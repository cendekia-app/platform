-- +goose Up
CREATE TABLE handover_correction (
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    id uuid PRIMARY KEY,
    handover_id uuid NOT NULL,
    deposit_line_id uuid NOT NULL,
    old_amount bigint NOT NULL CHECK (old_amount BETWEEN 0 AND 100000000),
    new_amount bigint NOT NULL CHECK (new_amount BETWEEN 0 AND 100000000 AND new_amount <> old_amount),
    reason text NOT NULL CHECK (length(reason) BETWEEN 10 AND 200),
    journal_id uuid NOT NULL,
    created_by uuid NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    version integer NOT NULL,
    UNIQUE (unit_id,handover_id,version),
    FOREIGN KEY (unit_id,handover_id,deposit_line_id) REFERENCES handover_line(unit_id,handover_id,deposit_line_id),
    FOREIGN KEY (unit_id,journal_id) REFERENCES ledger_journal(unit_id,id)
);

ALTER TABLE handover_correction ENABLE ROW LEVEL SECURITY;
ALTER TABLE handover_correction FORCE ROW LEVEL SECURITY;
CREATE POLICY handover_correction_tenant ON handover_correction
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT ON handover_correction TO cendekia_app;
CREATE TRIGGER handover_correction_immutable BEFORE UPDATE OR DELETE OR TRUNCATE ON handover_correction
    FOR EACH STATEMENT EXECUTE FUNCTION refuse_entry_change();
CREATE INDEX handover_correction_line ON handover_correction(unit_id,deposit_line_id,version DESC);
CREATE INDEX handover_correction_actor ON handover_correction(unit_id,created_by,created_at);

-- +goose Down
DROP TABLE handover_correction;
