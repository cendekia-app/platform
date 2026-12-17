-- +goose Up
-- The nightly reconcile job (spec 0011) reads every unit's ledger, one unit scope per transaction, and appends one run
-- row per unit. Its login role is a member of this group only. The finance migration grants it read on the ledger and
-- insert on run rows; it has no policy of its own, so the tenancy policies still decide which unit it sees, and like
-- cendekia_app it owns nothing.
-- +goose StatementBegin
DO $$
BEGIN
    CREATE ROLE cendekia_reconcile NOLOGIN;
EXCEPTION WHEN duplicate_object THEN NULL;
END
$$;
-- +goose StatementEnd
-- The tenancy policies call current_unit() and readable_units(), which live in this schema.
GRANT USAGE ON SCHEMA tenancy TO cendekia_reconcile;

-- +goose Down
-- The role is shared by every database on the server, so it is not dropped here.
REVOKE USAGE ON SCHEMA tenancy FROM cendekia_reconcile;
