-- +goose Up
-- The tenant is a unit (a TK, MI or MTs). db.InTenantBatch sets, for one transaction, app.unit_id (the unit a
-- writing scope acts on) and app.unit_ids (the units the scope may read, comma-separated); a read-only scope sets
-- only app.unit_ids, so every WITH CHECK on current_unit() refuses its writes. Policies call these
-- functions wrapped in a scalar subquery, (SELECT tenancy.current_unit()), so Postgres evaluates them once per
-- statement instead of once per row.
CREATE FUNCTION current_unit() RETURNS uuid
    LANGUAGE sql STABLE PARALLEL SAFE
    AS $$ SELECT NULLIF(current_setting('app.unit_id', true), '')::uuid $$;

CREATE FUNCTION readable_units() RETURNS uuid[]
    LANGUAGE sql STABLE PARALLEL SAFE
    AS $$ SELECT COALESCE(string_to_array(NULLIF(current_setting('app.unit_ids', true), ''), ',')::uuid[], '{}') $$;

-- The application's privileges belong to this group role; the login role the api connects with is a member of it and
-- owns nothing, so row-level security always applies to it.
-- +goose StatementBegin
DO $$
BEGIN
    CREATE ROLE cendekia_app NOLOGIN;
EXCEPTION WHEN duplicate_object THEN NULL;
END
$$;
-- +goose StatementEnd
GRANT USAGE ON SCHEMA tenancy TO cendekia_app;

-- +goose Down
REVOKE USAGE ON SCHEMA tenancy FROM cendekia_app;
DROP FUNCTION readable_units();
DROP FUNCTION current_unit();
