-- +goose Up
CREATE TABLE fee_statement_line (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    created_at timestamptz NOT NULL DEFAULT now(),
    bank_account_id uuid NOT NULL,
    credit_digest bytea NOT NULL CHECK (octet_length(credit_digest) = 32),
    reference_suffix text NOT NULL CHECK (reference_suffix ~ '^[A-Za-z0-9_-]{4}$'),
    received_on date NOT NULL,
    amount bigint NOT NULL CHECK (amount BETWEEN 1 AND 100000000),
    importer_subject uuid NOT NULL,
    UNIQUE (unit_id, id),
    UNIQUE (unit_id, bank_account_id, credit_digest)
);
ALTER TABLE fee_statement_line ENABLE ROW LEVEL SECURITY;
ALTER TABLE fee_statement_line FORCE ROW LEVEL SECURITY;
CREATE POLICY fee_statement_line_read ON fee_statement_line FOR SELECT
    USING ((SELECT tenancy.readable_units()) = ARRAY[unit_id]);
CREATE POLICY fee_statement_line_tenant ON fee_statement_line
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
CREATE TRIGGER fee_statement_line_immutable BEFORE UPDATE OR DELETE ON fee_statement_line
    FOR EACH ROW EXECUTE FUNCTION ledger_refuse_change();
CREATE TRIGGER fee_statement_line_no_truncate BEFORE TRUNCATE ON fee_statement_line
    FOR EACH STATEMENT EXECUTE FUNCTION ledger_refuse_change();
GRANT SELECT, INSERT ON fee_statement_line TO cendekia_app;

-- Read-only staff can check the link without access to the verifier's evidence.
CREATE TABLE fee_statement_claim (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    created_at timestamptz NOT NULL DEFAULT now(),
    line_id uuid NOT NULL,
    bank_credit_id uuid NOT NULL,
    disagrees boolean NOT NULL,
    UNIQUE (unit_id, line_id),
    UNIQUE (unit_id, bank_credit_id),
    FOREIGN KEY (unit_id, line_id) REFERENCES fee_statement_line (unit_id, id),
    FOREIGN KEY (unit_id, bank_credit_id) REFERENCES fee_bank_credit (unit_id, id)
);
ALTER TABLE fee_statement_claim ENABLE ROW LEVEL SECURITY;
ALTER TABLE fee_statement_claim FORCE ROW LEVEL SECURITY;
CREATE POLICY fee_statement_claim_read ON fee_statement_claim FOR SELECT
    USING ((SELECT tenancy.readable_units()) = ARRAY[unit_id]);
CREATE POLICY fee_statement_claim_tenant ON fee_statement_claim
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
CREATE TRIGGER fee_statement_claim_immutable BEFORE UPDATE OR DELETE ON fee_statement_claim
    FOR EACH ROW EXECUTE FUNCTION ledger_refuse_change();
CREATE TRIGGER fee_statement_claim_no_truncate BEFORE TRUNCATE ON fee_statement_claim
    FOR EACH STATEMENT EXECUTE FUNCTION ledger_refuse_change();
GRANT SELECT, INSERT ON fee_statement_claim TO cendekia_app;

-- +goose Down
DROP TABLE fee_statement_claim;
DROP TABLE fee_statement_line;
