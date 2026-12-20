-- +goose Up
-- Staff and safe accounts already have a ledger identity. Store only the
-- extra fields needed to display a bank, never the full account number.
CREATE TABLE bank_account (
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    id uuid PRIMARY KEY,
    ledger_account_id uuid NOT NULL,
    label text NOT NULL CHECK (length(label) BETWEEN 1 AND 60),
    bank_name text NOT NULL CHECK (length(bank_name) BETWEEN 2 AND 60),
    account_number_last4 text NOT NULL CHECK (account_number_last4 ~ '^[0-9]{4}$'),
    created_by uuid NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (unit_id,ledger_account_id),
    FOREIGN KEY (unit_id,ledger_account_id) REFERENCES ledger_account(unit_id,id)
);

CREATE TABLE cash_transfer (
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    id uuid PRIMARY KEY,
    kind text NOT NULL CHECK (kind IN ('safe_to_bank','bank_to_safe')),
    from_account_id uuid NOT NULL,
    to_account_id uuid NOT NULL,
    amount bigint NOT NULL CHECK (amount BETWEEN 1 AND 1000000000000),
    reference text NOT NULL CHECK (length(reference) BETWEEN 1 AND 40),
    business_date date NOT NULL,
    journal_id uuid NOT NULL,
    created_by uuid NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    CHECK (from_account_id <> to_account_id),
    UNIQUE (unit_id,journal_id),
    FOREIGN KEY (unit_id,from_account_id) REFERENCES ledger_account(unit_id,id),
    FOREIGN KEY (unit_id,to_account_id) REFERENCES ledger_account(unit_id,id),
    FOREIGN KEY (unit_id,journal_id) REFERENCES ledger_journal(unit_id,id)
);
CREATE INDEX cash_transfer_date ON cash_transfer(unit_id,business_date);
CREATE INDEX cash_transfer_recent ON cash_transfer(unit_id,created_at DESC,id DESC);

ALTER TABLE bank_account ENABLE ROW LEVEL SECURITY;
ALTER TABLE bank_account FORCE ROW LEVEL SECURITY;
CREATE POLICY bank_account_tenant ON bank_account
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT ON bank_account TO cendekia_app;
CREATE TRIGGER bank_account_immutable BEFORE UPDATE OR DELETE OR TRUNCATE ON bank_account
    FOR EACH STATEMENT EXECUTE FUNCTION refuse_entry_change();

ALTER TABLE cash_transfer ENABLE ROW LEVEL SECURITY;
ALTER TABLE cash_transfer FORCE ROW LEVEL SECURITY;
CREATE POLICY cash_transfer_tenant ON cash_transfer
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT ON cash_transfer TO cendekia_app;
CREATE TRIGGER cash_transfer_immutable BEFORE UPDATE OR DELETE OR TRUNCATE ON cash_transfer
    FOR EACH STATEMENT EXECUTE FUNCTION refuse_entry_change();

-- +goose Down
DROP TABLE cash_transfer;
DROP TABLE bank_account;
