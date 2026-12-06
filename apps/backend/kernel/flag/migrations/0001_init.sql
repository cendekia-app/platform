-- +goose Up
-- A row with unit_id NULL is the global value of a flag; a row with a unit overrides it for that unit only. Flags are
-- configuration, not tenant data: the application reads them all and never writes them (an operator changes a flag
-- with SQL), so the table has no row-level security.
CREATE TABLE feature_flags (
    key        text NOT NULL CHECK (key ~ '^[a-z][a-z0-9_.-]*$'),
    unit_id    uuid,
    enabled    boolean NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT feature_flags_key_unit UNIQUE NULLS NOT DISTINCT (key, unit_id)
);

GRANT USAGE ON SCHEMA flag TO cendekia_app;
GRANT SELECT ON feature_flags TO cendekia_app;

-- +goose Down
DROP TABLE feature_flags;
