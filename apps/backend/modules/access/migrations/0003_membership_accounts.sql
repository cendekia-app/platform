-- +goose Up
-- Expand in place. An opaque legacy subject needs an authoritative account
-- mapping. Never manufacture an account or a foundation for those rows.
ALTER TABLE membership
    ADD COLUMN account_id uuid,
    ADD COLUMN foundation_id uuid,
    ADD COLUMN status text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'revoked')),
    ADD COLUMN revoked_at timestamptz,
    ADD COLUMN version integer NOT NULL DEFAULT 1 CHECK (version > 0),
    ADD COLUMN created_by uuid NOT NULL DEFAULT '00000000-0000-0000-0000-000000000000',
    ADD CONSTRAINT membership_revocation CHECK ((status = 'revoked') = (revoked_at IS NOT NULL)),
    ADD CONSTRAINT membership_account UNIQUE (unit_id, account_id);
ALTER TABLE membership_role ADD COLUMN account_id uuid,
    ADD CONSTRAINT role_account UNIQUE (unit_id, account_id, role),
    ADD CONSTRAINT role_membership_account FOREIGN KEY (unit_id, account_id)
        REFERENCES membership (unit_id, account_id);

-- Both generations of writers must use the same identity for the self policies
-- and the account keys. The old text key and FK stay in place during rollout.
-- +goose StatementBegin
CREATE FUNCTION sync_account_subject() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.account_id IS NOT NULL THEN
        IF NEW.subject IS NULL THEN
            NEW.subject := NEW.account_id::text;
        ELSIF NEW.subject <> NEW.account_id::text THEN
            RAISE EXCEPTION 'inconsistent membership identity';
        END IF;
    ELSIF NEW.subject ~ '^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$' THEN
        NEW.account_id := NEW.subject::uuid;
    END IF;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER sync_member BEFORE INSERT OR UPDATE ON membership
    FOR EACH ROW EXECUTE FUNCTION sync_account_subject();
CREATE TRIGGER sync_role BEFORE INSERT OR UPDATE ON membership_role
    FOR EACH ROW EXECUTE FUNCTION sync_account_subject();

UPDATE membership SET account_id = subject::uuid
WHERE subject ~ '^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$';
UPDATE membership_role r SET account_id = m.account_id
FROM membership m WHERE m.unit_id = r.unit_id AND m.subject = r.subject AND m.account_id IS NOT NULL;
CREATE INDEX membership_active_account ON membership (account_id) WHERE status = 'active';
CREATE INDEX membership_active_foundation ON membership (account_id, foundation_id) WHERE status = 'active';
REVOKE DELETE ON membership FROM cendekia_app;

-- +goose Down
GRANT DELETE ON membership TO cendekia_app;
DROP INDEX membership_active_account;
DROP INDEX membership_active_foundation;
DROP TRIGGER sync_role ON membership_role;
DROP TRIGGER sync_member ON membership;
DROP FUNCTION sync_account_subject();
ALTER TABLE membership_role DROP COLUMN account_id;
ALTER TABLE membership DROP COLUMN account_id, DROP COLUMN foundation_id, DROP COLUMN status,
    DROP COLUMN revoked_at, DROP COLUMN version, DROP COLUMN created_by;
