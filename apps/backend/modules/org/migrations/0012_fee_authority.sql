-- +goose Up
-- The signed rule that lets one unit collect fees (spec 0004, fee authority; spec 0019 FR-001). Console staff record it
-- from the issuer's decree and another member of staff approves it. The school's own accounts can only read it.
CREATE TABLE fee_authority (
    id                uuid PRIMARY KEY,
    unit_id           uuid NOT NULL DEFAULT tenancy.current_unit() REFERENCES unit (id),
    revision          integer NOT NULL CHECK (revision > 0),
    ownership         text NOT NULL CHECK (ownership IN ('public', 'private')),
    education_stream  text NOT NULL CHECK (education_stream IN ('sekolah', 'madrasah')),
    allowed_fee_kinds text[] NOT NULL CHECK (allowed_fee_kinds <@ ARRAY['spp', 'admission', 'reenrolment', 'activity']),
    accept_voluntary  boolean NOT NULL,
    relief_approved   boolean NOT NULL,
    custody_approved  boolean NOT NULL,
    opening_approved  boolean NOT NULL,
    valid_from        date NOT NULL,
    valid_through     date NOT NULL,
    issuer            text NOT NULL CHECK (length(issuer) BETWEEN 3 AND 160),
    decree_number     text NOT NULL CHECK (length(decree_number) BETWEEN 1 AND 100),
    decreed_on        date NOT NULL,
    jurisdiction      text NOT NULL CHECK (length(jurisdiction) BETWEEN 3 AND 160),
    status            text NOT NULL DEFAULT 'proposed' CHECK (status IN ('proposed', 'approved', 'rejected', 'revoked')),
    proposed_by       uuid NOT NULL,
    proposed_at       timestamptz NOT NULL,
    decided_by        uuid,
    decided_at        timestamptz,
    decision_note     text CHECK (length(decision_note) BETWEEN 1 AND 500),
    version           integer NOT NULL DEFAULT 1 CHECK (version > 0),
    UNIQUE (unit_id, revision),
    CHECK (valid_through >= valid_from),
    -- A public unit never charges a compulsory fee, and a private one only alongside its relief scheme.
    CHECK (allowed_fee_kinds = '{}' OR (ownership = 'private' AND relief_approved)),
    CHECK (NOT opening_approved OR (ownership = 'private' AND custody_approved)),
    CHECK ((status = 'proposed') = (decided_by IS NULL)),
    CHECK ((decided_by IS NULL) = (decided_at IS NULL)),
    CHECK (status <> 'approved' OR decided_by <> proposed_by)
);
CREATE UNIQUE INDEX fee_authority_one_proposal ON fee_authority (unit_id) WHERE status = 'proposed';

ALTER TABLE fee_authority ENABLE ROW LEVEL SECURITY;
ALTER TABLE fee_authority FORCE ROW LEVEL SECURITY;
CREATE POLICY fee_authority_tenant ON fee_authority FOR SELECT TO cendekia_app
    USING (unit_id = (SELECT tenancy.current_unit()));
CREATE POLICY fee_authority_console ON fee_authority TO cendekia_console
    USING ((SELECT tenancy.console_scope())) WITH CHECK ((SELECT tenancy.console_scope()));
GRANT SELECT ON fee_authority TO cendekia_app;
GRANT SELECT, INSERT, UPDATE (status, decided_by, decided_at, decision_note, version) ON fee_authority TO cendekia_console;

-- +goose Down
DROP TABLE fee_authority;
