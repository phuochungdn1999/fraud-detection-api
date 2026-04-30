package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/binn/fraud-detection-api/internal/scorer"
	"github.com/binn/fraud-detection-api/internal/store"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type Server struct {
	st       *store.Store
	scorer   *scorer.Client

	subsMu sync.Mutex
	subs   map[chan *store.Transaction]struct{}
}

func New(st *store.Store, sc *scorer.Client) http.Handler {
	s := &Server{st: st, scorer: sc, subs: map[chan *store.Transaction]struct{}{}}
	r := chi.NewRouter()
	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("ok")) })
	r.Get("/metrics", s.metrics)
	r.Route("/v1", func(r chi.Router) {
		r.Post("/transactions", s.ingest)
		r.Get("/transactions/{id}", s.get)
		r.Get("/alerts/stream", s.stream)
	})
	return r
}

type ingestReq struct {
	ExternalID  string  `json:"externalId"`
	CardID      string  `json:"cardId"`
	AmountCents int64   `json:"amountCents"`
	Currency    string  `json:"currency"`
	MerchantCat string  `json:"merchantCategory"`
	HourOfDay   int     `json:"hourOfDay"`
	DistanceKM  float64 `json:"distanceKm"`
}

func (s *Server) ingest(w http.ResponseWriter, r *http.Request) {
	var body ingestReq
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "bad json", 400)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 500*time.Millisecond)
	defer cancel()

	res, err := s.scorer.Score(ctx, scorer.Request{
		AmountCents: body.AmountCents,
		HourOfDay:   body.HourOfDay,
		MerchantCat: body.MerchantCat,
		DistanceKM:  body.DistanceKM,
	})
	if err != nil {
		http.Error(w, fmt.Sprintf("scoring failed: %v", err), 502)
		return
	}

	t := &store.Transaction{
		ID:          uuid.NewString(),
		ExternalID:  body.ExternalID,
		CardID:      body.CardID,
		AmountCents: body.AmountCents,
		Currency:    body.Currency,
		MerchantCat: body.MerchantCat,
		HourOfDay:   body.HourOfDay,
		DistanceKM:  body.DistanceKM,
		Score:       &res.Score,
		Decision:    &res.Decision,
		CreatedAt:   time.Now(),
	}
	if err := s.st.Insert(r.Context(), t); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	if res.Decision == "block" || res.Decision == "review" {
		s.fanout(t)
	}
	writeJSON(w, 201, t)
}

func (s *Server) get(w http.ResponseWriter, r *http.Request) {
	t, err := s.st.Get(r.Context(), chi.URLParam(r, "id"))
	if errors.Is(err, store.ErrNotFound) {
		http.Error(w, "not found", 404)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	writeJSON(w, 200, t)
}

func (s *Server) stream(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", 500)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	ch := make(chan *store.Transaction, 16)
	s.subsMu.Lock()
	s.subs[ch] = struct{}{}
	s.subsMu.Unlock()
	defer func() {
		s.subsMu.Lock()
		delete(s.subs, ch)
		s.subsMu.Unlock()
	}()

	for {
		select {
		case <-r.Context().Done():
			return
		case t := <-ch:
			b, _ := json.Marshal(t)
			fmt.Fprintf(w, "data: %s\n\n", b)
			flusher.Flush()
		}
	}
}

func (s *Server) fanout(t *store.Transaction) {
	s.subsMu.Lock()
	defer s.subsMu.Unlock()
	for ch := range s.subs {
		select {
		case ch <- t:
		default:
			// slow consumer; drop rather than block the request path
		}
	}
}

func (s *Server) metrics(w http.ResponseWriter, _ *http.Request) {
	p50 := s.scorer.Percentile(0.50).Microseconds()
	p99 := s.scorer.Percentile(0.99).Microseconds()
	fmt.Fprintf(w, "# TYPE scorer_latency_microseconds gauge\n")
	fmt.Fprintf(w, "scorer_latency_microseconds{quantile=\"0.5\"} %d\n", p50)
	fmt.Fprintf(w, "scorer_latency_microseconds{quantile=\"0.99\"} %d\n", p99)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("content-type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}
