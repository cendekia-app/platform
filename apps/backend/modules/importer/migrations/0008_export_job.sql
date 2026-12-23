-- +goose Up
ALTER TABLE export ADD COLUMN request_key text, ADD COLUMN request_hash bytea,
 ADD UNIQUE (unit_id,subject,request_key), ADD UNIQUE(unit_id,id);
ALTER TABLE job ALTER COLUMN import_id DROP NOT NULL, ADD COLUMN export_id uuid UNIQUE,
 ADD FOREIGN KEY (unit_id,export_id) REFERENCES export(unit_id,id),
 ADD CONSTRAINT job_kind_target CHECK ((kind='export' AND export_id IS NOT NULL AND import_id IS NULL)
 OR (kind<>'export' AND export_id IS NULL AND import_id IS NOT NULL));

-- +goose Down
DELETE FROM job WHERE kind='export';
ALTER TABLE job DROP CONSTRAINT job_kind_target,DROP COLUMN export_id,ALTER COLUMN import_id SET NOT NULL;
ALTER TABLE export DROP COLUMN request_key,DROP COLUMN request_hash,DROP CONSTRAINT export_unit_id_id_key;
