// Package scorer talks to the Python ML sidecar.
//
// We treat the sidecar as a hot dependency on the request path, so we set
// aggressive timeouts and track latency. If scoring fails we surface the
// error rather than silently approving — fail-closed is the right default
// for a fraud system.
package scorer

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"
)

type Request struct {
	AmountCents  int64   `json:"amount_cents"`
	HourOfDay    int     `json:"hour_of_day"`
	MerchantCat  string  `json:"merchant_cat"`
	DistanceKM   float64 `json:"distance_km"`
}

type Response struct {
	Score    float64 `json:"score"`
	Decision string  `json:"decision"`
}

type Client struct {
	url    string
	http   *http.Client

	mu     sync.Mutex
	latencies []time.Duration
}

func New(url string) *Client {
	return &Client{
		url:  url,
		http: &http.Client{Timeout: 250 * time.Millisecond},
	}
}

func (c *Client) Score(ctx context.Context, r Request) (*Response, error) {
	body, _ := json.Marshal(r)
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, c.url+"/score", bytes.NewReader(body))
	req.Header.Set("content-type", "application/json")

	start := time.Now()
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("scorer call: %w", err)
	}
	defer resp.Body.Close()
	c.record(time.Since(start))

	if resp.StatusCode != 200 {
		return nil, errors.New("scorer non-200")
	}
	var out Response
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) record(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.latencies = append(c.latencies, d)
	if len(c.latencies) > 1000 {
		c.latencies = c.latencies[len(c.latencies)-1000:]
	}
}

// Percentile returns approximate p50/p99 over the last 1000 calls.
func (c *Client) Percentile(p float64) time.Duration {
	c.mu.Lock()
	defer c.mu.Unlock()
	n := len(c.latencies)
	if n == 0 {
		return 0
	}
	cp := make([]time.Duration, n)
	copy(cp, c.latencies)
	// insertion sort for small n on the hot path is fine; we cap at 1000
	for i := 1; i < n; i++ {
		for j := i; j > 0 && cp[j-1] > cp[j]; j-- {
			cp[j-1], cp[j] = cp[j], cp[j-1]
		}
	}
	idx := int(float64(n-1) * p)
	return cp[idx]
}
