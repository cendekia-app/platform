-- +goose Up
CREATE TABLE handover_credit (
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    deposit_line_id uuid NOT NULL,
    handover_id uuid NOT NULL,
    journal_id uuid,
    PRIMARY KEY (unit_id,deposit_line_id),
    FOREIGN KEY (unit_id,handover_id,deposit_line_id) REFERENCES handover_line(unit_id,handover_id,deposit_line_id),
    FOREIGN KEY (unit_id,journal_id) REFERENCES ledger_journal(unit_id,id)
);

ALTER TABLE handover_credit ENABLE ROW LEVEL SECURITY;
ALTER TABLE handover_credit FORCE ROW LEVEL SECURITY;
CREATE POLICY handover_credit_tenant ON handover_credit
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT ON handover_credit TO cendekia_app;
CREATE TRIGGER handover_credit_immutable BEFORE UPDATE OR DELETE OR TRUNCATE ON handover_credit
    FOR EACH STATEMENT EXECUTE FUNCTION refuse_entry_change();

-- Keep the original receipt intact. All current-state reads use the latest correction.
CREATE VIEW effective_deposit_line WITH (security_invoker=true) AS
SELECT l.id,l.unit_id,l.account_id,l.student_id,l.deposit_id,l.journal_id,coalesce(c.new_amount,l.amount) AS amount,
       CASE WHEN k.deposit_line_id IS NULL THEN l.status ELSE 'credited' END AS status
FROM deposit_line l
LEFT JOIN handover_credit k ON (k.unit_id,k.deposit_line_id)=(l.unit_id,l.id)
LEFT JOIN LATERAL (
    SELECT new_amount FROM handover_correction
    WHERE unit_id=l.unit_id AND deposit_line_id=l.id ORDER BY version DESC LIMIT 1
) c ON true;
GRANT SELECT ON effective_deposit_line TO cendekia_app;

-- +goose Down
DROP VIEW effective_deposit_line;
DROP TABLE handover_credit;
