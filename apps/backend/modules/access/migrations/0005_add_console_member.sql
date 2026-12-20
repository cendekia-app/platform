-- +goose Up
CREATE TABLE console_member (
    account_id uuid PRIMARY KEY,
    created_by uuid NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
ALTER TABLE console_member ENABLE ROW LEVEL SECURITY;
ALTER TABLE console_member FORCE ROW LEVEL SECURITY;
CREATE POLICY console_member_self ON console_member FOR SELECT TO cendekia_app
    USING (account_id = (SELECT tenancy.current_subject())::uuid);
GRANT SELECT ON console_member TO cendekia_app;

-- +goose Down
DROP TABLE console_member;
