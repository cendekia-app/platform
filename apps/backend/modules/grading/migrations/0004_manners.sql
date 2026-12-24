-- +goose Up
-- The three words of the report book of a madrasah diniyah takmiliyah (spec 0062). Empty until given, and elsewhere.
ALTER TABLE pupil_report
    ADD COLUMN conduct     text NOT NULL DEFAULT '' CHECK (conduct IN ('', 'A', 'B', 'C', 'K')),
    ADD COLUMN diligence   text NOT NULL DEFAULT '' CHECK (diligence IN ('', 'A', 'B', 'C', 'K')),
    ADD COLUMN cleanliness text NOT NULL DEFAULT '' CHECK (cleanliness IN ('', 'A', 'B', 'C', 'K'));
GRANT UPDATE (conduct, diligence, cleanliness) ON pupil_report TO cendekia_app;

-- +goose Down
ALTER TABLE pupil_report DROP COLUMN conduct, DROP COLUMN diligence, DROP COLUMN cleanliness;
