-- +goose Up
-- Hold the exact share until the original function has recorded the answer.
-- +goose StatementBegin
CREATE FUNCTION family_answer(plan uuid, agreed boolean, note text, account uuid, at timestamptz, expected integer) RETURNS boolean
    LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = inclusive, pg_temp
    AS $$
BEGIN
    PERFORM 1 FROM inclusive.plan p
    WHERE p.id = $1 AND p.unit_id = tenancy.family_unit() AND p.student_id = tenancy.family_child()
        AND tenancy.family_pupil() IS NULL AND p.state = 'shared' AND p.version = expected FOR UPDATE;
    IF NOT FOUND THEN
        RETURN false;
    END IF;
    RETURN inclusive.family_answer($1, $2, $3, $4, $5);
END
$$;
-- +goose StatementEnd
REVOKE EXECUTE ON FUNCTION family_answer(uuid, boolean, text, uuid, timestamptz) FROM cendekia_family;
REVOKE ALL ON FUNCTION family_answer(uuid, boolean, text, uuid, timestamptz, integer) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION family_answer(uuid, boolean, text, uuid, timestamptz, integer) TO cendekia_family;

-- +goose Down
GRANT EXECUTE ON FUNCTION family_answer(uuid, boolean, text, uuid, timestamptz) TO cendekia_family;
DROP FUNCTION family_answer(uuid, boolean, text, uuid, timestamptz, integer);
