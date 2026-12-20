-- +goose Up
CREATE TABLE enrolment (
    id         uuid PRIMARY KEY,
    unit_id    uuid NOT NULL DEFAULT tenancy.current_unit(),
    created_at timestamptz NOT NULL DEFAULT now(),
    student_id uuid NOT NULL,
    semester_id uuid NOT NULL,
    status text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'ended')),
    ended_on date,
    end_reason text CHECK (end_reason IN ('withdrawn', 'transferred_out', 'graduated', 'entered_in_error')),
    ended_by_entry_id uuid,
    cancellation_note text CHECK (length(cancellation_note) BETWEEN 3 AND 200),
    version integer NOT NULL DEFAULT 1 CHECK (version > 0),
    UNIQUE (unit_id,id),
    UNIQUE (unit_id,student_id,semester_id),
    FOREIGN KEY (unit_id,semester_id) REFERENCES semester (unit_id,id),
    CHECK ((status='ended') = (ended_on IS NOT NULL)),
    CHECK ((status='ended') = (end_reason IS NOT NULL))
);
CREATE INDEX enrolment_unit_id_idx ON enrolment (unit_id);

ALTER TABLE enrolment ENABLE ROW LEVEL SECURITY;
ALTER TABLE enrolment FORCE ROW LEVEL SECURITY;
CREATE POLICY enrolment_tenant ON enrolment
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT, UPDATE ON enrolment TO cendekia_app;

-- +goose Down
DROP TABLE enrolment;
