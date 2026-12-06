-- +goose Up
-- A foreign key check skips row-level security, so a key on account_id alone would let an entry of one unit point at
-- another unit's account. The key now includes unit_id: an entry and its account always belong to the same unit.
ALTER TABLE savings_account ADD CONSTRAINT savings_account_unit_id_id_key UNIQUE (unit_id, id);
ALTER TABLE savings_entry DROP CONSTRAINT savings_entry_account_id_fkey;
ALTER TABLE savings_entry ADD CONSTRAINT savings_entry_account_fkey
    FOREIGN KEY (unit_id, account_id) REFERENCES savings_account (unit_id, id);

-- Entries are append-only for everyone, the table owner included: corrections are new rows (kind 'correction').
-- The application role has no UPDATE or DELETE grant; this trigger also stops a migration or a manual session.
-- +goose StatementBegin
CREATE FUNCTION refuse_entry_change() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    RAISE EXCEPTION 'savings entries are append-only; record a correction instead'
        USING ERRCODE = 'insufficient_privilege';
END
$$;
-- +goose StatementEnd
CREATE TRIGGER savings_entry_append_only
    BEFORE UPDATE OR DELETE ON savings_entry
    FOR EACH ROW EXECUTE FUNCTION refuse_entry_change();
CREATE TRIGGER savings_entry_no_truncate
    BEFORE TRUNCATE ON savings_entry
    FOR EACH STATEMENT EXECUTE FUNCTION refuse_entry_change();

-- +goose Down
DROP TRIGGER savings_entry_no_truncate ON savings_entry;
DROP TRIGGER savings_entry_append_only ON savings_entry;
DROP FUNCTION refuse_entry_change();
ALTER TABLE savings_entry DROP CONSTRAINT savings_entry_account_fkey;
ALTER TABLE savings_entry ADD CONSTRAINT savings_entry_account_id_fkey
    FOREIGN KEY (account_id) REFERENCES savings_account (id);
ALTER TABLE savings_account DROP CONSTRAINT savings_account_unit_id_id_key;
