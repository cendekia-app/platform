-- +goose Up
CREATE TABLE inbox (
    event_id uuid NOT NULL,
    handler text NOT NULL,
    unit_id    uuid NOT NULL DEFAULT tenancy.current_unit(),
    processed_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (unit_id, event_id, handler)
);

ALTER TABLE inbox ENABLE ROW LEVEL SECURITY;
ALTER TABLE inbox FORCE ROW LEVEL SECURITY;
CREATE POLICY inbox_tenant ON inbox
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT ON inbox TO cendekia_app;

-- +goose Down
DROP TABLE inbox;
