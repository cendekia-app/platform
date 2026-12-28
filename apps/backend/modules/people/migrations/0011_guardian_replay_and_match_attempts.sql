-- +goose Up
-- Guardian submissions keep the same UUID as other people keys. Only their
-- encrypted original response is additional. Existing keys need no backfill.
ALTER TABLE idempotency ADD COLUMN guardian_response bytea;
GRANT UPDATE (guardian_response) ON idempotency TO cendekia_app;

CREATE TABLE guardian_match_attempt (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    subject_digest bytea NOT NULL CHECK (octet_length(subject_digest) = 32),
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX guardian_match_attempt_unit_idx ON guardian_match_attempt (unit_id, created_at);
CREATE INDEX guardian_match_attempt_subject_idx ON guardian_match_attempt (subject_digest, created_at DESC);
ALTER TABLE guardian_match_attempt ENABLE ROW LEVEL SECURITY;
ALTER TABLE guardian_match_attempt FORCE ROW LEVEL SECURITY;
CREATE POLICY guardian_match_attempt_tenant ON guardian_match_attempt
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT ON guardian_match_attempt TO cendekia_app;

-- AC-063 follows the subject across units. Only the retry delay leaves this
-- function. The lookup does not store the requested identifier or a match.
GRANT SELECT (subject_digest, created_at) ON guardian_match_attempt TO cendekia_people_owner;
CREATE POLICY guardian_match_count ON guardian_match_attempt FOR SELECT TO cendekia_people_owner USING (true);
-- +goose StatementBegin
CREATE FUNCTION guardian_match_wait(actor bytea, at_time timestamptz) RETURNS integer
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = people, pg_temp AS $$
    SELECT ceil(extract(epoch FROM created_at + interval '1 hour' - at_time))::integer
    FROM guardian_match_attempt
    WHERE subject_digest = actor AND created_at > at_time - interval '1 hour'
    ORDER BY created_at DESC OFFSET 19 LIMIT 1
$$;
-- +goose StatementEnd
-- The new owner needs CREATE on the schema unless the migrating role is a superuser (it is not on Neon).
GRANT CREATE ON SCHEMA people TO cendekia_people_owner;
ALTER FUNCTION guardian_match_wait(bytea,timestamptz) OWNER TO cendekia_people_owner;
REVOKE CREATE ON SCHEMA people FROM cendekia_people_owner;
REVOKE ALL ON FUNCTION guardian_match_wait(bytea,timestamptz) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION guardian_match_wait(bytea,timestamptz) TO cendekia_app;

-- +goose Down
DROP FUNCTION guardian_match_wait(bytea,timestamptz);
DROP TABLE guardian_match_attempt;
ALTER TABLE idempotency DROP COLUMN guardian_response;
