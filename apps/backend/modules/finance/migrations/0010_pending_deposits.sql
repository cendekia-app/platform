-- +goose Up
CREATE TABLE deposit (
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    id uuid NOT NULL,
    request_hash bytea NOT NULL CHECK (octet_length(request_hash) = 32),
    channel text NOT NULL CHECK (channel IN ('collective','teller')),
    class_group_id uuid NOT NULL,
    recorded_by uuid NOT NULL,
    posted_on date NOT NULL,
    note text NOT NULL CHECK (length(note) <= 200),
    PRIMARY KEY (unit_id, id)
);

-- The immutable line is also the receipt and audit snapshot. Subsequent
-- handovers and corrections reference this line without rewriting it.
CREATE TABLE deposit_line (
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    id uuid NOT NULL,
    deposit_id uuid NOT NULL,
    position smallint NOT NULL CHECK (position BETWEEN 1 AND 60),
    account_id uuid NOT NULL,
    student_id uuid NOT NULL,
    journal_id uuid NOT NULL,
    amount bigint NOT NULL CHECK (amount BETWEEN 1 AND 100000000),
    receipt_id uuid NOT NULL,
    receipt_number text NOT NULL CHECK (length(receipt_number) BETWEEN 1 AND 40),
    balance_after bigint NOT NULL CHECK (balance_after >= 0),
    pending_amount bigint NOT NULL CHECK (pending_amount >= amount),
    status text NOT NULL DEFAULT 'pending' CHECK (status = 'pending'),
    actor_role text NOT NULL,
    basis text NOT NULL CHECK (basis IN ('student_weekday_median','class_median','none')),
    suggestion bigint CHECK (suggestion BETWEEN 1 AND 100000000),
    equals_suggestion boolean GENERATED ALWAYS AS (coalesce(amount = suggestion, false)) STORED,
    PRIMARY KEY (unit_id, id),
    UNIQUE (unit_id, deposit_id, position),
    UNIQUE (unit_id, deposit_id, account_id),
    UNIQUE (unit_id, receipt_id),
    UNIQUE (unit_id, receipt_number),
    UNIQUE (unit_id, journal_id),
    FOREIGN KEY (unit_id, deposit_id) REFERENCES deposit (unit_id, id),
    FOREIGN KEY (unit_id, account_id) REFERENCES savings_account (unit_id, id),
    FOREIGN KEY (unit_id, journal_id) REFERENCES ledger_journal (unit_id, id)
);
CREATE INDEX deposit_line_history ON deposit_line (unit_id, account_id, deposit_id);
CREATE INDEX deposit_class_history ON deposit (unit_id, class_group_id, posted_on DESC);

ALTER TABLE deposit ENABLE ROW LEVEL SECURITY;
ALTER TABLE deposit FORCE ROW LEVEL SECURITY;
CREATE POLICY deposit_tenant ON deposit
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT ON deposit TO cendekia_app;
CREATE TRIGGER deposit_immutable BEFORE UPDATE OR DELETE OR TRUNCATE ON deposit
    FOR EACH STATEMENT EXECUTE FUNCTION refuse_entry_change();

ALTER TABLE deposit_line ENABLE ROW LEVEL SECURITY;
ALTER TABLE deposit_line FORCE ROW LEVEL SECURITY;
CREATE POLICY deposit_line_tenant ON deposit_line
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT ON deposit_line TO cendekia_app;
CREATE TRIGGER deposit_line_immutable BEFORE UPDATE OR DELETE OR TRUNCATE ON deposit_line
    FOR EACH STATEMENT EXECUTE FUNCTION refuse_entry_change();

-- +goose Down
DROP TABLE deposit_line;
DROP TABLE deposit;
