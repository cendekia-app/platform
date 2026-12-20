-- +goose Up
-- The foundation inferred from unit selection must never authorize board administration.
CREATE OR REPLACE FUNCTION current_foundation() RETURNS uuid
    LANGUAGE sql STABLE PARALLEL SAFE
    AS $$ SELECT NULLIF(current_setting('app.tenant_foundation_id', true), '')::uuid $$;

-- +goose Down
CREATE OR REPLACE FUNCTION current_foundation() RETURNS uuid
    LANGUAGE sql STABLE PARALLEL SAFE
    AS $$ SELECT NULLIF(current_setting('app.foundation_id', true), '')::uuid $$;
