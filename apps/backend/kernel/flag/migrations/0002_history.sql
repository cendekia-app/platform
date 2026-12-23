-- +goose Up
-- Audited feature flag history (spec 0006, ST-05.3).
-- feature_flags stays without row-level security because flags are platform
-- configuration (ADR 0013); only cendekia_console writes values and direct SQL
-- leaves a history row through the trigger below.
ALTER TABLE feature_flags
    ADD COLUMN id         uuid NOT NULL DEFAULT uuidv7() UNIQUE,
    ADD COLUMN version    integer NOT NULL DEFAULT 1 CHECK (version >= 1),
    ADD COLUMN updated_by text NOT NULL DEFAULT 'sql:migration';

CREATE TABLE feature_flag_change (
    id          uuid PRIMARY KEY DEFAULT uuidv7(),
    key         text NOT NULL,
    unit_id     uuid,
    old_enabled boolean,
    new_enabled boolean,
    actor       text NOT NULL CHECK (length(actor) BETWEEN 1 AND 100),
    reason      text NOT NULL CHECK (length(reason) BETWEEN 1 AND 500),
    value_id    uuid NOT NULL,
    changed_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX feature_flag_change_key_idx ON feature_flag_change (key, changed_at DESC, id);

-- +goose StatementBegin
CREATE FUNCTION record_feature_flag_change() RETURNS trigger
    LANGUAGE plpgsql SECURITY DEFINER SET search_path = pg_catalog
    AS $$
DECLARE
    v_actor  text := left(COALESCE(NULLIF(current_setting('flag.actor', true), ''), 'sql:' || session_user), 100);
    v_reason text := left(COALESCE(NULLIF(current_setting('flag.reason', true), ''), 'direct SQL'), 500);
BEGIN
    IF TG_OP = 'INSERT' THEN
        INSERT INTO flag.feature_flag_change (key, unit_id, old_enabled, new_enabled, actor, reason, value_id)
        VALUES (NEW.key, NEW.unit_id, NULL, NEW.enabled, v_actor, v_reason, NEW.id);
        RETURN NEW;
    ELSIF TG_OP = 'UPDATE' THEN
        INSERT INTO flag.feature_flag_change (key, unit_id, old_enabled, new_enabled, actor, reason, value_id)
        VALUES (NEW.key, NEW.unit_id, OLD.enabled, NEW.enabled, v_actor, v_reason, NEW.id);
        RETURN NEW;
    ELSIF TG_OP = 'DELETE' THEN
        INSERT INTO flag.feature_flag_change (key, unit_id, old_enabled, new_enabled, actor, reason, value_id)
        VALUES (OLD.key, OLD.unit_id, OLD.enabled, NULL, v_actor, v_reason, OLD.id);
        RETURN OLD;
    END IF;
    RETURN NULL;
END
$$;
-- +goose StatementEnd

-- Direct SQL must also move the version, or a console edit holding the old one
-- would silently undo it.
-- +goose StatementBegin
CREATE FUNCTION bump_feature_flag_version() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    IF NEW.version = OLD.version THEN
        NEW.version := OLD.version + 1;
        NEW.updated_by := left('sql:' || session_user, 100);
        NEW.updated_at := now();
    END IF;
    RETURN NEW;
END
$$;
-- +goose StatementEnd

CREATE TRIGGER feature_flags_version
    BEFORE UPDATE ON feature_flags
    FOR EACH ROW EXECUTE FUNCTION bump_feature_flag_version();

CREATE TRIGGER feature_flags_history
    AFTER INSERT OR UPDATE OR DELETE ON feature_flags
    FOR EACH ROW EXECUTE FUNCTION record_feature_flag_change();

GRANT USAGE ON SCHEMA flag TO cendekia_console;
GRANT SELECT, INSERT, DELETE, UPDATE (enabled, version, updated_at, updated_by) ON feature_flags TO cendekia_console;
-- History is written only by the trigger (as its owner) and read only by the console.
ALTER TABLE feature_flag_change ENABLE ROW LEVEL SECURITY;
CREATE POLICY feature_flag_change_console ON feature_flag_change FOR SELECT TO cendekia_console USING (true);
GRANT SELECT ON feature_flag_change TO cendekia_console;

-- +goose Down
DROP TRIGGER feature_flags_history ON feature_flags;
DROP FUNCTION record_feature_flag_change();
DROP TRIGGER feature_flags_version ON feature_flags;
DROP FUNCTION bump_feature_flag_version();
DROP TABLE feature_flag_change;
ALTER TABLE feature_flags
    DROP COLUMN updated_by,
    DROP COLUMN version,
    DROP COLUMN id;
