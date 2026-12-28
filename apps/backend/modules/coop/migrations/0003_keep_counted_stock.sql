-- +goose Up
-- The changes on the shelf cannot tell us what was counted, especially when nothing moved.
ALTER TABLE movement ADD COLUMN counted jsonb
    CHECK (counted IS NULL OR (kind = 'count' AND jsonb_typeof(counted) = 'array'
        AND jsonb_array_length(counted) BETWEEN 1 AND 100));

-- +goose Down
ALTER TABLE movement DROP COLUMN counted;
