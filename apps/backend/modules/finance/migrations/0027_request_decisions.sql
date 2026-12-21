-- +goose Up
CREATE TABLE deduction_purpose (
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    id uuid PRIMARY KEY,
    name text NOT NULL CHECK (length(name) BETWEEN 3 AND 60),
    name_key text GENERATED ALWAYS AS (lower(btrim(name))) STORED,
    max_amount bigint CHECK (max_amount BETWEEN 1 AND 100000000),
    status text NOT NULL CHECK (status IN ('proposed','active','rejected','deactivated')),
    pending_action text CHECK (pending_action IN ('activate','deactivate','reactivate')),
    payable_account_id uuid,
    proposed_by uuid NOT NULL,
    proposed_at timestamptz NOT NULL,
    decided_by uuid CHECK (decided_by IS DISTINCT FROM proposed_by),
    decided_at timestamptz,
    decision_reason text CHECK (length(decision_reason) <= 200),
    version integer NOT NULL DEFAULT 1,
    UNIQUE (unit_id,id),
    FOREIGN KEY (unit_id,payable_account_id) REFERENCES ledger_account(unit_id,id)
);
CREATE UNIQUE INDEX purpose_name ON deduction_purpose(unit_id,name_key) WHERE status <> 'rejected';
CREATE TRIGGER purpose_label BEFORE UPDATE OF name ON deduction_purpose
    FOR EACH STATEMENT EXECUTE FUNCTION refuse_entry_change();

CREATE TABLE purpose_event (
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    id uuid PRIMARY KEY,
    purpose_id uuid NOT NULL,
    kind text NOT NULL CHECK (kind IN ('proposed','approved','rejected')),
    action text NOT NULL,
    actor uuid NOT NULL,
    reason text,
    at timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (unit_id,purpose_id) REFERENCES deduction_purpose(unit_id,id)
);

CREATE TABLE debit_batch (
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    id uuid PRIMARY KEY,
    purpose_id uuid NOT NULL,
    amount bigint NOT NULL CHECK (amount BETWEEN 1 AND 100000000),
    class_group_id uuid,
    note text CHECK (length(note) <= 200),
    created_by uuid NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (unit_id,id,purpose_id,amount),
    FOREIGN KEY (unit_id,purpose_id) REFERENCES deduction_purpose(unit_id,id)
);

CREATE TABLE debit_request (
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    id uuid PRIMARY KEY,
    kind text NOT NULL CHECK (kind IN ('deduction','withdrawal')),
    batch_id uuid,
    account_id uuid NOT NULL,
    student_id uuid NOT NULL,
    class_group_id uuid,
    purpose_id uuid,
    paid_from_account_id uuid,
    amount bigint NOT NULL CHECK (amount BETWEEN 1 AND 100000000),
    status text NOT NULL CHECK (status IN ('pending_approval','approved','declined','expired','cancelled')),
    requested_by uuid NOT NULL,
    requested_at timestamptz NOT NULL,
    expires_at timestamptz NOT NULL,
    decided_at timestamptz,
    posting_date date,
    journal_id uuid,
    cancel_reason text CHECK (length(cancel_reason) <= 200),
    version integer NOT NULL DEFAULT 1,
    UNIQUE (unit_id,batch_id,account_id),
    CHECK ((kind = 'deduction') = (purpose_id IS NOT NULL AND batch_id IS NOT NULL)),
    CHECK ((kind = 'withdrawal') = (paid_from_account_id IS NOT NULL)),
    CHECK ((status = 'approved') = (journal_id IS NOT NULL)),
    FOREIGN KEY (unit_id,batch_id,purpose_id,amount) REFERENCES debit_batch(unit_id,id,purpose_id,amount),
    FOREIGN KEY (unit_id,account_id) REFERENCES savings_account(unit_id,id),
    FOREIGN KEY (unit_id,journal_id) REFERENCES ledger_journal(unit_id,id)
);
CREATE INDEX debit_due ON debit_request(unit_id,expires_at) WHERE status='pending_approval';

CREATE TABLE deposit_correction (
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    id uuid PRIMARY KEY,
    deposit_line_id uuid NOT NULL,
    original_amount bigint NOT NULL CHECK (original_amount BETWEEN 0 AND 100000000),
    reason text NOT NULL CHECK (length(reason) BETWEEN 10 AND 500),
    corrected_amount bigint CHECK (corrected_amount BETWEEN 1 AND 100000000 AND corrected_amount <> original_amount),
    status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','approved','rejected','cancelled')),
    requested_by uuid NOT NULL,
    requested_at timestamptz NOT NULL,
    decided_by uuid,
    decided_at timestamptz,
    decision_reason text CHECK (length(decision_reason) BETWEEN 10 AND 500),
    reversal_journal_id uuid,
    adjustment_journal_id uuid,
    replacement_line_id uuid,
    receipt_id uuid,
    receipt_number text,
    net_amount bigint CHECK (net_amount <> 0),
    balance_after bigint CHECK (balance_after >= 0),
    issued_on date,
    UNIQUE(unit_id,receipt_id),
    UNIQUE(unit_id,receipt_number),
    CHECK ((status='approved') = (num_nonnulls(receipt_id,receipt_number,net_amount,balance_after,issued_on)=5)),
    version integer NOT NULL DEFAULT 1,
    CHECK (decided_by IS DISTINCT FROM requested_by OR status='cancelled'),
    CHECK (num_nonnulls(reversal_journal_id,adjustment_journal_id) = CASE WHEN status='approved' THEN 1 ELSE 0 END),
    FOREIGN KEY (unit_id,deposit_line_id) REFERENCES deposit_line(unit_id,id),
    FOREIGN KEY (unit_id,replacement_line_id) REFERENCES deposit_line(unit_id,id),
    FOREIGN KEY (unit_id,reversal_journal_id) REFERENCES ledger_journal(unit_id,id),
    FOREIGN KEY (unit_id,adjustment_journal_id) REFERENCES ledger_journal(unit_id,id)
);
CREATE UNIQUE INDEX correction_pending ON deposit_correction(unit_id,deposit_line_id) WHERE status='pending';
CREATE TRIGGER correction_final BEFORE UPDATE ON deposit_correction
    FOR EACH ROW WHEN (OLD.status <> 'pending') EXECUTE FUNCTION refuse_entry_change();

ALTER TABLE deduction_purpose ENABLE ROW LEVEL SECURITY;
ALTER TABLE deduction_purpose FORCE ROW LEVEL SECURITY;
CREATE POLICY deduction_purpose_tenant ON deduction_purpose
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT, UPDATE (status,pending_action,payable_account_id,proposed_by,proposed_at,decided_by,decided_at,decision_reason,version) ON deduction_purpose TO cendekia_app;

ALTER TABLE purpose_event ENABLE ROW LEVEL SECURITY;
ALTER TABLE purpose_event FORCE ROW LEVEL SECURITY;
CREATE POLICY purpose_event_tenant ON purpose_event
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT ON purpose_event TO cendekia_app;
CREATE TRIGGER purpose_event_immutable BEFORE UPDATE OR DELETE OR TRUNCATE ON purpose_event
    FOR EACH STATEMENT EXECUTE FUNCTION refuse_entry_change();

ALTER TABLE debit_batch ENABLE ROW LEVEL SECURITY;
ALTER TABLE debit_batch FORCE ROW LEVEL SECURITY;
CREATE POLICY debit_batch_tenant ON debit_batch
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT ON debit_batch TO cendekia_app;
CREATE TRIGGER debit_batch_immutable BEFORE UPDATE OR DELETE OR TRUNCATE ON debit_batch
    FOR EACH STATEMENT EXECUTE FUNCTION refuse_entry_change();

ALTER TABLE debit_request ENABLE ROW LEVEL SECURITY;
ALTER TABLE debit_request FORCE ROW LEVEL SECURITY;
CREATE POLICY debit_request_tenant ON debit_request
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT, UPDATE (status,decided_at,posting_date,journal_id,cancel_reason,version) ON debit_request TO cendekia_app;

ALTER TABLE deposit_correction ENABLE ROW LEVEL SECURITY;
ALTER TABLE deposit_correction FORCE ROW LEVEL SECURITY;
CREATE POLICY deposit_correction_tenant ON deposit_correction
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT, UPDATE (status,decided_by,decided_at,decision_reason,reversal_journal_id,adjustment_journal_id,replacement_line_id,receipt_id,receipt_number,net_amount,balance_after,issued_on,version) ON deposit_correction TO cendekia_app;

CREATE OR REPLACE VIEW effective_deposit_line WITH (security_invoker=true) AS
SELECT l.id,l.unit_id,l.account_id,l.student_id,l.deposit_id,l.journal_id,coalesce(c.new_amount,l.amount) AS amount,
       CASE WHEN r.reversal_journal_id IS NOT NULL THEN 'voided' WHEN r.id IS NOT NULL THEN 'corrected' WHEN k.deposit_line_id IS NULL THEN l.status ELSE 'credited' END AS status
FROM deposit_line l
LEFT JOIN handover_credit k ON (k.unit_id,k.deposit_line_id)=(l.unit_id,l.id)
LEFT JOIN LATERAL (
    SELECT new_amount FROM handover_correction
    WHERE unit_id=l.unit_id AND deposit_line_id=l.id ORDER BY version DESC LIMIT 1
) c ON true
LEFT JOIN LATERAL (
    SELECT id,corrected_amount,reversal_journal_id FROM deposit_correction
    WHERE unit_id=l.unit_id AND deposit_line_id=l.id AND status='approved' ORDER BY decided_at DESC,id DESC LIMIT 1
) r ON true;

-- Only discover units with due work. Updates still run under the unit policy.
-- +goose StatementBegin
CREATE FUNCTION due_deduction_units() RETURNS SETOF uuid LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = finance, pg_temp SET row_security = off AS $$
SELECT DISTINCT unit_id FROM finance.debit_request
WHERE kind='deduction' AND status='pending_approval' AND expires_at <= now()
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION due_deduction_units() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION due_deduction_units() TO cendekia_relay;

-- +goose Down
DROP FUNCTION due_deduction_units();
CREATE OR REPLACE VIEW effective_deposit_line WITH (security_invoker=true) AS
SELECT l.id,l.unit_id,l.account_id,l.student_id,l.deposit_id,l.journal_id,coalesce(c.new_amount,l.amount) AS amount,
       CASE WHEN k.deposit_line_id IS NULL THEN l.status ELSE 'credited' END AS status
FROM deposit_line l
LEFT JOIN handover_credit k ON (k.unit_id,k.deposit_line_id)=(l.unit_id,l.id)
LEFT JOIN LATERAL (
    SELECT new_amount FROM handover_correction
    WHERE unit_id=l.unit_id AND deposit_line_id=l.id ORDER BY version DESC LIMIT 1
) c ON true;
DROP TABLE deposit_correction, debit_request, debit_batch, purpose_event, deduction_purpose;
