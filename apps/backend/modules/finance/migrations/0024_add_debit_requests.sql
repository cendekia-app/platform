-- +goose Up
CREATE TABLE deduction_purpose (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    name text NOT NULL CHECK (length(name) BETWEEN 3 AND 60),
    name_key text GENERATED ALWAYS AS (lower(btrim(name))) STORED,
    max_amount bigint CHECK (max_amount BETWEEN 1 AND 100000000),
    status text NOT NULL CHECK (status IN ('proposed','active','rejected','deactivated')),
    pending_action text CHECK (pending_action IN ('activate','deactivate','reactivate')),
    payable_account_id uuid,
    FOREIGN KEY (unit_id,payable_account_id) REFERENCES ledger_account(unit_id,id),
    proposed_by uuid NOT NULL,
    proposed_at timestamptz NOT NULL,
    decided_by uuid,
    decided_at timestamptz,
    decision_reason text CHECK (length(decision_reason) <= 200),
    version int NOT NULL DEFAULT 1,
    UNIQUE (unit_id,id)
);
ALTER TABLE deduction_purpose ENABLE ROW LEVEL SECURITY;
ALTER TABLE deduction_purpose FORCE ROW LEVEL SECURITY;
CREATE POLICY deduction_purpose_tenant ON deduction_purpose
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT, UPDATE ON deduction_purpose TO cendekia_app;
CREATE TABLE purpose_event (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    purpose_id uuid NOT NULL,
    FOREIGN KEY (unit_id,purpose_id) REFERENCES deduction_purpose(unit_id,id),
    kind text NOT NULL CHECK (kind IN ('proposed','approved','rejected')),
    action text NOT NULL,
    actor uuid NOT NULL,
    reason text,
    at timestamptz NOT NULL DEFAULT now()
);
ALTER TABLE purpose_event ENABLE ROW LEVEL SECURITY;
ALTER TABLE purpose_event FORCE ROW LEVEL SECURITY;
CREATE POLICY purpose_event_tenant ON purpose_event
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT ON purpose_event TO cendekia_app;
CREATE TRIGGER purpose_event_immutable BEFORE UPDATE OR DELETE OR TRUNCATE ON purpose_event
    FOR EACH STATEMENT EXECUTE FUNCTION refuse_entry_change();
CREATE TABLE debit_batch (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    purpose_id uuid NOT NULL,
    FOREIGN KEY (unit_id,purpose_id) REFERENCES deduction_purpose(unit_id,id),
    amount bigint NOT NULL CHECK (amount BETWEEN 1 AND 100000000),
    class_group_id uuid,
    note text CHECK (length(note) <= 200),
    created_by uuid NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (unit_id,id)
);
ALTER TABLE debit_batch ENABLE ROW LEVEL SECURITY;
ALTER TABLE debit_batch FORCE ROW LEVEL SECURITY;
CREATE POLICY debit_batch_tenant ON debit_batch
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT ON debit_batch TO cendekia_app;
CREATE TRIGGER debit_batch_immutable BEFORE UPDATE OR DELETE OR TRUNCATE ON debit_batch
    FOR EACH STATEMENT EXECUTE FUNCTION refuse_entry_change();
CREATE TABLE debit_request (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    kind text NOT NULL CHECK (kind IN ('deduction','withdrawal')),
    batch_id uuid,
    FOREIGN KEY (unit_id,batch_id) REFERENCES debit_batch(unit_id,id),
    account_id uuid NOT NULL,
    FOREIGN KEY (unit_id,account_id) REFERENCES savings_account(unit_id,id),
    student_id uuid NOT NULL,
    purpose_id uuid,
    FOREIGN KEY (unit_id,purpose_id) REFERENCES deduction_purpose(unit_id,id),
    paid_from_account_id uuid,
    FOREIGN KEY (unit_id,paid_from_account_id) REFERENCES ledger_account(unit_id,id),
    amount bigint NOT NULL CHECK (amount BETWEEN 1 AND 100000000),
    status text NOT NULL CHECK (status IN ('pending_approval','approved','declined','expired','cancelled')),
    requested_by uuid NOT NULL,
    requested_at timestamptz NOT NULL,
    expires_at timestamptz NOT NULL,
    decided_at timestamptz,
    posting_date date,
    journal_id uuid,
    FOREIGN KEY (unit_id,journal_id) REFERENCES ledger_journal(unit_id,id),
    cancel_reason text CHECK (length(cancel_reason) <= 200),
    version int NOT NULL DEFAULT 1,
    CHECK ((kind = 'deduction') = (purpose_id IS NOT NULL AND batch_id IS NOT NULL)),
    CHECK ((kind = 'withdrawal') = (paid_from_account_id IS NOT NULL)),
    CHECK ((status = 'approved') = (journal_id IS NOT NULL)),
    UNIQUE (unit_id,id),
    note text CHECK (length(note)<=200),
    UNIQUE (unit_id,batch_id,account_id)
);
ALTER TABLE debit_request ENABLE ROW LEVEL SECURITY;
ALTER TABLE debit_request FORCE ROW LEVEL SECURITY;
CREATE POLICY debit_request_tenant ON debit_request
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT, UPDATE ON debit_request TO cendekia_app;
CREATE TABLE debit_approval (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    request_id uuid NOT NULL,
    FOREIGN KEY (unit_id,request_id) REFERENCES debit_request(unit_id,id),
    UNIQUE (unit_id, request_id),
    channel text NOT NULL CHECK (channel IN ('teller_pin','guardian_app')),
    decision text NOT NULL CHECK (decision IN ('approved','declined')),
    guardian_id uuid NOT NULL,
    desk_staff_id uuid,
    decided_at timestamptz NOT NULL DEFAULT now(),
    CHECK ((channel = 'teller_pin') = (desk_staff_id IS NOT NULL))
);
ALTER TABLE debit_approval ENABLE ROW LEVEL SECURITY;
ALTER TABLE debit_approval FORCE ROW LEVEL SECURITY;
CREATE POLICY debit_approval_tenant ON debit_approval
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT ON debit_approval TO cendekia_app;
CREATE TRIGGER debit_approval_immutable BEFORE UPDATE OR DELETE OR TRUNCATE ON debit_approval
    FOR EACH STATEMENT EXECUTE FUNCTION refuse_entry_change();
CREATE TABLE pin_failure (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    request_id uuid NOT NULL,
    FOREIGN KEY (unit_id,request_id) REFERENCES debit_request(unit_id,id),
    guardian_id uuid NOT NULL,
    desk_staff_id uuid NOT NULL,
    outcome text NOT NULL CHECK (outcome IN ('incorrect','locked','not_set')),
    at timestamptz NOT NULL DEFAULT now()
);
ALTER TABLE pin_failure ENABLE ROW LEVEL SECURITY;
ALTER TABLE pin_failure FORCE ROW LEVEL SECURITY;
CREATE POLICY pin_failure_tenant ON pin_failure
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT ON pin_failure TO cendekia_app;
CREATE TRIGGER pin_failure_immutable BEFORE UPDATE OR DELETE OR TRUNCATE ON pin_failure
    FOR EACH STATEMENT EXECUTE FUNCTION refuse_entry_change();
CREATE TABLE purpose_payment (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    purpose_id uuid NOT NULL,
    FOREIGN KEY (unit_id,purpose_id) REFERENCES deduction_purpose(unit_id,id),
    amount bigint NOT NULL CHECK (amount BETWEEN 1 AND 1000000000000),
    paid_from_account_id uuid NOT NULL,
    FOREIGN KEY (unit_id,paid_from_account_id) REFERENCES ledger_account(unit_id,id),
    recipient text NOT NULL CHECK (length(recipient) BETWEEN 3 AND 100),
    reference text NOT NULL CHECK (length(reference) BETWEEN 1 AND 40),
    status text NOT NULL CHECK (status IN ('pending_approval','paid','rejected')),
    requested_by uuid NOT NULL,
    requested_at timestamptz NOT NULL,
    decided_by uuid,
    decided_at timestamptz,
    decision_reason text,
    posting_date date,
    journal_id uuid,
    FOREIGN KEY (unit_id,journal_id) REFERENCES ledger_journal(unit_id,id),
    version int NOT NULL DEFAULT 1
);
ALTER TABLE purpose_payment ENABLE ROW LEVEL SECURITY;
ALTER TABLE purpose_payment FORCE ROW LEVEL SECURITY;
CREATE POLICY purpose_payment_tenant ON purpose_payment
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT, UPDATE ON purpose_payment TO cendekia_app;

CREATE UNIQUE INDEX purpose_name ON deduction_purpose(unit_id,name_key) WHERE status <> 'rejected';
CREATE TRIGGER purpose_label BEFORE UPDATE OF name OR DELETE ON deduction_purpose
    FOR EACH ROW EXECUTE FUNCTION refuse_entry_change();
CREATE INDEX debit_due ON debit_request(unit_id,expires_at) WHERE status='pending_approval';
CREATE INDEX debit_account ON debit_request(unit_id,account_id,requested_at DESC,id DESC);
CREATE INDEX debit_decided ON debit_request(unit_id,requested_by,decided_at);
CREATE INDEX desk_failures ON pin_failure(unit_id,desk_staff_id,at);
CREATE INDEX payment_status ON purpose_payment(unit_id,status);

-- +goose Down
DROP TABLE purpose_payment;
DROP TABLE pin_failure;
DROP TABLE debit_approval;
DROP TABLE debit_request;
DROP TABLE debit_batch;
DROP TABLE purpose_event;
DROP TABLE deduction_purpose;
