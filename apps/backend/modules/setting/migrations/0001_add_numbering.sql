-- +goose Up
-- Document number series (spec 0010 FR-016..FR-021, BR-004). One row per unit and series code, created on first use.
CREATE TABLE number_series (
    id           uuid PRIMARY KEY,
    unit_id      uuid NOT NULL DEFAULT tenancy.current_unit(),
    code         text NOT NULL CHECK (length(code) BETWEEN 1 AND 60),
    format       text NOT NULL CHECK (length(format) BETWEEN 6 AND 60),
    reset_period text NOT NULL CHECK (reset_period IN ('yearly', 'monthly', 'never')),
    start_at     bigint NOT NULL CHECK (start_at BETWEEN 1 AND 999999999),
    version      integer NOT NULL DEFAULT 1 CHECK (version > 0),
    created_at   timestamptz NOT NULL DEFAULT now(),
    UNIQUE (unit_id, id),
    UNIQUE (unit_id, code)
);

-- The last sequence issued in a series and period. The caller's transaction holds the row lock until it ends, so
-- concurrent callers queue and a rollback undoes the increment (FR-017, FR-018).
CREATE TABLE number_counter (
    unit_id   uuid NOT NULL DEFAULT tenancy.current_unit(),
    series_id uuid NOT NULL,
    period    text NOT NULL CHECK (period ~ '^(all|[0-9]{4}(-[0-9]{2})?)$'),
    last_seq  bigint NOT NULL CHECK (last_seq >= 1),
    PRIMARY KEY (series_id, period),
    FOREIGN KEY (unit_id, series_id) REFERENCES number_series (unit_id, id)
);

-- Every committed number, append-only (BR-004).
CREATE TABLE issued_number (
    id        uuid PRIMARY KEY,
    unit_id   uuid NOT NULL DEFAULT tenancy.current_unit(),
    series_id uuid NOT NULL,
    period    text NOT NULL CHECK (period ~ '^(all|[0-9]{4}(-[0-9]{2})?)$'),
    seq       bigint NOT NULL CHECK (seq >= 1),
    number    text NOT NULL CHECK (length(number) BETWEEN 1 AND 40),
    issued_on date NOT NULL,
    issued_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (series_id, period, seq),
    UNIQUE (series_id, number),
    FOREIGN KEY (unit_id, series_id) REFERENCES number_series (unit_id, id)
);
CREATE INDEX number_series_unit_id_idx ON number_series (unit_id);
CREATE INDEX number_counter_unit_id_idx ON number_counter (unit_id);
CREATE INDEX issued_number_unit_id_idx ON issued_number (unit_id);

-- +goose StatementBegin
CREATE FUNCTION issued_number_append_only() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'issued numbers are append-only' USING ERRCODE = '23514';
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER issued_number_append_only BEFORE UPDATE OR DELETE ON issued_number
    FOR EACH ROW EXECUTE FUNCTION issued_number_append_only();

ALTER TABLE number_series ENABLE ROW LEVEL SECURITY;
ALTER TABLE number_series FORCE ROW LEVEL SECURITY;
CREATE POLICY number_series_tenant ON number_series
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
ALTER TABLE number_counter ENABLE ROW LEVEL SECURITY;
ALTER TABLE number_counter FORCE ROW LEVEL SECURITY;
CREATE POLICY number_counter_tenant ON number_counter
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
ALTER TABLE issued_number ENABLE ROW LEVEL SECURITY;
ALTER TABLE issued_number FORCE ROW LEVEL SECURITY;
CREATE POLICY issued_number_tenant ON issued_number
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));

GRANT USAGE ON SCHEMA setting TO cendekia_app;
GRANT SELECT, INSERT ON number_series, number_counter, issued_number TO cendekia_app;
GRANT UPDATE (format, reset_period, start_at, version) ON number_series TO cendekia_app;
GRANT UPDATE (last_seq) ON number_counter TO cendekia_app;

-- +goose Down
DROP TABLE issued_number;
DROP FUNCTION issued_number_append_only();
DROP TABLE number_counter;
DROP TABLE number_series;
REVOKE USAGE ON SCHEMA setting FROM cendekia_app;
