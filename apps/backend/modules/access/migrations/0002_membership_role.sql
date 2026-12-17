-- +goose Up
-- The roles a member holds in a unit (spec 0005 FR-001, BR-002). Permissions come from the roles through the matrix in
-- code; nothing grants a permission to a person directly. A role change replaces the set, so rows are inserted and
-- deleted, never updated. Same policies as membership: managed inside the unit, readable by the person themselves.
CREATE TABLE membership_role (
    unit_id    uuid NOT NULL DEFAULT tenancy.current_unit(),
    subject    text NOT NULL,
    role       text NOT NULL CHECK (role IN ('operator', 'treasurer', 'teller', 'homeroom_teacher', 'principal',
                                             'foundation_board', 'guardian', 'console_staff')),
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (unit_id, subject, role),
    FOREIGN KEY (unit_id, subject) REFERENCES membership (unit_id, subject) ON DELETE CASCADE
);

ALTER TABLE membership_role ENABLE ROW LEVEL SECURITY;
ALTER TABLE membership_role FORCE ROW LEVEL SECURITY;
CREATE POLICY membership_role_tenant ON membership_role
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
CREATE POLICY membership_role_self ON membership_role FOR SELECT
    USING (subject = (SELECT tenancy.current_subject()));

GRANT SELECT, INSERT, DELETE ON membership_role TO cendekia_app;

-- +goose Down
DROP TABLE membership_role;
