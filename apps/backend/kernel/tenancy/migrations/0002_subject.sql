-- +goose Up
-- The signed-in subject (Clerk user ID) for the one transaction that resolves a request's scope: a policy can let a
-- person read their own rows (their memberships) before any unit is chosen.
CREATE FUNCTION current_subject() RETURNS text
    LANGUAGE sql STABLE PARALLEL SAFE
    AS $$ SELECT NULLIF(current_setting('app.subject', true), '') $$;

-- +goose Down
DROP FUNCTION current_subject();
