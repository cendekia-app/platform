-- +goose Up
-- Students and their status history (spec 0007, FR-022 to FR-028, FR-034). Every row belongs to one unit (the
-- tenant); unit_id comes from the transaction's scope, so a query never passes it. The NIK is kept only encrypted,
-- with a keyed digest for exact matching and its last four digits for the masked display (FR-037).
CREATE TABLE student (
    id                 uuid PRIMARY KEY,
    unit_id            uuid NOT NULL DEFAULT tenancy.current_unit(),
    foundation_id      uuid NOT NULL, -- from org.Unit, never from the request
    full_name          text NOT NULL CHECK (length(full_name) BETWEEN 1 AND 150),
    name_key           text NOT NULL,
    gender             text NOT NULL CHECK (gender IN ('male', 'female')),
    birth_date         date NOT NULL,
    birth_place        text CHECK (length(birth_place) <= 100),
    nis                text CHECK (nis ~ '^[0-9A-Za-z./-]{1,20}$'),
    nisn               text CHECK (nisn ~ '^[0-9]{10}$'),
    nik_ciphertext     bytea,
    nik_key_version    smallint CHECK (nik_key_version >= 1),
    nik_digest         bytea CHECK (octet_length(nik_digest) = 32),
    nik_last_four      text CHECK (nik_last_four ~ '^[0-9]{4}$'),
    address            text CHECK (length(address) <= 500),
    admission_kind     text NOT NULL CHECK (admission_kind IN ('new', 'transfer_in')),
    origin_school_name text CHECK (length(origin_school_name) <= 200),
    origin_npsn        text CHECK (origin_npsn ~ '^[0-9A-Z]{8}$'),
    status             text NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'transferred_out', 'graduated', 'withdrawn')),
    status_since       date NOT NULL,
    source_student_id  uuid,
    source_unit_id     uuid,
    version            integer NOT NULL DEFAULT 1 CHECK (version > 0),
    created_at         timestamptz NOT NULL DEFAULT now(),
    updated_at         timestamptz NOT NULL DEFAULT now(),
    UNIQUE (id, unit_id),
    UNIQUE (id, foundation_id),
    CONSTRAINT student_nisn_unique UNIQUE (unit_id, nisn),
    CONSTRAINT student_nis_unique UNIQUE (unit_id, nis),
    -- The four NIK columns are all set or all empty.
    CHECK ((nik_ciphertext IS NULL) = (nik_digest IS NULL)
        AND (nik_digest IS NULL) = (nik_key_version IS NULL)
        AND (nik_key_version IS NULL) = (nik_last_four IS NULL))
);
CREATE INDEX student_nik_lookup ON student (unit_id, nik_digest) WHERE nik_digest IS NOT NULL;
CREATE INDEX student_name_idx ON student (unit_id, name_key, id);
CREATE INDEX student_dup_idx ON student (unit_id, name_key, birth_date);
CREATE INDEX student_active_idx ON student (foundation_id) WHERE status = 'active';

-- Append-only. A foreign key check skips row-level security, so the key includes unit_id: an entry and its student
-- always belong to the same unit.
CREATE TABLE student_status_entry (
    id                      uuid PRIMARY KEY,
    unit_id                 uuid NOT NULL DEFAULT tenancy.current_unit(),
    student_id              uuid NOT NULL,
    event                   text NOT NULL CHECK (event IN
        ('registered', 'transferred_in', 'transferred_out', 'graduated', 'withdrawn', 'reinstated')),
    from_status             text,
    to_status               text NOT NULL,
    effective_on            date NOT NULL,
    withdrawal_reason       text CHECK (withdrawal_reason IN ('moved_away', 'dropped_out', 'deceased', 'other')),
    destination_unit_id     uuid,
    destination_school_name text CHECK (length(destination_school_name) <= 200),
    destination_npsn        text CHECK (destination_npsn ~ '^[0-9A-Z]{8}$'),
    note                    text CHECK (length(note) <= 200),
    reverses_entry_id       uuid REFERENCES student_status_entry (id),
    recorded_by             text NOT NULL CHECK (length(recorded_by) BETWEEN 1 AND 200), -- the scope's subject
    created_at              timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (student_id, unit_id) REFERENCES student (id, unit_id)
);
CREATE INDEX student_status_entry_student_idx ON student_status_entry (student_id, created_at);

-- A replayed Idempotency-Key returns the first response; the same key with another request is refused. A key lives
-- seven days; after that it reads as new and its row is taken over. The request is kept only as a SHA-256 hash and
-- the response carries the NIK masked.
CREATE TABLE idempotency (
    unit_id      uuid NOT NULL DEFAULT tenancy.current_unit(),
    key          text NOT NULL CHECK (key ~ '^[A-Za-z0-9_-]{1,64}$'),
    request_hash bytea NOT NULL CHECK (octet_length(request_hash) = 32),
    status_code  smallint NOT NULL,
    response     jsonb NOT NULL,
    created_at   timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (unit_id, key)
);
CREATE INDEX idempotency_created_idx ON idempotency (created_at);

CREATE TABLE outbox (
    id           uuid PRIMARY KEY,
    name         text NOT NULL,
    unit_id      uuid NOT NULL,
    occurred_at  timestamptz NOT NULL,
    payload      jsonb NOT NULL,
    published_at timestamptz
);
CREATE INDEX outbox_unpublished_idx ON outbox (occurred_at) WHERE published_at IS NULL;

ALTER TABLE student ENABLE ROW LEVEL SECURITY;
ALTER TABLE student FORCE ROW LEVEL SECURITY;
CREATE POLICY student_tenant ON student
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));

ALTER TABLE student_status_entry ENABLE ROW LEVEL SECURITY;
ALTER TABLE student_status_entry FORCE ROW LEVEL SECURITY;
CREATE POLICY student_status_entry_tenant ON student_status_entry
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));

ALTER TABLE idempotency ENABLE ROW LEVEL SECURITY;
ALTER TABLE idempotency FORCE ROW LEVEL SECURITY;
CREATE POLICY idempotency_tenant ON idempotency
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));

ALTER TABLE outbox ENABLE ROW LEVEL SECURITY;
ALTER TABLE outbox FORCE ROW LEVEL SECURITY;
CREATE POLICY outbox_tenant ON outbox
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));

GRANT USAGE ON SCHEMA people TO cendekia_app;
GRANT SELECT, INSERT, UPDATE ON student TO cendekia_app;
GRANT SELECT, INSERT ON student_status_entry, idempotency, outbox TO cendekia_app;
-- UPDATE only to take over a key older than seven days; the app never deletes.
GRANT UPDATE (request_hash, status_code, response, created_at) ON idempotency TO cendekia_app;

-- The worker's outbox relay reads and marks every unit's events (kernel/event.Relay).
GRANT USAGE ON SCHEMA people TO cendekia_relay;
GRANT SELECT, UPDATE (published_at) ON outbox TO cendekia_relay;
CREATE POLICY outbox_relay ON outbox TO cendekia_relay USING (true) WITH CHECK (true);

-- +goose Down
REVOKE SELECT, UPDATE (published_at) ON outbox FROM cendekia_relay;
REVOKE USAGE ON SCHEMA people FROM cendekia_relay;
DROP TABLE outbox;
DROP TABLE idempotency;
DROP TABLE student_status_entry;
DROP TABLE student;
