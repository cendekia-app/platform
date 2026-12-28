-- +goose Up
CREATE TABLE guardian_evidence (
    id uuid NOT NULL,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    registered_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (unit_id,id)
);

CREATE TABLE guardian (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    foundation_id uuid NOT NULL DEFAULT tenancy.current_foundation(),
    full_name text NOT NULL CHECK (length(full_name) BETWEEN 1 AND 150),
    name_key text NOT NULL,
    nik_ciphertext bytea, nik_digest bytea, nik_last_four text,
    phone_ciphertext bytea, phone_digest bytea, email_ciphertext bytea,
    version integer NOT NULL DEFAULT 1,
    UNIQUE (id,foundation_id),
    UNIQUE (foundation_id,nik_digest)
);
CREATE INDEX guardian_phone ON guardian (foundation_id,phone_digest);

CREATE TABLE guardian_link (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    foundation_id uuid NOT NULL DEFAULT tenancy.current_foundation(),
    student_id uuid NOT NULL, guardian_id uuid NOT NULL,
    FOREIGN KEY (student_id,unit_id) REFERENCES student (id,unit_id),
    FOREIGN KEY (student_id,foundation_id) REFERENCES student (id,foundation_id),
    FOREIGN KEY (guardian_id,foundation_id) REFERENCES guardian (id,foundation_id),
    relationship text NOT NULL CHECK (relationship IN ('father','mother','guardian','other')),
    is_primary boolean NOT NULL DEFAULT false, started_at timestamptz NOT NULL DEFAULT now(),
    ended_at timestamptz, end_reason text, version integer NOT NULL DEFAULT 1,
    UNIQUE(unit_id,id)
);
CREATE UNIQUE INDEX guardian_link_active ON guardian_link(student_id,guardian_id) WHERE ended_at IS NULL;
CREATE UNIQUE INDEX guardian_link_primary ON guardian_link(student_id) WHERE is_primary AND ended_at IS NULL;
CREATE INDEX guardian_link_lookup ON guardian_link(guardian_id,unit_id) WHERE ended_at IS NULL;
CREATE TABLE guardian_authority (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    link_id uuid NOT NULL,
    revision integer NOT NULL CHECK (revision > 0),
    basis text CHECK (basis IN ('parental_authority','legal_guardianship')),
    evidence_ref uuid,
    FOREIGN KEY (unit_id,evidence_ref) REFERENCES guardian_evidence (unit_id,id),
    valid_from date NOT NULL,
    valid_until date CHECK (valid_until > valid_from),
    checked_by uuid NOT NULL,
    checked_at timestamptz NOT NULL DEFAULT now(),
    revokes_id uuid,
    UNIQUE (unit_id, link_id, id),
    UNIQUE (unit_id, link_id, revision),
    FOREIGN KEY (unit_id, link_id) REFERENCES guardian_link (unit_id, id),
    FOREIGN KEY (unit_id, link_id, revokes_id) REFERENCES guardian_authority (unit_id, link_id, id),
    CHECK (revokes_id IS DISTINCT FROM id),
    CHECK ((revokes_id IS NULL AND basis IS NOT NULL AND evidence_ref IS NOT NULL)
        OR (revokes_id IS NOT NULL AND basis IS NULL AND evidence_ref IS NULL AND valid_until IS NULL))
);
CREATE UNIQUE INDEX guardian_authority_one_revocation
    ON guardian_authority (unit_id, link_id, revokes_id) WHERE revokes_id IS NOT NULL;

CREATE TABLE guardian_pin (
    guardian_id uuid PRIMARY KEY REFERENCES guardian(id),
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    pin_hash text NOT NULL, pepper_version smallint NOT NULL,
    failed_attempts smallint NOT NULL DEFAULT 0 CHECK (failed_attempts BETWEEN 0 AND 4),
    locked_until timestamptz, set_at timestamptz NOT NULL, version bigint NOT NULL DEFAULT 1
);
CREATE TABLE guardian_pin_attempt (
    id uuid PRIMARY KEY, unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    guardian_id uuid NOT NULL REFERENCES guardian(id), actor text NOT NULL, purpose text NOT NULL,
    outcome text NOT NULL CHECK (outcome IN ('success','incorrect','locked')),
    attempted_at timestamptz NOT NULL
);
CREATE TABLE guardian_match (
    token_digest bytea PRIMARY KEY, unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    subject text NOT NULL, guardian_id uuid NOT NULL REFERENCES guardian(id), expires_at timestamptz NOT NULL
);

ALTER TABLE guardian ENABLE ROW LEVEL SECURITY;
ALTER TABLE guardian FORCE ROW LEVEL SECURITY;
CREATE POLICY guardian_register ON guardian FOR INSERT
    WITH CHECK (foundation_id=tenancy.current_foundation() AND unit_id=tenancy.current_unit());
CREATE POLICY guardian_linked ON guardian FOR SELECT
    USING (foundation_id=tenancy.current_foundation() AND EXISTS
        (SELECT 1 FROM guardian_link l WHERE l.guardian_id=guardian.id AND l.ended_at IS NULL));
CREATE POLICY guardian_edit ON guardian FOR UPDATE
    USING (foundation_id=tenancy.current_foundation() AND EXISTS
        (SELECT 1 FROM guardian_link l WHERE l.guardian_id=guardian.id AND l.ended_at IS NULL AND l.unit_id=tenancy.current_unit()));
GRANT SELECT,INSERT ON guardian TO cendekia_app;
GRANT UPDATE(full_name,name_key,nik_ciphertext,nik_digest,nik_last_four,phone_ciphertext,phone_digest,email_ciphertext,version) ON guardian TO cendekia_app;

ALTER TABLE guardian_pin ENABLE ROW LEVEL SECURITY;
ALTER TABLE guardian_pin FORCE ROW LEVEL SECURITY;
CREATE POLICY guardian_pin_linked ON guardian_pin USING (EXISTS
    (SELECT 1 FROM guardian_link l WHERE l.guardian_id=guardian_pin.guardian_id AND l.ended_at IS NULL AND l.unit_id=tenancy.current_unit()));
CREATE POLICY guardian_pin_read ON guardian_pin FOR SELECT USING (EXISTS
 (SELECT 1 FROM guardian_link l WHERE l.guardian_id=guardian_pin.guardian_id AND l.ended_at IS NULL AND l.unit_id=ANY((SELECT tenancy.readable_units())::uuid[])));
GRANT SELECT, INSERT, UPDATE ON guardian_pin TO cendekia_app;

ALTER TABLE guardian_link ENABLE ROW LEVEL SECURITY;
ALTER TABLE guardian_link FORCE ROW LEVEL SECURITY;
CREATE POLICY guardian_link_unit ON guardian_link USING (unit_id=(SELECT tenancy.current_unit()))
    WITH CHECK (unit_id=(SELECT tenancy.current_unit()));
CREATE POLICY guardian_link_read ON guardian_link FOR SELECT USING (unit_id=ANY((SELECT tenancy.readable_units())::uuid[]));
GRANT SELECT, INSERT ON guardian_link TO cendekia_app;

ALTER TABLE guardian_evidence ENABLE ROW LEVEL SECURITY;
ALTER TABLE guardian_evidence FORCE ROW LEVEL SECURITY;
CREATE POLICY guardian_evidence_unit ON guardian_evidence USING (unit_id=(SELECT tenancy.current_unit()))
    WITH CHECK (unit_id=(SELECT tenancy.current_unit()));
GRANT SELECT, INSERT ON guardian_evidence TO cendekia_app;

ALTER TABLE guardian_authority ENABLE ROW LEVEL SECURITY;
ALTER TABLE guardian_authority FORCE ROW LEVEL SECURITY;
CREATE POLICY guardian_authority_unit ON guardian_authority USING (unit_id=(SELECT tenancy.current_unit()))
    WITH CHECK (unit_id=(SELECT tenancy.current_unit()));
GRANT SELECT, INSERT ON guardian_authority TO cendekia_app;

ALTER TABLE guardian_match ENABLE ROW LEVEL SECURITY;
ALTER TABLE guardian_match FORCE ROW LEVEL SECURITY;
CREATE POLICY guardian_match_unit ON guardian_match USING (unit_id=(SELECT tenancy.current_unit()))
    WITH CHECK (unit_id=(SELECT tenancy.current_unit()));
GRANT SELECT, INSERT ON guardian_match TO cendekia_app;

ALTER TABLE guardian_pin_attempt ENABLE ROW LEVEL SECURITY;
ALTER TABLE guardian_pin_attempt FORCE ROW LEVEL SECURITY;
CREATE POLICY guardian_pin_attempt_unit ON guardian_pin_attempt USING (unit_id=(SELECT tenancy.current_unit()))
    WITH CHECK (unit_id=(SELECT tenancy.current_unit()));
GRANT SELECT, INSERT ON guardian_pin_attempt TO cendekia_app;
GRANT UPDATE(relationship,is_primary,ended_at,end_reason,version) ON guardian_link TO cendekia_app;
GRANT DELETE ON guardian_match TO cendekia_app;

GRANT SELECT ON guardian, guardian_link TO cendekia_people_owner;
CREATE POLICY guardian_lookup ON guardian FOR SELECT TO cendekia_people_owner
    USING (foundation_id=(SELECT tenancy.current_foundation()));
-- +goose StatementBegin
CREATE FUNCTION match_guardian(nik bytea, phone bytea)
RETURNS TABLE (id uuid, full_name text, linked boolean)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = people, pg_temp AS $$
    SELECT g.id,g.full_name,EXISTS (SELECT 1 FROM guardian_link l
        WHERE l.guardian_id=g.id AND l.unit_id=tenancy.current_unit() AND l.ended_at IS NULL)
    FROM guardian g WHERE g.foundation_id=tenancy.current_foundation()
        AND (g.nik_digest=nik OR g.phone_digest=phone) ORDER BY g.id LIMIT 5
$$;
-- +goose StatementEnd
-- The new owner needs CREATE on the schema unless the migrating role is a superuser (it is not on Neon).
GRANT CREATE ON SCHEMA people TO cendekia_people_owner;
ALTER FUNCTION match_guardian(bytea,bytea) OWNER TO cendekia_people_owner;
REVOKE CREATE ON SCHEMA people FROM cendekia_people_owner;
REVOKE ALL ON FUNCTION match_guardian(bytea,bytea) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION match_guardian(bytea,bytea) TO cendekia_app;

-- +goose Down
DROP FUNCTION match_guardian(bytea,bytea);
DROP TABLE guardian_match, guardian_pin_attempt, guardian_pin, guardian_authority, guardian_evidence, guardian_link, guardian;
