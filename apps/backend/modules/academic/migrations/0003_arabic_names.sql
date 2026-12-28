-- +goose Up
-- The subject in Arabic, printed under its name on a report card (spec 0062). Empty when the school prints none.
ALTER TABLE subject ADD COLUMN name_ar text NOT NULL DEFAULT '' CHECK (length(name_ar) <= 100 AND name_ar = btrim(name_ar));
GRANT UPDATE (name_ar) ON subject TO cendekia_app;

-- +goose Down
ALTER TABLE subject DROP COLUMN name_ar;
