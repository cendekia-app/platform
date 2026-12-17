-- +goose Up
-- The foundation of the unit a request acts on. db.InTenantBatch sets app.foundation_id together with app.unit_id and
-- app.unit_ids, also for a read-only scope (a foundation board member reads what the foundation owns); a console
-- batch clears it. Unset, the function returns null, and a policy comparing a row to it matches nothing. Call it
-- wrapped in a scalar subquery, (SELECT tenancy.current_foundation()), like current_unit().
CREATE FUNCTION current_foundation() RETURNS uuid
    LANGUAGE sql STABLE PARALLEL SAFE
    AS $$ SELECT NULLIF(current_setting('app.foundation_id', true), '')::uuid $$;

-- +goose Down
DROP FUNCTION current_foundation();
