-- +goose Up
-- The long biodata of a pupil (spec 0059/FR-001), one sealed row per part. What the parts hold is in the domain's catalogue.
CREATE TABLE student_biodata (
    unit_id     uuid NOT NULL DEFAULT tenancy.current_unit(),
    student_id  uuid NOT NULL,
    part        text NOT NULL CHECK (part ~ '^[a-z_]{1,30}$'),
    ciphertext  bytea NOT NULL CHECK (length(ciphertext) <= 65536),
    key_version smallint NOT NULL,
    -- Counts from 1 for a part nobody saved, so the first row has 2.
    version     integer NOT NULL CHECK (version > 1),
    saved_at    timestamptz NOT NULL,
    PRIMARY KEY (unit_id, student_id, part),
    FOREIGN KEY (student_id, unit_id) REFERENCES student (id, unit_id)
);
ALTER TABLE student_biodata ENABLE ROW LEVEL SECURITY;
ALTER TABLE student_biodata FORCE ROW LEVEL SECURITY;
CREATE POLICY student_biodata_tenant ON student_biodata
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT, UPDATE (ciphertext, key_version, version, saved_at) ON student_biodata TO cendekia_app;

-- +goose Down
DROP TABLE student_biodata;
