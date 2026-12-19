-- +goose Up
-- Legacy accounts retain their balance until the ledger backfill. A linked
-- account must never accept a credit through the legacy balance writer.
ALTER TABLE savings_account
    ADD COLUMN ledger_account_id uuid,
    ADD COLUMN status text NOT NULL DEFAULT 'active' CHECK (status IN ('active','frozen','closed')),
    ADD COLUMN version integer NOT NULL DEFAULT 1 CHECK (version > 0),
    ADD COLUMN frozen_reason text CHECK (length(frozen_reason) BETWEEN 10 AND 500),
    ADD COLUMN opened_on date,
    ADD COLUMN closed_on date,
    ADD COLUMN open_key text,
    ADD FOREIGN KEY (unit_id, ledger_account_id) REFERENCES ledger_account (unit_id, id),
    ADD CHECK ((status = 'frozen') = (frozen_reason IS NOT NULL)),
    ADD CHECK ((status = 'closed') = (closed_on IS NOT NULL)),
    ADD CHECK ((ledger_account_id IS NULL) = (opened_on IS NULL)),
    ADD CHECK (ledger_account_id IS NULL OR balance = 0);

-- Keep the checks and constraints in the same transaction as the new
-- columns. Multiple NULL keys are valid for accounts awaiting backfill.
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT FROM savings_account WHERE open_key IS NOT NULL
               GROUP BY unit_id, open_key HAVING count(*) > 1) THEN
        RAISE EXCEPTION 'duplicate savings account open keys in a unit; resolve duplicates before migration 0011';
    END IF;
    IF EXISTS (SELECT FROM savings_account WHERE ledger_account_id IS NOT NULL
               GROUP BY unit_id, ledger_account_id HAVING count(*) > 1) THEN
        RAISE EXCEPTION 'duplicate savings account ledger links in a unit; resolve duplicates before migration 0011';
    END IF;
END
$$;
-- +goose StatementEnd
ALTER TABLE savings_account
    ADD UNIQUE (unit_id, open_key),
    ADD UNIQUE (unit_id, ledger_account_id);

CREATE TABLE inbox (
    event_id uuid NOT NULL,
    handler text NOT NULL,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    processed_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (unit_id, event_id, handler)
);
ALTER TABLE inbox ENABLE ROW LEVEL SECURITY;
ALTER TABLE inbox FORCE ROW LEVEL SECURITY;
CREATE POLICY inbox_tenant ON inbox
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT ON inbox TO cendekia_app;

CREATE TABLE savings_card (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    account_id uuid NOT NULL,
    code text NOT NULL UNIQUE CHECK (code ~ '^[A-Z2-7]{26}$'),
    issue_key text NOT NULL,
    status text NOT NULL DEFAULT 'active' CHECK (status IN ('active','blocked')),
    issued_at timestamptz NOT NULL,
    blocked_at timestamptz,
    blocked_reason text CHECK (blocked_reason IN ('lost','damaged','misuse','replaced','account_closed')),
    version integer NOT NULL DEFAULT 1 CHECK (version > 0),
    CHECK ((status = 'blocked') = (blocked_at IS NOT NULL)),
    CHECK ((status = 'blocked') = (blocked_reason IS NOT NULL)),
    UNIQUE (unit_id, issue_key),
    FOREIGN KEY (unit_id, account_id) REFERENCES savings_account (unit_id, id)
);
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT FROM savings_card WHERE status = 'active'
               GROUP BY unit_id, account_id HAVING count(*) > 1) THEN
        RAISE EXCEPTION 'multiple active cards for one savings account; resolve duplicates before migration 0011';
    END IF;
END
$$;
-- +goose StatementEnd
CREATE UNIQUE INDEX savings_card_active ON savings_card (unit_id, account_id) WHERE status = 'active';
ALTER TABLE savings_card ENABLE ROW LEVEL SECURITY;
ALTER TABLE savings_card FORCE ROW LEVEL SECURITY;
CREATE POLICY savings_card_tenant ON savings_card
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT, UPDATE (status, blocked_at, blocked_reason, version) ON savings_card TO cendekia_app;

-- +goose Down
DROP TABLE savings_card, inbox;
ALTER TABLE savings_account DROP COLUMN ledger_account_id, DROP COLUMN status, DROP COLUMN version,
    DROP COLUMN frozen_reason, DROP COLUMN opened_on, DROP COLUMN closed_on, DROP COLUMN open_key;
