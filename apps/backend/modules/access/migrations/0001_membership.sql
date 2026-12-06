-- +goose Up
-- Who may act on which unit. A read-only member (a foundation board member) reads the unit and writes nothing. Rows
-- are managed inside their unit (tenant policy). A person may also read their own memberships before any unit is
-- chosen (self policy): that is how the unit header is checked on every request.
CREATE TABLE membership (
    unit_id    uuid NOT NULL DEFAULT tenancy.current_unit(),
    subject    text NOT NULL CHECK (length(subject) BETWEEN 1 AND 100),
    read_only  boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (unit_id, subject)
);

ALTER TABLE membership ENABLE ROW LEVEL SECURITY;
ALTER TABLE membership FORCE ROW LEVEL SECURITY;
CREATE POLICY membership_tenant ON membership
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
CREATE POLICY membership_self ON membership FOR SELECT
    USING (subject = (SELECT tenancy.current_subject()));

GRANT USAGE ON SCHEMA access TO cendekia_app;
GRANT SELECT, INSERT, UPDATE, DELETE ON membership TO cendekia_app;

-- +goose Down
DROP TABLE membership;
REVOKE USAGE ON SCHEMA access FROM cendekia_app;
