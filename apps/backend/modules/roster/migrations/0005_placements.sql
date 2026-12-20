-- +goose Up
CREATE TABLE placement (
    id         uuid PRIMARY KEY,
    unit_id    uuid NOT NULL DEFAULT tenancy.current_unit(),
    created_at timestamptz NOT NULL DEFAULT now()
);
-- Natural keys are unique per unit: UNIQUE (unit_id, <key>). Indexes lead with unit_id.
CREATE INDEX placement_unit_id_idx ON placement (unit_id);

ALTER TABLE placement ENABLE ROW LEVEL SECURITY;
ALTER TABLE placement FORCE ROW LEVEL SECURITY;
CREATE POLICY placement_tenant ON placement
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT, UPDATE ON placement TO cendekia_app;

-- +goose Down
DROP TABLE placement;
