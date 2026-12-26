-- +goose Up
-- The double-entry ledger of spec 0011, in the shape coop uses it (0071). engines/ledger is the only writer: journals and postings are append-only for
-- everyone, the table owner included, and a mistake is fixed only with a reversing journal (ADR 0007, BR-001).

-- Accounts: one row per (unit, kind, holder). Mutable only in balance, last posting and closure.
CREATE TABLE ledger_account (
    id              uuid PRIMARY KEY,
    unit_id         uuid NOT NULL DEFAULT tenancy.current_unit(),
    kind            text NOT NULL,
    holder_kind     text NOT NULL,
    holder_id       uuid,
    normal_side     text NOT NULL CHECK (normal_side IN ('debit', 'credit')),
    allow_negative  boolean NOT NULL DEFAULT false,
    balance         bigint NOT NULL DEFAULT 0,
    last_posting_id uuid,
    status          text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'closed')),
    opened_at       timestamptz NOT NULL DEFAULT now(),
    closed_at       timestamptz,
    CHECK ((kind, holder_kind) IN (('coop_entry', 'member'), ('coop_regular', 'member'), ('coop_voluntary', 'member'), ('coop_fund', 'recipient'),
        ('coop_stock', 'unit'), ('coop_result', 'unit'), ('custody_cash', 'staff'), ('bank', 'bank_account'))),
    CHECK ((holder_kind = 'unit') = (holder_id IS NULL)),
    CHECK (normal_side = CASE WHEN kind IN ('custody_cash', 'bank', 'coop_stock') THEN 'debit' ELSE 'credit' END),
    CHECK (allow_negative = (kind = 'coop_result')),
    CHECK (allow_negative OR balance >= 0),
    CHECK ((status = 'closed') = (closed_at IS NOT NULL)),
    CHECK (status = 'open' OR balance = 0),
    UNIQUE (unit_id, id),
    UNIQUE NULLS NOT DISTINCT (unit_id, kind, holder_kind, holder_id)
);

-- The unit's lock: no journal may be dated on or before locked_through.
CREATE TABLE ledger_period (
    unit_id        uuid PRIMARY KEY DEFAULT tenancy.current_unit(),
    locked_through date,
    updated_at     timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE ledger_journal (
    id            uuid PRIMARY KEY,
    unit_id       uuid NOT NULL DEFAULT tenancy.current_unit(),
    source        text NOT NULL CHECK (source ~ '^[a-z]+\.[a-z_]+$' AND length(source) <= 64),
    source_ref    uuid NOT NULL,
    -- The range a value.Date can hold, so every journal stays readable.
    posted_on     date NOT NULL CHECK (posted_on BETWEEN '0001-01-01' AND '9999-12-31'),
    memo          text CHECK (length(memo) <= 200 AND memo !~ '[\x01-\x1f\x7f]'),
    recorded_by   uuid NOT NULL,
    recorded_at   timestamptz NOT NULL DEFAULT now(),
    reversal_of   uuid,
    reason        text CHECK (length(reason) BETWEEN 10 AND 500 AND reason !~ '[\x01-\x1f\x7f]'),
    correction_id uuid,
    requested_by  uuid,
    approved_by   uuid,
    -- The top-level transaction that recorded the journal: postings may be added only in that transaction (BR-001).
    created_xact  xid8 NOT NULL DEFAULT pg_current_xact_id(),
    UNIQUE (unit_id, id),
    UNIQUE (unit_id, id, posted_on),
    UNIQUE (unit_id, source, source_ref),
    UNIQUE (unit_id, reversal_of),
    FOREIGN KEY (unit_id, reversal_of) REFERENCES ledger_journal (unit_id, id),
    CHECK ((reversal_of IS NULL) = (source <> 'ledger.reversal')),
    CHECK ((reversal_of IS NULL) = (reason IS NULL) AND (reason IS NULL) = (correction_id IS NULL)
        AND (reason IS NULL) = (requested_by IS NULL) AND (reason IS NULL) = (approved_by IS NULL)),
    CHECK (requested_by IS DISTINCT FROM approved_by OR requested_by IS NULL)
);

CREATE TABLE ledger_posting (
    id            uuid PRIMARY KEY,
    unit_id       uuid NOT NULL DEFAULT tenancy.current_unit(),
    journal_id    uuid NOT NULL,
    line          smallint NOT NULL CHECK (line BETWEEN 1 AND 9000),
    account_id    uuid NOT NULL,
    amount        bigint NOT NULL CHECK (amount <> 0 AND amount BETWEEN -1000000000000000000 AND 1000000000000000000),
    posted_on     date NOT NULL,
    balance_after bigint NOT NULL,
    -- The previous posting on the account, read from ledger_account.last_posting_id under the account lock, so the
    -- balance_after chain follows these links rather than timestamps. NULL only for an account's first posting.
    prev_posting_id uuid UNIQUE,
    created_at    timestamptz NOT NULL DEFAULT clock_timestamp(),
    UNIQUE (journal_id, line),
    UNIQUE (journal_id, account_id),
    UNIQUE (account_id, id),
    -- A posting carries the day of its journal, so every reader puts a movement in the same period.
    FOREIGN KEY (unit_id, journal_id, posted_on) REFERENCES ledger_journal (unit_id, id, posted_on),
    FOREIGN KEY (unit_id, account_id) REFERENCES ledger_account (unit_id, id),
    -- The predecessor is a posting on the same account.
    FOREIGN KEY (account_id, prev_posting_id) REFERENCES ledger_posting (account_id, id)
);
-- An account's chain has one first posting.
CREATE UNIQUE INDEX ledger_posting_first_idx ON ledger_posting (account_id) WHERE prev_posting_id IS NULL;
CREATE INDEX ledger_posting_account_idx ON ledger_posting (account_id, posted_on DESC, created_at DESC, id DESC);
CREATE INDEX ledger_journal_unit_day_idx ON ledger_journal (unit_id, posted_on);

-- Results of the nightly job, one row per unit per run. Append-only.
CREATE TABLE ledger_reconciliation (
    id               uuid PRIMARY KEY,
    unit_id          uuid NOT NULL DEFAULT tenancy.current_unit(),
    run_id           uuid NOT NULL,
    started_at       timestamptz NOT NULL,
    finished_at      timestamptz,
    status           text NOT NULL CHECK (status IN ('ok', 'difference', 'failed')),
    journals_checked integer NOT NULL CHECK (journals_checked >= 0),
    accounts_checked integer NOT NULL CHECK (accounts_checked >= 0),
    postings_checked integer NOT NULL CHECK (postings_checked >= 0),
    difference_count integer NOT NULL CHECK (difference_count >= 0),
    failure_reason   text CHECK (length(failure_reason) <= 200),
    differences      jsonb NOT NULL DEFAULT '[]' CHECK (jsonb_array_length(differences) <= 100),
    UNIQUE (unit_id, run_id)
);
CREATE INDEX ledger_reconciliation_latest_idx ON ledger_reconciliation (unit_id, started_at DESC, id DESC);

-- Append-only for everyone: the application role has no UPDATE or DELETE grant, and these triggers also stop a
-- migration or a manual session.
-- +goose StatementBegin
CREATE FUNCTION ledger_refuse_change() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    RAISE EXCEPTION 'ledger rows are append-only; post a reversing journal instead'
        USING ERRCODE = 'insufficient_privilege';
END
$$;
-- +goose StatementEnd
CREATE TRIGGER ledger_journal_append_only BEFORE UPDATE OR DELETE ON ledger_journal
    FOR EACH ROW EXECUTE FUNCTION ledger_refuse_change();
CREATE TRIGGER ledger_journal_no_truncate BEFORE TRUNCATE ON ledger_journal
    FOR EACH STATEMENT EXECUTE FUNCTION ledger_refuse_change();
CREATE TRIGGER ledger_posting_append_only BEFORE UPDATE OR DELETE ON ledger_posting
    FOR EACH ROW EXECUTE FUNCTION ledger_refuse_change();
CREATE TRIGGER ledger_posting_no_truncate BEFORE TRUNCATE ON ledger_posting
    FOR EACH STATEMENT EXECUTE FUNCTION ledger_refuse_change();
CREATE TRIGGER ledger_reconciliation_append_only BEFORE UPDATE OR DELETE ON ledger_reconciliation
    FOR EACH ROW EXECUTE FUNCTION ledger_refuse_change();
CREATE TRIGGER ledger_reconciliation_no_truncate BEFORE TRUNCATE ON ledger_reconciliation
    FOR EACH STATEMENT EXECUTE FUNCTION ledger_refuse_change();

-- A lock only moves forward, never past today's horizon, and a unit's lock row is never removed.
-- +goose StatementBegin
CREATE FUNCTION ledger_period_forward_only() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    IF TG_OP = 'DELETE' THEN
        RAISE EXCEPTION 'a ledger period cannot be deleted' USING ERRCODE = 'insufficient_privilege';
    END IF;
    IF TG_OP = 'UPDATE' AND OLD.locked_through IS NOT NULL
        AND (NEW.locked_through IS NULL OR NEW.locked_through < OLD.locked_through) THEN
        RAISE EXCEPTION 'a ledger lock cannot move back' USING ERRCODE = 'check_violation';
    END IF;
    -- The close locks past days only. The horizon leaves a year for clock skew and dated fixtures, and keeps a
    -- representable posting day after any lock, so a lock can never leave the unit with no day to post on.
    IF NEW.locked_through > LEAST(DATE '9999-12-30',
            (statement_timestamp() AT TIME ZONE 'Asia/Jakarta')::date + 366) THEN
        RAISE EXCEPTION 'a ledger lock cannot pass today' USING ERRCODE = 'check_violation';
    END IF;
    RETURN NEW;
END
$$;
-- +goose StatementEnd
CREATE TRIGGER ledger_period_forward BEFORE INSERT OR UPDATE OR DELETE ON ledger_period
    FOR EACH ROW EXECUTE FUNCTION ledger_period_forward_only();
CREATE TRIGGER ledger_period_no_truncate BEFORE TRUNCATE ON ledger_period
    FOR EACH STATEMENT EXECUTE FUNCTION ledger_refuse_change();

-- Balanced at commit: a journal has at least two postings and they sum to zero, whoever wrote them.
-- +goose StatementBegin
CREATE FUNCTION ledger_check_journal_balanced() RETURNS trigger
    LANGUAGE plpgsql
    SET search_path = coop, pg_temp
    AS $$
DECLARE
    j   uuid;
    n   bigint;
    tot bigint;
BEGIN
    IF TG_TABLE_NAME = 'ledger_posting' THEN
        j := NEW.journal_id;
    ELSE
        j := NEW.id;
    END IF;
    SELECT count(*), coalesce(sum(amount), 0)::bigint INTO n, tot FROM coop.ledger_posting WHERE journal_id = j;
    IF n < 2 OR tot <> 0 THEN
        RAISE EXCEPTION 'ledger journal % is not balanced', j USING ERRCODE = 'check_violation';
    END IF;
    RETURN NULL;
END
$$;
-- +goose StatementEnd
CREATE CONSTRAINT TRIGGER ledger_journal_balanced AFTER INSERT ON ledger_posting
    DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION ledger_check_journal_balanced();
CREATE CONSTRAINT TRIGGER ledger_journal_has_postings AFTER INSERT ON ledger_journal
    DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION ledger_check_journal_balanced();

-- Applied at commit: each posting's balance_after is its predecessor's plus its change, and the chain of postings
-- that follow it ends at the account's recorded tip (last_posting_id and balance). A cycle or a chain that stops short
-- of the tip is refused, so a journal cannot commit without moving the balances it records, whoever wrote it.
-- +goose StatementBegin
CREATE FUNCTION ledger_check_posting_applied() RETURNS trigger
    LANGUAGE plpgsql
    SET search_path = coop, pg_temp
    AS $$
DECLARE
    side      text;
    last_id   uuid;
    balance   bigint;
    previous  bigint := 0;
    cur       uuid := NEW.id;
    cur_after bigint := NEW.balance_after;
    next_id   uuid;
    next_aft  bigint;
    seen      uuid[] := ARRAY[NEW.id];
BEGIN
    SELECT a.normal_side, a.last_posting_id, a.balance INTO side, last_id, balance
    FROM coop.ledger_account a WHERE a.id = NEW.account_id;
    IF NEW.prev_posting_id IS NOT NULL THEN
        SELECT p.balance_after INTO previous FROM coop.ledger_posting p WHERE p.id = NEW.prev_posting_id;
    END IF;
    IF side = 'credit' THEN
        previous := previous - NEW.amount;
    ELSE
        previous := previous + NEW.amount;
    END IF;
    LOOP
        SELECT n.id, n.balance_after INTO next_id, next_aft
        FROM coop.ledger_posting n WHERE n.prev_posting_id = cur;
        EXIT WHEN NOT FOUND;
        IF next_id = ANY (seen) THEN
            RAISE EXCEPTION 'ledger posting % is in a cycle', NEW.id USING ERRCODE = 'check_violation';
        END IF;
        seen := seen || next_id;
        cur := next_id;
        cur_after := next_aft;
    END LOOP;
    IF NEW.balance_after <> previous OR last_id IS DISTINCT FROM cur OR balance IS DISTINCT FROM cur_after THEN
        RAISE EXCEPTION 'ledger posting % is not applied to its account', NEW.id USING ERRCODE = 'check_violation';
    END IF;
    RETURN NULL;
END
$$;
-- +goose StatementEnd
CREATE CONSTRAINT TRIGGER ledger_posting_applied AFTER INSERT ON ledger_posting
    DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION ledger_check_posting_applied();

-- An account's balance moves only with its postings: at commit, the account's tip is a posting of its own with no
-- later posting, and its balance is that posting's balance_after (0 with no posting). The row is read again at
-- commit, so several updates in one transaction are checked once against the final state.
-- +goose StatementBegin
CREATE FUNCTION ledger_check_account_applied() RETURNS trigger
    LANGUAGE plpgsql
    SET search_path = coop, pg_temp
    AS $$
DECLARE
    tip     uuid;
    balance bigint;
BEGIN
    SELECT a.last_posting_id, a.balance INTO tip, balance FROM coop.ledger_account a WHERE a.id = NEW.id;
    IF tip IS NULL THEN
        IF balance <> 0 OR EXISTS (SELECT 1 FROM coop.ledger_posting p WHERE p.account_id = NEW.id) THEN
            RAISE EXCEPTION 'ledger account % balance does not match its postings', NEW.id USING ERRCODE = 'check_violation';
        END IF;
    ELSIF NOT EXISTS (SELECT 1 FROM coop.ledger_posting p
            WHERE p.id = tip AND p.account_id = NEW.id AND p.balance_after = balance)
        OR EXISTS (SELECT 1 FROM coop.ledger_posting n WHERE n.prev_posting_id = tip) THEN
        RAISE EXCEPTION 'ledger account % balance does not match its postings', NEW.id USING ERRCODE = 'check_violation';
    END IF;
    RETURN NULL;
END
$$;
-- +goose StatementEnd
CREATE CONSTRAINT TRIGGER ledger_account_applied AFTER INSERT OR UPDATE OF balance, last_posting_id ON ledger_account
    DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION ledger_check_account_applied();

-- A committed journal is final: a later transaction cannot add postings to it, even balanced ones (BR-001).
-- +goose StatementBegin
CREATE FUNCTION ledger_check_journal_open() RETURNS trigger
    LANGUAGE plpgsql
    SET search_path = coop, pg_temp
    AS $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM coop.ledger_journal WHERE id = NEW.journal_id AND created_xact = pg_current_xact_id()) THEN
        RAISE EXCEPTION 'ledger journal % is committed; post a reversing journal instead', NEW.journal_id
            USING ERRCODE = 'insufficient_privilege';
    END IF;
    RETURN NEW;
END
$$;
-- +goose StatementEnd
CREATE TRIGGER ledger_posting_open_journal BEFORE INSERT ON ledger_posting
    FOR EACH ROW EXECUTE FUNCTION ledger_check_journal_open();

-- No journal lands on a locked day, whoever writes it; Book also checks this before it locks accounts (BR-007).
-- Book opens the period row before it writes a journal. It is read FOR SHARE, so a concurrent lock of the day waits for
-- this journal's transaction instead of committing under it.
-- +goose StatementBegin
CREATE FUNCTION ledger_check_journal_day() RETURNS trigger
    LANGUAGE plpgsql
    SET search_path = coop, pg_temp
    AS $$
DECLARE
    locked date;
BEGIN
    SELECT locked_through INTO locked FROM coop.ledger_period WHERE unit_id = NEW.unit_id FOR SHARE;
    IF NOT FOUND THEN
        RAISE EXCEPTION 'ledger period is not open' USING ERRCODE = 'check_violation';
    END IF;
    IF locked IS NOT NULL AND NEW.posted_on <= locked THEN
        RAISE EXCEPTION 'ledger day % is locked', NEW.posted_on USING ERRCODE = 'check_violation';
    END IF;
    RETURN NEW;
END
$$;
-- +goose StatementEnd
CREATE TRIGGER ledger_journal_open_day BEFORE INSERT ON ledger_journal
    FOR EACH ROW EXECUTE FUNCTION ledger_check_journal_day();

ALTER TABLE ledger_account ENABLE ROW LEVEL SECURITY;
ALTER TABLE ledger_account FORCE ROW LEVEL SECURITY;
CREATE POLICY ledger_account_tenant ON ledger_account
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));

ALTER TABLE ledger_period ENABLE ROW LEVEL SECURITY;
ALTER TABLE ledger_period FORCE ROW LEVEL SECURITY;
CREATE POLICY ledger_period_tenant ON ledger_period
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));

ALTER TABLE ledger_journal ENABLE ROW LEVEL SECURITY;
ALTER TABLE ledger_journal FORCE ROW LEVEL SECURITY;
CREATE POLICY ledger_journal_tenant ON ledger_journal
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));

ALTER TABLE ledger_posting ENABLE ROW LEVEL SECURITY;
ALTER TABLE ledger_posting FORCE ROW LEVEL SECURITY;
CREATE POLICY ledger_posting_tenant ON ledger_posting
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));

ALTER TABLE ledger_reconciliation ENABLE ROW LEVEL SECURITY;
ALTER TABLE ledger_reconciliation FORCE ROW LEVEL SECURITY;
CREATE POLICY ledger_reconciliation_tenant ON ledger_reconciliation
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));

-- created_xact is left out of the insert grant, so the application cannot date a journal to another transaction.
GRANT SELECT ON ledger_journal, ledger_posting TO cendekia_app;
GRANT INSERT (id, unit_id, source, source_ref, posted_on, memo, recorded_by, recorded_at, reversal_of, reason,
    correction_id, requested_by, approved_by) ON ledger_journal TO cendekia_app;
GRANT INSERT ON ledger_posting TO cendekia_app;
GRANT SELECT, INSERT, UPDATE (balance, last_posting_id, status, closed_at) ON ledger_account TO cendekia_app;
GRANT SELECT, INSERT, UPDATE (locked_through, updated_at) ON ledger_period TO cendekia_app;
GRANT SELECT ON ledger_reconciliation TO cendekia_app;

-- The nightly job reads the ledger and appends its result, one unit at a time (0011, NFR-003).
GRANT USAGE ON SCHEMA coop TO cendekia_app, cendekia_family, cendekia_reconcile;
GRANT SELECT ON ledger_account, ledger_journal, ledger_posting TO cendekia_reconcile;
-- The job reads under a scope that names the unit without being it; the board's scope is alike, so the way in is the job's role.
CREATE POLICY ledger_account_reconcile ON ledger_account FOR SELECT TO cendekia_reconcile USING (unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]));
CREATE POLICY ledger_journal_reconcile ON ledger_journal FOR SELECT TO cendekia_reconcile USING (unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]));
CREATE POLICY ledger_posting_reconcile ON ledger_posting FOR SELECT TO cendekia_reconcile USING (unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]));
GRANT SELECT, INSERT ON ledger_reconciliation TO cendekia_reconcile;
-- +goose StatementBegin
CREATE FUNCTION ledger_reconcile_units() RETURNS SETOF uuid
    LANGUAGE sql STABLE SECURITY DEFINER
    SET search_path = coop, pg_temp
    SET row_security = off
    AS $$ SELECT DISTINCT unit_id FROM coop.ledger_account ORDER BY unit_id $$;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE FUNCTION ledger_reconcile_lock_period() RETURNS void
    LANGUAGE sql SECURITY DEFINER
    SET search_path = pg_catalog, pg_temp
    AS $$ SELECT 1 FROM coop.ledger_period WHERE unit_id = tenancy.current_unit() FOR SHARE; $$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION ledger_reconcile_units(), ledger_reconcile_lock_period() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION ledger_reconcile_units(), ledger_reconcile_lock_period() TO cendekia_reconcile;

-- +goose Down
DROP FUNCTION ledger_reconcile_lock_period(), ledger_reconcile_units();
DROP TABLE ledger_reconciliation;
DROP TABLE ledger_posting;
DROP TABLE ledger_journal;
DROP TABLE ledger_period;
DROP TABLE ledger_account;
DROP FUNCTION ledger_check_account_applied();
DROP FUNCTION ledger_check_posting_applied();
DROP FUNCTION ledger_check_journal_open();
DROP FUNCTION ledger_check_journal_day();
DROP FUNCTION ledger_check_journal_balanced();
DROP FUNCTION ledger_period_forward_only();
DROP FUNCTION ledger_refuse_change();
REVOKE USAGE ON SCHEMA coop FROM cendekia_app, cendekia_family, cendekia_reconcile;
