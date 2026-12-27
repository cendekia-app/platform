-- +goose Up
-- Approved references are provisioned by the owner. Neither runtime login can
-- assign roles or infer them from account or membership IDs.
CREATE TABLE consent_roles (
 foundation_id uuid NOT NULL,
 effective_from date NOT NULL,
 effective_until date CHECK (effective_until>=effective_from),
 controller_ref uuid NOT NULL,
 processor_ref uuid NOT NULL,
 PRIMARY KEY (foundation_id,effective_from)
);
ALTER TABLE consent_roles ENABLE ROW LEVEL SECURITY;
ALTER TABLE consent_roles FORCE ROW LEVEL SECURITY;
CREATE POLICY role_scope ON consent_roles FOR SELECT TO cendekia_app
 USING (foundation_id=(SELECT tenancy.current_foundation()));
GRANT SELECT ON consent_roles TO cendekia_app;
-- +goose Down
DROP TABLE consent_roles;
