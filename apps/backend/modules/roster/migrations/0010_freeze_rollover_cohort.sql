-- +goose Up
-- Historical plans have no reliable record of who was excluded on approval.
ALTER TABLE rollover_decision ADD COLUMN excluded_at_lock boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE rollover_decision DROP COLUMN excluded_at_lock;
