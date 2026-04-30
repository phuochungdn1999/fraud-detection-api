package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Transaction struct {
	ID          string    `json:"id"`
	ExternalID  string    `json:"externalId"`
	CardID      string    `json:"cardId"`
	AmountCents int64     `json:"amountCents"`
	Currency    string    `json:"currency"`
	MerchantCat string    `json:"merchantCategory"`
	HourOfDay   int       `json:"hourOfDay"`
	DistanceKM  float64   `json:"distanceKm"`
	Score       *float64  `json:"score,omitempty"`
	Decision    *string   `json:"decision,omitempty"`
	CreatedAt   time.Time `json:"createdAt"`
}

type Store struct{ db *pgxpool.Pool }

func New(db *pgxpool.Pool) *Store { return &Store{db: db} }

var ErrNotFound = errors.New("not found")

func (s *Store) Insert(ctx context.Context, t *Transaction) error {
	_, err := s.db.Exec(ctx, `
		INSERT INTO transactions(id, external_id, card_id, amount_cents, currency,
		                          merchant_cat, hour_of_day, distance_km, score, decision)
		VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
		ON CONFLICT (external_id) DO NOTHING`,
		t.ID, t.ExternalID, t.CardID, t.AmountCents, t.Currency,
		t.MerchantCat, t.HourOfDay, t.DistanceKM, t.Score, t.Decision)
	return err
}

func (s *Store) Get(ctx context.Context, id string) (*Transaction, error) {
	row := s.db.QueryRow(ctx, `
		SELECT id, external_id, card_id, amount_cents, currency,
		       merchant_cat, hour_of_day, distance_km, score, decision, created_at
		FROM transactions WHERE id=$1`, id)
	var t Transaction
	err := row.Scan(&t.ID, &t.ExternalID, &t.CardID, &t.AmountCents, &t.Currency,
		&t.MerchantCat, &t.HourOfDay, &t.DistanceKM, &t.Score, &t.Decision, &t.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &t, err
}
