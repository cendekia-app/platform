-- +goose Up
CREATE TABLE pilot_usage_week (
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    week_start date NOT NULL CHECK (extract(isodow FROM week_start) = 1),
    open_days integer NOT NULL CHECK (open_days BETWEEN 0 AND 7),
    treasurers_total integer NOT NULL CHECK (treasurers_total >= 0),
    treasurers_active integer NOT NULL CHECK (treasurers_active BETWEEN 0 AND treasurers_total),
    homeroom_total integer NOT NULL CHECK (homeroom_total >= 0),
    homeroom_active integer NOT NULL CHECK (homeroom_active BETWEEN 0 AND homeroom_total),
    deposits_count integer NOT NULL CHECK (deposits_count >= 0),
    deposits_total bigint NOT NULL CHECK (deposits_total >= 0),
    daily_closes integer NOT NULL CHECK (daily_closes BETWEEN 0 AND open_days),
    unexplained_differences integer NOT NULL CHECK (unexplained_differences >= 0),
    computed_at timestamptz NOT NULL,
    PRIMARY KEY (unit_id, week_start)
);

ALTER TABLE pilot_usage_week ENABLE ROW LEVEL SECURITY;
ALTER TABLE pilot_usage_week FORCE ROW LEVEL SECURITY;
CREATE POLICY pilot_usage_week_tenant ON pilot_usage_week TO cendekia_app
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT, UPDATE ON pilot_usage_week TO cendekia_app;
CREATE POLICY pilot_usage_week_console ON pilot_usage_week FOR SELECT TO cendekia_console
    USING ((SELECT tenancy.console_scope()));
GRANT SELECT ON pilot_usage_week TO cendekia_console;

-- +goose Down
DROP TABLE pilot_usage_week;
