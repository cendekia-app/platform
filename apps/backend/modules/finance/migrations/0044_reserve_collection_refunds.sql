-- +goose Up
CREATE INDEX collection_instruction_bank ON collection_instruction (unit_id, bank_account_id);
CREATE TABLE collection_refund (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (unit_id, id),
    capture_id uuid NOT NULL,
    amount bigint NOT NULL CHECK (amount BETWEEN 1 AND 100000000),
    reason text NOT NULL CHECK (reason IN ('excess','duplicate','unallocated')),
    maker_staff uuid NOT NULL,
    maker_subject uuid NOT NULL,
    UNIQUE (unit_id,id,maker_staff,maker_subject),
    FOREIGN KEY (unit_id,capture_id) REFERENCES gateway_capture(unit_id,id)
);
ALTER TABLE collection_refund ENABLE ROW LEVEL SECURITY;
ALTER TABLE collection_refund FORCE ROW LEVEL SECURITY;
CREATE POLICY collection_refund_read ON collection_refund FOR SELECT
    USING ((SELECT tenancy.readable_units()) = ARRAY[unit_id]);
CREATE POLICY collection_refund_tenant ON collection_refund
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
CREATE TRIGGER collection_refund_immutable BEFORE UPDATE OR DELETE ON collection_refund
    FOR EACH ROW EXECUTE FUNCTION ledger_refuse_change();
CREATE TRIGGER collection_refund_no_truncate BEFORE TRUNCATE ON collection_refund
    FOR EACH STATEMENT EXECUTE FUNCTION ledger_refuse_change();
GRANT SELECT, INSERT ON collection_refund TO cendekia_app;

CREATE INDEX collection_refund_capture ON collection_refund (unit_id,capture_id);
CREATE TABLE collection_decision (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (unit_id, id),
    maker_staff uuid NOT NULL,
    maker_subject uuid NOT NULL,
    checker_staff uuid NOT NULL CHECK (checker_staff<>maker_staff),
    checker_subject uuid NOT NULL CHECK (checker_subject<>maker_subject),
    approved boolean NOT NULL,
    reason text NOT NULL CHECK (reason IN ('evidence_confirmed','evidence_insufficient','duplicate','policy_mismatch')),
    FOREIGN KEY (unit_id,id,maker_staff,maker_subject) REFERENCES collection_refund(unit_id,id,maker_staff,maker_subject),
    UNIQUE (unit_id,id,approved)
);
ALTER TABLE collection_decision ENABLE ROW LEVEL SECURITY;
ALTER TABLE collection_decision FORCE ROW LEVEL SECURITY;
CREATE POLICY collection_decision_read ON collection_decision FOR SELECT
    USING ((SELECT tenancy.readable_units()) = ARRAY[unit_id]);
CREATE POLICY collection_decision_tenant ON collection_decision
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
CREATE TRIGGER collection_decision_immutable BEFORE UPDATE OR DELETE ON collection_decision
    FOR EACH ROW EXECUTE FUNCTION ledger_refuse_change();
CREATE TRIGGER collection_decision_no_truncate BEFORE TRUNCATE ON collection_decision
    FOR EACH STATEMENT EXECUTE FUNCTION ledger_refuse_change();
GRANT SELECT, INSERT ON collection_decision TO cendekia_app;

-- +goose Down
DROP TABLE collection_decision, collection_refund;
DROP INDEX collection_instruction_bank;
