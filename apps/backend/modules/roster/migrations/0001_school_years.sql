-- +goose Up
-- School years and their two semesters (spec 0007, FR-001 to FR-005). Every row belongs to one unit (the tenant);
-- unit_id comes from the transaction's scope, so a query never passes it.
CREATE TABLE school_year (
    id         uuid PRIMARY KEY,
    unit_id    uuid NOT NULL DEFAULT tenancy.current_unit(),
    name       text NOT NULL CHECK (name ~ '^[0-9]{4}/[0-9]{4}$'),
    starts_on  date NOT NULL,
    ends_on    date NOT NULL CHECK (ends_on > starts_on),
    status     text NOT NULL DEFAULT 'planned' CHECK (status IN ('planned', 'active', 'closed')),
    version    integer NOT NULL DEFAULT 1 CHECK (version > 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (unit_id, id),
    UNIQUE (unit_id, name)
);
-- BR-008: at most one active year per unit, even if two writers race past the use case's check.
CREATE UNIQUE INDEX school_year_one_active ON school_year (unit_id) WHERE status = 'active';

-- A foreign key check skips row-level security, so the key includes unit_id: a semester and its year always belong
-- to the same unit.
CREATE TABLE semester (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    school_year_id uuid NOT NULL,
    number         smallint NOT NULL CHECK (number IN (1, 2)),
    starts_on      date NOT NULL,
    ends_on        date NOT NULL CHECK (ends_on >= starts_on),
    version        integer NOT NULL DEFAULT 1 CHECK (version > 0),
    created_at     timestamptz NOT NULL DEFAULT now(),
    updated_at     timestamptz NOT NULL DEFAULT now(),
    UNIQUE (unit_id, id),
    UNIQUE (unit_id, school_year_id, number),
    FOREIGN KEY (unit_id, school_year_id) REFERENCES school_year (unit_id, id)
);

-- A replayed Idempotency-Key returns the first response; the same key with another request is refused.
-- A key lives seven days; after that it reads as new and its row is taken over.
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

ALTER TABLE school_year ENABLE ROW LEVEL SECURITY;
ALTER TABLE school_year FORCE ROW LEVEL SECURITY;
CREATE POLICY school_year_tenant ON school_year
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));

ALTER TABLE semester ENABLE ROW LEVEL SECURITY;
ALTER TABLE semester FORCE ROW LEVEL SECURITY;
CREATE POLICY semester_tenant ON semester
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));

ALTER TABLE idempotency ENABLE ROW LEVEL SECURITY;
ALTER TABLE idempotency FORCE ROW LEVEL SECURITY;
CREATE POLICY idempotency_tenant ON idempotency
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));

GRANT USAGE ON SCHEMA roster TO cendekia_app;
GRANT SELECT, INSERT, UPDATE ON school_year, semester TO cendekia_app;
GRANT SELECT, INSERT ON idempotency TO cendekia_app;
-- UPDATE only to take over a key older than seven days; the app never deletes.
GRANT UPDATE (request_hash, status_code, response, created_at) ON idempotency TO cendekia_app;

-- +goose Down
DROP TABLE idempotency;
DROP TABLE semester;
DROP TABLE school_year;
