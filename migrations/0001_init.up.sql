CREATE TABLE IF NOT EXISTS transactions (
  id              UUID PRIMARY KEY,
  external_id     TEXT UNIQUE NOT NULL,
  card_id         TEXT NOT NULL,
  amount_cents    BIGINT NOT NULL,
  currency        TEXT NOT NULL,
  merchant_cat    TEXT NOT NULL,
  hour_of_day     INT NOT NULL,
  distance_km     DOUBLE PRECISION NOT NULL,
  score           DOUBLE PRECISION,
  decision        TEXT,
  created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS tx_card_idx ON transactions(card_id, created_at DESC);
CREATE INDEX IF NOT EXISTS tx_decision_idx ON transactions(decision, created_at DESC);
