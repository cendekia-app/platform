-- +goose Up
-- The worker's outbox relay reads every unit's unpublished events, which the tenancy policies would hide from it. Its
-- login role is a member of this group, and each outbox table has a policy for this group only. It is granted nothing
-- else, and like cendekia_app it owns nothing and cannot bypass row-level security on any other table.
-- +goose StatementBegin
DO $$
BEGIN
    CREATE ROLE cendekia_relay NOLOGIN;
EXCEPTION WHEN duplicate_object THEN NULL;
END
$$;
-- +goose StatementEnd

-- +goose Down
-- The role is shared by every database on the server, so it is not dropped here.
SELECT 1;
