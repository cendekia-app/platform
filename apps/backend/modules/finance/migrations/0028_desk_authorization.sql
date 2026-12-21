-- +goose Up
ALTER TABLE debit_request ADD COLUMN note text,
    ADD UNIQUE(unit_id,id),
    ADD FOREIGN KEY(unit_id,paid_from_account_id) REFERENCES ledger_account(unit_id,id);

CREATE TABLE debit_approval (
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    id uuid PRIMARY KEY,
    request_id uuid NOT NULL,
    channel text NOT NULL CHECK (channel IN ('teller_pin','guardian_app')),
    decision text NOT NULL CHECK (decision IN ('approved','declined')),
    guardian_id uuid NOT NULL,
    desk_staff_id uuid,
    decided_at timestamptz NOT NULL,
    receipt_number text,
    UNIQUE(unit_id,request_id),
    UNIQUE(unit_id,receipt_number),
    CHECK ((decision='approved') = (receipt_number IS NOT NULL)),
    CHECK ((channel='teller_pin') = (desk_staff_id IS NOT NULL)),
    FOREIGN KEY(unit_id,request_id) REFERENCES debit_request(unit_id,id)
);

CREATE TABLE pin_failure (
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    id uuid PRIMARY KEY,
    request_id uuid NOT NULL,
    guardian_id uuid NOT NULL,
    desk_staff_id uuid NOT NULL,
    outcome text NOT NULL CHECK (outcome IN ('incorrect','locked','not_set')),
    at timestamptz NOT NULL,
    FOREIGN KEY(unit_id,request_id) REFERENCES debit_request(unit_id,id)
);
CREATE INDEX pin_failure_staff ON pin_failure(unit_id,desk_staff_id,at);

CREATE TABLE purpose_payment (
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    id uuid PRIMARY KEY,
    purpose_id uuid NOT NULL,
    paid_from_account_id uuid NOT NULL,
    amount bigint NOT NULL CHECK (amount BETWEEN 1 AND 1000000000000),
    recipient text NOT NULL,
    reference text NOT NULL,
    requested_by uuid NOT NULL,
    requested_at timestamptz NOT NULL,
    status text NOT NULL CHECK (status IN ('pending_approval','paid','rejected')),
    decided_by uuid CHECK (decided_by <> requested_by),
    decided_at timestamptz,
    decision_reason text,
    posting_date date,
    journal_id uuid,
    version integer NOT NULL DEFAULT 1,
    CHECK ((status='paid') = (journal_id IS NOT NULL)),
    FOREIGN KEY(unit_id,purpose_id) REFERENCES deduction_purpose(unit_id,id),
    FOREIGN KEY(unit_id,paid_from_account_id) REFERENCES ledger_account(unit_id,id),
    FOREIGN KEY(unit_id,journal_id) REFERENCES ledger_journal(unit_id,id)
);

ALTER TABLE pin_failure ENABLE ROW LEVEL SECURITY;
ALTER TABLE pin_failure FORCE ROW LEVEL SECURITY;
CREATE POLICY pin_failure_tenant ON pin_failure
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT ON pin_failure TO cendekia_app;

ALTER TABLE debit_approval ENABLE ROW LEVEL SECURITY;
ALTER TABLE debit_approval FORCE ROW LEVEL SECURITY;
CREATE POLICY debit_approval_tenant ON debit_approval
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT ON debit_approval TO cendekia_app;

ALTER TABLE purpose_payment ENABLE ROW LEVEL SECURITY;
ALTER TABLE purpose_payment FORCE ROW LEVEL SECURITY;
CREATE POLICY purpose_payment_tenant ON purpose_payment
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT, UPDATE (status,decided_by,decided_at,decision_reason,posting_date,journal_id,version) ON purpose_payment TO cendekia_app;

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION due_deduction_units() RETURNS SETOF uuid LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = finance, pg_temp SET row_security = off AS $$
SELECT DISTINCT unit_id FROM finance.debit_request
WHERE status='pending_approval' AND expires_at <= now()
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION due_deduction_units() RETURNS SETOF uuid LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = finance, pg_temp SET row_security = off AS $$
SELECT DISTINCT unit_id FROM finance.debit_request
WHERE kind='deduction' AND status='pending_approval' AND expires_at <= now()
$$;
-- +goose StatementEnd
DROP TABLE purpose_payment,pin_failure,debit_approval;
ALTER TABLE debit_request DROP COLUMN note,
    DROP CONSTRAINT debit_request_unit_id_id_key,
    DROP CONSTRAINT debit_request_unit_id_paid_from_account_id_fkey;
