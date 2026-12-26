-- +goose Up
ALTER TABLE import ADD COLUMN label_supplied boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE import DROP COLUMN label_supplied;
