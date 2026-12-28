-- +goose Up
-- The limit of the school for a day. No row and an empty limit mean the same.
CREATE TABLE rules (
    unit_id     uuid PRIMARY KEY DEFAULT tenancy.current_unit(),
    daily_limit bigint CHECK (daily_limit BETWEEN 0 AND 10000000),
    version     integer NOT NULL DEFAULT 1 CHECK (version > 0)
);

-- Who keeps pocket money, and since when. The treasurer needs no row.
CREATE TABLE keeper (
    id       uuid PRIMARY KEY,
    unit_id  uuid NOT NULL DEFAULT tenancy.current_unit(),
    staff_id uuid NOT NULL,
    since    timestamptz NOT NULL,
    since_by uuid NOT NULL,
    until    timestamptz,
    until_by uuid,
    CHECK ((until IS NULL) = (until_by IS NULL))
);
CREATE UNIQUE INDEX keeper_now ON keeper (unit_id, staff_id) WHERE until IS NULL;

-- The limit for one pupil. An empty one was taken away. The audit log keeps the earlier ones.
CREATE TABLE spending_limit (
    unit_id     uuid NOT NULL DEFAULT tenancy.current_unit(),
    student_id  uuid NOT NULL,
    daily_limit bigint CHECK (daily_limit BETWEEN 0 AND 10000000),
    set_by      text NOT NULL CHECK (set_by IN ('guardian', 'school')),
    account_id  uuid NOT NULL,
    set_at      timestamptz NOT NULL,
    PRIMARY KEY (unit_id, student_id)
);

CREATE TABLE stall (
    id       uuid PRIMARY KEY,
    unit_id  uuid NOT NULL DEFAULT tenancy.current_unit(),
    name     text NOT NULL CHECK (length(name) BETWEEN 1 AND 100),
    outside  boolean NOT NULL,
    archived boolean NOT NULL DEFAULT false,
    version  integer NOT NULL DEFAULT 1 CHECK (version > 0),
    UNIQUE (unit_id, id)
);
CREATE UNIQUE INDEX stall_name ON stall (unit_id, lower(name)) WHERE NOT archived;

CREATE TABLE stall_cashier (
    unit_id  uuid NOT NULL DEFAULT tenancy.current_unit(),
    stall_id uuid NOT NULL,
    staff_id uuid NOT NULL,
    PRIMARY KEY (unit_id, stall_id, staff_id),
    FOREIGN KEY (unit_id, stall_id) REFERENCES stall (unit_id, id)
);

-- An item that is taken off the menu stays. A purchase keeps the name and price it was sold at.
CREATE TABLE menu_item (
    id       uuid PRIMARY KEY,
    unit_id  uuid NOT NULL DEFAULT tenancy.current_unit(),
    stall_id uuid NOT NULL,
    name     text NOT NULL CHECK (length(name) BETWEEN 1 AND 60),
    price    bigint NOT NULL CHECK (price BETWEEN 1 AND 10000000),
    learning boolean NOT NULL,
    place    integer NOT NULL CHECK (place >= 0),
    archived boolean NOT NULL DEFAULT false,
    UNIQUE (unit_id, id),
    FOREIGN KEY (unit_id, stall_id) REFERENCES stall (unit_id, id)
);
CREATE INDEX menu_item_stall ON menu_item (unit_id, stall_id) WHERE NOT archived;

-- What a journal was for. counted is the part that uses the limit of day.
CREATE TABLE movement (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    kind           text NOT NULL CHECK (kind IN ('deposit', 'allowance', 'need', 'returned', 'sale', 'refund', 'stall_payment', 'handover', 'from_bank', 'to_bank')),
    student_id     uuid,
    stall_id       uuid,
    from_staff_id  uuid,
    via            text CHECK (via IN ('cash', 'bank')),
    amount         bigint NOT NULL CHECK (amount BETWEEN 1 AND 1000000000),
    counted        bigint NOT NULL CHECK (counted BETWEEN 0 AND amount),
    note           text NOT NULL DEFAULT '' CHECK (length(note) <= 200),
    refund_of      uuid UNIQUE,
    day            date NOT NULL,
    late           boolean NOT NULL DEFAULT false,
    submission_key text NOT NULL CHECK (length(submission_key) BETWEEN 1 AND 64),
    staff_id       uuid NOT NULL,
    recorded_by    uuid NOT NULL,
    recorded_at    timestamptz NOT NULL,
    journal_id     uuid NOT NULL UNIQUE,
    CHECK ((student_id IS NOT NULL) = (kind IN ('deposit', 'allowance', 'need', 'returned', 'sale', 'refund'))),
    CHECK ((stall_id IS NOT NULL) = (kind IN ('sale', 'refund', 'stall_payment'))),
    CHECK ((from_staff_id IS NOT NULL) = (kind = 'handover')),
    CHECK ((via IS NOT NULL) = (kind IN ('deposit', 'allowance', 'need', 'returned', 'stall_payment'))),
    CHECK ((refund_of IS NOT NULL) = (kind = 'refund')),
    CHECK (counted = 0 OR kind IN ('allowance', 'sale', 'refund')),
    CHECK (kind <> 'allowance' OR counted = amount),
    CHECK (NOT late OR kind = 'sale'),
    CHECK (kind NOT IN ('need', 'returned') OR note <> ''),
    UNIQUE (unit_id, id),
    CONSTRAINT movement_once UNIQUE NULLS NOT DISTINCT (unit_id, submission_key, student_id),
    FOREIGN KEY (unit_id, stall_id) REFERENCES stall (unit_id, id),
    FOREIGN KEY (unit_id, refund_of) REFERENCES movement (unit_id, id),
    FOREIGN KEY (unit_id, journal_id) REFERENCES ledger_journal (unit_id, id)
);
CREATE INDEX movement_student ON movement (unit_id, student_id, recorded_at DESC, id DESC) WHERE student_id IS NOT NULL;
CREATE INDEX movement_spent ON movement (unit_id, day, student_id) WHERE counted > 0;
CREATE INDEX movement_stall ON movement (unit_id, stall_id, recorded_at DESC, id DESC) WHERE stall_id IS NOT NULL;

CREATE TABLE sale_line (
    unit_id     uuid NOT NULL DEFAULT tenancy.current_unit(),
    movement_id uuid NOT NULL,
    line        smallint NOT NULL CHECK (line BETWEEN 1 AND 50),
    item_id     uuid,
    name        text NOT NULL CHECK (length(name) <= 60),
    price       bigint NOT NULL CHECK (price BETWEEN 1 AND 10000000),
    quantity    integer NOT NULL CHECK (quantity BETWEEN 1 AND 100),
    learning    boolean NOT NULL,
    PRIMARY KEY (movement_id, line),
    CHECK (item_id IS NOT NULL OR NOT learning),
    CHECK ((item_id IS NULL) = (name = '')),
    FOREIGN KEY (unit_id, movement_id) REFERENCES movement (unit_id, id),
    FOREIGN KEY (unit_id, item_id) REFERENCES menu_item (unit_id, id)
);

-- Somebody asks, somebody else decides. The ledger holds the reversal of an approved one.
CREATE TABLE correction (
    id           uuid PRIMARY KEY,
    unit_id      uuid NOT NULL DEFAULT tenancy.current_unit(),
    movement_id  uuid NOT NULL,
    reason       text NOT NULL CHECK (length(reason) BETWEEN 10 AND 300),
    requested_by uuid NOT NULL,
    requested_at timestamptz NOT NULL,
    state        text NOT NULL DEFAULT 'asked' CHECK (state IN ('asked', 'approved', 'refused')),
    decided_by   uuid,
    decided_at   timestamptz,
    CHECK ((state = 'asked') = (decided_by IS NULL) AND (decided_by IS NULL) = (decided_at IS NULL)),
    CHECK (decided_by IS DISTINCT FROM requested_by OR decided_by IS NULL),
    UNIQUE (unit_id, id),
    FOREIGN KEY (unit_id, movement_id) REFERENCES movement (unit_id, id)
);
CREATE UNIQUE INDEX correction_open ON correction (unit_id, movement_id) WHERE state <> 'refused';

CREATE TRIGGER movement_append_only BEFORE UPDATE OR DELETE ON movement FOR EACH ROW EXECUTE FUNCTION ledger_refuse_change();
CREATE TRIGGER movement_no_truncate BEFORE TRUNCATE ON movement FOR EACH STATEMENT EXECUTE FUNCTION ledger_refuse_change();
CREATE TRIGGER sale_line_append_only BEFORE UPDATE OR DELETE ON sale_line FOR EACH ROW EXECUTE FUNCTION ledger_refuse_change();
CREATE TRIGGER sale_line_no_truncate BEFORE TRUNCATE ON sale_line FOR EACH STATEMENT EXECUTE FUNCTION ledger_refuse_change();

-- Only the unit of the request: a scope that reads several units, such as the board's, gets nothing.
-- +goose StatementBegin
DO $$
DECLARE t text;
BEGIN
    FOREACH t IN ARRAY ARRAY['rules', 'keeper', 'spending_limit', 'stall', 'stall_cashier', 'menu_item', 'movement', 'sale_line', 'correction'] LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
        EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
        EXECUTE format('CREATE POLICY %I ON %I TO cendekia_app USING (unit_id = (SELECT tenancy.current_unit()))
            WITH CHECK (unit_id = (SELECT tenancy.current_unit()))', t || '_tenant', t);
    END LOOP;
END
$$;
-- +goose StatementEnd

GRANT SELECT, INSERT ON rules, keeper, spending_limit, stall, stall_cashier, menu_item, movement, sale_line, correction TO cendekia_app;
GRANT UPDATE (daily_limit, version) ON rules TO cendekia_app;
GRANT UPDATE (until, until_by) ON keeper TO cendekia_app;
GRANT UPDATE (daily_limit, set_by, account_id, set_at) ON spending_limit TO cendekia_app;
GRANT UPDATE (name, outside, archived, version) ON stall TO cendekia_app;
GRANT DELETE ON stall_cashier TO cendekia_app;
GRANT UPDATE (name, price, learning, place, archived) ON menu_item TO cendekia_app;
GRANT UPDATE (state, decided_by, decided_at) ON correction TO cendekia_app;

-- A guardian sets the limit of their own child, in their own name. A pupil's own account does not.
CREATE POLICY spending_limit_family ON spending_limit TO cendekia_family
    USING (unit_id = (SELECT tenancy.family_unit()) AND student_id = (SELECT tenancy.family_child()) AND (SELECT tenancy.family_pupil()) IS NULL)
    WITH CHECK (unit_id = (SELECT tenancy.family_unit()) AND student_id = (SELECT tenancy.family_child())
        AND (SELECT tenancy.family_pupil()) IS NULL AND set_by = 'guardian');
GRANT SELECT ON spending_limit TO cendekia_family;
GRANT INSERT (unit_id, student_id, daily_limit, set_by, account_id, set_at), UPDATE (daily_limit, set_by, account_id, set_at) ON spending_limit TO cendekia_family;

-- The other tables hold more than a family may read, so it gets answers for its own child instead.
CREATE POLICY rules_family ON rules FOR SELECT TO CURRENT_USER USING (unit_id = (SELECT tenancy.family_unit()));
CREATE POLICY spending_limit_child ON spending_limit FOR SELECT TO CURRENT_USER
    USING (unit_id = (SELECT tenancy.family_unit()) AND student_id = (SELECT tenancy.family_child()));
CREATE POLICY stall_family ON stall FOR SELECT TO CURRENT_USER USING (unit_id = (SELECT tenancy.family_unit()));
CREATE POLICY movement_family ON movement FOR SELECT TO CURRENT_USER
    USING (unit_id = (SELECT tenancy.family_unit()) AND student_id = (SELECT tenancy.family_child()));
CREATE POLICY sale_line_family ON sale_line FOR SELECT TO CURRENT_USER USING (unit_id = (SELECT tenancy.family_unit()));
CREATE POLICY correction_family ON correction FOR SELECT TO CURRENT_USER USING (unit_id = (SELECT tenancy.family_unit()));
CREATE POLICY ledger_account_family ON ledger_account FOR SELECT TO CURRENT_USER
    USING (unit_id = (SELECT tenancy.family_unit()) AND kind = 'pocket_money' AND holder_id = (SELECT tenancy.family_child()));

CREATE FUNCTION family_purse(on_day date) RETURNS TABLE (balance bigint, spent bigint, school_limit bigint, own_limit bigint, own_set_by text)
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = canteen, pg_temp
    AS $$
SELECT coalesce((SELECT a.balance FROM canteen.ledger_account a WHERE a.unit_id = (SELECT tenancy.family_unit()) AND a.kind = 'pocket_money'
        AND a.holder_id = (SELECT tenancy.family_child())), 0),
    coalesce((SELECT sum(CASE m.kind WHEN 'refund' THEN -m.counted ELSE m.counted END) FROM canteen.movement m
        WHERE m.unit_id = (SELECT tenancy.family_unit()) AND m.student_id = (SELECT tenancy.family_child()) AND m.day = on_day AND m.counted > 0
            AND NOT EXISTS (SELECT 1 FROM canteen.correction c WHERE c.unit_id = m.unit_id AND c.movement_id = m.id AND c.state = 'approved')), 0)::bigint,
    (SELECT r.daily_limit FROM canteen.rules r WHERE r.unit_id = (SELECT tenancy.family_unit())),
    l.daily_limit, coalesce(l.set_by, '')
FROM (SELECT 1) one LEFT JOIN canteen.spending_limit l ON l.unit_id = (SELECT tenancy.family_unit()) AND l.student_id = (SELECT tenancy.family_child())
WHERE (SELECT tenancy.family_child()) IS NOT NULL AND (SELECT tenancy.family_pupil()) IS NULL
$$;

-- Newest first. A corrected movement stays, marked.
CREATE FUNCTION family_movements(since timestamptz) RETURNS TABLE (id uuid, kind text, stall text, amount bigint, note text, late boolean, day date, recorded_at timestamptz, corrected boolean)
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = canteen, pg_temp
    AS $$
SELECT m.id, m.kind, coalesce(s.name, ''), m.amount, m.note, m.late, m.day, m.recorded_at,
    EXISTS (SELECT 1 FROM canteen.correction c WHERE c.unit_id = m.unit_id AND c.movement_id = m.id AND c.state = 'approved')
FROM canteen.movement m LEFT JOIN canteen.stall s ON (s.unit_id, s.id) = (m.unit_id, m.stall_id)
WHERE m.unit_id = (SELECT tenancy.family_unit()) AND m.student_id = (SELECT tenancy.family_child())
    AND (SELECT tenancy.family_pupil()) IS NULL AND m.recorded_at >= since
ORDER BY m.recorded_at DESC, m.id DESC LIMIT 1000
$$;

CREATE FUNCTION family_lines(since timestamptz) RETURNS TABLE (movement_id uuid, name text, price bigint, quantity integer, learning boolean)
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = canteen, pg_temp
    AS $$
SELECT l.movement_id, l.name, l.price, l.quantity, l.learning
FROM canteen.movement m JOIN canteen.sale_line l ON (l.unit_id, l.movement_id) = (m.unit_id, m.id)
WHERE m.unit_id = (SELECT tenancy.family_unit()) AND m.student_id = (SELECT tenancy.family_child())
    AND (SELECT tenancy.family_pupil()) IS NULL AND m.recorded_at >= since
ORDER BY l.movement_id, l.line
$$;
REVOKE ALL ON FUNCTION family_purse(date), family_movements(timestamptz), family_lines(timestamptz) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION family_purse(date), family_movements(timestamptz), family_lines(timestamptz) TO cendekia_family;

-- +goose Down
DROP FUNCTION family_lines(timestamptz), family_movements(timestamptz), family_purse(date);
DROP POLICY ledger_account_family ON ledger_account;
DROP TABLE correction, sale_line, movement, menu_item, stall_cashier, stall, spending_limit, keeper, rules;
