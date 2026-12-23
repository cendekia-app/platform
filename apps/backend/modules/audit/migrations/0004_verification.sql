-- +goose Up
CREATE TABLE daily_digest (
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    day date NOT NULL,
    entry_count bigint NOT NULL CHECK (entry_count > 0),
    first_seq bigint NOT NULL CHECK (first_seq > 0),
    last_seq bigint NOT NULL CHECK (last_seq >= first_seq),
    last_hash bytea NOT NULL CHECK (octet_length(last_hash) = 32),
    previous_digest_sha256 bytea CHECK (octet_length(previous_digest_sha256) = 32),
    object_key text NOT NULL UNIQUE CHECK (length(object_key) BETWEEN 1 AND 512),
    written_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (unit_id, day)
);
CREATE TABLE chain_break (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    kind text NOT NULL CHECK (kind IN ('hash_mismatch','sequence_gap','digest_missing','digest_mismatch')),
    seq bigint CHECK (seq > 0),
    day date NOT NULL,
    detected_at timestamptz NOT NULL DEFAULT now(),
    resolved_at timestamptz CHECK (resolved_at >= detected_at),
    resolution_note text CHECK (length(resolution_note) <= 500),
    CHECK ((resolved_at IS NULL) = (resolution_note IS NULL))
);
CREATE INDEX chain_break_listing_idx ON chain_break (unit_id, detected_at DESC, id);
CREATE TABLE verification (
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    verified_at timestamptz NOT NULL,
    PRIMARY KEY (unit_id, verified_at)
);
CREATE TRIGGER immutable_digest BEFORE UPDATE OR DELETE ON daily_digest
    FOR EACH ROW EXECUTE FUNCTION refuse_change();
CREATE TRIGGER digest_no_truncate BEFORE TRUNCATE ON daily_digest
    FOR EACH STATEMENT EXECUTE FUNCTION refuse_change();
ALTER TABLE verification ENABLE ROW LEVEL SECURITY;
ALTER TABLE verification FORCE ROW LEVEL SECURITY;
CREATE POLICY verification_read ON verification FOR SELECT TO cendekia_app
    USING (unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]));
GRANT SELECT ON verification TO cendekia_app;
ALTER TABLE daily_digest ENABLE ROW LEVEL SECURITY;
ALTER TABLE daily_digest FORCE ROW LEVEL SECURITY;
CREATE POLICY daily_digest_read ON daily_digest FOR SELECT TO cendekia_app
    USING (unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]));
GRANT SELECT ON daily_digest TO cendekia_app;
ALTER TABLE chain_break ENABLE ROW LEVEL SECURITY;
ALTER TABLE chain_break FORCE ROW LEVEL SECURITY;
CREATE POLICY chain_break_read ON chain_break FOR SELECT TO cendekia_app
    USING (unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]));
GRANT SELECT ON chain_break TO cendekia_app;

-- +goose Down
DROP TABLE verification, daily_digest, chain_break;
