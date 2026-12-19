-- +goose Up
CREATE TABLE monitors (
  id bigserial PRIMARY KEY,
  name text NOT NULL,
  url text NOT NULL,
  interval_sec int NOT NULL DEFAULT 60 CHECK (interval_sec >= 30),
  expected_code int NOT NULL DEFAULT 200 CHECK (expected_code BETWEEN 100 AND 599),
  active boolean NOT NULL DEFAULT true,
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE checks (
  id bigserial PRIMARY KEY,
  monitor_id bigint NOT NULL REFERENCES monitors(id) ON DELETE CASCADE,
  checked_at timestamptz NOT NULL DEFAULT now(),
  ok boolean NOT NULL,
  status_code int,
  latency_ms int NOT NULL,
  error text
);

CREATE INDEX checks_monitor_time ON checks (monitor_id, checked_at DESC);

-- +goose Down
DROP TABLE checks;
DROP TABLE monitors;
