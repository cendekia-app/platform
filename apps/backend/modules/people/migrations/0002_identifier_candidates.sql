-- +goose Up
CREATE TABLE identifier_candidate (
    id         uuid PRIMARY KEY,
    unit_id    uuid NOT NULL DEFAULT tenancy.current_unit(),
    created_at timestamptz NOT NULL DEFAULT now()
);
-- Natural keys are unique per unit: UNIQUE (unit_id, <key>). Indexes lead with unit_id.
CREATE INDEX identifier_candidate_unit_id_idx ON identifier_candidate (unit_id);

ALTER TABLE identifier_candidate ENABLE ROW LEVEL SECURITY;
ALTER TABLE identifier_candidate FORCE ROW LEVEL SECURITY;
CREATE POLICY identifier_candidate_tenant ON identifier_candidate
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT, UPDATE ON identifier_candidate TO cendekia_app;

-- +goose Down
DROP TABLE identifier_candidate;
