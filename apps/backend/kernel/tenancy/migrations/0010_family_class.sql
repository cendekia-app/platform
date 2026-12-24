-- +goose Up
-- The class the child is in today, so a policy can limit what a school wrote for one class (0036 FR-011).
CREATE FUNCTION family_class() RETURNS uuid LANGUAGE sql STABLE PARALLEL SAFE
    AS $$ SELECT NULLIF(current_setting('app.family_class_id', true), '')::uuid $$;

-- +goose Down
DROP FUNCTION family_class();
