-- +goose Up
-- A database first migrated through a connection that dropped search_path has the functions of versions 1 to 10 in
-- public, and this one then fails to find tenancy.family_child(). Move them first; elsewhere this does nothing. It is
-- here, not in a later version, because a later one would never be reached.
-- +goose StatementBegin
DO $$
DECLARE
    name text;
BEGIN
    FOREACH name IN ARRAY ARRAY[
        'current_unit', 'readable_units', 'current_subject', 'console_scope', 'current_foundation',
        'family_unit', 'family_foundation', 'family_child', 'family_guardian', 'family_class'
    ] LOOP
        IF to_regprocedure(format('public.%I()', name)) IS NOT NULL
            AND to_regprocedure(format('tenancy.%I()', name)) IS NULL THEN
            EXECUTE format('ALTER FUNCTION public.%I() SET SCHEMA tenancy', name);
        END IF;
    END LOOP;
END
$$;
-- +goose StatementEnd

-- A student may sign in as themself (0038). Such a request has the same scope of one child, without a guardian, and says
-- so. This function names the student only then: a policy for what only the student may write uses it, so a guardian
-- cannot act in the child's name.
CREATE FUNCTION family_pupil() RETURNS uuid LANGUAGE sql STABLE PARALLEL SAFE
    AS $$ SELECT CASE WHEN current_setting('app.family_pupil', true) = 'on' THEN tenancy.family_child() END $$;

-- +goose Down
DROP FUNCTION family_pupil();
