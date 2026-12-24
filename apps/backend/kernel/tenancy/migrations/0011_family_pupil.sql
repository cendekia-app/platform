-- +goose Up
-- A student may sign in as themself (0038). Such a request has the same scope of one child, without a guardian, and says
-- so. This function names the student only then: a policy for what only the student may write uses it, so a guardian
-- cannot act in the child's name.
CREATE FUNCTION family_pupil() RETURNS uuid LANGUAGE sql STABLE PARALLEL SAFE
    AS $$ SELECT CASE WHEN current_setting('app.family_pupil', true) = 'on' THEN tenancy.family_child() END $$;

-- +goose Down
DROP FUNCTION family_pupil();
