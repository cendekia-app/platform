-- +goose Up
-- A wave (gelombang). The year and grade names are copied so that the list never waits for another module.
CREATE TABLE intake (
    id               uuid PRIMARY KEY,
    unit_id          uuid NOT NULL DEFAULT tenancy.current_unit(),
    name             text NOT NULL CHECK (length(name) BETWEEN 1 AND 80),
    school_year_id   uuid NOT NULL,
    school_year_name text NOT NULL,
    grade_level_id   uuid NOT NULL,
    grade_level_name text NOT NULL,
    first_grade      boolean NOT NULL,
    opens_on         date NOT NULL,
    ends_on          date NOT NULL CHECK (ends_on >= opens_on),
    seats            integer NOT NULL CHECK (seats BETWEEN 1 AND 2000),
    ranking          text NOT NULL CHECK (ranking IN ('registered', 'age', 'score')),
    documents        text[] NOT NULL DEFAULT '{}',
    status           text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'open', 'closed')),
    version          integer NOT NULL DEFAULT 1 CHECK (version > 0),
    last_number      integer NOT NULL DEFAULT 0 CHECK (last_number >= 0),
    made_by          uuid NOT NULL,
    made_staff       uuid NOT NULL,
    made_at          timestamptz NOT NULL,
    opened_by        uuid,
    opened_staff     uuid,
    opened_at        timestamptz,
    closed_by        uuid,
    closed_staff     uuid,
    closed_at        timestamptz,
    request_by       uuid NOT NULL,
    request_key      text NOT NULL CHECK (length(request_key) BETWEEN 1 AND 64),
    fingerprint      text NOT NULL CHECK (length(fingerprint) = 64),
    CHECK (NOT (first_grade AND ranking = 'score')),
    CHECK ((status = 'draft') = (opened_at IS NULL)),
    CHECK ((status = 'closed') = (closed_at IS NOT NULL)),
    -- BR-002: whoever wrote the wave never opens it.
    CHECK (opened_by <> made_by AND opened_staff <> made_staff),
    UNIQUE (unit_id, id),
    UNIQUE (unit_id, request_by, request_key)
);

-- One child in one wave. The details of a child who was not enrolled are erased after the retention period (FR-013),
-- so they may be empty only then.
CREATE TABLE application (
    id                  uuid PRIMARY KEY,
    unit_id             uuid NOT NULL DEFAULT tenancy.current_unit(),
    intake_id           uuid NOT NULL,
    school_year_id      uuid NOT NULL,
    number              integer NOT NULL CHECK (number > 0),
    status              text NOT NULL DEFAULT 'registered'
        CHECK (status IN ('registered', 'offered', 'reserve', 'accepted', 'enrolled', 'declined', 'withdrawn')),
    child_name          text,
    name_key            text,
    gender              text CHECK (gender IN ('male', 'female')),
    birth_date          date,
    birth_place         text,
    nisn                text,
    previous_school     text,
    guardian_name       text,
    relationship        text CHECK (relationship IN ('father', 'mother', 'guardian', 'other')),
    phone_ciphertext    bytea,
    phone_key_version   smallint,
    consent_at          timestamptz NOT NULL,
    documents_seen      text[] NOT NULL DEFAULT '{}',
    score               integer CHECK (score BETWEEN 0 AND 10000),
    reserve_place       integer CHECK (reserve_place > 0),
    offer_until         date,
    student_id          uuid,
    version             integer NOT NULL DEFAULT 1 CHECK (version > 0),
    made_by             uuid NOT NULL,
    made_staff          uuid NOT NULL,
    made_at             timestamptz NOT NULL,
    request_key         text NOT NULL CHECK (length(request_key) BETWEEN 1 AND 64),
    fingerprint         text NOT NULL CHECK (length(fingerprint) = 64),
    erased_at           timestamptz,
    CHECK (erased_at IS NOT NULL OR (child_name IS NOT NULL AND name_key IS NOT NULL AND gender IS NOT NULL
        AND birth_date IS NOT NULL AND guardian_name IS NOT NULL AND relationship IS NOT NULL
        AND phone_ciphertext IS NOT NULL AND phone_key_version IS NOT NULL)),
    CHECK ((status = 'enrolled') = (student_id IS NOT NULL)),
    CHECK ((status = 'reserve') = (reserve_place IS NOT NULL)),
    CHECK (status NOT IN ('offered', 'accepted', 'enrolled') OR offer_until IS NOT NULL),
    UNIQUE (unit_id, id),
    UNIQUE (unit_id, intake_id, number),
    UNIQUE (unit_id, made_by, request_key),
    UNIQUE (unit_id, student_id),
    FOREIGN KEY (unit_id, intake_id) REFERENCES intake (unit_id, id)
);
CREATE INDEX application_child ON application (unit_id, school_year_id, name_key, birth_date);

-- Every change of an application, append-only.
CREATE TABLE application_event (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    application_id uuid NOT NULL,
    from_status    text NOT NULL,
    to_status      text NOT NULL,
    actor_id       uuid NOT NULL,
    actor_staff    uuid NOT NULL,
    reason         text NOT NULL DEFAULT '' CHECK (length(reason) <= 200),
    at             timestamptz NOT NULL,
    FOREIGN KEY (unit_id, application_id) REFERENCES application (unit_id, id)
);
CREATE INDEX application_event_application ON application_event (unit_id, application_id, id);

-- A proposal to decide a wave, and the principal's answer.
CREATE TABLE selection (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    intake_id      uuid NOT NULL,
    status         text NOT NULL DEFAULT 'waiting' CHECK (status IN ('waiting', 'approved', 'rejected')),
    offer_until    date NOT NULL,
    reserves       integer NOT NULL CHECK (reserves >= 0),
    tie_reason     text NOT NULL DEFAULT '' CHECK (length(tie_reason) <= 200),
    reason         text NOT NULL DEFAULT '' CHECK (length(reason) <= 200),
    proposed_by    uuid NOT NULL,
    proposed_staff uuid NOT NULL,
    proposed_at    timestamptz NOT NULL,
    decided_by     uuid,
    decided_staff  uuid,
    decided_at     timestamptz,
    version        integer NOT NULL DEFAULT 1 CHECK (version > 0),
    CHECK ((status = 'waiting') = (decided_at IS NULL)),
    -- BR-002: nobody decides their own proposal.
    CHECK (decided_by <> proposed_by AND decided_staff <> proposed_staff),
    UNIQUE (unit_id, id),
    FOREIGN KEY (unit_id, intake_id) REFERENCES intake (unit_id, id)
);
CREATE UNIQUE INDEX selection_one_waiting ON selection (unit_id, intake_id) WHERE status = 'waiting';
CREATE INDEX selection_intake ON selection (unit_id, intake_id, id);

CREATE TABLE selection_row (
    unit_id             uuid NOT NULL DEFAULT tenancy.current_unit(),
    selection_id        uuid NOT NULL,
    application_id      uuid NOT NULL,
    place               integer NOT NULL CHECK (place > 0),
    result              text NOT NULL CHECK (result IN ('offered', 'reserve')),
    application_version integer NOT NULL CHECK (application_version > 0),
    PRIMARY KEY (unit_id, selection_id, place),
    UNIQUE (unit_id, selection_id, application_id),
    FOREIGN KEY (unit_id, selection_id) REFERENCES selection (unit_id, id),
    FOREIGN KEY (unit_id, application_id) REFERENCES application (unit_id, id)
);

-- +goose StatementBegin
DO $$
DECLARE t text;
BEGIN
    FOREACH t IN ARRAY ARRAY['intake', 'application', 'application_event', 'selection', 'selection_row'] LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
        EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
        EXECUTE format('CREATE POLICY %I ON %I USING (unit_id = (SELECT tenancy.current_unit())
            OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
            WITH CHECK (unit_id = (SELECT tenancy.current_unit()))', t || '_tenant', t);
    END LOOP;
END
$$;
-- +goose StatementEnd

GRANT USAGE ON SCHEMA admission TO cendekia_app;
GRANT SELECT, INSERT ON intake, application, application_event, selection, selection_row TO cendekia_app;
GRANT UPDATE (name, school_year_id, school_year_name, grade_level_id, grade_level_name, first_grade, opens_on, ends_on,
    seats, ranking, documents, status, version, last_number, made_by, made_staff, made_at,
    opened_by, opened_staff, opened_at, closed_by, closed_staff, closed_at) ON intake TO cendekia_app;
GRANT UPDATE (status, child_name, name_key, gender, birth_date, birth_place, nisn, previous_school, guardian_name,
    relationship, phone_ciphertext, phone_key_version, documents_seen, score, reserve_place, offer_until, student_id,
    version) ON application TO cendekia_app;
GRANT UPDATE (status, reason, decided_by, decided_staff, decided_at, version) ON selection TO cendekia_app;

-- +goose Down
DROP TABLE selection_row, selection, application_event, application, intake;
REVOKE USAGE ON SCHEMA admission FROM cendekia_app;
