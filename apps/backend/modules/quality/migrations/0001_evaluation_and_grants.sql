-- +goose Up
-- What a school thinks of itself in a calendar year. The items are code with their source; a row says what was chosen.
CREATE TABLE evaluation (
    unit_id     uuid NOT NULL DEFAULT tenancy.current_unit(),
    year        integer NOT NULL CHECK (year BETWEEN 2000 AND 9998),
    finished_on date,
    version     integer NOT NULL DEFAULT 1 CHECK (version > 0),
    PRIMARY KEY (unit_id, year)
);

CREATE TABLE evaluation_item (
    unit_id  uuid NOT NULL DEFAULT tenancy.current_unit(),
    year     integer NOT NULL,
    number   integer NOT NULL CHECK (number BETWEEN 1 AND 50),
    level    integer NOT NULL CHECK (level BETWEEN 0 AND 4),
    evidence text NOT NULL CHECK (length(evidence) <= 2000),
    version  integer NOT NULL CHECK (version > 1),
    PRIMARY KEY (unit_id, year, number),
    FOREIGN KEY (unit_id, year) REFERENCES evaluation (unit_id, year)
);

CREATE TABLE improvement (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    year           integer NOT NULL,
    item           integer NOT NULL CHECK (item BETWEEN 1 AND 50),
    plan           text NOT NULL CHECK (length(plan) BETWEEN 1 AND 500),
    lead           text NOT NULL CHECK (length(lead) BETWEEN 1 AND 100),
    due_on         date NOT NULL,
    done_on        date,
    done_note      text NOT NULL DEFAULT '' CHECK (length(done_note) <= 500),
    cancelled      boolean NOT NULL DEFAULT false,
    submission_key text NOT NULL,
    version        integer NOT NULL DEFAULT 1 CHECK (version > 0),
    CHECK (done_on IS NOT NULL OR done_note = ''),
    UNIQUE (unit_id, id),
    CONSTRAINT improvement_key UNIQUE (unit_id, submission_key),
    FOREIGN KEY (unit_id, year) REFERENCES evaluation (unit_id, year)
);
CREATE INDEX improvement_year ON improvement (unit_id, year);

-- The plan of an operational grant. A record of its cash book holds the row, so the sums below never change under it.
CREATE TABLE grant_plan (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    year           integer NOT NULL CHECK (year BETWEEN 2000 AND 9998),
    programme      text NOT NULL CHECK (programme IN ('regular', 'performance', 'affirmation', 'regional', 'other')),
    state_school   boolean NOT NULL,
    granted        bigint NOT NULL CHECK (granted BETWEEN 1 AND 1000000000000),
    carried        bigint NOT NULL CHECK (carried BETWEEN 0 AND 1000000000000),
    approved       boolean NOT NULL DEFAULT false,
    met_on         date,
    reason         text NOT NULL DEFAULT '' CHECK (length(reason) <= 500),
    half_sent_on   date,
    year_sent_on   date,
    submission_key text NOT NULL,
    version        integer NOT NULL DEFAULT 1 CHECK (version > 0),
    CHECK (NOT approved OR met_on IS NOT NULL),
    UNIQUE (unit_id, id),
    CONSTRAINT grant_plan_once UNIQUE (unit_id, year, programme),
    CONSTRAINT grant_plan_key UNIQUE (unit_id, submission_key)
);

CREATE TABLE grant_item (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    grant_id       uuid NOT NULL,
    position       integer NOT NULL CHECK (position BETWEEN 0 AND 299),
    component      text NOT NULL CHECK (component ~ '^[a-z_]{1,30}$'),
    name           text NOT NULL CHECK (length(name) BETWEEN 1 AND 200),
    books          boolean NOT NULL,
    quantity       bigint NOT NULL CHECK (quantity BETWEEN 1 AND 100000),
    unit           text NOT NULL CHECK (length(unit) BETWEEN 1 AND 30),
    price          bigint NOT NULL CHECK (price BETWEEN 1 AND 10000000000),
    first_month    integer NOT NULL CHECK (first_month BETWEEN 1 AND 12),
    last_month     integer NOT NULL CHECK (last_month BETWEEN first_month AND 12),
    improvement_id uuid,
    CHECK (quantity * price * (last_month - first_month + 1) <= 1000000000000),
    UNIQUE (unit_id, grant_id, id),
    FOREIGN KEY (unit_id, grant_id) REFERENCES grant_plan (unit_id, id),
    CONSTRAINT grant_item_improvement FOREIGN KEY (unit_id, improvement_id) REFERENCES improvement (unit_id, id)
);

-- Money that came in has no item. A mirror has the negative amount of the record it cancels.
CREATE TABLE grant_record (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    grant_id       uuid NOT NULL,
    item_id        uuid,
    day            date NOT NULL,
    amount         bigint NOT NULL CHECK (amount <> 0 AND abs(amount) <= 1000000000000),
    stage          integer NOT NULL CHECK (stage BETWEEN 0 AND 2),
    party          text NOT NULL CHECK (length(party) <= 150),
    proof          text NOT NULL CHECK (length(proof) <= 100),
    cash           boolean NOT NULL,
    reverses       uuid,
    reason         text NOT NULL DEFAULT '' CHECK (length(reason) <= 500),
    recorded_by    uuid NOT NULL,
    recorded_at    timestamptz NOT NULL DEFAULT now(),
    submission_key text NOT NULL,
    CHECK ((reverses IS NULL) = (amount > 0) AND (reverses IS NULL) = (reason = '')),
    CHECK (item_id IS NULL AND party = '' AND NOT cash OR item_id IS NOT NULL AND stage = 0 AND party <> '' AND proof <> ''),
    UNIQUE (unit_id, id),
    CONSTRAINT grant_record_key UNIQUE (unit_id, recorded_by, submission_key),
    CONSTRAINT grant_record_reverses UNIQUE (unit_id, reverses),
    FOREIGN KEY (unit_id, grant_id) REFERENCES grant_plan (unit_id, id),
    FOREIGN KEY (unit_id, grant_id, item_id) REFERENCES grant_item (unit_id, grant_id, id),
    FOREIGN KEY (unit_id, reverses) REFERENCES grant_record (unit_id, id)
);
CREATE INDEX grant_record_book ON grant_record (unit_id, grant_id, day, id);
CREATE INDEX grant_record_item ON grant_record (unit_id, grant_id, item_id) WHERE item_id IS NOT NULL;

-- The money rules hold whatever the application asks: spending stays inside its item and inside the money, only an approved plan
-- pays, an approved plan keeps its items, and a record never changes.
-- +goose StatementBegin
CREATE FUNCTION check_record() RETURNS trigger LANGUAGE plpgsql SET search_path = '' AS $$
DECLARE plan quality.grant_plan;
BEGIN
    SELECT * INTO plan FROM quality.grant_plan WHERE unit_id = NEW.unit_id AND id = NEW.grant_id FOR UPDATE;
    IF extract(year FROM NEW.day) <> plan.year THEN
        RAISE EXCEPTION 'the record is outside the year of the grant' USING ERRCODE = 'check_violation';
    END IF;
    IF NEW.item_id IS NOT NULL AND NEW.reverses IS NULL AND NOT plan.approved THEN
        RAISE EXCEPTION 'only an approved plan pays' USING ERRCODE = 'check_violation';
    END IF;
    IF NEW.reverses IS NOT NULL AND NOT EXISTS (SELECT 1 FROM quality.grant_record r WHERE r.unit_id = NEW.unit_id AND r.id = NEW.reverses
        AND r.grant_id = NEW.grant_id AND r.item_id IS NOT DISTINCT FROM NEW.item_id AND r.stage = NEW.stage AND r.amount = -NEW.amount AND r.reverses IS NULL) THEN
        RAISE EXCEPTION 'a mirror cancels one whole record' USING ERRCODE = 'check_violation';
    END IF;
    RETURN NEW;
END
$$;
CREATE FUNCTION check_plan_draft() RETURNS trigger LANGUAGE plpgsql SET search_path = '' AS $$
DECLARE item quality.grant_item := coalesce(NEW, OLD);
BEGIN
    IF EXISTS (SELECT 1 FROM quality.grant_plan WHERE unit_id = item.unit_id AND id = item.grant_id AND approved) THEN
        RAISE EXCEPTION 'an approved plan keeps its items' USING ERRCODE = 'restrict_violation';
    END IF;
    RETURN item;
END
$$;
CREATE FUNCTION check_grant_sums() RETURNS trigger LANGUAGE plpgsql SET search_path = '' AS $$
BEGIN
    IF EXISTS (SELECT 1 FROM quality.grant_item i JOIN quality.grant_record r ON (r.unit_id, r.grant_id, r.item_id) = (i.unit_id, i.grant_id, i.id)
        WHERE i.unit_id = tenancy.current_unit() GROUP BY i.id HAVING sum(r.amount) > i.quantity * i.price * (i.last_month - i.first_month + 1)) THEN
        RAISE EXCEPTION 'spending is above the plan of its item' USING ERRCODE = 'check_violation', CONSTRAINT = 'grant_item_spent';
    END IF;
    IF EXISTS (SELECT 1 FROM quality.grant_plan g JOIN quality.grant_record r ON (r.unit_id, r.grant_id) = (g.unit_id, g.id)
        WHERE g.unit_id = tenancy.current_unit() GROUP BY g.id HAVING g.carried + sum(CASE WHEN r.item_id IS NULL THEN r.amount ELSE -r.amount END) < 0) THEN
        RAISE EXCEPTION 'spending is above the money of the grant' USING ERRCODE = 'check_violation', CONSTRAINT = 'grant_money';
    END IF;
    RETURN NULL;
END
$$;
CREATE FUNCTION keep_record() RETURNS trigger LANGUAGE plpgsql SET search_path = '' AS $$
BEGIN
    RAISE EXCEPTION 'a record never changes; record its mirror' USING ERRCODE = 'restrict_violation';
END
$$;
-- +goose StatementEnd
CREATE TRIGGER grant_record_rules BEFORE INSERT ON grant_record FOR EACH ROW EXECUTE FUNCTION check_record();
CREATE TRIGGER grant_record_sums AFTER INSERT ON grant_record FOR EACH STATEMENT EXECUTE FUNCTION check_grant_sums();
CREATE TRIGGER grant_record_kept BEFORE UPDATE OR DELETE ON grant_record FOR EACH ROW EXECUTE FUNCTION keep_record();
CREATE TRIGGER grant_record_not_emptied BEFORE TRUNCATE ON grant_record FOR EACH STATEMENT EXECUTE FUNCTION keep_record();
CREATE TRIGGER grant_item_draft BEFORE INSERT OR UPDATE OR DELETE ON grant_item FOR EACH ROW EXECUTE FUNCTION check_plan_draft();
CREATE TRIGGER grant_item_sums AFTER UPDATE ON grant_item FOR EACH STATEMENT EXECUTE FUNCTION check_grant_sums();
CREATE TRIGGER grant_plan_sums AFTER UPDATE ON grant_plan FOR EACH STATEMENT EXECUTE FUNCTION check_grant_sums();

-- +goose StatementBegin
DO $$
DECLARE t text;
BEGIN
    FOREACH t IN ARRAY ARRAY['evaluation', 'evaluation_item', 'improvement', 'grant_plan', 'grant_item', 'grant_record'] LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
        EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
        EXECUTE format('CREATE POLICY %I ON %I USING (unit_id = (SELECT tenancy.current_unit())
            OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
            WITH CHECK (unit_id = (SELECT tenancy.current_unit()))', t || '_tenant', t);
    END LOOP;
END
$$;
-- +goose StatementEnd

GRANT USAGE ON SCHEMA quality TO cendekia_app;
GRANT SELECT, INSERT ON evaluation, evaluation_item, improvement, grant_plan, grant_item, grant_record TO cendekia_app;
GRANT UPDATE (finished_on, version) ON evaluation TO cendekia_app;
GRANT UPDATE (level, evidence, version) ON evaluation_item TO cendekia_app;
GRANT UPDATE (item, plan, lead, due_on, done_on, done_note, cancelled, version) ON improvement TO cendekia_app;
GRANT UPDATE (state_school, granted, carried, approved, met_on, reason, half_sent_on, year_sent_on, version) ON grant_plan TO cendekia_app;
GRANT UPDATE (position, component, name, books, quantity, unit, price, first_month, last_month, improvement_id) ON grant_item TO cendekia_app;
GRANT DELETE ON grant_item TO cendekia_app;

-- +goose Down
DROP TABLE grant_record, grant_item, grant_plan, improvement, evaluation_item, evaluation;
DROP FUNCTION check_record(), check_plan_draft(), check_grant_sums(), keep_record();
REVOKE USAGE ON SCHEMA quality FROM cendekia_app;
