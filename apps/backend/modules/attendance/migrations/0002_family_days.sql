-- +goose Up
-- A register keeps the marks of a whole class in one value, so a guardian gets no access to the table. This function
-- answers with the mark of the child of the request only (0036 FR-011, FR-012).
CREATE POLICY register_revision_family ON register_revision FOR SELECT TO CURRENT_USER
    USING (unit_id = (SELECT tenancy.family_unit()));

-- The newest revision decides, also when it no longer names the child. The semester is that of the child's newest mark.
CREATE FUNCTION family_days() RETURNS TABLE (school_day date, status text, late boolean)
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = attendance, pg_temp
    AS $$
WITH newest AS (
    SELECT DISTINCT ON (r.class_group_id, r.school_day) r.school_day, r.semester_id, r.marks, r.created_at
    FROM attendance.register_revision r
    WHERE r.unit_id = (SELECT tenancy.family_unit())
    ORDER BY r.class_group_id, r.school_day, r.revision DESC
), mine AS (
    SELECT DISTINCT ON (n.school_day) n.school_day, n.semester_id, m.mark
    FROM newest n CROSS JOIN LATERAL pg_catalog.jsonb_array_elements(n.marks) AS m (mark)
    WHERE m.mark ->> 'studentId' = (SELECT tenancy.family_child())::text
    ORDER BY n.school_day, n.created_at DESC
)
SELECT d.school_day, d.mark ->> 'status', COALESCE((d.mark ->> 'late')::boolean, false)
FROM mine d
WHERE d.semester_id = (SELECT l.semester_id FROM mine l ORDER BY l.school_day DESC LIMIT 1)
ORDER BY d.school_day DESC
$$;
REVOKE ALL ON FUNCTION family_days() FROM PUBLIC;
GRANT USAGE ON SCHEMA attendance TO cendekia_family;
GRANT EXECUTE ON FUNCTION family_days() TO cendekia_family;

-- +goose Down
DROP FUNCTION family_days();
DROP POLICY register_revision_family ON register_revision;
REVOKE USAGE ON SCHEMA attendance FROM cendekia_family;
