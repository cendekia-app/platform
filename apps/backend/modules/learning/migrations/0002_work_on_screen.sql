-- +goose Up
-- Pupils with an account hand in on screen when the teacher allows it, and read what the teacher noted (0047).
ALTER TABLE assignment ADD COLUMN on_screen boolean NOT NULL DEFAULT false;
ALTER TABLE submission ADD COLUMN note text NOT NULL DEFAULT '' CHECK (length(note) <= 500);
GRANT UPDATE (on_screen) ON assignment TO cendekia_app;
GRANT UPDATE (note) ON submission TO cendekia_app;

-- The last text a pupil handed in. What the teacher makes of it stays in submission.
CREATE TABLE answer (
    unit_id       uuid NOT NULL DEFAULT tenancy.current_unit(),
    assignment_id uuid NOT NULL,
    student_id    uuid NOT NULL,
    body          text NOT NULL CHECK (length(body) BETWEEN 1 AND 10000),
    handed_in_at  timestamptz NOT NULL,
    PRIMARY KEY (unit_id, assignment_id, student_id),
    FOREIGN KEY (unit_id, assignment_id) REFERENCES assignment (unit_id, id)
);
ALTER TABLE answer ENABLE ROW LEVEL SECURITY;
ALTER TABLE answer FORCE ROW LEVEL SECURITY;
CREATE POLICY answer_tenant ON answer FOR SELECT TO cendekia_app
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]));
GRANT SELECT ON answer TO cendekia_app;

-- A family reads the work given to the class of today and the record of the child. Only the pupil writes, and only until
-- the teacher recorded something.
GRANT USAGE ON SCHEMA learning TO cendekia_family;
GRANT SELECT (unit_id, id, teaching_id, class_group_id, title, topic, instructions, given_on, due_on, scored, on_screen) ON assignment TO cendekia_family;
GRANT SELECT ON submission TO cendekia_family;
GRANT SELECT, INSERT, UPDATE (body, handed_in_at) ON answer TO cendekia_family;
CREATE POLICY assignment_family ON assignment FOR SELECT TO cendekia_family
    USING (unit_id = (SELECT tenancy.family_unit()) AND class_group_id = (SELECT tenancy.family_class()));
CREATE POLICY submission_family ON submission FOR SELECT TO cendekia_family
    USING (unit_id = (SELECT tenancy.family_unit()) AND student_id = (SELECT tenancy.family_child()));
CREATE POLICY answer_family ON answer FOR SELECT TO cendekia_family
    USING (unit_id = (SELECT tenancy.family_unit()) AND student_id = (SELECT tenancy.family_child()));
-- +goose StatementBegin
DO $$
DECLARE own text := 'unit_id = (SELECT tenancy.family_unit()) AND student_id = (SELECT tenancy.family_pupil())
    AND EXISTS (SELECT 1 FROM learning.assignment g WHERE g.unit_id = answer.unit_id AND g.id = answer.assignment_id AND g.on_screen)
    AND NOT EXISTS (SELECT 1 FROM learning.submission w WHERE w.unit_id = answer.unit_id AND w.assignment_id = answer.assignment_id
        AND w.student_id = answer.student_id)';
BEGIN
    EXECUTE format('CREATE POLICY answer_family_add ON answer FOR INSERT TO cendekia_family WITH CHECK (%s)', own);
    EXECUTE format('CREATE POLICY answer_family_change ON answer FOR UPDATE TO cendekia_family USING (%s)', own);
END
$$;
-- +goose StatementEnd

-- +goose Down
DROP TABLE answer;
DROP POLICY assignment_family ON assignment;
DROP POLICY submission_family ON submission;
REVOKE ALL ON assignment, submission FROM cendekia_family;
REVOKE USAGE ON SCHEMA learning FROM cendekia_family;
ALTER TABLE submission DROP COLUMN note;
ALTER TABLE assignment DROP COLUMN on_screen;
