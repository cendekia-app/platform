-- +goose Up
-- An assessment that another module filled in, such as an exam. Sending again finds it here.
ALTER TABLE assessment ADD COLUMN source_id uuid;
CREATE UNIQUE INDEX assessment_source ON assessment (unit_id, gradebook_id, source_id);
GRANT UPDATE (source_id) ON assessment TO cendekia_app;

-- +goose Down
DROP INDEX assessment_source;
ALTER TABLE assessment DROP COLUMN source_id;
