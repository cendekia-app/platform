-- +goose Up
-- One close per business date (BR-008). A count is appended on every attempt and never changed (FR-022).
CREATE TABLE day_close (
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    id uuid PRIMARY KEY,
    business_date date NOT NULL,
    status text NOT NULL DEFAULT 'counted' CHECK (status IN ('counted','locked')),
    opening_amount bigint NOT NULL CHECK (opening_amount >= 0),
    expected_amount bigint NOT NULL CHECK (expected_amount >= 0),
    counted_amount bigint NOT NULL CHECK (counted_amount BETWEEN 0 AND 1000000000000),
    lines jsonb NOT NULL DEFAULT '[]'::jsonb,
    -- Journals dated on or before business_date when the latest count was taken: a later one means the cash moved.
    journal_mark bigint NOT NULL CHECK (journal_mark >= 0),
    count_attempts integer NOT NULL DEFAULT 1 CHECK (count_attempts >= 1),
    note text CHECK (length(note) <= 500),
    report_number text CHECK (length(report_number) <= 40),
    difference_journal_id uuid,
    staff_custody jsonb,
    created_by uuid NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    locked_by uuid,
    locked_at timestamptz,
    version integer NOT NULL DEFAULT 1 CHECK (version >= 1),
    UNIQUE (unit_id, id),
    UNIQUE (unit_id, business_date),
    UNIQUE (unit_id, report_number),
    FOREIGN KEY (unit_id, difference_journal_id) REFERENCES ledger_journal (unit_id, id),
    CHECK ((status = 'locked') = (report_number IS NOT NULL AND locked_by IS NOT NULL AND locked_at IS NOT NULL
        AND staff_custody IS NOT NULL))
);

ALTER TABLE day_close ENABLE ROW LEVEL SECURITY;
ALTER TABLE day_close FORCE ROW LEVEL SECURITY;
CREATE POLICY day_close_tenant ON day_close
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT, UPDATE (status, opening_amount, expected_amount, counted_amount, lines, journal_mark,
    count_attempts, note, report_number, difference_journal_id, staff_custody, locked_by, locked_at, version)
    ON day_close TO cendekia_app;
CREATE INDEX day_close_date ON day_close (unit_id, business_date DESC);

CREATE TABLE day_close_count (
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    id uuid PRIMARY KEY,
    day_close_id uuid NOT NULL,
    attempt integer NOT NULL CHECK (attempt >= 1),
    denominations jsonb NOT NULL,
    counted_amount bigint NOT NULL CHECK (counted_amount BETWEEN 0 AND 1000000000000),
    counted_by uuid NOT NULL,
    counted_at timestamptz NOT NULL,
    UNIQUE (unit_id, day_close_id, attempt),
    FOREIGN KEY (unit_id, day_close_id) REFERENCES day_close (unit_id, id)
);

ALTER TABLE day_close_count ENABLE ROW LEVEL SECURITY;
ALTER TABLE day_close_count FORCE ROW LEVEL SECURITY;
CREATE POLICY day_close_count_tenant ON day_close_count
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT ON day_close_count TO cendekia_app;
CREATE TRIGGER day_close_count_immutable BEFORE UPDATE OR DELETE OR TRUNCATE ON day_close_count
    FOR EACH STATEMENT EXECUTE FUNCTION refuse_entry_change();

-- +goose Down
DROP TABLE day_close_count;
DROP TABLE day_close;
