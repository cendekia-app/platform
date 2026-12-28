-- +goose Up
CREATE TABLE gateway_refund (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (unit_id, id),
    approved boolean NOT NULL DEFAULT true CHECK (approved),
    binding_id uuid NOT NULL,
    refund_id uuid NOT NULL,
    confirmed_on date NOT NULL,
    completed boolean NOT NULL,
    journal_id uuid,
    CHECK (completed = (journal_id IS NOT NULL)),
    UNIQUE (unit_id,binding_id,refund_id),
    UNIQUE (unit_id,journal_id),
    FOREIGN KEY (unit_id,id,approved) REFERENCES collection_decision(unit_id,id,approved),
    FOREIGN KEY (unit_id,journal_id) REFERENCES ledger_journal(unit_id,id)
);
ALTER TABLE gateway_refund ENABLE ROW LEVEL SECURITY;
ALTER TABLE gateway_refund FORCE ROW LEVEL SECURITY;
CREATE POLICY gateway_refund_read ON gateway_refund FOR SELECT
    USING ((SELECT tenancy.readable_units()) = ARRAY[unit_id]);
CREATE POLICY gateway_refund_tenant ON gateway_refund
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
CREATE TRIGGER gateway_refund_immutable BEFORE UPDATE OR DELETE ON gateway_refund
    FOR EACH ROW EXECUTE FUNCTION ledger_refuse_change();
CREATE TRIGGER gateway_refund_no_truncate BEFORE TRUNCATE ON gateway_refund
    FOR EACH STATEMENT EXECUTE FUNCTION ledger_refuse_change();
GRANT SELECT, INSERT ON gateway_refund TO cendekia_app;

CREATE TABLE gateway_batch (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (unit_id, id),
    binding_id uuid NOT NULL,
    batch_id uuid NOT NULL,
    bank_account_id uuid NOT NULL,
    credit_digest bytea NOT NULL CHECK (octet_length(credit_digest)=32),
    reported_on date NOT NULL,
    gross bigint NOT NULL CHECK (gross BETWEEN 1 AND 50000000000),
    cost bigint NOT NULL CHECK (cost BETWEEN 0 AND gross),
    withheld bigint NOT NULL CHECK (withheld BETWEEN 0 AND gross),
    net bigint NOT NULL CHECK (net BETWEEN 1 AND 100000000 AND net=gross-cost-withheld),
    details jsonb NOT NULL CHECK (jsonb_typeof(details)='object'),
    UNIQUE (unit_id,binding_id,batch_id),
    UNIQUE (unit_id,bank_account_id,credit_digest)
);
ALTER TABLE gateway_batch ENABLE ROW LEVEL SECURITY;
ALTER TABLE gateway_batch FORCE ROW LEVEL SECURITY;
CREATE POLICY gateway_batch_read ON gateway_batch FOR SELECT
    USING ((SELECT tenancy.readable_units()) = ARRAY[unit_id]);
CREATE POLICY gateway_batch_tenant ON gateway_batch
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
CREATE TRIGGER gateway_batch_immutable BEFORE UPDATE OR DELETE ON gateway_batch
    FOR EACH ROW EXECUTE FUNCTION ledger_refuse_change();
CREATE TRIGGER gateway_batch_no_truncate BEFORE TRUNCATE ON gateway_batch
    FOR EACH STATEMENT EXECUTE FUNCTION ledger_refuse_change();
GRANT SELECT, INSERT ON gateway_batch TO cendekia_app;

CREATE TABLE gateway_settlement (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (unit_id, id),
    line_id uuid NOT NULL,
    journal_id uuid NOT NULL,
    UNIQUE (unit_id,line_id),
    UNIQUE (unit_id,journal_id),
    FOREIGN KEY (unit_id,id) REFERENCES gateway_batch(unit_id,id),
    FOREIGN KEY (unit_id,line_id) REFERENCES fee_statement_line(unit_id,id),
    FOREIGN KEY (unit_id,journal_id) REFERENCES ledger_journal(unit_id,id)
);
ALTER TABLE gateway_settlement ENABLE ROW LEVEL SECURITY;
ALTER TABLE gateway_settlement FORCE ROW LEVEL SECURITY;
CREATE POLICY gateway_settlement_read ON gateway_settlement FOR SELECT
    USING ((SELECT tenancy.readable_units()) = ARRAY[unit_id]);
CREATE POLICY gateway_settlement_tenant ON gateway_settlement
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
CREATE TRIGGER gateway_settlement_immutable BEFORE UPDATE OR DELETE ON gateway_settlement
    FOR EACH ROW EXECUTE FUNCTION ledger_refuse_change();
CREATE TRIGGER gateway_settlement_no_truncate BEFORE TRUNCATE ON gateway_settlement
    FOR EACH STATEMENT EXECUTE FUNCTION ledger_refuse_change();
GRANT SELECT, INSERT ON gateway_settlement TO cendekia_app;

CREATE TABLE gateway_batch_item (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (unit_id, id),
    batch_id uuid NOT NULL,
    capture_id uuid,
    request_id uuid,
    CHECK (num_nonnulls(capture_id,request_id)=1),
    UNIQUE (unit_id,capture_id),
    UNIQUE (unit_id,request_id),
    FOREIGN KEY (unit_id,batch_id) REFERENCES gateway_batch(unit_id,id),
    FOREIGN KEY (unit_id,capture_id) REFERENCES gateway_capture(unit_id,id),
    FOREIGN KEY (unit_id,request_id) REFERENCES gateway_refund(unit_id,id)
);
ALTER TABLE gateway_batch_item ENABLE ROW LEVEL SECURITY;
ALTER TABLE gateway_batch_item FORCE ROW LEVEL SECURITY;
CREATE POLICY gateway_batch_item_read ON gateway_batch_item FOR SELECT
    USING ((SELECT tenancy.readable_units()) = ARRAY[unit_id]);
CREATE POLICY gateway_batch_item_tenant ON gateway_batch_item
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
CREATE TRIGGER gateway_batch_item_immutable BEFORE UPDATE OR DELETE ON gateway_batch_item
    FOR EACH ROW EXECUTE FUNCTION ledger_refuse_change();
CREATE TRIGGER gateway_batch_item_no_truncate BEFORE TRUNCATE ON gateway_batch_item
    FOR EACH STATEMENT EXECUTE FUNCTION ledger_refuse_change();
GRANT SELECT, INSERT ON gateway_batch_item TO cendekia_app;

CREATE TABLE gateway_exception (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (unit_id, id),
    binding_id uuid NOT NULL,
    provider_id uuid NOT NULL,
    reported_on date NOT NULL,
    issue text NOT NULL CHECK (issue IN ('payment','refund','bank','net','fee','conflict')),
    fingerprint bytea NOT NULL CHECK (octet_length(fingerprint)=32),
    UNIQUE (unit_id,binding_id,provider_id,reported_on,issue,fingerprint)
);
ALTER TABLE gateway_exception ENABLE ROW LEVEL SECURITY;
ALTER TABLE gateway_exception FORCE ROW LEVEL SECURITY;
CREATE POLICY gateway_exception_read ON gateway_exception FOR SELECT
    USING ((SELECT tenancy.readable_units()) = ARRAY[unit_id]);
CREATE POLICY gateway_exception_tenant ON gateway_exception
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
CREATE TRIGGER gateway_exception_immutable BEFORE UPDATE OR DELETE ON gateway_exception
    FOR EACH ROW EXECUTE FUNCTION ledger_refuse_change();
CREATE TRIGGER gateway_exception_no_truncate BEFORE TRUNCATE ON gateway_exception
    FOR EACH STATEMENT EXECUTE FUNCTION ledger_refuse_change();
GRANT SELECT, INSERT ON gateway_exception TO cendekia_app;

-- +goose Down
DROP TABLE gateway_exception, gateway_batch_item, gateway_settlement, gateway_batch, gateway_refund;
