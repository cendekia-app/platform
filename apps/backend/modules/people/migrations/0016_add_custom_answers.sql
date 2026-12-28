-- +goose Up
-- What a record holds in the fields its unit added (spec 0010 FR-013, FR-015), sealed because a school may ask anything.
CREATE TABLE custom_answers (
    unit_id     uuid NOT NULL DEFAULT tenancy.current_unit(),
    entity      text NOT NULL CHECK (entity IN ('student', 'guardian', 'staff')),
    record_id   uuid NOT NULL,
    ciphertext  bytea NOT NULL CHECK (length(ciphertext) <= 262144),
    key_version smallint NOT NULL,
    -- Counts from 1 for a record nobody filled in, so the first row has 2.
    version     integer NOT NULL CHECK (version > 1),
    saved_at    timestamptz NOT NULL,
    PRIMARY KEY (unit_id, entity, record_id)
);
ALTER TABLE custom_answers ENABLE ROW LEVEL SECURITY;
ALTER TABLE custom_answers FORCE ROW LEVEL SECURITY;
CREATE POLICY custom_answers_tenant ON custom_answers
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT, UPDATE (ciphertext, key_version, version, saved_at) ON custom_answers TO cendekia_app;

-- +goose Down
DROP TABLE custom_answers;
