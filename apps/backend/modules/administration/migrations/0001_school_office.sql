-- +goose Up
-- A retry replays the original result even after the office edits or discards a draft.
CREATE TABLE idempotency (
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    created_by     uuid NOT NULL,
    target         text NOT NULL,
    submission_key text NOT NULL,
    request_hash   bytea NOT NULL,
    response       jsonb NOT NULL,
    created_at     timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (unit_id, created_by, target, submission_key)
);
CREATE INDEX receipt_expiry ON idempotency (unit_id, created_at);
ALTER TABLE idempotency ENABLE ROW LEVEL SECURITY;
ALTER TABLE idempotency FORCE ROW LEVEL SECURITY;
CREATE POLICY idempotency_tenant ON idempotency
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT, DELETE ON idempotency TO cendekia_app;

-- Outgoing letters. The number, letterhead and pupil are kept as they were on the day the principal issued the letter.
CREATE TABLE letter (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    kind           text NOT NULL CHECK (kind IN ('letter', 'certificate')),
    subject        text NOT NULL CHECK (length(subject) BETWEEN 1 AND 200),
    addressee      text NOT NULL DEFAULT '' CHECK (length(addressee) <= 300),
    attachment     text NOT NULL DEFAULT '' CHECK (length(attachment) <= 100),
    body           text NOT NULL CHECK (length(body) BETWEEN 1 AND 10000),
    student_id     uuid,
    state          text NOT NULL DEFAULT 'draft' CHECK (state IN ('draft', 'submitted', 'issued', 'void')),
    reason         text NOT NULL DEFAULT '' CHECK (length(reason) <= 500),
    number         text,
    issued_on      date,
    head           jsonb,
    about          jsonb,
    created_by     uuid NOT NULL,
    version        integer NOT NULL DEFAULT 1 CHECK (version > 0),
    CHECK ((state IN ('issued', 'void')) = (number IS NOT NULL)),
    CHECK ((number IS NULL) = (issued_on IS NULL) AND (number IS NULL) = (head IS NULL)),
    UNIQUE (unit_id, number)
);
CREATE INDEX letter_list ON letter (unit_id, id DESC);

-- A letter that left the school never changes. It can only be voided.
-- +goose StatementBegin
CREATE FUNCTION keep_issued_letter() RETURNS trigger LANGUAGE plpgsql SET search_path = '' AS $$
BEGIN
    IF OLD.number IS NULL THEN
        RETURN CASE WHEN TG_OP = 'DELETE' THEN OLD ELSE NEW END;
    END IF;
    IF TG_OP = 'UPDATE' AND OLD.state = 'issued' AND NEW.state = 'void'
        AND to_jsonb(NEW) - ARRAY['state', 'reason', 'version'] = to_jsonb(OLD) - ARRAY['state', 'reason', 'version'] THEN
        RETURN NEW;
    END IF;
    RAISE EXCEPTION 'an issued letter cannot be changed' USING ERRCODE = 'restrict_violation';
END
$$;
-- +goose StatementEnd
CREATE TRIGGER letter_issued BEFORE UPDATE OR DELETE ON letter FOR EACH ROW EXECUTE FUNCTION keep_issued_letter();

CREATE TABLE incoming_letter (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    number         text NOT NULL,
    received_on    date NOT NULL,
    written_on     date NOT NULL CHECK (written_on <= received_on),
    letter_number  text NOT NULL DEFAULT '' CHECK (length(letter_number) <= 100),
    sender         text NOT NULL CHECK (length(sender) BETWEEN 1 AND 200),
    summary        text NOT NULL CHECK (length(summary) BETWEEN 1 AND 1000),
    addressee      text NOT NULL DEFAULT '' CHECK (length(addressee) <= 200),
    note           text NOT NULL DEFAULT '' CHECK (length(note) <= 1000),
    created_by     uuid NOT NULL,
    submission_key text NOT NULL,
    version        integer NOT NULL DEFAULT 1 CHECK (version > 0),
    UNIQUE (unit_id, number),
    UNIQUE (unit_id, created_by, submission_key)
);
CREATE INDEX incoming_letter_list ON incoming_letter (unit_id, id DESC);

CREATE TABLE graduation (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    school_year_id uuid NOT NULL,
    year_name      text NOT NULL,
    decided_on     date NOT NULL,
    class_ids      uuid[] NOT NULL,
    subjects       text[] NOT NULL,
    state          text NOT NULL DEFAULT 'draft' CHECK (state IN ('draft', 'submitted', 'issued')),
    reason         text NOT NULL DEFAULT '' CHECK (length(reason) <= 500),
    number         text,
    revision       integer NOT NULL DEFAULT 0 CHECK (revision >= 0),
    issued_on      date,
    head           jsonb,
    created_by     uuid NOT NULL,
    submission_key text NOT NULL,
    version        integer NOT NULL DEFAULT 1 CHECK (version > 0),
    CHECK (state <> 'issued' OR (number IS NOT NULL AND issued_on IS NOT NULL AND head IS NOT NULL AND revision > 0)),
    UNIQUE (unit_id, id),
    UNIQUE (unit_id, number),
    CONSTRAINT graduation_year UNIQUE (unit_id, school_year_id),
    UNIQUE (unit_id, created_by, submission_key)
);

-- marks holds whole hundredths in the order of graduation.subjects. pupil is the identity the documents print.
CREATE TABLE graduate (
    unit_id           uuid NOT NULL DEFAULT tenancy.current_unit(),
    graduation_id     uuid NOT NULL,
    student_id        uuid NOT NULL,
    position          integer NOT NULL CHECK (position >= 0),
    pupil             jsonb NOT NULL,
    graduated         boolean,
    marks             integer[] NOT NULL CHECK (0 <= ALL (marks) AND 10000 >= ALL (marks)),
    letter_number     text,
    transcript_number text,
    diploma_number    text CHECK (length(diploma_number) <= 50),
    PRIMARY KEY (unit_id, graduation_id, student_id),
    FOREIGN KEY (unit_id, graduation_id) REFERENCES graduation (unit_id, id),
    UNIQUE (unit_id, letter_number),
    UNIQUE (unit_id, transcript_number)
);
CREATE INDEX graduate_student ON graduate (unit_id, student_id);

-- +goose StatementBegin
DO $$
DECLARE t text;
BEGIN
    FOREACH t IN ARRAY ARRAY['letter', 'incoming_letter', 'graduation', 'graduate'] LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
        EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
        EXECUTE format('CREATE POLICY %I ON %I USING (unit_id = (SELECT tenancy.current_unit())
            OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
            WITH CHECK (unit_id = (SELECT tenancy.current_unit()))', t || '_tenant', t);
    END LOOP;
END
$$;
-- +goose StatementEnd

GRANT USAGE ON SCHEMA administration TO cendekia_app;
GRANT SELECT, INSERT ON letter, incoming_letter, graduation, graduate TO cendekia_app;
GRANT UPDATE (kind, subject, addressee, attachment, body, student_id, state, reason, number, issued_on, head, about, version), DELETE ON letter TO cendekia_app;
GRANT UPDATE (received_on, written_on, letter_number, sender, summary, addressee, note, version) ON incoming_letter TO cendekia_app;
GRANT UPDATE (school_year_id, year_name, decided_on, class_ids, subjects, state, reason, number, revision, issued_on, head, version) ON graduation TO cendekia_app;
GRANT UPDATE (position, pupil, graduated, marks, letter_number, transcript_number, diploma_number), DELETE ON graduate TO cendekia_app;

-- +goose Down
DROP TABLE graduate, graduation, incoming_letter, letter, idempotency;
DROP FUNCTION keep_issued_letter();
REVOKE USAGE ON SCHEMA administration FROM cendekia_app;
