-- +goose Up
REVOKE UPDATE ON savings_account FROM cendekia_app;
GRANT UPDATE (status, frozen_reason, closed_on, version) ON savings_account TO cendekia_app;

-- Local opening balances still use append-only deposits until ledger backfill.
-- RLS checks the inserted entry's unit. Credit only its matching unlinked account.
-- +goose StatementBegin
CREATE FUNCTION credit_legacy_deposit() RETURNS trigger
    LANGUAGE plpgsql SECURITY DEFINER SET search_path = pg_catalog, pg_temp
    AS $$
BEGIN
    UPDATE finance.savings_account
       SET balance = balance + NEW.amount
     WHERE unit_id = NEW.unit_id AND id = NEW.account_id
       AND ledger_account_id IS NULL AND NEW.amount > 0;
    IF NOT FOUND THEN
        RAISE EXCEPTION 'invalid legacy deposit' USING ERRCODE = 'check_violation';
    END IF;
    RETURN NULL;
END
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION credit_legacy_deposit() FROM PUBLIC;
CREATE TRIGGER credit_legacy_deposit AFTER INSERT ON savings_entry
    FOR EACH ROW WHEN (NEW.kind = 'deposit') EXECUTE FUNCTION credit_legacy_deposit();

-- +goose Down
DROP TRIGGER credit_legacy_deposit ON savings_entry;
DROP FUNCTION credit_legacy_deposit();
REVOKE UPDATE (status, frozen_reason, closed_on, version) ON savings_account FROM cendekia_app;
GRANT UPDATE ON savings_account TO cendekia_app;
