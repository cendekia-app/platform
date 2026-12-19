-- +goose Up
CREATE TABLE invitation (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    purpose text NOT NULL CHECK (purpose IN ('new_account', 'relink')),
    staff_id uuid NOT NULL,
    account_id uuid REFERENCES account(id),
    email text NOT NULL CHECK (length(email) BETWEEN 3 AND 254 AND email = lower(email)),
    roles text[] NOT NULL CHECK (cardinality(roles) BETWEEN 1 AND 6),
    token_hash bytea NOT NULL UNIQUE CHECK (octet_length(token_hash) = 32),
    clerk_invitation_id text,
    status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','accepted','revoked','expired')),
    expires_at timestamptz NOT NULL,
    invited_by uuid NOT NULL,
    create_key text NOT NULL,
    accept_key text,
    UNIQUE (unit_id,invited_by,create_key),
    replaces_id uuid,
    accepted_at timestamptz,
    version integer NOT NULL DEFAULT 1 CHECK (version > 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (unit_id,id),
    FOREIGN KEY (unit_id,replaces_id) REFERENCES invitation(unit_id,id),
    CHECK (account_id IS NOT NULL OR (purpose <> 'relink' AND status <> 'accepted')),
    CHECK ((status = 'accepted') = (accepted_at IS NOT NULL))
);
CREATE UNIQUE INDEX pending_staff ON invitation (unit_id,staff_id) WHERE status='pending';
CREATE INDEX invitation_page ON invitation (unit_id,created_at DESC,id);
CREATE INDEX invitation_expiry ON invitation (expires_at) WHERE status='pending';

CREATE FUNCTION current_token_hash() RETURNS bytea LANGUAGE sql STABLE PARALLEL SAFE
    AS $$ SELECT decode(NULLIF(current_setting('auth.token_hash',true),''),'hex') $$;

ALTER TABLE invitation ENABLE ROW LEVEL SECURITY;
ALTER TABLE invitation FORCE ROW LEVEL SECURITY;
CREATE POLICY invitation_tenant ON invitation
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
CREATE POLICY invitation_by_token ON invitation FOR SELECT TO cendekia_app
    USING (token_hash = (SELECT auth.current_token_hash()));
CREATE POLICY invitation_accept ON invitation FOR UPDATE TO cendekia_app
    USING (token_hash = (SELECT auth.current_token_hash()) AND status='pending')
    WITH CHECK (token_hash = (SELECT auth.current_token_hash()) AND status='accepted');
GRANT SELECT, INSERT, UPDATE ON invitation TO cendekia_app;

CREATE TABLE outbox (
    id uuid PRIMARY KEY,
    name text NOT NULL,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    occurred_at timestamptz NOT NULL,
    payload jsonb NOT NULL,
    published_at timestamptz
);
CREATE INDEX outbox_unpublished_idx ON outbox (occurred_at) WHERE published_at IS NULL;
ALTER TABLE outbox ENABLE ROW LEVEL SECURITY;
ALTER TABLE outbox FORCE ROW LEVEL SECURITY;
CREATE POLICY outbox_tenant ON outbox
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT ON outbox TO cendekia_app;
GRANT USAGE ON SCHEMA auth TO cendekia_relay;
GRANT SELECT, UPDATE (published_at) ON outbox TO cendekia_relay;
CREATE POLICY outbox_relay ON outbox TO cendekia_relay USING (true) WITH CHECK (true);

-- +goose Down
DROP TABLE outbox;
REVOKE USAGE ON SCHEMA auth FROM cendekia_relay;
DROP TABLE invitation;
DROP FUNCTION current_token_hash();
