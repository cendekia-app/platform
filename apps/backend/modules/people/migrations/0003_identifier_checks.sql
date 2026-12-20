-- +goose Up
CREATE TABLE identifier_check (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    candidate_id uuid NOT NULL,
    issuer_source text NOT NULL CHECK (issuer_source IN
        ('nisn_reference','verval_pd','dukcapil_civil_record','education_registry','bkn','education_authority')),
    outcome text NOT NULL CHECK (outcome IN ('confirmed','conflict')),
    checked_on date NOT NULL,
    verified_by uuid NOT NULL,
    recorded_at timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (unit_id, candidate_id) REFERENCES identifier_candidate (unit_id, id)
);
CREATE INDEX identifier_check_latest_idx ON identifier_check (unit_id,candidate_id,recorded_at DESC,id DESC);

ALTER TABLE identifier_check ENABLE ROW LEVEL SECURITY;
ALTER TABLE identifier_check FORCE ROW LEVEL SECURITY;
CREATE POLICY identifier_check_tenant ON identifier_check
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT ON identifier_check TO cendekia_app;

-- +goose Down
DROP TABLE identifier_check;
