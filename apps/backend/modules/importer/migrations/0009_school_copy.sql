-- +goose Up
-- The school's own copy is an archive, and it may hold more rows than one list.
ALTER TABLE export DROP CONSTRAINT export_format_check, DROP CONSTRAINT export_row_count_check,
 ADD CONSTRAINT export_format_check CHECK (format IN ('csv','xlsx','zip')),
 ADD CONSTRAINT export_row_count_check CHECK (row_count BETWEEN 0 AND 2000000);

-- What a finished file holds, so that every later read of it can say the same (0050 FR-006).
ALTER TABLE export ADD COLUMN parts text[] NOT NULL DEFAULT '{}';

-- +goose Down
ALTER TABLE export DROP COLUMN parts;
DELETE FROM job WHERE export_id IN (SELECT id FROM export WHERE format='zip');
DELETE FROM export WHERE format='zip';
ALTER TABLE export DROP CONSTRAINT export_format_check, DROP CONSTRAINT export_row_count_check,
 ADD CONSTRAINT export_format_check CHECK (format IN ('csv','xlsx')),
 ADD CONSTRAINT export_row_count_check CHECK (row_count BETWEEN 0 AND 50000);
