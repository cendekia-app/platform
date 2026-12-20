-- +goose Up
CREATE TABLE cash_difference (
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    id uuid PRIMARY KEY,
    kind text NOT NULL CHECK (kind IN ('shortage','surplus')),
    source text NOT NULL CHECK (source IN ('handover','day_close')),
    source_id uuid NOT NULL,
    custody_account_id uuid NOT NULL,
    holder_staff_id uuid,
    amount bigint NOT NULL CHECK (amount BETWEEN 1 AND 1000000000000),
    business_date date NOT NULL,
    journal_id uuid NOT NULL,
    note text NOT NULL CHECK (length(note) <= 500),
    created_by uuid NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    CHECK ((kind='shortage') = (holder_staff_id IS NOT NULL)),
    UNIQUE (unit_id,id),
    UNIQUE (unit_id,source,source_id),
    FOREIGN KEY (unit_id,custody_account_id) REFERENCES ledger_account(unit_id,id),
    FOREIGN KEY (unit_id,journal_id) REFERENCES ledger_journal(unit_id,id)
);
CREATE INDEX cash_difference_date ON cash_difference(unit_id,business_date DESC,id DESC);
CREATE INDEX cash_difference_holder ON cash_difference(unit_id,holder_staff_id) WHERE kind='shortage';

CREATE TABLE shortage_settlement (
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    id uuid PRIMARY KEY,
    difference_id uuid NOT NULL,
    amount bigint NOT NULL CHECK (amount BETWEEN 1 AND 1000000000000),
    note text CHECK (length(note) <= 200),
    business_date date NOT NULL,
    journal_id uuid NOT NULL,
    created_by uuid NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (unit_id,difference_id) REFERENCES cash_difference(unit_id,id),
    FOREIGN KEY (unit_id,journal_id) REFERENCES ledger_journal(unit_id,id)
);
CREATE INDEX shortage_settlement_difference ON shortage_settlement(unit_id,difference_id);

ALTER TABLE cash_difference ENABLE ROW LEVEL SECURITY;
ALTER TABLE cash_difference FORCE ROW LEVEL SECURITY;
CREATE POLICY cash_difference_tenant ON cash_difference
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT ON cash_difference TO cendekia_app;
CREATE TRIGGER cash_difference_immutable BEFORE UPDATE OR DELETE OR TRUNCATE ON cash_difference
    FOR EACH STATEMENT EXECUTE FUNCTION refuse_entry_change();

ALTER TABLE shortage_settlement ENABLE ROW LEVEL SECURITY;
ALTER TABLE shortage_settlement FORCE ROW LEVEL SECURITY;
CREATE POLICY shortage_settlement_tenant ON shortage_settlement
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT ON shortage_settlement TO cendekia_app;
CREATE TRIGGER shortage_settlement_immutable BEFORE UPDATE OR DELETE OR TRUNCATE ON shortage_settlement
    FOR EACH STATEMENT EXECUTE FUNCTION refuse_entry_change();

-- +goose Down
DROP TABLE shortage_settlement;
DROP TABLE cash_difference;
