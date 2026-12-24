-- +goose Up
-- One physical safe holds three kinds of money. The day close counts school fees and contributions apart from savings
-- (specs 0012 and 0019). A row belongs to one count attempt and never changes.
CREATE TABLE day_close_stream (
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    id uuid PRIMARY KEY,
    day_close_id uuid NOT NULL,
    attempt integer NOT NULL CHECK (attempt >= 1),
    stream text NOT NULL CHECK (stream IN ('fees','contributions')),
    opening_amount bigint NOT NULL CHECK (opening_amount >= 0),
    expected_amount bigint NOT NULL CHECK (expected_amount >= 0),
    counted_amount bigint NOT NULL CHECK (counted_amount BETWEEN 0 AND 1000000000000),
    UNIQUE (unit_id, day_close_id, attempt, stream),
    FOREIGN KEY (unit_id, day_close_id) REFERENCES day_close (unit_id, id)
);

ALTER TABLE day_close_stream ENABLE ROW LEVEL SECURITY;
ALTER TABLE day_close_stream FORCE ROW LEVEL SECURITY;
CREATE POLICY day_close_stream_tenant ON day_close_stream
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT ON day_close_stream TO cendekia_app;
CREATE TRIGGER day_close_stream_immutable BEFORE UPDATE OR DELETE OR TRUNCATE ON day_close_stream
    FOR EACH STATEMENT EXECUTE FUNCTION refuse_entry_change();

-- +goose Down
DROP TABLE day_close_stream;
