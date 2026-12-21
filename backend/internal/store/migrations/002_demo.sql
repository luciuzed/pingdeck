-- +goose Up
CREATE TABLE demo_seed (
  id boolean PRIMARY KEY DEFAULT true CHECK (id)
);

-- +goose Down
DROP TABLE demo_seed;
