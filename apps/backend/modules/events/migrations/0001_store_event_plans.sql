-- +goose Up
CREATE TABLE programme (
    id         uuid PRIMARY KEY,
    unit_id    uuid NOT NULL DEFAULT tenancy.current_unit(),
    calendar_id uuid NOT NULL,
    committee uuid[] NOT NULL,
    budget bigint NOT NULL CHECK (budget>=0),
    spent bigint CHECK (spent>=0),
    snapshot jsonb NOT NULL,
    UNIQUE (unit_id,id)
);
CREATE UNIQUE INDEX active_programme ON programme (unit_id,calendar_id)
    WHERE snapshot->'Head'->>'stage' <> 'cancelled';

ALTER TABLE programme ENABLE ROW LEVEL SECURITY;
ALTER TABLE programme FORCE ROW LEVEL SECURITY;
CREATE POLICY programme_tenant ON programme
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT USAGE ON SCHEMA events TO cendekia_app;
GRANT SELECT, INSERT, UPDATE ON programme TO cendekia_app;

-- +goose Down
DROP TABLE programme;
REVOKE USAGE ON SCHEMA events FROM cendekia_app;
