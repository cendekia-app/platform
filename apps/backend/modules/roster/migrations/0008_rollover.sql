-- +goose Up
CREATE TABLE rollover_plan (
    id              uuid PRIMARY KEY,
    unit_id         uuid NOT NULL DEFAULT tenancy.current_unit(),
    source_year_id  uuid NOT NULL,
    target_year_id  uuid NOT NULL CHECK (target_year_id <> source_year_id),
    status          text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'submitted', 'locked')),
    editor          text NOT NULL CHECK (length(editor) BETWEEN 1 AND 200),
    submitter       text CHECK (length(submitter) BETWEEN 1 AND 200),
    digest          bytea CHECK (octet_length(digest) = 32),
    approval_ref    text CHECK (length(approval_ref) BETWEEN 1 AND 100),
    first_submitted_at timestamptz,
    locked_at       timestamptz,
    version         integer NOT NULL DEFAULT 1 CHECK (version > 0),
    created_at      timestamptz NOT NULL DEFAULT now(),
    UNIQUE (unit_id, id),
    UNIQUE (unit_id, source_year_id),
    FOREIGN KEY (unit_id, source_year_id) REFERENCES school_year (unit_id, id),
    FOREIGN KEY (unit_id, target_year_id) REFERENCES school_year (unit_id, id),
    CHECK (status = 'draft' OR (submitter IS NOT NULL AND digest IS NOT NULL AND first_submitted_at IS NOT NULL)),
    CHECK ((status = 'locked') = (locked_at IS NOT NULL AND approval_ref IS NOT NULL))
);

CREATE TABLE rollover_decision (
    unit_id         uuid NOT NULL DEFAULT tenancy.current_unit(),
    plan_id         uuid NOT NULL,
    student_id      uuid NOT NULL,
    source_class_id uuid,
    outcome         text NOT NULL CHECK (outcome IN ('promote', 'repeat', 'graduate')),
    target_class_id uuid,
    reason          text CHECK (reason IN ('school_decision', 'continued_learning', 'attendance')),
    decision_ref    text CHECK (length(decision_ref) BETWEEN 1 AND 100),
    graduates_on    date,
    excluded_at_lock boolean NOT NULL DEFAULT false,
    updated_at      timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (unit_id, plan_id, student_id),
    FOREIGN KEY (unit_id, plan_id) REFERENCES rollover_plan (unit_id, id),
    FOREIGN KEY (unit_id, source_class_id) REFERENCES class_group (unit_id, id),
    FOREIGN KEY (unit_id, target_class_id) REFERENCES class_group (unit_id, id),
    CHECK ((outcome = 'graduate') = (target_class_id IS NULL)),
    CHECK ((outcome = 'graduate') = (graduates_on IS NOT NULL)),
    CHECK ((outcome = 'repeat') = (reason IS NOT NULL)),
    CHECK ((outcome = 'promote') = (decision_ref IS NULL))
);

ALTER TABLE rollover_plan ENABLE ROW LEVEL SECURITY;
ALTER TABLE rollover_plan FORCE ROW LEVEL SECURITY;
CREATE POLICY rollover_plan_tenant ON rollover_plan
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
ALTER TABLE rollover_decision ENABLE ROW LEVEL SECURITY;
ALTER TABLE rollover_decision FORCE ROW LEVEL SECURITY;
CREATE POLICY rollover_decision_tenant ON rollover_decision
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));

-- +goose StatementBegin
CREATE FUNCTION refuse_locked_rollover() RETURNS trigger LANGUAGE plpgsql SET search_path = roster, pg_temp AS $$
BEGIN
    IF TG_TABLE_NAME = 'rollover_plan' THEN
        IF OLD.status = 'locked' THEN
            RAISE EXCEPTION 'a locked rollover cannot change' USING ERRCODE = '23514';
        END IF;
    ELSIF EXISTS (SELECT FROM rollover_plan p WHERE (p.unit_id, p.id) = (NEW.unit_id, NEW.plan_id) AND p.status = 'locked') THEN
        RAISE EXCEPTION 'a locked rollover cannot change' USING ERRCODE = '23514';
    END IF;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER rollover_plan_locked BEFORE UPDATE ON rollover_plan FOR EACH ROW EXECUTE FUNCTION refuse_locked_rollover();
CREATE TRIGGER rollover_decision_locked BEFORE INSERT OR UPDATE ON rollover_decision FOR EACH ROW EXECUTE FUNCTION refuse_locked_rollover();

GRANT SELECT, INSERT, UPDATE ON rollover_plan, rollover_decision TO cendekia_app;

-- +goose Down
DROP TABLE rollover_decision;
DROP TABLE rollover_plan;
DROP FUNCTION refuse_locked_rollover();
