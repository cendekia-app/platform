-- +goose Up
-- A guardian's word that a child is sick or away (0037). The reason can hold health data, so a scope that only reads,
-- such as the board's, gets none of it.
CREATE TABLE leave_notice (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    student_id     uuid NOT NULL,
    guardian_id    uuid NOT NULL,
    kind           text NOT NULL CHECK (kind IN ('sakit', 'izin')),
    first_day      date NOT NULL,
    last_day       date NOT NULL,
    reason         text NOT NULL CHECK (length(reason) BETWEEN 1 AND 500),
    submission_key text NOT NULL CHECK (length(submission_key) BETWEEN 1 AND 64),
    sent_at        timestamptz NOT NULL,
    cancelled_at   timestamptz,
    UNIQUE (unit_id, id),
    UNIQUE (unit_id, student_id, guardian_id, submission_key),
    CHECK (last_day BETWEEN first_day AND first_day + 30)
);
CREATE INDEX leave_notice_days ON leave_notice (unit_id, student_id, last_day);

ALTER TABLE leave_notice ENABLE ROW LEVEL SECURITY;
ALTER TABLE leave_notice FORCE ROW LEVEL SECURITY;
CREATE POLICY leave_notice_tenant ON leave_notice FOR SELECT TO cendekia_app
    USING (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT ON leave_notice TO cendekia_app;

-- A guardian has only what they wrote themselves about the child of the request.
CREATE POLICY leave_notice_family ON leave_notice TO cendekia_family
    USING (unit_id = (SELECT tenancy.family_unit()) AND student_id = (SELECT tenancy.family_child())
        AND guardian_id = (SELECT tenancy.family_guardian()))
    WITH CHECK (unit_id = (SELECT tenancy.family_unit()) AND student_id = (SELECT tenancy.family_child())
        AND guardian_id = (SELECT tenancy.family_guardian()));
GRANT SELECT, INSERT, UPDATE (cancelled_at) ON leave_notice TO cendekia_family;

-- +goose Down
DROP TABLE leave_notice;
