-- +goose Up
CREATE TABLE syahadah (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    exam_id uuid NOT NULL,
    student_id uuid NOT NULL,
    edition integer NOT NULL CHECK (edition > 0),
    number text NOT NULL CHECK (number <> ''),
    pupil text NOT NULL,
    school text NOT NULL,
    principal text NOT NULL CHECK (btrim(principal) <> ''),
    staff_number text NOT NULL CHECK (btrim(staff_number) <> ''),
    subject text NOT NULL,
    mark integer NOT NULL CHECK (mark BETWEEN 0 AND 100),
    held_on date NOT NULL,
    issued_on date NOT NULL,
    issued_by uuid NOT NULL,
    issued_at timestamptz NOT NULL,
    submission_key text NOT NULL,
    review text NOT NULL,
    cancelled_at timestamptz,
    cancelled_by uuid,
    reason text CHECK (length(btrim(reason)) BETWEEN 1 AND 300),
    CHECK (num_nonnulls(cancelled_at,cancelled_by,reason) IN (0,3)),
    FOREIGN KEY (unit_id,exam_id) REFERENCES exam(unit_id,id),
    UNIQUE (unit_id,number),
    UNIQUE (unit_id,exam_id,edition),
    UNIQUE (unit_id,submission_key)
);
CREATE UNIQUE INDEX valid_syahadah ON syahadah(unit_id,exam_id) WHERE cancelled_at IS NULL;
ALTER TABLE syahadah ENABLE ROW LEVEL SECURITY;
ALTER TABLE syahadah FORCE ROW LEVEL SECURITY;
CREATE POLICY syahadah_tenant ON syahadah TO cendekia_app
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT ON syahadah TO cendekia_app;
GRANT UPDATE (cancelled_at,cancelled_by,reason) ON syahadah TO cendekia_app;

CREATE POLICY syahadah_family ON syahadah FOR SELECT TO CURRENT_USER
    USING (unit_id = (SELECT tenancy.family_unit()) AND student_id = (SELECT tenancy.family_child()) AND cancelled_at IS NULL);
CREATE FUNCTION family_syahadah() RETURNS TABLE (
    exam_id uuid, number text, pupil text, school text, principal text, staff_number text,
    subject text, mark integer, held_on date, issued_on date
) LANGUAGE sql STABLE SECURITY DEFINER SET search_path = tahfizh, pg_temp AS $$
SELECT s.exam_id,s.number,s.pupil,s.school,s.principal,s.staff_number,s.subject,s.mark,s.held_on,s.issued_on
FROM tahfizh.syahadah s JOIN tahfizh.exam e ON (e.unit_id,e.id,e.student_id)=(s.unit_id,s.exam_id,s.student_id)
WHERE s.unit_id=(SELECT tenancy.family_unit()) AND s.student_id=(SELECT tenancy.family_child())
  AND s.cancelled_at IS NULL AND e.voided_at IS NULL AND e.passed
$$;
REVOKE ALL ON FUNCTION family_syahadah() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION family_syahadah() TO cendekia_family;

-- +goose Down
DROP FUNCTION family_syahadah();
DROP TABLE syahadah;
