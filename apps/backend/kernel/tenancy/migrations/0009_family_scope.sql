-- +goose Up
-- A guardian's request (ADR 0021). db.InTenantBatch switches such a transaction to cendekia_family and names one
-- child, its unit and foundation, and the guardian. The unit settings stay empty, so staff policies match nothing. The
-- role starts without any privilege: a module that shows something to families grants the table or the columns to it
-- and adds a policy on these functions.
CREATE FUNCTION family_unit() RETURNS uuid LANGUAGE sql STABLE PARALLEL SAFE
    AS $$ SELECT NULLIF(current_setting('app.family_unit_id', true), '')::uuid $$;
CREATE FUNCTION family_foundation() RETURNS uuid LANGUAGE sql STABLE PARALLEL SAFE
    AS $$ SELECT NULLIF(current_setting('app.family_foundation_id', true), '')::uuid $$;
CREATE FUNCTION family_child() RETURNS uuid LANGUAGE sql STABLE PARALLEL SAFE
    AS $$ SELECT NULLIF(current_setting('app.family_child_id', true), '')::uuid $$;
CREATE FUNCTION family_guardian() RETURNS uuid LANGUAGE sql STABLE PARALLEL SAFE
    AS $$ SELECT NULLIF(current_setting('app.family_guardian_id', true), '')::uuid $$;

-- +goose StatementBegin
DO $$
BEGIN
    CREATE ROLE cendekia_family NOLOGIN;
EXCEPTION WHEN duplicate_object OR unique_violation THEN NULL;
END
$$;
-- +goose StatementEnd
-- The application may become this role for one transaction and never holds its privileges otherwise.
-- +goose StatementBegin
DO $$
BEGIN
    IF NOT EXISTS (SELECT FROM pg_auth_members WHERE roleid = 'cendekia_family'::regrole AND member = 'cendekia_app'::regrole) THEN
        GRANT cendekia_family TO cendekia_app WITH INHERIT FALSE, SET TRUE;
    END IF;
END
$$;
-- +goose StatementEnd
GRANT USAGE ON SCHEMA tenancy TO cendekia_family;

-- +goose Down
-- The role is shared by every database on the server, so it is not dropped here.
REVOKE USAGE ON SCHEMA tenancy FROM cendekia_family;
DROP FUNCTION family_guardian();
DROP FUNCTION family_child();
DROP FUNCTION family_foundation();
DROP FUNCTION family_unit();
