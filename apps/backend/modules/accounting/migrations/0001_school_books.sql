-- +goose Up
-- The calendar of a school's books. An entry holds the row in share mode and a month closes with it locked, so no entry
-- lands in a month that is closing.
CREATE TABLE book (
    unit_id        uuid PRIMARY KEY DEFAULT tenancy.current_unit(),
    first_month    integer NOT NULL CHECK (first_month IN (1, 7)),
    since          date NOT NULL CHECK (extract(day FROM since) = 1),
    closed_through date CHECK (closed_through >= since),
    reason         text NOT NULL DEFAULT '' CHECK (length(reason) <= 500),
    submission_key text NOT NULL,
    version        integer NOT NULL DEFAULT 1 CHECK (version > 0)
);

-- line says where the account stands in the statements. filled are the accounts of finance shown here; only finance posts on a
-- locked one.
CREATE TABLE account (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit() REFERENCES book (unit_id),
    code           text NOT NULL CHECK (code ~ '^[0-9]{3,8}$'),
    name           text NOT NULL CHECK (length(name) BETWEEN 1 AND 100),
    line           text NOT NULL CHECK (line IN ('cash', 'receivable', 'short_investment', 'other_current', 'investment', 'fixed',
        'payable', 'deferred', 'savings', 'long_payable', 'benefits', 'opening', 'release',
        'donation', 'service', 'investment_income', 'other_income', 'from_units',
        'salaries', 'professional', 'administrative', 'depreciation', 'interest', 'other_expense', 'to_units')),
    filled         text[] NOT NULL DEFAULT '{}',
    locked         boolean NOT NULL DEFAULT false,
    archived       boolean NOT NULL DEFAULT false,
    submission_key text,
    version        integer NOT NULL DEFAULT 1 CHECK (version > 0),
    CHECK (NOT archived OR filled = '{}'),
    UNIQUE (unit_id, id),
    CONSTRAINT account_code UNIQUE (unit_id, code),
    CONSTRAINT account_key UNIQUE (unit_id, submission_key)
);

CREATE TABLE fund (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit() REFERENCES book (unit_id),
    name           text NOT NULL CHECK (length(name) BETWEEN 1 AND 100),
    restricted     boolean NOT NULL,
    general        boolean NOT NULL DEFAULT false,
    archived       boolean NOT NULL DEFAULT false,
    submission_key text,
    version        integer NOT NULL DEFAULT 1 CHECK (version > 0),
    CHECK (NOT general OR NOT restricted AND NOT archived),
    UNIQUE (unit_id, id),
    CONSTRAINT fund_name UNIQUE (unit_id, name),
    CONSTRAINT fund_key UNIQUE (unit_id, submission_key)
);
CREATE UNIQUE INDEX fund_general ON fund (unit_id) WHERE general;

CREATE TABLE entry (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit() REFERENCES book (unit_id),
    number         text NOT NULL,
    day            date NOT NULL,
    memo           text NOT NULL CHECK (length(memo) BETWEEN 1 AND 200),
    proof          text NOT NULL DEFAULT '' CHECK (length(proof) <= 100),
    opening        boolean NOT NULL DEFAULT false,
    reverses       uuid,
    reason         text NOT NULL DEFAULT '' CHECK (length(reason) <= 500),
    recorded_by    uuid NOT NULL,
    recorded_at    timestamptz NOT NULL DEFAULT now(),
    submission_key text NOT NULL,
    -- Lines join an entry only in the transaction that recorded it.
    created_xact   xid8 NOT NULL DEFAULT pg_current_xact_id(),
    CHECK ((reverses IS NULL) = (reason = '')),
    UNIQUE (unit_id, id),
    UNIQUE (unit_id, number),
    UNIQUE (unit_id, recorded_by, submission_key),
    CONSTRAINT entry_reverses UNIQUE (unit_id, reverses),
    FOREIGN KEY (unit_id, reverses) REFERENCES entry (unit_id, id)
);
CREATE INDEX entry_day ON entry (unit_id, day);
CREATE INDEX entry_list ON entry (unit_id, id DESC);

-- A debit is positive.
CREATE TABLE entry_line (
    unit_id    uuid NOT NULL DEFAULT tenancy.current_unit(),
    entry_id   uuid NOT NULL,
    position   integer NOT NULL CHECK (position BETWEEN 0 AND 199),
    account_id uuid NOT NULL,
    fund_id    uuid NOT NULL,
    amount     bigint NOT NULL CHECK (amount <> 0 AND abs(amount) <= 100000000000000),
    PRIMARY KEY (unit_id, entry_id, position),
    FOREIGN KEY (unit_id, entry_id) REFERENCES entry (unit_id, id),
    FOREIGN KEY (unit_id, account_id) REFERENCES account (unit_id, id),
    FOREIGN KEY (unit_id, fund_id) REFERENCES fund (unit_id, id)
);
CREATE INDEX entry_line_account ON entry_line (unit_id, account_id);

-- The rules of an entry hold whatever the application asks: it stands on an open day, gets no lines later, balances, and never
-- touches what only finance may post.
-- +goose StatementBegin
CREATE FUNCTION check_entry_day() RETURNS trigger LANGUAGE plpgsql SET search_path = '' AS $$
DECLARE b accounting.book;
BEGIN
    SELECT * INTO b FROM accounting.book WHERE unit_id = NEW.unit_id;
    IF NEW.day <= coalesce(b.closed_through, 'epoch') OR NEW.day < b.since - 1 OR (NEW.day = b.since - 1) <> NEW.opening
        OR (NEW.opening AND b.closed_through IS NOT NULL) THEN
        RAISE EXCEPTION 'the entry is outside the open months' USING ERRCODE = 'check_violation';
    END IF;
    RETURN NEW;
END
$$;
CREATE FUNCTION check_entry_line() RETURNS trigger LANGUAGE plpgsql SET search_path = '' AS $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM accounting.entry WHERE unit_id = NEW.unit_id AND id = NEW.entry_id
        AND created_xact = pg_current_xact_id()) THEN
        RAISE EXCEPTION 'a recorded entry gets no more lines' USING ERRCODE = 'restrict_violation';
    END IF;
    IF EXISTS (SELECT 1 FROM accounting.account WHERE unit_id = NEW.unit_id AND id = NEW.account_id AND locked) THEN
        RAISE EXCEPTION 'only finance posts on this account' USING ERRCODE = 'check_violation';
    END IF;
    RETURN NEW;
END
$$;
CREATE FUNCTION check_entry_balance() RETURNS trigger LANGUAGE plpgsql SET search_path = '' AS $$
BEGIN
    IF (SELECT count(*) < 2 OR sum(amount) <> 0 FROM accounting.entry_line WHERE unit_id = NEW.unit_id AND entry_id = NEW.id) THEN
        RAISE EXCEPTION 'the entry does not balance' USING ERRCODE = 'check_violation';
    END IF;
    RETURN NULL;
END
$$;
CREATE FUNCTION keep_entry() RETURNS trigger LANGUAGE plpgsql SET search_path = '' AS $$
BEGIN
    RAISE EXCEPTION 'an entry never changes; record its mirror' USING ERRCODE = 'restrict_violation';
END
$$;
-- +goose StatementEnd
CREATE TRIGGER entry_day_open BEFORE INSERT ON entry FOR EACH ROW EXECUTE FUNCTION check_entry_day();
CREATE TRIGGER entry_line_rules BEFORE INSERT ON entry_line FOR EACH ROW EXECUTE FUNCTION check_entry_line();
CREATE CONSTRAINT TRIGGER entry_balances AFTER INSERT ON entry DEFERRABLE INITIALLY DEFERRED
    FOR EACH ROW EXECUTE FUNCTION check_entry_balance();
CREATE TRIGGER entry_kept BEFORE UPDATE OR DELETE ON entry FOR EACH ROW EXECUTE FUNCTION keep_entry();
CREATE TRIGGER entry_line_kept BEFORE UPDATE OR DELETE ON entry_line FOR EACH ROW EXECUTE FUNCTION keep_entry();
CREATE TRIGGER entry_not_emptied BEFORE TRUNCATE ON entry FOR EACH STATEMENT EXECUTE FUNCTION keep_entry();
CREATE TRIGGER entry_line_not_emptied BEFORE TRUNCATE ON entry_line FOR EACH STATEMENT EXECUTE FUNCTION keep_entry();

CREATE TABLE budget (
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit() REFERENCES book (unit_id),
    year    integer NOT NULL CHECK (year BETWEEN 2000 AND 9998),
    state   text NOT NULL CHECK (state IN ('draft', 'approved')),
    version integer NOT NULL CHECK (version > 1),
    PRIMARY KEY (unit_id, year)
);

CREATE TABLE budget_line (
    unit_id    uuid NOT NULL DEFAULT tenancy.current_unit(),
    year       integer NOT NULL,
    account_id uuid NOT NULL,
    amount     bigint NOT NULL CHECK (amount BETWEEN 1 AND 1000000000000),
    PRIMARY KEY (unit_id, year, account_id),
    FOREIGN KEY (unit_id, year) REFERENCES budget (unit_id, year),
    FOREIGN KEY (unit_id, account_id) REFERENCES account (unit_id, id)
);

-- +goose StatementBegin
DO $$
DECLARE t text;
BEGIN
    FOREACH t IN ARRAY ARRAY['book', 'account', 'fund', 'entry', 'entry_line', 'budget', 'budget_line'] LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
        EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
        EXECUTE format('CREATE POLICY %I ON %I USING (unit_id = (SELECT tenancy.current_unit())
            OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
            WITH CHECK (unit_id = (SELECT tenancy.current_unit()))', t || '_tenant', t);
    END LOOP;
END
$$;
-- +goose StatementEnd

GRANT USAGE ON SCHEMA accounting TO cendekia_app;
GRANT SELECT, INSERT ON book, account, fund, entry, entry_line, budget, budget_line TO cendekia_app;
GRANT UPDATE (closed_through, reason, version) ON book TO cendekia_app;
GRANT UPDATE (code, name, line, archived, version) ON account TO cendekia_app;
GRANT UPDATE (name, archived, version) ON fund TO cendekia_app;
GRANT UPDATE (state, version) ON budget TO cendekia_app;
GRANT DELETE ON budget_line TO cendekia_app;

-- +goose Down
DROP TABLE budget_line, budget, entry_line, entry, fund, account, book;
DROP FUNCTION check_entry_day(), check_entry_line(), check_entry_balance(), keep_entry();
REVOKE USAGE ON SCHEMA accounting FROM cendekia_app;
