-- +goose Up
CREATE TABLE inbox (
    event_id uuid NOT NULL,
    handler text NOT NULL,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    processed_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (unit_id, event_id, handler)
);
CREATE TABLE support_interval (
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    grant_id uuid NOT NULL,
    access_level text CHECK (access_level IN ('read','write')),
    starts_at timestamptz,
    expires_at timestamptz CHECK (expires_at > starts_at),
    revoked_at timestamptz,
    PRIMARY KEY (unit_id,grant_id),
    CHECK ((access_level IS NULL) = (starts_at IS NULL) AND (access_level IS NULL) = (expires_at IS NULL)),
    CHECK (access_level IS NOT NULL OR revoked_at IS NOT NULL)
);
ALTER TABLE inbox ENABLE ROW LEVEL SECURITY;
ALTER TABLE inbox FORCE ROW LEVEL SECURITY;
CREATE POLICY inbox_scope ON inbox TO cendekia_app
    USING (unit_id = (SELECT tenancy.current_unit())) WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
ALTER TABLE support_interval ENABLE ROW LEVEL SECURITY;
ALTER TABLE support_interval FORCE ROW LEVEL SECURITY;
CREATE POLICY support_interval_scope ON support_interval TO cendekia_app
    USING (unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT ON inbox TO cendekia_app;
GRANT SELECT, INSERT, UPDATE (access_level, starts_at, expires_at, revoked_at) ON support_interval TO cendekia_app;

-- +goose Down
DROP TABLE support_interval, inbox;
