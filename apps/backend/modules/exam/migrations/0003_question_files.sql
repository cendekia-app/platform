-- +goose Up
-- The pictures and sounds of questions (0048). Small, never changed and never overwritten; the questions refer to them.
CREATE TABLE file (
    id         uuid PRIMARY KEY,
    unit_id    uuid NOT NULL DEFAULT tenancy.current_unit(),
    author_id  uuid NOT NULL,
    media_type text NOT NULL CHECK (media_type IN ('image/png', 'image/jpeg', 'image/webp', 'audio/mpeg', 'audio/mp4', 'application/ogg', 'audio/wave')),
    bytes      bytea NOT NULL CHECK (octet_length(bytes) BETWEEN 1 AND 4194304),
    digest     bytea NOT NULL GENERATED ALWAYS AS (sha256(bytes)) STORED,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (unit_id, id),
    UNIQUE (unit_id, author_id, digest)
);
-- Pictures and sounds are packed already.
ALTER TABLE file ALTER COLUMN bytes SET STORAGE EXTERNAL;
ALTER TABLE file ENABLE ROW LEVEL SECURITY;
ALTER TABLE file FORCE ROW LEVEL SECURITY;
CREATE POLICY file_tenant ON file TO cendekia_app USING (unit_id = (SELECT tenancy.current_unit())
    OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT ON file TO cendekia_app;

CREATE POLICY file_family ON file FOR SELECT TO CURRENT_USER USING (unit_id = (SELECT tenancy.family_unit()));

-- A file of the exam a pupil is taking, under the same conditions as its questions.
CREATE FUNCTION family_file(sitting uuid, wanted uuid, by_device uuid) RETURNS TABLE (media_type text, bytes bytea)
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = exam, pg_temp
    AS $$
SELECT f.media_type, f.bytes FROM exam.file f
WHERE f.unit_id = (SELECT tenancy.family_unit()) AND f.id = wanted
    AND EXISTS (SELECT 1 FROM exam.family_questions(sitting, NULL, by_device) q
        WHERE jsonb_path_exists(q.content, '$.**.file ? (@ == $f)', jsonb_build_object('f', wanted::text)))
$$;
REVOKE ALL ON FUNCTION family_file(uuid, uuid, uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION family_file(uuid, uuid, uuid) TO cendekia_family;

-- +goose Down
DROP FUNCTION family_file(uuid, uuid, uuid);
DROP TABLE file;
