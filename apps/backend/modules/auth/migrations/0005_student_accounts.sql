-- +goose Up
-- A student signs in as themself (0038). The account is nobody else's: it holds no staff record, no unit role and no
-- guardian link. Whether it may be used is decided elsewhere, on every request.
ALTER TABLE account DROP CONSTRAINT account_kind_check;
ALTER TABLE account ADD CONSTRAINT account_kind_check CHECK (kind IN ('staff', 'board', 'console', 'guardian', 'student'));

CREATE TABLE student_account (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    foundation_id uuid NOT NULL DEFAULT tenancy.current_foundation(),
    account_id uuid NOT NULL REFERENCES account (id),
    student_id uuid NOT NULL,
    status text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'revoked')),
    linked_at timestamptz NOT NULL,
    revoked_at timestamptz CHECK ((status = 'revoked') = (revoked_at IS NOT NULL)),
    version integer NOT NULL DEFAULT 1 CHECK (version > 0),
    UNIQUE (unit_id, id)
);
-- One student per account and one account per student in a unit (FR-004).
CREATE UNIQUE INDEX student_account_account ON student_account (unit_id, account_id) WHERE status = 'active';
CREATE UNIQUE INDEX student_account_person ON student_account (unit_id, student_id) WHERE status = 'active';
CREATE INDEX student_account_self ON student_account (account_id) WHERE status = 'active';

ALTER TABLE student_account ENABLE ROW LEVEL SECURITY;
ALTER TABLE student_account FORCE ROW LEVEL SECURITY;
CREATE POLICY student_account_tenant ON student_account TO cendekia_app
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()) AND foundation_id = (SELECT tenancy.current_foundation()));
-- The signed-in account finds its own links before any unit is known.
CREATE POLICY student_account_own ON student_account FOR SELECT TO cendekia_app
    USING (account_id::text = (SELECT tenancy.current_subject()));
GRANT SELECT, INSERT, UPDATE (status, revoked_at, version) ON student_account TO cendekia_app;

-- As with guardians, the address is used once and only a salted digest stays. attempts counts dates of birth tried.
CREATE TABLE student_invitation (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    student_id uuid NOT NULL,
    email_digest bytea NOT NULL CHECK (octet_length(email_digest) = 32),
    email_hint text NOT NULL CHECK (length(email_hint) <= 260),
    token_hash bytea NOT NULL UNIQUE CHECK (octet_length(token_hash) = 32),
    clerk_invitation_id text,
    status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'accepted', 'revoked')),
    attempts smallint NOT NULL DEFAULT 0 CHECK (attempts BETWEEN 0 AND 5),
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
CREATE UNIQUE INDEX student_invitation_pending ON student_invitation (unit_id, student_id) WHERE status = 'pending';
CREATE INDEX student_invitation_latest ON student_invitation (unit_id, student_id, created_at DESC);

ALTER TABLE student_invitation ENABLE ROW LEVEL SECURITY;
ALTER TABLE student_invitation FORCE ROW LEVEL SECURITY;
CREATE POLICY student_invitation_tenant ON student_invitation TO cendekia_app
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
CREATE POLICY student_invitation_by_token ON student_invitation FOR SELECT TO cendekia_app
    USING (token_hash = (SELECT auth.current_token_hash()));
GRANT SELECT, INSERT, UPDATE (status, attempts, clerk_invitation_id, account_id, accepted_at, version) ON student_invitation TO cendekia_app;

-- +goose Down
DROP TABLE student_invitation, student_account;
DELETE FROM account WHERE kind = 'student';
ALTER TABLE account DROP CONSTRAINT account_kind_check;
ALTER TABLE account ADD CONSTRAINT account_kind_check CHECK (kind IN ('staff', 'board', 'console', 'guardian'));
