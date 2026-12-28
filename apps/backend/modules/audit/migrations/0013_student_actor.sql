-- +goose Up
-- Students sign in and act themselves (0038); the trail must call them neither staff nor guardian.
ALTER TABLE entry DROP CONSTRAINT entry_actor_kind_check;
ALTER TABLE entry ADD CONSTRAINT entry_actor_kind_check
    CHECK (actor_kind IN ('staff', 'console', 'system', 'guardian_pin', 'guardian', 'student')) NOT VALID;
ALTER TABLE entry VALIDATE CONSTRAINT entry_actor_kind_check;
ALTER TABLE read_entry DROP CONSTRAINT read_entry_actor_kind_check;
ALTER TABLE read_entry ADD CONSTRAINT read_entry_actor_kind_check
    CHECK (actor_kind IN ('staff', 'console', 'system', 'guardian_pin', 'guardian', 'student')) NOT VALID;
ALTER TABLE read_entry VALIDATE CONSTRAINT read_entry_actor_kind_check;

-- The scope of the transaction says who acts, so neither can be logged as the other.
DROP POLICY read_entry_family ON read_entry;
CREATE POLICY read_entry_family ON read_entry FOR INSERT TO cendekia_family
    WITH CHECK (unit_id = (SELECT tenancy.family_unit()) AND purpose = 'view'
        AND actor_kind = (SELECT CASE WHEN tenancy.family_pupil() IS NULL THEN 'guardian' ELSE 'student' END)
        AND target_ids = ARRAY[(SELECT tenancy.family_child())]);

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION append_family_entry(
    p_actor_subject text, p_source_ip inet, p_user_agent text, p_action text, p_target_type text, p_target_id uuid, p_changes jsonb
) RETURNS bigint
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path = pg_catalog, pg_temp
    AS $$
DECLARE
    unit uuid := tenancy.family_unit();
    previous text := coalesce(current_setting('app.unit_id', true), '');
    entry_id bigint;
    actor text := CASE WHEN tenancy.family_pupil() IS NULL THEN 'guardian' ELSE 'student' END;
BEGIN
    IF unit IS NULL THEN
        RAISE EXCEPTION 'audit: no family scope' USING ERRCODE = 'insufficient_privilege';
    END IF;
    PERFORM set_config('app.unit_id', unit::text, true);
    entry_id := audit.append_entry(unit, actor, p_actor_subject, actor, p_source_ip, p_user_agent, p_action,
        p_target_type, p_target_id, p_changes, NULL);
    PERFORM set_config('app.unit_id', previous, true);
    RETURN entry_id;
END
$$;
-- +goose StatementEnd

-- +goose Down
-- The trail is append-only, so rows written meanwhile stay and only new ones are checked.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION append_family_entry(
    p_actor_subject text, p_source_ip inet, p_user_agent text, p_action text, p_target_type text, p_target_id uuid, p_changes jsonb
) RETURNS bigint
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path = pg_catalog, pg_temp
    AS $$
DECLARE
    unit uuid := tenancy.family_unit();
    previous text := coalesce(current_setting('app.unit_id', true), '');
    entry_id bigint;
BEGIN
    IF unit IS NULL THEN
        RAISE EXCEPTION 'audit: no family scope' USING ERRCODE = 'insufficient_privilege';
    END IF;
    PERFORM set_config('app.unit_id', unit::text, true);
    entry_id := audit.append_entry(unit, 'guardian', p_actor_subject, 'guardian', p_source_ip, p_user_agent, p_action,
        p_target_type, p_target_id, p_changes, NULL);
    PERFORM set_config('app.unit_id', previous, true);
    RETURN entry_id;
END
$$;
-- +goose StatementEnd
DROP POLICY read_entry_family ON read_entry;
CREATE POLICY read_entry_family ON read_entry FOR INSERT TO cendekia_family
    WITH CHECK (unit_id = (SELECT tenancy.family_unit()) AND actor_kind = 'guardian' AND purpose = 'view'
        AND target_ids = ARRAY[(SELECT tenancy.family_child())]);
ALTER TABLE entry DROP CONSTRAINT entry_actor_kind_check;
ALTER TABLE entry ADD CONSTRAINT entry_actor_kind_check
    CHECK (actor_kind IN ('staff', 'console', 'system', 'guardian_pin', 'guardian')) NOT VALID;
ALTER TABLE read_entry DROP CONSTRAINT read_entry_actor_kind_check;
ALTER TABLE read_entry ADD CONSTRAINT read_entry_actor_kind_check
    CHECK (actor_kind IN ('staff', 'console', 'system', 'guardian_pin', 'guardian')) NOT VALID;
