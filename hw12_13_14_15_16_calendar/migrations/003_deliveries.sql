CREATE TABLE IF NOT EXISTS deliveries (
 event_id text PRIMARY KEY,
 delivered_at timestamptz NOT NULL DEFAULT now()
);
