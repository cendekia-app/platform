-- +goose Up
-- Every row belongs to one unit (the tenant). Writes are allowed only for the unit set on the transaction; reads also
-- for the units the caller may read (see tenancy.readable_units).
CREATE TABLE savings_account (
    id         uuid PRIMARY KEY,
    unit_id    uuid NOT NULL,
    student_id uuid NOT NULL,
    balance    bigint NOT NULL DEFAULT 0 CHECK (balance >= 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (unit_id, student_id)
);

-- Append-only: the application role can insert and read entries, never update or delete them. Corrections are new
-- rows.
CREATE TABLE savings_entry (
    id         uuid PRIMARY KEY,
    unit_id    uuid NOT NULL,
    account_id uuid NOT NULL REFERENCES savings_account (id),
    batch_id   uuid NOT NULL,
    kind       text NOT NULL CHECK (kind IN ('deposit', 'debit', 'correction')),
    amount     bigint NOT NULL CHECK (amount <> 0),
    note       text CHECK (length(note) <= 200),
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX savings_entry_account_idx ON savings_entry (account_id, created_at);

CREATE TABLE idempotency (
    unit_id    uuid NOT NULL,
    key        text NOT NULL,
    batch_id   uuid NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (unit_id, key)
);

CREATE TABLE outbox (
    id           uuid PRIMARY KEY,
    name         text NOT NULL,
    unit_id      uuid NOT NULL,
    occurred_at  timestamptz NOT NULL,
    payload      jsonb NOT NULL,
    published_at timestamptz
);
CREATE INDEX outbox_unpublished_idx ON outbox (occurred_at) WHERE published_at IS NULL;

ALTER TABLE savings_account ENABLE ROW LEVEL SECURITY;
ALTER TABLE savings_account FORCE ROW LEVEL SECURITY;
CREATE POLICY savings_account_tenant ON savings_account
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));

ALTER TABLE savings_entry ENABLE ROW LEVEL SECURITY;
ALTER TABLE savings_entry FORCE ROW LEVEL SECURITY;
CREATE POLICY savings_entry_tenant ON savings_entry
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));

ALTER TABLE idempotency ENABLE ROW LEVEL SECURITY;
ALTER TABLE idempotency FORCE ROW LEVEL SECURITY;
CREATE POLICY idempotency_tenant ON idempotency
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));

ALTER TABLE outbox ENABLE ROW LEVEL SECURITY;
ALTER TABLE outbox FORCE ROW LEVEL SECURITY;
CREATE POLICY outbox_tenant ON outbox
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));

GRANT USAGE ON SCHEMA finance TO cendekia_app;
GRANT SELECT, INSERT, UPDATE ON savings_account TO cendekia_app;
GRANT SELECT, INSERT ON savings_entry, idempotency, outbox TO cendekia_app;

-- +goose Down
DROP TABLE outbox;
DROP TABLE idempotency;
DROP TABLE savings_entry;
DROP TABLE savings_account;
