-- +goose Up
-- Only aggregate counts may be read across a foundation. No pupil IDs leave the unit.
CREATE TABLE active_student_total (
    unit_id uuid PRIMARY KEY DEFAULT tenancy.current_unit(),
    foundation_id uuid NOT NULL,
    active integer NOT NULL CHECK (active >= 0)
);
CREATE INDEX student_total_foundation_idx ON active_student_total (foundation_id);

-- Backfill before FORCE on the new aggregate. The migration owner holds the student lock until commit.
ALTER TABLE student NO FORCE ROW LEVEL SECURITY;
INSERT INTO active_student_total (unit_id, foundation_id, active)
SELECT unit_id, foundation_id, count(*) FROM student WHERE status = 'active' GROUP BY unit_id, foundation_id;
ALTER TABLE student FORCE ROW LEVEL SECURITY;

ALTER TABLE active_student_total ENABLE ROW LEVEL SECURITY;
ALTER TABLE active_student_total FORCE ROW LEVEL SECURITY;
CREATE POLICY active_student_total_tenant ON active_student_total
    USING (unit_id = (SELECT tenancy.current_unit()) OR foundation_id = (SELECT tenancy.current_foundation()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT, UPDATE ON active_student_total TO cendekia_app;

-- +goose Down
DROP TABLE active_student_total;
