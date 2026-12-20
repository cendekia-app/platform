-- +goose Up
-- Missing jurisdiction cannot establish regional clearance.
ALTER TABLE unit ADD COLUMN regency text CHECK (length(trim(regency)) BETWEEN 2 AND 100);

-- +goose Down
ALTER TABLE unit DROP COLUMN regency;
