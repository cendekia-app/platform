-- +goose Up
CREATE TABLE weekly_report (
    id         uuid PRIMARY KEY,
    unit_id    uuid NOT NULL DEFAULT tenancy.current_unit(),
    week_start date NOT NULL CHECK (extract(isodow FROM week_start)=1),
    staff jsonb NOT NULL CHECK (jsonb_typeof(staff)='array'),
    UNIQUE(unit_id,week_start),
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX weekly_report_unit_id_idx ON weekly_report (unit_id);

ALTER TABLE weekly_report ENABLE ROW LEVEL SECURITY;
ALTER TABLE weekly_report FORCE ROW LEVEL SECURITY;
CREATE POLICY weekly_report_tenant ON weekly_report
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT ON weekly_report TO cendekia_app;

-- +goose Down
DROP TABLE weekly_report;
