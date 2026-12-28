-- +goose Up
GRANT USAGE ON SCHEMA search TO cendekia_app;

CREATE TABLE inbox (
    event_id uuid NOT NULL,
    handler text NOT NULL,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    processed_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (event_id,handler)
);
CREATE TABLE automation_rule (
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    kind text NOT NULL CHECK (kind IN ('alpa','late')),
    days integer NOT NULL CHECK (days BETWEEN 1 AND 7),
    enabled boolean NOT NULL,
    version integer NOT NULL CHECK (version>0),
    changed_at timestamptz NOT NULL,
    changed_by uuid NOT NULL,
    PRIMARY KEY (unit_id,kind)
);
CREATE TABLE follow_up (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    student_id uuid NOT NULL,
    class_id uuid NOT NULL,
    kind text NOT NULL CHECK (kind IN ('alpa','late')),
    week_of date NOT NULL CHECK (extract(isodow FROM week_of)=1),
    created_on date NOT NULL CHECK (created_on BETWEEN week_of AND week_of+6),
    days integer NOT NULL CHECK (days BETWEEN 1 AND 7),
    observed integer NOT NULL CHECK (observed BETWEEN days AND 7),
    done_by uuid,
    done_at timestamptz,
    CHECK ((done_at IS NULL)=(done_by IS NULL)),
    UNIQUE (unit_id,student_id,week_of,kind)
);
CREATE INDEX follow_up_open_idx ON follow_up(unit_id,class_id,created_on) WHERE done_at IS NULL;
CREATE INDEX follow_up_log_idx ON follow_up(unit_id,created_on);

ALTER TABLE inbox ENABLE ROW LEVEL SECURITY;
ALTER TABLE inbox FORCE ROW LEVEL SECURITY;
CREATE POLICY inbox_tenant ON inbox
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT ON inbox TO cendekia_app;

ALTER TABLE automation_rule ENABLE ROW LEVEL SECURITY;
ALTER TABLE automation_rule FORCE ROW LEVEL SECURITY;
CREATE POLICY automation_rule_tenant ON automation_rule
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT, UPDATE (days,enabled,version,changed_at,changed_by) ON automation_rule TO cendekia_app;

ALTER TABLE follow_up ENABLE ROW LEVEL SECURITY;
ALTER TABLE follow_up FORCE ROW LEVEL SECURITY;
CREATE POLICY follow_up_tenant ON follow_up
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT, UPDATE (done_by,done_at) ON follow_up TO cendekia_app;

-- +goose Down
DROP TABLE follow_up, automation_rule, inbox;
REVOKE USAGE ON SCHEMA search FROM cendekia_app;
