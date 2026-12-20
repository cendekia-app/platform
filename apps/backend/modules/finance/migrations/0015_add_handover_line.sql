-- +goose Up
CREATE TABLE handover_line (
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    handover_id uuid NOT NULL,
    deposit_line_id uuid NOT NULL,
    PRIMARY KEY (unit_id,handover_id,deposit_line_id),
    FOREIGN KEY (unit_id,handover_id) REFERENCES handover(unit_id,id),
    FOREIGN KEY (unit_id,deposit_line_id) REFERENCES deposit_line(unit_id,id)
);

ALTER TABLE handover_line ENABLE ROW LEVEL SECURITY;
ALTER TABLE handover_line FORCE ROW LEVEL SECURITY;
CREATE POLICY handover_line_tenant ON handover_line
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT ON handover_line TO cendekia_app;
CREATE TRIGGER handover_line_immutable BEFORE UPDATE OR DELETE OR TRUNCATE ON handover_line
    FOR EACH STATEMENT EXECUTE FUNCTION refuse_entry_change();
CREATE INDEX handover_line_deposit ON handover_line(unit_id,deposit_line_id);

-- +goose Down
DROP TABLE handover_line;
