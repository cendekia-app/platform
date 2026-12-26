-- +goose Up
-- The usual savings. No row and zero mean the same.
CREATE TABLE rules (
    unit_id uuid PRIMARY KEY DEFAULT tenancy.current_unit(),
    entry   bigint NOT NULL CHECK (entry BETWEEN 0 AND 1000000000),
    regular bigint NOT NULL CHECK (regular BETWEEN 0 AND 1000000000),
    version integer NOT NULL DEFAULT 1 CHECK (version > 0)
);

-- Who runs the cooperative and who watches over them, and since when. One person has one task at a time.
CREATE TABLE task (
    id       uuid PRIMARY KEY,
    unit_id  uuid NOT NULL DEFAULT tenancy.current_unit(),
    staff_id uuid NOT NULL,
    role     text NOT NULL CHECK (role IN ('officer', 'supervisor')),
    since    timestamptz NOT NULL,
    since_by uuid NOT NULL,
    until    timestamptz,
    until_by uuid,
    CHECK ((until IS NULL) = (until_by IS NULL))
);
CREATE UNIQUE INDEX task_now ON task (unit_id, staff_id) WHERE until IS NULL;

-- A member who left stays on record, and joins again under a new number.
CREATE TABLE member (
    id                 uuid PRIMARY KEY,
    unit_id            uuid NOT NULL DEFAULT tenancy.current_unit(),
    number             integer NOT NULL CHECK (number > 0),
    staff_id           uuid,
    student_id         uuid,
    guardian_agreed_on date,
    joined_on          date NOT NULL,
    joined_by          uuid NOT NULL,
    left_on            date,
    left_by            uuid,
    CHECK ((staff_id IS NULL) <> (student_id IS NULL)),
    CHECK ((student_id IS NULL) = (guardian_agreed_on IS NULL)),
    CHECK ((left_on IS NULL) = (left_by IS NULL)),
    UNIQUE (unit_id, id),
    UNIQUE (unit_id, number)
);
CREATE UNIQUE INDEX member_staff ON member (unit_id, staff_id) WHERE left_on IS NULL;
CREATE UNIQUE INDEX member_student ON member (unit_id, student_id) WHERE left_on IS NULL;

CREATE TABLE product (
    id       uuid PRIMARY KEY,
    unit_id  uuid NOT NULL DEFAULT tenancy.current_unit(),
    name     text NOT NULL CHECK (length(name) BETWEEN 1 AND 80),
    kind     text NOT NULL CHECK (kind IN ('general', 'uniform', 'textbook')),
    about    text NOT NULL DEFAULT '' CHECK (length(about) <= 500),
    archived boolean NOT NULL DEFAULT false,
    version  integer NOT NULL DEFAULT 1 CHECK (version > 0),
    UNIQUE (unit_id, id)
);
CREATE UNIQUE INDEX product_name ON product (unit_id, lower(name)) WHERE NOT archived;

-- A size of a product, or the product itself when it has one size only. One that is taken away stays, because records name it.
CREATE TABLE variant (
    id         uuid PRIMARY KEY,
    unit_id    uuid NOT NULL DEFAULT tenancy.current_unit(),
    product_id uuid NOT NULL,
    label      text NOT NULL CHECK (length(label) <= 30),
    price      bigint NOT NULL CHECK (price BETWEEN 1 AND 100000000),
    place      integer NOT NULL CHECK (place >= 0),
    archived   boolean NOT NULL DEFAULT false,
    UNIQUE (unit_id, id),
    FOREIGN KEY (unit_id, product_id) REFERENCES product (unit_id, id)
);
CREATE INDEX variant_product ON variant (unit_id, product_id);

-- What a guardian wants for their child, at the prices of that moment.
CREATE TABLE customer_order (
    id         uuid PRIMARY KEY,
    unit_id    uuid NOT NULL DEFAULT tenancy.current_unit(),
    student_id uuid NOT NULL,
    state      text NOT NULL DEFAULT 'placed' CHECK (state IN ('placed', 'ready', 'collected', 'cancelled')),
    reason     text NOT NULL DEFAULT '' CHECK (length(reason) <= 200),
    ordered_by uuid NOT NULL,
    ordered_at timestamptz NOT NULL,
    changed_at timestamptz NOT NULL,
    UNIQUE (unit_id, id)
);
CREATE INDEX customer_order_student ON customer_order (unit_id, student_id, ordered_at DESC);
CREATE INDEX customer_order_open ON customer_order (unit_id, ordered_at) WHERE state IN ('placed', 'ready');

CREATE TABLE order_line (
    unit_id    uuid NOT NULL DEFAULT tenancy.current_unit(),
    order_id   uuid NOT NULL,
    line       smallint NOT NULL CHECK (line BETWEEN 1 AND 20),
    variant_id uuid NOT NULL,
    name       text NOT NULL CHECK (length(name) BETWEEN 1 AND 120),
    price      bigint NOT NULL CHECK (price BETWEEN 1 AND 100000000),
    quantity   integer NOT NULL CHECK (quantity BETWEEN 1 AND 20),
    PRIMARY KEY (order_id, line),
    UNIQUE (order_id, variant_id),
    FOREIGN KEY (unit_id, order_id) REFERENCES customer_order (unit_id, id),
    FOREIGN KEY (unit_id, variant_id) REFERENCES variant (unit_id, id)
);

-- A part of the profit that was kept for a purpose, such as reserves.
CREATE TABLE fund (
    id      uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    name    text NOT NULL CHECK (length(name) BETWEEN 1 AND 60),
    UNIQUE (unit_id, id)
);
CREATE UNIQUE INDEX fund_name ON fund (unit_id, lower(name));

-- What a journal was for. Goods that cost nothing move without one.
CREATE TABLE movement (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    kind           text NOT NULL CHECK (kind IN ('entry', 'regular', 'voluntary', 'withdrawal', 'leaving', 'goods', 'count', 'sale', 'return',
        'expense', 'income', 'fund_use', 'profit', 'handover', 'from_bank', 'to_bank')),
    member_id      uuid,
    student_id     uuid,
    from_staff_id  uuid,
    fund_id        uuid,
    order_id       uuid,
    return_of      uuid,
    via            text CHECK (via IN ('cash', 'bank')),
    amount         bigint NOT NULL CHECK (amount BETWEEN 0 AND 1000000000000),
    note           text NOT NULL DEFAULT '' CHECK (length(note) <= 200),
    day            date NOT NULL,
    submission_key text NOT NULL CHECK (length(submission_key) BETWEEN 1 AND 64),
    place          smallint NOT NULL CHECK (place BETWEEN 1 AND 500),
    staff_id       uuid NOT NULL,
    recorded_by    uuid NOT NULL,
    recorded_at    timestamptz NOT NULL,
    journal_id     uuid UNIQUE,
    CHECK (member_id IS NOT NULL OR kind NOT IN ('entry', 'regular', 'voluntary', 'withdrawal', 'leaving')),
    CHECK (member_id IS NULL OR kind IN ('entry', 'regular', 'voluntary', 'withdrawal', 'leaving', 'sale', 'return')),
    CHECK (student_id IS NULL OR kind IN ('sale', 'return')),
    CHECK ((from_staff_id IS NOT NULL) = (kind = 'handover')),
    CHECK ((fund_id IS NOT NULL) = (kind = 'fund_use')),
    CHECK (order_id IS NULL OR kind = 'sale'),
    CHECK ((return_of IS NOT NULL) = (kind = 'return')),
    CHECK ((via IS NOT NULL) = (kind IN ('entry', 'regular', 'voluntary', 'withdrawal', 'leaving', 'goods', 'sale', 'return', 'expense', 'income', 'fund_use'))),
    CHECK (amount > 0 OR kind IN ('count', 'leaving')),
    CHECK (note <> '' OR kind NOT IN ('count', 'expense', 'income', 'fund_use')),
    CHECK (journal_id IS NOT NULL OR kind IN ('count', 'leaving')),
    UNIQUE (unit_id, id),
    CONSTRAINT movement_once UNIQUE (unit_id, submission_key, place),
    FOREIGN KEY (unit_id, member_id) REFERENCES member (unit_id, id),
    FOREIGN KEY (unit_id, fund_id) REFERENCES fund (unit_id, id),
    FOREIGN KEY (unit_id, order_id) REFERENCES customer_order (unit_id, id),
    FOREIGN KEY (unit_id, return_of) REFERENCES movement (unit_id, id),
    FOREIGN KEY (unit_id, journal_id) REFERENCES ledger_journal (unit_id, id)
);
CREATE INDEX movement_time ON movement (unit_id, recorded_at DESC, id DESC);
CREATE INDEX movement_member ON movement (unit_id, member_id, recorded_at DESC) WHERE member_id IS NOT NULL;
CREATE INDEX movement_student ON movement (unit_id, student_id, recorded_at DESC) WHERE student_id IS NOT NULL;
CREATE INDEX movement_return ON movement (unit_id, return_of) WHERE return_of IS NOT NULL;
CREATE UNIQUE INDEX movement_order ON movement (unit_id, order_id) WHERE order_id IS NOT NULL;

-- Goods that moved: a plus onto the shelf, a minus off it. The shelf is the sum, so it cannot disagree with its records.
CREATE TABLE movement_line (
    unit_id     uuid NOT NULL DEFAULT tenancy.current_unit(),
    movement_id uuid NOT NULL,
    line        smallint NOT NULL CHECK (line BETWEEN 1 AND 100),
    variant_id  uuid NOT NULL,
    name        text NOT NULL CHECK (length(name) BETWEEN 1 AND 120),
    price       bigint NOT NULL CHECK (price BETWEEN 0 AND 100000000),
    quantity    integer NOT NULL CHECK (quantity <> 0 AND quantity BETWEEN -100000 AND 100000),
    cost        bigint NOT NULL CHECK (cost BETWEEN -1000000000000 AND 1000000000000 AND (cost = 0 OR (cost > 0) = (quantity > 0))),
    PRIMARY KEY (movement_id, line),
    UNIQUE (movement_id, variant_id),
    FOREIGN KEY (unit_id, movement_id) REFERENCES movement (unit_id, id),
    FOREIGN KEY (unit_id, variant_id) REFERENCES variant (unit_id, id)
);
CREATE INDEX movement_line_variant ON movement_line (unit_id, variant_id);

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

-- The division of a year. It can be prepared again until somebody else approves it.
CREATE TABLE profit (
    unit_id     uuid NOT NULL DEFAULT tenancy.current_unit(),
    year        integer NOT NULL CHECK (year BETWEEN 2020 AND 2200),
    amount      bigint NOT NULL CHECK (amount BETWEEN 1 AND 1000000000000),
    prepared_by uuid NOT NULL,
    prepared_at timestamptz NOT NULL,
    meeting_on  date,
    approved_by uuid,
    approved_at timestamptz,
    movement_id uuid,
    PRIMARY KEY (unit_id, year),
    CHECK ((approved_by IS NULL) = (approved_at IS NULL) AND (approved_by IS NULL) = (meeting_on IS NULL) AND (approved_by IS NULL) = (movement_id IS NULL)),
    CHECK (approved_by IS DISTINCT FROM prepared_by OR approved_by IS NULL),
    FOREIGN KEY (unit_id, movement_id) REFERENCES movement (unit_id, id)
);

-- permille of the profit, for members by savings, for members by purchases, or for a fund with that name.
CREATE TABLE profit_part (
    unit_id  uuid NOT NULL DEFAULT tenancy.current_unit(),
    year     integer NOT NULL,
    place    smallint NOT NULL CHECK (place BETWEEN 1 AND 12),
    kind     text NOT NULL CHECK (kind IN ('savings', 'purchases', 'fund')),
    name     text NOT NULL CHECK (length(name) BETWEEN 1 AND 60),
    permille integer NOT NULL CHECK (permille BETWEEN 1 AND 1000),
    amount   bigint NOT NULL CHECK (amount >= 0),
    PRIMARY KEY (unit_id, year, place),
    FOREIGN KEY (unit_id, year) REFERENCES profit (unit_id, year)
);

CREATE TABLE profit_share (
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    year           integer NOT NULL,
    member_id      uuid NOT NULL,
    from_savings   bigint NOT NULL CHECK (from_savings >= 0),
    from_purchases bigint NOT NULL CHECK (from_purchases >= 0),
    PRIMARY KEY (unit_id, year, member_id),
    FOREIGN KEY (unit_id, year) REFERENCES profit (unit_id, year),
    FOREIGN KEY (unit_id, member_id) REFERENCES member (unit_id, id)
);

CREATE TRIGGER movement_append_only BEFORE UPDATE OR DELETE ON movement FOR EACH ROW EXECUTE FUNCTION ledger_refuse_change();
CREATE TRIGGER movement_no_truncate BEFORE TRUNCATE ON movement FOR EACH STATEMENT EXECUTE FUNCTION ledger_refuse_change();
CREATE TRIGGER movement_line_append_only BEFORE UPDATE OR DELETE ON movement_line FOR EACH ROW EXECUTE FUNCTION ledger_refuse_change();
CREATE TRIGGER movement_line_no_truncate BEFORE TRUNCATE ON movement_line FOR EACH STATEMENT EXECUTE FUNCTION ledger_refuse_change();

-- What the meeting decided is final.
-- +goose StatementBegin
CREATE FUNCTION keep_approved_profit() RETURNS trigger LANGUAGE plpgsql SET search_path = coop, pg_temp AS $$
BEGIN
    IF EXISTS (SELECT 1 FROM coop.profit p WHERE (p.unit_id, p.year) = (coalesce(OLD.unit_id, NEW.unit_id), coalesce(OLD.year, NEW.year)) AND p.approved_at IS NOT NULL) THEN
        RAISE EXCEPTION 'an approved division of profit cannot change' USING ERRCODE = 'insufficient_privilege';
    END IF;
    RETURN CASE TG_OP WHEN 'DELETE' THEN OLD ELSE NEW END;
END
$$;
-- +goose StatementEnd
CREATE TRIGGER profit_final BEFORE UPDATE OR DELETE ON profit FOR EACH ROW EXECUTE FUNCTION keep_approved_profit();
CREATE TRIGGER profit_part_final BEFORE INSERT OR UPDATE OR DELETE ON profit_part FOR EACH ROW EXECUTE FUNCTION keep_approved_profit();
CREATE TRIGGER profit_share_final BEFORE INSERT OR UPDATE OR DELETE ON profit_share FOR EACH ROW EXECUTE FUNCTION keep_approved_profit();

-- Only the unit of the request: a scope that reads several units, such as the board's, gets nothing.
-- +goose StatementBegin
DO $$
DECLARE t text;
BEGIN
    FOREACH t IN ARRAY ARRAY['rules', 'task', 'member', 'product', 'variant', 'customer_order', 'order_line', 'fund', 'movement', 'movement_line', 'correction',
        'profit', 'profit_part', 'profit_share'] LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
        EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
        EXECUTE format('CREATE POLICY %I ON %I TO cendekia_app USING (unit_id = (SELECT tenancy.current_unit()))
            WITH CHECK (unit_id = (SELECT tenancy.current_unit()))', t || '_tenant', t);
        EXECUTE format('GRANT SELECT, INSERT ON %I TO cendekia_app', t);
    END LOOP;
    -- The functions for families read as the owner, and see the unit of the family only.
    FOREACH t IN ARRAY ARRAY['product', 'variant', 'movement_line', 'correction', 'ledger_account'] LOOP
        EXECUTE format('CREATE POLICY %I ON %I FOR SELECT TO CURRENT_USER USING (unit_id = (SELECT tenancy.family_unit()))', t || '_family', t);
    END LOOP;
    FOREACH t IN ARRAY ARRAY['member', 'movement', 'customer_order'] LOOP
        EXECUTE format('CREATE POLICY %I ON %I FOR SELECT TO CURRENT_USER USING (unit_id = (SELECT tenancy.family_unit()))', t || '_family', t);
    END LOOP;
END
$$;
-- +goose StatementEnd

GRANT UPDATE (entry, regular, version) ON rules TO cendekia_app;
GRANT UPDATE (until, until_by) ON task TO cendekia_app;
GRANT UPDATE (left_on, left_by) ON member TO cendekia_app;
GRANT UPDATE (name, kind, about, archived, version) ON product TO cendekia_app;
GRANT UPDATE (label, price, place, archived) ON variant TO cendekia_app;
GRANT UPDATE (state, reason, changed_at) ON customer_order TO cendekia_app;
GRANT UPDATE (state, decided_by, decided_at) ON correction TO cendekia_app;
GRANT UPDATE (amount, prepared_by, prepared_at, meeting_on, approved_by, approved_at, movement_id) ON profit TO cendekia_app;
GRANT DELETE ON profit_part, profit_share TO cendekia_app;

-- A guardian orders for their own child and cancels it. A pupil's own account does not.
CREATE POLICY order_line_family ON order_line FOR SELECT TO CURRENT_USER USING (unit_id = (SELECT tenancy.family_unit()));
CREATE POLICY order_line_family_add ON order_line FOR INSERT TO CURRENT_USER WITH CHECK (unit_id = (SELECT tenancy.family_unit()));
CREATE POLICY customer_order_family_add ON customer_order FOR INSERT TO CURRENT_USER
    WITH CHECK (unit_id = (SELECT tenancy.family_unit()) AND student_id = (SELECT tenancy.family_child()));
CREATE POLICY customer_order_family_change ON customer_order FOR UPDATE TO CURRENT_USER
    USING (unit_id = (SELECT tenancy.family_unit()) AND student_id = (SELECT tenancy.family_child()));
CREATE POLICY profit_share_family ON profit_share FOR SELECT TO CURRENT_USER USING (unit_id = (SELECT tenancy.family_unit()));
CREATE POLICY profit_family ON profit FOR SELECT TO CURRENT_USER USING (unit_id = (SELECT tenancy.family_unit()));

-- The child's membership with what is saved. No row for a child who is no member.
CREATE FUNCTION family_member() RETURNS TABLE (number integer, joined_on date, entry bigint, regular bigint, voluntary bigint)
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = coop, pg_temp
    AS $$
SELECT m.number, m.joined_on, coalesce(sum(a.balance) FILTER (WHERE a.kind = 'coop_entry'), 0)::bigint,
    coalesce(sum(a.balance) FILTER (WHERE a.kind = 'coop_regular'), 0)::bigint, coalesce(sum(a.balance) FILTER (WHERE a.kind = 'coop_voluntary'), 0)::bigint
FROM coop.member m LEFT JOIN coop.ledger_account a ON a.unit_id = m.unit_id AND a.holder_id = m.id AND a.holder_kind = 'member'
WHERE m.unit_id = (SELECT tenancy.family_unit()) AND m.student_id = (SELECT tenancy.family_child()) AND (SELECT tenancy.family_pupil()) IS NULL AND m.left_on IS NULL
GROUP BY m.id
$$;

-- Savings, purchases and shares of the child, newest first. A corrected record stays, marked.
CREATE FUNCTION family_movements(since timestamptz) RETURNS TABLE (id uuid, kind text, amount bigint, note text, recorded_at timestamptz, corrected boolean)
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = coop, pg_temp
    AS $$
SELECT m.id, m.kind, m.amount, CASE WHEN m.kind IN ('entry', 'regular', 'voluntary', 'withdrawal', 'leaving') THEN m.note ELSE '' END, m.recorded_at,
    EXISTS (SELECT 1 FROM coop.correction c WHERE c.unit_id = m.unit_id AND c.movement_id = m.id AND c.state = 'approved')
FROM coop.movement m
WHERE m.unit_id = (SELECT tenancy.family_unit()) AND (SELECT tenancy.family_pupil()) IS NULL AND m.recorded_at >= since
    AND (m.student_id = (SELECT tenancy.family_child()) OR m.member_id IN (SELECT x.id FROM coop.member x WHERE x.unit_id = (SELECT tenancy.family_unit())
        AND x.student_id = (SELECT tenancy.family_child())))
UNION ALL
SELECT s.member_id, 'profit', s.from_savings + s.from_purchases, p.year::text, p.approved_at, false
FROM coop.profit_share s JOIN coop.profit p ON (p.unit_id, p.year) = (s.unit_id, s.year) JOIN coop.member x ON (x.unit_id, x.id) = (s.unit_id, s.member_id)
WHERE s.unit_id = (SELECT tenancy.family_unit()) AND x.student_id = (SELECT tenancy.family_child()) AND (SELECT tenancy.family_pupil()) IS NULL
    AND p.approved_at >= since AND s.from_savings + s.from_purchases > 0
ORDER BY 5 DESC, 1 DESC LIMIT 500
$$;

CREATE FUNCTION family_lines(since timestamptz) RETURNS TABLE (movement_id uuid, name text, price bigint, quantity integer)
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = coop, pg_temp
    AS $$
SELECT l.movement_id, l.name, l.price, abs(l.quantity)
FROM coop.family_movements(since) m JOIN coop.movement_line l ON l.unit_id = (SELECT tenancy.family_unit()) AND l.movement_id = m.id
WHERE m.kind IN ('sale', 'return') ORDER BY l.movement_id, l.line
$$;

-- What a guardian can order. schoolwear says whether uniforms and textbooks are open; it never tells how many are left.
CREATE FUNCTION family_products(schoolwear boolean) RETURNS TABLE (product_id uuid, name text, kind text, about text, variant_id uuid, label text, price bigint, in_stock boolean)
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = coop, pg_temp
    AS $$
SELECT p.id, p.name, p.kind, p.about, v.id, v.label, v.price,
    coalesce((SELECT sum(l.quantity) FROM coop.movement_line l WHERE l.unit_id = v.unit_id AND l.variant_id = v.id
        AND NOT EXISTS (SELECT 1 FROM coop.correction c WHERE c.unit_id = l.unit_id AND c.movement_id = l.movement_id AND c.state = 'approved')), 0) > 0
FROM coop.product p JOIN coop.variant v ON (v.unit_id, v.product_id) = (p.unit_id, p.id)
WHERE p.unit_id = (SELECT tenancy.family_unit()) AND NOT p.archived AND NOT v.archived AND (schoolwear OR p.kind = 'general')
    AND (SELECT tenancy.family_child()) IS NOT NULL AND (SELECT tenancy.family_pupil()) IS NULL
ORDER BY lower(p.name), p.id, v.place, v.id
$$;

CREATE FUNCTION family_orders() RETURNS TABLE (id uuid, state text, reason text, ordered_at timestamptz, line smallint, name text, price bigint, quantity integer)
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = coop, pg_temp
    AS $$
SELECT o.id, o.state, o.reason, o.ordered_at, l.line, l.name, l.price, l.quantity
FROM (SELECT * FROM coop.customer_order x WHERE x.unit_id = (SELECT tenancy.family_unit()) AND x.student_id = (SELECT tenancy.family_child())
        AND (SELECT tenancy.family_pupil()) IS NULL ORDER BY x.ordered_at DESC, x.id DESC LIMIT 50) o
    JOIN coop.order_line l ON (l.unit_id, l.order_id) = (o.unit_id, o.id)
ORDER BY o.ordered_at DESC, o.id DESC, l.line
$$;

-- Prices come from the shelf, never from the request. Answers how many lines were ordered, or -1 with five orders open.
-- +goose StatementBegin
CREATE FUNCTION family_order(order_id uuid, variants uuid[], quantities integer[], schoolwear boolean, account uuid, at timestamptz) RETURNS integer
    LANGUAGE plpgsql SECURITY DEFINER SET search_path = coop, pg_temp
    AS $$
DECLARE n integer;
BEGIN
    IF tenancy.family_child() IS NULL OR tenancy.family_pupil() IS NOT NULL THEN
        RETURN 0;
    END IF;
    PERFORM pg_advisory_xact_lock(hashtextextended('coop.order:' || tenancy.family_child()::text, 0));
    IF (SELECT count(*) FROM coop.customer_order o WHERE o.unit_id = tenancy.family_unit() AND o.student_id = tenancy.family_child() AND o.state IN ('placed', 'ready')) >= 5 THEN
        RETURN -1;
    END IF;
    INSERT INTO coop.customer_order (id, unit_id, student_id, ordered_by, ordered_at, changed_at) VALUES (order_id, tenancy.family_unit(), tenancy.family_child(), account, at, at);
    INSERT INTO coop.order_line (unit_id, order_id, line, variant_id, name, price, quantity)
        SELECT tenancy.family_unit(), family_order.order_id, w.place, v.id, rtrim(p.name || ' ' || v.label), v.price, w.quantity
        FROM unnest(variants, quantities) WITH ORDINALITY AS w (variant, quantity, place) JOIN coop.variant v ON v.id = w.variant JOIN coop.product p ON p.id = v.product_id
        WHERE NOT v.archived AND NOT p.archived AND (schoolwear OR p.kind = 'general');
    GET DIAGNOSTICS n = ROW_COUNT;
    RETURN n;
END
$$;
-- +goose StatementEnd

CREATE FUNCTION family_cancel_order(wanted uuid, at timestamptz) RETURNS TABLE (id uuid)
    LANGUAGE sql SECURITY DEFINER SET search_path = coop, pg_temp
    AS $$
UPDATE coop.customer_order o SET state = 'cancelled', changed_at = at
WHERE o.unit_id = (SELECT tenancy.family_unit()) AND o.student_id = (SELECT tenancy.family_child()) AND (SELECT tenancy.family_pupil()) IS NULL
    AND o.id = wanted AND o.state = 'placed' RETURNING o.id
$$;
REVOKE ALL ON FUNCTION family_member(), family_movements(timestamptz), family_lines(timestamptz), family_products(boolean), family_orders(),
    family_order(uuid, uuid[], integer[], boolean, uuid, timestamptz), family_cancel_order(uuid, timestamptz) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION family_member(), family_movements(timestamptz), family_lines(timestamptz), family_products(boolean), family_orders(),
    family_order(uuid, uuid[], integer[], boolean, uuid, timestamptz), family_cancel_order(uuid, timestamptz) TO cendekia_family;

-- +goose Down
DROP FUNCTION family_cancel_order(uuid, timestamptz), family_order(uuid, uuid[], integer[], boolean, uuid, timestamptz), family_orders(), family_products(boolean),
    family_lines(timestamptz), family_movements(timestamptz), family_member();
DROP POLICY ledger_account_family ON ledger_account;
DROP TABLE profit_share, profit_part, profit;
DROP FUNCTION keep_approved_profit();
DROP TABLE correction, movement_line, movement, fund, order_line, customer_order, variant, product, member, task, rules;
