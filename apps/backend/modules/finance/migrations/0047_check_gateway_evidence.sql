-- +goose Up
-- Only D93's authenticated report import can attest to coverage for a day.
-- The nightly role can append a check, never a verified binding or journal.
CREATE TABLE gateway_reconciliation (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (unit_id, id),
    through_on date NOT NULL,
    verified_binding uuid,
    proof jsonb NOT NULL CHECK (jsonb_typeof(proof)='object'
        AND proof ?& ARRAY['id','throughOn','status','source','issues']
        AND (proof->>'id')::uuid=id AND (proof->>'throughOn')::date=through_on
        AND proof->>'status' IN ('matched','review','incomplete')
        AND proof->>'source'=CASE WHEN verified_binding IS NULL THEN 'nightly' ELSE 'retry' END)
);
CREATE INDEX gateway_reconciliation_days ON gateway_reconciliation (unit_id, through_on, id DESC);
ALTER TABLE gateway_reconciliation ENABLE ROW LEVEL SECURITY;
ALTER TABLE gateway_reconciliation FORCE ROW LEVEL SECURITY;
CREATE POLICY gateway_reconciliation_read ON gateway_reconciliation FOR SELECT
    USING ((SELECT tenancy.readable_units()) = ARRAY[unit_id]);
CREATE POLICY gateway_reconciliation_tenant ON gateway_reconciliation
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
CREATE TRIGGER gateway_reconciliation_immutable BEFORE UPDATE OR DELETE ON gateway_reconciliation
    FOR EACH ROW EXECUTE FUNCTION ledger_refuse_change();
CREATE TRIGGER gateway_reconciliation_no_truncate BEFORE TRUNCATE ON gateway_reconciliation
    FOR EACH STATEMENT EXECUTE FUNCTION ledger_refuse_change();
GRANT SELECT, INSERT ON gateway_reconciliation TO cendekia_app;
GRANT INSERT (id, through_on, created_at, proof) ON gateway_reconciliation TO cendekia_reconcile;
GRANT SELECT (through_on, verified_binding) ON gateway_reconciliation TO cendekia_reconcile;
GRANT SELECT (unit_id, id, invoice_id) ON collection_request TO cendekia_reconcile;
GRANT SELECT (unit_id, id, binding_id, bank_account_id, created_at) ON collection_instruction TO cendekia_reconcile;
GRANT SELECT (unit_id, id, payment_id, binding_id, instruction_id, amount, received_at, disputed) ON gateway_notice TO cendekia_reconcile;
GRANT SELECT (unit_id, id, payment_id, binding_id, gross, applied, journal_id, receipt_id, instruction_id, notice_id) ON gateway_capture TO cendekia_reconcile;
GRANT SELECT (id) ON fee_receipt TO cendekia_reconcile;
GRANT SELECT (unit_id, id, amount) ON collection_refund TO cendekia_reconcile;
GRANT SELECT (unit_id, id, approved, created_at) ON collection_decision TO cendekia_reconcile;
GRANT SELECT (unit_id, id, binding_id, refund_id, journal_id, completed, confirmed_on) ON gateway_refund TO cendekia_reconcile;
GRANT SELECT (unit_id, id, binding_id, bank_account_id, credit_digest, batch_id, reported_on, gross, cost, withheld, net) ON gateway_batch TO cendekia_reconcile;
GRANT SELECT (batch_id, capture_id, request_id) ON gateway_batch_item TO cendekia_reconcile;
GRANT SELECT (unit_id, id, journal_id, line_id) ON gateway_settlement TO cendekia_reconcile;
GRANT SELECT (issue, provider_id, binding_id, reported_on) ON gateway_exception TO cendekia_reconcile;
GRANT SELECT (unit_id, id, bank_account_id, credit_digest, amount, received_on) ON fee_statement_line TO cendekia_reconcile;
GRANT SELECT (unit_id, line_id, disagrees, bank_credit_id) ON fee_statement_claim TO cendekia_reconcile;
GRANT SELECT (unit_id, id, settlement_id, verified_amount, verified_on, bank_account_id, credit_digest) ON fee_bank_credit TO cendekia_reconcile;

-- +goose Down
REVOKE SELECT (unit_id, id, settlement_id, verified_amount, verified_on, bank_account_id, credit_digest) ON fee_bank_credit FROM cendekia_reconcile;
REVOKE SELECT (unit_id, line_id, disagrees, bank_credit_id) ON fee_statement_claim FROM cendekia_reconcile;
REVOKE SELECT (unit_id, id, bank_account_id, credit_digest, amount, received_on) ON fee_statement_line FROM cendekia_reconcile;
REVOKE SELECT (issue, provider_id, binding_id, reported_on) ON gateway_exception FROM cendekia_reconcile;
REVOKE SELECT (unit_id, id, journal_id, line_id) ON gateway_settlement FROM cendekia_reconcile;
REVOKE SELECT (batch_id, capture_id, request_id) ON gateway_batch_item FROM cendekia_reconcile;
REVOKE SELECT (unit_id, id, binding_id, bank_account_id, credit_digest, batch_id, reported_on, gross, cost, withheld, net) ON gateway_batch FROM cendekia_reconcile;
REVOKE SELECT (unit_id, id, binding_id, refund_id, journal_id, completed, confirmed_on) ON gateway_refund FROM cendekia_reconcile;
REVOKE SELECT (unit_id, id, approved, created_at) ON collection_decision FROM cendekia_reconcile;
REVOKE SELECT (unit_id, id, amount) ON collection_refund FROM cendekia_reconcile;
REVOKE SELECT (id) ON fee_receipt FROM cendekia_reconcile;
REVOKE SELECT (unit_id, id, payment_id, binding_id, gross, applied, journal_id, receipt_id, instruction_id, notice_id) ON gateway_capture FROM cendekia_reconcile;
REVOKE SELECT (unit_id, id, payment_id, binding_id, instruction_id, amount, received_at, disputed) ON gateway_notice FROM cendekia_reconcile;
REVOKE SELECT (unit_id, id, binding_id, bank_account_id, created_at) ON collection_instruction FROM cendekia_reconcile;
REVOKE SELECT (unit_id, id, invoice_id) ON collection_request FROM cendekia_reconcile;
DROP TABLE gateway_reconciliation;
