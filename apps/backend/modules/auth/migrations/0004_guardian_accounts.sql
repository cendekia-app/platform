-- +goose Up
-- Guardians sign in too (spec 0036). A guardian account holds no staff record and no unit role; guardian_account links it,
-- or a staff account, to one guardian record per unit. Whether the guardian may see a child is decided elsewhere, on
-- every request.
ALTER TABLE account DROP CONSTRAINT account_kind_check;
ALTER TABLE account ADD CONSTRAINT account_kind_check CHECK (kind IN ('staff', 'board', 'console', 'guardian'));

CREATE TABLE guardian_account (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    foundation_id uuid NOT NULL DEFAULT tenancy.current_foundation(),
    account_id uuid NOT NULL REFERENCES account (id),
    guardian_id uuid NOT NULL,
    status text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'revoked')),
    linked_at timestamptz NOT NULL,
    revoked_at timestamptz CHECK ((status = 'revoked') = (revoked_at IS NOT NULL)),
    version integer NOT NULL DEFAULT 1 CHECK (version > 0),
    UNIQUE (unit_id, id)
);
-- One person per account and one account per person in a unit (FR-004).
CREATE UNIQUE INDEX guardian_account_account ON guardian_account (unit_id, account_id) WHERE status = 'active';
CREATE UNIQUE INDEX guardian_account_guardian ON guardian_account (unit_id, guardian_id) WHERE status = 'active';
CREATE INDEX guardian_account_self ON guardian_account (account_id) WHERE status = 'active';

ALTER TABLE guardian_account ENABLE ROW LEVEL SECURITY;
ALTER TABLE guardian_account FORCE ROW LEVEL SECURITY;
CREATE POLICY guardian_account_tenant ON guardian_account TO cendekia_app
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()) AND foundation_id = (SELECT tenancy.current_foundation()));
-- The signed-in account finds its own links before any unit is known.
CREATE POLICY guardian_account_own ON guardian_account FOR SELECT TO cendekia_app
    USING (account_id::text = (SELECT tenancy.current_subject()));
GRANT SELECT, INSERT, UPDATE (status, revoked_at, version) ON guardian_account TO cendekia_app;

-- The address itself is used once, for the email, and never stored: a salted digest checks the person who accepts.
CREATE TABLE guardian_invitation (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    guardian_id uuid NOT NULL,
    email_digest bytea NOT NULL CHECK (octet_length(email_digest) = 32),
    email_hint text NOT NULL CHECK (length(email_hint) <= 260),
    token_hash bytea NOT NULL UNIQUE CHECK (octet_length(token_hash) = 32),
    clerk_invitation_id text,
    status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'accepted', 'revoked')),
    expires_at timestamptz NOT NULL,
    invited_by uuid NOT NULL,
    create_key text NOT NULL,
    account_id uuid REFERENCES account (id),
    accepted_at timestamptz,
    version integer NOT NULL DEFAULT 1 CHECK (version > 0),
    created_at timestamptz NOT NULL,
    UNIQUE (unit_id, id),
    UNIQUE (unit_id, invited_by, create_key),
    CHECK ((status = 'accepted') = (accepted_at IS NOT NULL)),
    CHECK ((status = 'accepted') = (account_id IS NOT NULL))
);
CREATE UNIQUE INDEX guardian_invitation_pending ON guardian_invitation (unit_id, guardian_id) WHERE status = 'pending';
CREATE INDEX guardian_invitation_latest ON guardian_invitation (unit_id, guardian_id, created_at DESC);

ALTER TABLE guardian_invitation ENABLE ROW LEVEL SECURITY;
ALTER TABLE guardian_invitation FORCE ROW LEVEL SECURITY;
CREATE POLICY guardian_invitation_tenant ON guardian_invitation TO cendekia_app
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
CREATE POLICY guardian_invitation_by_token ON guardian_invitation FOR SELECT TO cendekia_app
    USING (token_hash = (SELECT auth.current_token_hash()));
GRANT SELECT, INSERT, UPDATE (status, clerk_invitation_id, account_id, accepted_at, version) ON guardian_invitation TO cendekia_app;

-- +goose Down
DROP TABLE guardian_invitation, guardian_account;
DELETE FROM account WHERE kind = 'guardian';
ALTER TABLE account DROP CONSTRAINT account_kind_check;
ALTER TABLE account ADD CONSTRAINT account_kind_check CHECK (kind IN ('staff', 'board', 'console'));
