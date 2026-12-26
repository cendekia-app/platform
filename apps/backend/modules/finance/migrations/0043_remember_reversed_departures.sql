-- +goose Up
CREATE TABLE savings_reinstatement (
    unit_id    uuid NOT NULL DEFAULT tenancy.current_unit(),
    student_id uuid NOT NULL,
    entry_id   uuid NOT NULL,
    PRIMARY KEY (unit_id, student_id, entry_id)
);

ALTER TABLE savings_reinstatement ENABLE ROW LEVEL SECURITY;
ALTER TABLE savings_reinstatement FORCE ROW LEVEL SECURITY;
CREATE POLICY savings_reinstatement_tenant ON savings_reinstatement
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT ON savings_reinstatement TO cendekia_app;

-- +goose Down
DROP TABLE savings_reinstatement;
