-- +goose Up
-- What a guardian writes joins the chain of the child's unit (0037 FR-011). A family transaction names no unit that staff
-- policies know, so append_entry refuses it. This function takes the unit from the family scope, fixes the actor to a
-- guardian, and gives the setting back when it returns: PostgreSQL limits a SET LOCAL to a function with a SET clause
-- for the same setting.
-- +goose StatementBegin
CREATE FUNCTION append_family_entry(
    p_actor_subject text, p_source_ip inet, p_user_agent text, p_action text, p_target_type text, p_target_id uuid, p_changes jsonb
) RETURNS bigint
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path = pg_catalog, pg_temp
    SET app.unit_id = ''
    AS $$
DECLARE
    unit uuid := tenancy.family_unit();
BEGIN
    IF unit IS NULL THEN
        RAISE EXCEPTION 'audit: no family scope' USING ERRCODE = 'insufficient_privilege';
    END IF;
    PERFORM set_config('app.unit_id', unit::text, true);
    RETURN audit.append_entry(unit, 'guardian', p_actor_subject, 'guardian', p_source_ip, p_user_agent, p_action,
        p_target_type, p_target_id, p_changes, NULL);
END
$$;
-- +goose StatementEnd
ALTER FUNCTION append_family_entry(text, inet, text, text, text, uuid, jsonb) OWNER TO cendekia_audit_owner;
REVOKE ALL ON FUNCTION append_family_entry(text, inet, text, text, text, uuid, jsonb) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION append_family_entry(text, inet, text, text, text, uuid, jsonb) TO cendekia_family;

-- +goose Down
DROP FUNCTION append_family_entry(text, inet, text, text, text, uuid, jsonb);
