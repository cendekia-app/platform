-- +goose Up
-- A staff identity is shared within one foundation. Only assignments in the
-- caller's own unit can make an identity registered elsewhere visible.
CREATE TABLE staff (
    id              uuid PRIMARY KEY,
    unit_id         uuid NOT NULL DEFAULT tenancy.current_unit(),
    foundation_id   uuid NOT NULL DEFAULT tenancy.current_foundation(),
    full_name       text NOT NULL CHECK (length(full_name) BETWEEN 1 AND 150),
    name_key        text NOT NULL,
    gender          text NOT NULL CHECK (gender IN ('male', 'female')),
    nik_ciphertext  bytea CHECK (octet_length(nik_ciphertext) > 0),
    nik_key_version smallint CHECK (nik_key_version >= 1),
    nik_digest      bytea CHECK (octet_length(nik_digest) = 32),
    nik_last_four   text CHECK (nik_last_four ~ '^[0-9]{4}$'),
    nip             text CHECK (nip ~ '^[0-9]{18}$'),
    nuptk           text CHECK (nuptk ~ '^[0-9]{16}$'),
    email           text CHECK (length(email) BETWEEN 1 AND 254),
    phone_ciphertext bytea CHECK (octet_length(phone_ciphertext) > 0),
    phone_key_version smallint CHECK (phone_key_version >= 1),
    phone_digest    bytea CHECK (octet_length(phone_digest) = 32),
    version         integer NOT NULL DEFAULT 1 CHECK (version > 0),
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    UNIQUE (id, foundation_id),
    UNIQUE (foundation_id, nik_digest),
    UNIQUE (foundation_id, nip),
    UNIQUE (foundation_id, nuptk),
    CHECK (num_nonnulls(nik_ciphertext, nik_key_version, nik_digest, nik_last_four) IN (0, 4)),
    CHECK (num_nonnulls(phone_ciphertext, phone_key_version, phone_digest) IN (0, 3))
);
CREATE UNIQUE INDEX staff_email ON staff (foundation_id, lower(email)) WHERE email IS NOT NULL;
CREATE INDEX staff_name_idx ON staff (foundation_id, name_key, id);

CREATE TABLE staff_assignment (
    id            uuid PRIMARY KEY,
    unit_id       uuid NOT NULL DEFAULT tenancy.current_unit(),
    foundation_id uuid NOT NULL DEFAULT tenancy.current_foundation(),
    staff_id      uuid NOT NULL,
    position      text NOT NULL CHECK (position IN ('principal', 'vice_principal', 'teacher', 'treasurer',
                      'administration', 'operator', 'counselor', 'librarian', 'support', 'other')),
    starts_on     date NOT NULL,
    ends_on       date CHECK (ends_on >= starts_on),
    version       integer NOT NULL DEFAULT 1 CHECK (version > 0),
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (staff_id, foundation_id) REFERENCES staff (id, foundation_id)
);
CREATE UNIQUE INDEX staff_assignment_active ON staff_assignment (staff_id, unit_id, position) WHERE ends_on IS NULL;
CREATE INDEX staff_assignment_unit_idx ON staff_assignment (unit_id, staff_id);

ALTER TABLE staff_assignment ENABLE ROW LEVEL SECURITY;
ALTER TABLE staff_assignment FORCE ROW LEVEL SECURITY;
CREATE POLICY staff_assignment_tenant ON staff_assignment
    USING (foundation_id = (SELECT tenancy.current_foundation()) AND
        (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[])))
    WITH CHECK (foundation_id = (SELECT tenancy.current_foundation()) AND unit_id = (SELECT tenancy.current_unit()));

ALTER TABLE staff ENABLE ROW LEVEL SECURITY;
ALTER TABLE staff FORCE ROW LEVEL SECURITY;
CREATE POLICY staff_register ON staff FOR INSERT
    WITH CHECK (foundation_id = (SELECT tenancy.current_foundation()) AND unit_id = (SELECT tenancy.current_unit()));
CREATE POLICY staff_assigned ON staff FOR SELECT
    USING (foundation_id = (SELECT tenancy.current_foundation()) AND
        EXISTS (SELECT 1 FROM staff_assignment AS a WHERE a.staff_id = staff.id));
-- The registering unit stays fixed, even when another assigned unit edits contact details. Only an assignment that
-- has not ended (school calendar day in Jakarta) lets a unit edit the shared identity.
CREATE POLICY staff_edit ON staff FOR UPDATE
    USING (foundation_id = (SELECT tenancy.current_foundation()) AND
        EXISTS (SELECT 1 FROM staff_assignment AS a
                WHERE a.staff_id = staff.id AND a.unit_id = (SELECT tenancy.current_unit())
                  AND (a.ends_on IS NULL OR a.ends_on >= (now() AT TIME ZONE 'Asia/Jakarta')::date)));

GRANT SELECT, INSERT ON staff, staff_assignment TO cendekia_app;
GRANT UPDATE (full_name, name_key, gender, nik_ciphertext, nik_key_version, nik_digest, nik_last_four,
              nip, nuptk, email, phone_ciphertext, phone_key_version, phone_digest, version, updated_at) ON staff TO cendekia_app;
GRANT UPDATE (position, ends_on, version, updated_at) ON staff_assignment TO cendekia_app;


-- A short-lived proof that an operator matched a staff member by an exact identifier (FR-054). Only a digest of the
-- token is stored; the token itself is valid for the subject and unit that asked.
CREATE TABLE staff_match (
    id           uuid PRIMARY KEY,
    unit_id      uuid NOT NULL DEFAULT tenancy.current_unit(),
    subject      text NOT NULL,
    staff_id     uuid NOT NULL,
    token_digest bytea NOT NULL UNIQUE CHECK (octet_length(token_digest) = 32),
    created_at   timestamptz NOT NULL DEFAULT now(),
    expires_at   timestamptz NOT NULL
);
CREATE INDEX staff_match_subject_idx ON staff_match (unit_id, subject, created_at DESC);
ALTER TABLE staff_match ENABLE ROW LEVEL SECURITY;
ALTER TABLE staff_match FORCE ROW LEVEL SECURITY;
CREATE POLICY staff_match_tenant ON staff_match
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
-- A token is spent by deleting it when the assignment it names is created.
GRANT SELECT, INSERT, DELETE ON staff_match TO cendekia_app;

-- Every identifier probe (a match, or a create or update that hit a taken identifier) is kept so it can be limited per
-- operator and per unit. It is written in its own transaction, so a miss that rolls back the request still counts.
CREATE TABLE staff_attempt (
    id         uuid PRIMARY KEY,
    unit_id    uuid NOT NULL DEFAULT tenancy.current_unit(),
    subject    text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX staff_attempt_unit_idx ON staff_attempt (unit_id, created_at DESC);
CREATE INDEX staff_attempt_subject_idx ON staff_attempt (unit_id, subject, created_at DESC);
ALTER TABLE staff_attempt ENABLE ROW LEVEL SECURITY;
ALTER TABLE staff_attempt FORCE ROW LEVEL SECURITY;
CREATE POLICY staff_attempt_tenant ON staff_attempt
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT ON staff_attempt TO cendekia_app;

-- Matching reads staff of the whole foundation, which row-level security hides from a unit that has no assignment
-- yet. match_staff is the one way across: a definer-rights function owned by a non-login role that may read staff of
-- the caller's foundation, returning at most two rows and nothing but an ID, the name and whether the caller's
-- unit already has an assignment.
-- +goose StatementBegin
DO $$
BEGIN
    CREATE ROLE cendekia_people_owner NOLOGIN;
    EXECUTE format('GRANT cendekia_people_owner TO %I WITH SET TRUE', current_user);
EXCEPTION WHEN duplicate_object OR unique_violation THEN NULL;
END
$$;
-- +goose StatementEnd
GRANT USAGE ON SCHEMA tenancy, people TO cendekia_people_owner;
GRANT SELECT ON staff, staff_assignment TO cendekia_people_owner;
CREATE POLICY staff_match_read ON staff FOR SELECT TO cendekia_people_owner
    USING (foundation_id = (SELECT tenancy.current_foundation()));
CREATE POLICY staff_match_assignments ON staff_assignment FOR SELECT TO cendekia_people_owner
    USING (foundation_id = (SELECT tenancy.current_foundation()));

-- +goose StatementBegin
CREATE FUNCTION match_staff(p_nik_digest bytea, p_nip text, p_nuptk text, p_email text)
RETURNS TABLE (id uuid, full_name text, assigned boolean)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = people, pg_temp AS $$
    SELECT s.id, s.full_name,
           EXISTS (SELECT 1 FROM staff_assignment a
                   WHERE a.staff_id = s.id AND a.unit_id = (SELECT tenancy.current_unit()))
    FROM staff s
    WHERE s.foundation_id = (SELECT tenancy.current_foundation())
      AND ((p_nik_digest IS NOT NULL AND s.nik_digest = p_nik_digest)
        OR (p_nip IS NOT NULL AND s.nip = p_nip)
        OR (p_nuptk IS NOT NULL AND s.nuptk = p_nuptk)
        OR (p_email IS NOT NULL AND lower(s.email) = lower(p_email)))
    LIMIT 2
$$;
-- +goose StatementEnd
-- The new owner needs CREATE on the schema unless the migrating role is a superuser (it is not on Neon).
GRANT CREATE ON SCHEMA people TO cendekia_people_owner;
ALTER FUNCTION match_staff(bytea, text, text, text) OWNER TO cendekia_people_owner;
REVOKE CREATE ON SCHEMA people FROM cendekia_people_owner;
REVOKE ALL ON FUNCTION match_staff(bytea, text, text, text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION match_staff(bytea, text, text, text) TO cendekia_app;

-- +goose Down
DROP FUNCTION match_staff(bytea, text, text, text);
DROP POLICY staff_match_assignments ON staff_assignment;
DROP POLICY staff_match_read ON staff;
DROP TABLE staff_attempt;
DROP TABLE staff_match;
DROP POLICY staff_assigned ON staff;
DROP POLICY staff_edit ON staff;
DROP TABLE staff_assignment;
DROP TABLE staff;
