-- +goose Up
-- Console staff read the trail without the network details of school staff (spec 0009, Data), and each of those reads
-- is itself logged: under the unit when one is chosen, else under the platform (the nil UUID).
CREATE POLICY entry_console_read ON entry FOR SELECT TO cendekia_console
    USING ((SELECT tenancy.console_scope()));
GRANT SELECT (id, unit_id, seq, hash, occurred_at, actor_kind, actor_subject, role, action, target_type, target_id,
    changes, note) ON entry TO cendekia_console;
CREATE POLICY read_entry_console_append ON read_entry FOR INSERT TO cendekia_console
    WITH CHECK ((SELECT tenancy.console_scope()) AND actor_kind = 'console');
GRANT INSERT ON read_entry TO cendekia_console;
CREATE POLICY chain_break_console_read ON chain_break FOR SELECT TO cendekia_console
    USING ((SELECT tenancy.console_scope()));
GRANT SELECT ON chain_break TO cendekia_console;
CREATE INDEX chain_break_console_idx ON chain_break (detected_at DESC, id DESC);

-- The console lists every chain together, newest first.
CREATE INDEX audit_entry_platform_idx ON entry (occurred_at DESC, id DESC);

-- +goose Down
DROP INDEX audit_entry_platform_idx;
DROP INDEX chain_break_console_idx;
REVOKE SELECT ON chain_break FROM cendekia_console;
DROP POLICY chain_break_console_read ON chain_break;
REVOKE INSERT ON read_entry FROM cendekia_console;
DROP POLICY read_entry_console_append ON read_entry;
REVOKE SELECT (id, unit_id, seq, hash, occurred_at, actor_kind, actor_subject, role, action, target_type, target_id,
    changes, note) ON entry FROM cendekia_console;
DROP POLICY entry_console_read ON entry;
