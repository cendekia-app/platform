-- +goose Up
-- Fee and contribution cash leaves a desk through a count by someone else, and reaches the bank from the safe. The two
-- streams never share an account with savings or with each other.
CREATE TABLE fee_handover (
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    id uuid PRIMARY KEY,
    stream text NOT NULL CHECK (stream IN ('fees','contributions')),
    custody_account_id uuid NOT NULL,
    holder_staff_id uuid NOT NULL,
    business_date date NOT NULL,
    expected_amount bigint NOT NULL CHECK (expected_amount BETWEEN 1 AND 1000000000000),
    status text NOT NULL DEFAULT 'open' CHECK (status IN ('open','disputed','settled','settled_short','returned')),
    version integer NOT NULL DEFAULT 1 CHECK (version > 0),
    note text CHECK (length(note) BETWEEN 10 AND 500),
    created_at timestamptz NOT NULL DEFAULT now(),
    closed_by uuid,
    closed_at timestamptz,
    journal_id uuid,
    UNIQUE (unit_id,id),
    FOREIGN KEY (unit_id,custody_account_id) REFERENCES ledger_account(unit_id,id),
    FOREIGN KEY (unit_id,journal_id) REFERENCES ledger_journal(unit_id,id),
    CHECK ((status IN ('open','disputed')) = (closed_at IS NULL)),
    CHECK ((closed_by IS NULL) = (closed_at IS NULL)),
    CHECK (closed_by <> holder_staff_id),
    CHECK ((status IN ('settled','settled_short')) = (journal_id IS NOT NULL)),
    CHECK (status NOT IN ('settled_short','returned') OR note IS NOT NULL)
);
CREATE UNIQUE INDEX fee_handover_pending ON fee_handover(unit_id,custody_account_id) WHERE status IN ('open','disputed');
CREATE INDEX fee_handover_day ON fee_handover(unit_id,business_date,status);
CREATE INDEX fee_handover_holder ON fee_handover(unit_id,holder_staff_id,id DESC);

CREATE TABLE fee_handover_count (
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    id uuid PRIMARY KEY,
    handover_id uuid NOT NULL,
    version integer NOT NULL,
    counted_amount bigint NOT NULL CHECK (counted_amount BETWEEN 0 AND 1000000000000),
    counted_by uuid NOT NULL,
    counted_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (unit_id,handover_id,version),
    FOREIGN KEY (unit_id,handover_id) REFERENCES fee_handover(unit_id,id)
);

CREATE TABLE fee_deposit (
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    id uuid PRIMARY KEY,
    stream text NOT NULL CHECK (stream IN ('fees','contributions')),
    from_account_id uuid NOT NULL,
    to_account_id uuid NOT NULL,
    bank_account_id uuid NOT NULL,
    amount bigint NOT NULL CHECK (amount BETWEEN 1 AND 1000000000000),
    reference text NOT NULL CHECK (length(reference) BETWEEN 1 AND 40),
    business_date date NOT NULL,
    journal_id uuid NOT NULL,
    recorded_by uuid NOT NULL,
    recorded_at timestamptz NOT NULL DEFAULT now(),
    CHECK (from_account_id <> to_account_id),
    UNIQUE (unit_id,journal_id),
    UNIQUE (unit_id,bank_account_id,reference),
    FOREIGN KEY (unit_id,from_account_id) REFERENCES ledger_account(unit_id,id),
    FOREIGN KEY (unit_id,to_account_id) REFERENCES ledger_account(unit_id,id),
    FOREIGN KEY (unit_id,journal_id) REFERENCES ledger_journal(unit_id,id)
);

ALTER TABLE fee_handover ENABLE ROW LEVEL SECURITY;
ALTER TABLE fee_handover FORCE ROW LEVEL SECURITY;
CREATE POLICY fee_handover_tenant ON fee_handover
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT, UPDATE (status, version, note, closed_by, closed_at, journal_id) ON fee_handover TO cendekia_app;
CREATE TRIGGER fee_handover_kept BEFORE DELETE ON fee_handover
    FOR EACH ROW EXECUTE FUNCTION ledger_refuse_change();
CREATE TRIGGER fee_handover_no_truncate BEFORE TRUNCATE ON fee_handover
    FOR EACH STATEMENT EXECUTE FUNCTION ledger_refuse_change();

ALTER TABLE fee_handover_count ENABLE ROW LEVEL SECURITY;
ALTER TABLE fee_handover_count FORCE ROW LEVEL SECURITY;
CREATE POLICY fee_handover_count_tenant ON fee_handover_count
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT ON fee_handover_count TO cendekia_app;
CREATE TRIGGER fee_handover_count_immutable BEFORE UPDATE OR DELETE ON fee_handover_count
    FOR EACH ROW EXECUTE FUNCTION ledger_refuse_change();
CREATE TRIGGER fee_handover_count_no_truncate BEFORE TRUNCATE ON fee_handover_count
    FOR EACH STATEMENT EXECUTE FUNCTION ledger_refuse_change();

ALTER TABLE fee_deposit ENABLE ROW LEVEL SECURITY;
ALTER TABLE fee_deposit FORCE ROW LEVEL SECURITY;
CREATE POLICY fee_deposit_tenant ON fee_deposit
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT ON fee_deposit TO cendekia_app;
CREATE TRIGGER fee_deposit_immutable BEFORE UPDATE OR DELETE ON fee_deposit
    FOR EACH ROW EXECUTE FUNCTION ledger_refuse_change();
CREATE TRIGGER fee_deposit_no_truncate BEFORE TRUNCATE ON fee_deposit
    FOR EACH STATEMENT EXECUTE FUNCTION ledger_refuse_change();

-- +goose Down
DROP TABLE fee_deposit;
DROP TABLE fee_handover_count;
DROP TABLE fee_handover;
