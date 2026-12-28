-- +goose Up
CREATE TABLE serving (
    id         uuid PRIMARY KEY,
    unit_id    uuid NOT NULL DEFAULT tenancy.current_unit(),
    service_day date NOT NULL,
    slot text NOT NULL,
    source text NOT NULL,
    active boolean NOT NULL,
    snapshot jsonb NOT NULL,
    UNIQUE (unit_id,id)
);
CREATE UNIQUE INDEX active_serving ON serving (unit_id,service_day,slot,source) WHERE active;
CREATE INDEX serving_week ON serving (unit_id,service_day,id);

ALTER TABLE serving ENABLE ROW LEVEL SECURITY;
ALTER TABLE serving FORCE ROW LEVEL SECURITY;
CREATE POLICY serving_tenant ON serving
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT USAGE ON SCHEMA meals TO cendekia_app;
GRANT SELECT, INSERT, UPDATE ON serving TO cendekia_app;

-- +goose Down
DROP TABLE serving;
REVOKE USAGE ON SCHEMA meals FROM cendekia_app;
