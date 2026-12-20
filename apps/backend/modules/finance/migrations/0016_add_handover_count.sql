-- +goose Up
CREATE TABLE handover_count (
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    id uuid PRIMARY KEY,
    handover_id uuid NOT NULL,
    counted_amount bigint NOT NULL CHECK (counted_amount BETWEEN 0 AND 1000000000000),
    expected_amount bigint NOT NULL CHECK (expected_amount >= 0),
    counted_by uuid NOT NULL,
    counted_at timestamptz NOT NULL,
    version integer NOT NULL,
    UNIQUE (unit_id,handover_id,version),
    FOREIGN KEY (unit_id,handover_id) REFERENCES handover(unit_id,id)
);

ALTER TABLE handover_count ENABLE ROW LEVEL SECURITY;
ALTER TABLE handover_count FORCE ROW LEVEL SECURITY;
CREATE POLICY handover_count_tenant ON handover_count
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT ON handover_count TO cendekia_app;
CREATE TRIGGER handover_count_immutable BEFORE UPDATE OR DELETE OR TRUNCATE ON handover_count
    FOR EACH STATEMENT EXECUTE FUNCTION refuse_entry_change();

-- +goose Down
DROP TABLE handover_count;
