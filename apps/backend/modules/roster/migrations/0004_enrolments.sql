-- +goose Up
CREATE TABLE enrolment (
    id         uuid PRIMARY KEY,
    unit_id    uuid NOT NULL DEFAULT tenancy.current_unit(),
    created_at timestamptz NOT NULL DEFAULT now()
);
-- Natural keys are unique per unit: UNIQUE (unit_id, <key>). Indexes lead with unit_id.
CREATE INDEX enrolment_unit_id_idx ON enrolment (unit_id);

ALTER TABLE enrolment ENABLE ROW LEVEL SECURITY;
ALTER TABLE enrolment FORCE ROW LEVEL SECURITY;
CREATE POLICY enrolment_tenant ON enrolment
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT, UPDATE ON enrolment TO cendekia_app;

-- +goose Down
DROP TABLE enrolment;
