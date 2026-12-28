-- +goose Up
-- A guardian's read is logged in the guardian's own transaction (0036 FR-014): only about the child of the request, and
-- never as somebody else. The family role still cannot read the log.
GRANT USAGE ON SCHEMA audit TO cendekia_family;
GRANT INSERT ON read_entry TO cendekia_family;
CREATE POLICY read_entry_family ON read_entry FOR INSERT TO cendekia_family
    WITH CHECK (unit_id = (SELECT tenancy.family_unit()) AND actor_kind = 'guardian' AND purpose = 'view'
        AND target_ids = ARRAY[(SELECT tenancy.family_child())]);

-- +goose Down
DROP POLICY read_entry_family ON read_entry;
REVOKE INSERT ON read_entry FROM cendekia_family;
REVOKE USAGE ON SCHEMA audit FROM cendekia_family;
