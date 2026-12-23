-- +goose Up
CREATE TABLE fee_command (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    created_at timestamptz NOT NULL DEFAULT now(),
    subject uuid NOT NULL,
    command_key text NOT NULL,
    fingerprint bytea NOT NULL,
    operation text NOT NULL,
    response jsonb NOT NULL,
    UNIQUE (unit_id, id),
    UNIQUE (unit_id, subject,command_key)
);
ALTER TABLE fee_command ENABLE ROW LEVEL SECURITY;
ALTER TABLE fee_command FORCE ROW LEVEL SECURITY;
CREATE POLICY fee_command_tenant ON fee_command
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
CREATE TRIGGER fee_command_immutable BEFORE UPDATE OR DELETE ON fee_command
    FOR EACH ROW EXECUTE FUNCTION ledger_refuse_change();
CREATE TRIGGER fee_command_no_truncate BEFORE TRUNCATE ON fee_command
    FOR EACH STATEMENT EXECUTE FUNCTION ledger_refuse_change();
GRANT SELECT, INSERT ON fee_command TO cendekia_app;

CREATE TABLE fee_plan (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    created_at timestamptz NOT NULL DEFAULT now(),
    school_year_id uuid NOT NULL,
    fee_code text NOT NULL,
    kind text NOT NULL,
    title text NOT NULL,
    amount bigint NOT NULL,
    scope jsonb NOT NULL,
    schedule jsonb NOT NULL,
    authors uuid[] NOT NULL,
    published_on date,
    archived_on date,
    maker_subject uuid NOT NULL,
    maker_staff uuid NOT NULL,
    checker_subject uuid,
    checker_staff uuid,
    status text NOT NULL,
    version integer NOT NULL DEFAULT 1 CHECK (version > 0),
    authority_record_id uuid NOT NULL,
    authority_revision integer NOT NULL,
    UNIQUE (unit_id, id),
    CHECK ((checker_subject IS NULL) = (checker_staff IS NULL) AND maker_subject <> checker_subject AND maker_staff <> checker_staff AND amount BETWEEN 1 AND 100000000 AND status IN ('draft','published','archived') AND (status <> 'published' OR (checker_staff IS NOT NULL AND published_on IS NOT NULL)))
);
ALTER TABLE fee_plan ENABLE ROW LEVEL SECURITY;
ALTER TABLE fee_plan FORCE ROW LEVEL SECURITY;
CREATE POLICY fee_plan_read ON fee_plan FOR SELECT
    USING ((SELECT tenancy.readable_units()) = ARRAY[unit_id]);
CREATE POLICY fee_plan_tenant ON fee_plan
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT, UPDATE (status, checker_subject, checker_staff, version, title, amount, scope, schedule, authors, published_on, archived_on, authority_record_id, authority_revision) ON fee_plan TO cendekia_app;

CREATE TABLE fee_relief (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    created_at timestamptz NOT NULL DEFAULT now(),
    plan_id uuid NOT NULL,
    student_id uuid NOT NULL,
    from_occurrence text NOT NULL,
    through_occurrence text NOT NULL,
    terms jsonb NOT NULL,
    evidence_reference text NOT NULL,
    reason text NOT NULL,
    decision_reason text,
    revocation jsonb,
    maker_subject uuid NOT NULL,
    maker_staff uuid NOT NULL,
    checker_subject uuid,
    checker_staff uuid,
    status text NOT NULL,
    version integer NOT NULL DEFAULT 1 CHECK (version > 0),
    authority_record_id uuid NOT NULL,
    authority_revision integer NOT NULL,
    UNIQUE (unit_id, id),
    FOREIGN KEY (unit_id, plan_id) REFERENCES fee_plan (unit_id, id),
    CHECK ((checker_subject IS NULL) = (checker_staff IS NULL) AND maker_subject <> checker_subject AND maker_staff <> checker_staff AND status IN ('proposed','approved','rejected','partially_revoked','revoked'))
);
ALTER TABLE fee_relief ENABLE ROW LEVEL SECURITY;
ALTER TABLE fee_relief FORCE ROW LEVEL SECURITY;
CREATE POLICY fee_relief_read ON fee_relief FOR SELECT
    USING ((SELECT tenancy.readable_units()) = ARRAY[unit_id]);
CREATE POLICY fee_relief_tenant ON fee_relief
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT, UPDATE (status, checker_subject, checker_staff, version, decision_reason, revocation) ON fee_relief TO cendekia_app;

CREATE TABLE fee_relief_occurrence (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    created_at timestamptz NOT NULL DEFAULT now(),
    relief_id uuid NOT NULL,
    student_id uuid NOT NULL,
    school_year_id uuid NOT NULL,
    fee_code text NOT NULL,
    occurrence text NOT NULL,
    status text NOT NULL,
    UNIQUE (unit_id, id),
    FOREIGN KEY (unit_id, relief_id) REFERENCES fee_relief (unit_id, id),
    CHECK (status IN ('active','revoked'))
);
ALTER TABLE fee_relief_occurrence ENABLE ROW LEVEL SECURITY;
ALTER TABLE fee_relief_occurrence FORCE ROW LEVEL SECURITY;
CREATE POLICY fee_relief_occurrence_read ON fee_relief_occurrence FOR SELECT
    USING ((SELECT tenancy.readable_units()) = ARRAY[unit_id]);
CREATE POLICY fee_relief_occurrence_tenant ON fee_relief_occurrence
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT, UPDATE (status) ON fee_relief_occurrence TO cendekia_app;

CREATE TABLE fee_preview (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    created_at timestamptz NOT NULL DEFAULT now(),
    subject uuid NOT NULL,
    kind text NOT NULL,
    selection jsonb NOT NULL,
    snapshot jsonb NOT NULL,
    digest bytea NOT NULL,
    expires_at timestamptz NOT NULL,
    consumed_at timestamptz,
    UNIQUE (unit_id, id),
    CHECK (kind IN ('bill_run','opening_arrear'))
);
ALTER TABLE fee_preview ENABLE ROW LEVEL SECURITY;
ALTER TABLE fee_preview FORCE ROW LEVEL SECURITY;
CREATE POLICY fee_preview_tenant ON fee_preview
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT, UPDATE (consumed_at) ON fee_preview TO cendekia_app;

CREATE TABLE fee_bill_run (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    created_at timestamptz NOT NULL DEFAULT now(),
    plan_id uuid NOT NULL,
    occurrence text NOT NULL,
    preview_id uuid NOT NULL,
    subject uuid NOT NULL,
    total_chunks integer NOT NULL,
    completed_chunks integer NOT NULL,
    status text NOT NULL,
    version integer NOT NULL DEFAULT 1 CHECK (version > 0),
    result jsonb NOT NULL,
    UNIQUE (unit_id, id),
    FOREIGN KEY (unit_id, plan_id) REFERENCES fee_plan (unit_id, id),
    FOREIGN KEY (unit_id, preview_id) REFERENCES fee_preview (unit_id, id),
    UNIQUE (unit_id, preview_id),
    CHECK (completed_chunks BETWEEN 0 AND total_chunks AND status IN ('running','paused','completed','failed'))
);
ALTER TABLE fee_bill_run ENABLE ROW LEVEL SECURITY;
ALTER TABLE fee_bill_run FORCE ROW LEVEL SECURITY;
CREATE POLICY fee_bill_run_read ON fee_bill_run FOR SELECT
    USING ((SELECT tenancy.readable_units()) = ARRAY[unit_id]);
CREATE POLICY fee_bill_run_tenant ON fee_bill_run
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT, UPDATE (completed_chunks, status, version, result) ON fee_bill_run TO cendekia_app;

CREATE TABLE fee_bill_run_chunk (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    created_at timestamptz NOT NULL DEFAULT now(),
    run_id uuid NOT NULL,
    chunk_index integer NOT NULL,
    student_ids uuid[] NOT NULL,
    status text NOT NULL,
    billed_amount bigint NOT NULL,
    committed_at timestamptz,
    UNIQUE (unit_id, id),
    FOREIGN KEY (unit_id, run_id) REFERENCES fee_bill_run (unit_id, id),
    UNIQUE (unit_id, run_id,chunk_index),
    CHECK (cardinality(student_ids) BETWEEN 1 AND 200 AND billed_amount >= 0)
);
ALTER TABLE fee_bill_run_chunk ENABLE ROW LEVEL SECURITY;
ALTER TABLE fee_bill_run_chunk FORCE ROW LEVEL SECURITY;
CREATE POLICY fee_bill_run_chunk_read ON fee_bill_run_chunk FOR SELECT
    USING ((SELECT tenancy.readable_units()) = ARRAY[unit_id]);
CREATE POLICY fee_bill_run_chunk_tenant ON fee_bill_run_chunk
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT, UPDATE (status, billed_amount, committed_at) ON fee_bill_run_chunk TO cendekia_app;

CREATE TABLE fee_opening_arrear_batch (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    created_at timestamptz NOT NULL DEFAULT now(),
    preview_id uuid NOT NULL,
    cutoff_on date NOT NULL,
    total_amount bigint NOT NULL,
    evidence_reference text NOT NULL,
    decision_reason text,
    maker_subject uuid NOT NULL,
    maker_staff uuid NOT NULL,
    checker_subject uuid,
    checker_staff uuid,
    status text NOT NULL,
    version integer NOT NULL DEFAULT 1 CHECK (version > 0),
    authority_record_id uuid NOT NULL,
    authority_revision integer NOT NULL,
    UNIQUE (unit_id, id),
    FOREIGN KEY (unit_id, preview_id) REFERENCES fee_preview (unit_id, id),
    UNIQUE (unit_id, preview_id),
    CHECK ((checker_subject IS NULL) = (checker_staff IS NULL) AND maker_subject <> checker_subject AND maker_staff <> checker_staff AND total_amount>0)
);
ALTER TABLE fee_opening_arrear_batch ENABLE ROW LEVEL SECURITY;
ALTER TABLE fee_opening_arrear_batch FORCE ROW LEVEL SECURITY;
CREATE POLICY fee_opening_arrear_batch_read ON fee_opening_arrear_batch FOR SELECT
    USING ((SELECT tenancy.readable_units()) = ARRAY[unit_id]);
CREATE POLICY fee_opening_arrear_batch_tenant ON fee_opening_arrear_batch
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT, UPDATE (status, checker_subject, checker_staff, version, decision_reason) ON fee_opening_arrear_batch TO cendekia_app;

CREATE TABLE fee_invoice (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    created_at timestamptz NOT NULL DEFAULT now(),
    student_id uuid NOT NULL,
    school_year_id uuid NOT NULL,
    plan_id uuid,
    run_id uuid,
    opening_batch_id uuid,
    legacy_reference text,
    fee_code text NOT NULL,
    kind text NOT NULL,
    title text NOT NULL,
    occurrence text NOT NULL,
    eligible_on date NOT NULL,
    issued_on date NOT NULL,
    posted_on date NOT NULL,
    due_on date NOT NULL,
    early_issued boolean NOT NULL,
    gross_amount bigint NOT NULL,
    relief_amount bigint NOT NULL,
    relief_id uuid,
    journal_id uuid,
    authority_record_id uuid NOT NULL,
    authority_revision integer NOT NULL,
    UNIQUE (unit_id, id),
    FOREIGN KEY (unit_id, plan_id) REFERENCES fee_plan (unit_id, id),
    FOREIGN KEY (unit_id, run_id) REFERENCES fee_bill_run (unit_id, id),
    FOREIGN KEY (unit_id, opening_batch_id) REFERENCES fee_opening_arrear_batch (unit_id, id),
    FOREIGN KEY (unit_id, journal_id) REFERENCES ledger_journal (unit_id, id),
    FOREIGN KEY (unit_id, relief_id) REFERENCES fee_relief (unit_id, id),
    UNIQUE (unit_id, student_id,legacy_reference),
    UNIQUE (unit_id, journal_id),
    CHECK (gross_amount BETWEEN 1 AND 100000000 AND relief_amount BETWEEN 0 AND gross_amount
        AND (journal_id IS NULL) = (gross_amount = relief_amount)
        AND (kind = 'opening_arrear') = (plan_id IS NULL)
        AND (kind = 'opening_arrear') = (opening_batch_id IS NOT NULL)
        AND (kind = 'opening_arrear') = (legacy_reference IS NOT NULL))
);
ALTER TABLE fee_invoice ENABLE ROW LEVEL SECURITY;
ALTER TABLE fee_invoice FORCE ROW LEVEL SECURITY;
CREATE POLICY fee_invoice_read ON fee_invoice FOR SELECT
    USING ((SELECT tenancy.readable_units()) = ARRAY[unit_id]);
CREATE POLICY fee_invoice_tenant ON fee_invoice
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
CREATE TRIGGER fee_invoice_immutable BEFORE UPDATE OR DELETE ON fee_invoice
    FOR EACH ROW EXECUTE FUNCTION ledger_refuse_change();
CREATE TRIGGER fee_invoice_no_truncate BEFORE TRUNCATE ON fee_invoice
    FOR EACH STATEMENT EXECUTE FUNCTION ledger_refuse_change();
GRANT SELECT, INSERT ON fee_invoice TO cendekia_app;

CREATE TABLE fee_opening_arrear_line (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    created_at timestamptz NOT NULL DEFAULT now(),
    batch_id uuid NOT NULL,
    student_id uuid NOT NULL,
    school_year_id uuid NOT NULL,
    underlying_kind text NOT NULL,
    label text NOT NULL,
    legacy_reference text NOT NULL,
    original_due_on date NOT NULL,
    amount bigint NOT NULL,
    invoice_id uuid,
    UNIQUE (unit_id, id),
    FOREIGN KEY (unit_id, batch_id) REFERENCES fee_opening_arrear_batch (unit_id, id),
    FOREIGN KEY (unit_id, invoice_id) REFERENCES fee_invoice (unit_id, id),
    UNIQUE (unit_id, batch_id,student_id,legacy_reference),
    CHECK (amount BETWEEN 1 AND 100000000)
);
ALTER TABLE fee_opening_arrear_line ENABLE ROW LEVEL SECURITY;
ALTER TABLE fee_opening_arrear_line FORCE ROW LEVEL SECURITY;
CREATE POLICY fee_opening_arrear_line_read ON fee_opening_arrear_line FOR SELECT
    USING ((SELECT tenancy.readable_units()) = ARRAY[unit_id]);
CREATE POLICY fee_opening_arrear_line_tenant ON fee_opening_arrear_line
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT, UPDATE (invoice_id) ON fee_opening_arrear_line TO cendekia_app;

CREATE TABLE fee_invoice_balance (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    created_at timestamptz NOT NULL DEFAULT now(),
    invoice_id uuid NOT NULL,
    paid_amount bigint NOT NULL,
    credit_amount bigint NOT NULL,
    balance bigint NOT NULL,
    version integer NOT NULL DEFAULT 1 CHECK (version > 0),
    UNIQUE (unit_id, id),
    FOREIGN KEY (unit_id, invoice_id) REFERENCES fee_invoice (unit_id, id),
    UNIQUE (unit_id, invoice_id),
    CHECK (paid_amount>=0 AND credit_amount>=0 AND balance>=0 AND paid_amount+credit_amount+balance<=100000000)
);
ALTER TABLE fee_invoice_balance ENABLE ROW LEVEL SECURITY;
ALTER TABLE fee_invoice_balance FORCE ROW LEVEL SECURITY;
CREATE POLICY fee_invoice_balance_read ON fee_invoice_balance FOR SELECT
    USING ((SELECT tenancy.readable_units()) = ARRAY[unit_id]);
CREATE POLICY fee_invoice_balance_tenant ON fee_invoice_balance
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT, UPDATE (paid_amount, credit_amount, balance, version) ON fee_invoice_balance TO cendekia_app;

CREATE TABLE fee_bank_credit (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    created_at timestamptz NOT NULL DEFAULT now(),
    bank_account_id uuid NOT NULL,
    credit_digest bytea NOT NULL,
    verified_amount bigint NOT NULL,
    verified_on date NOT NULL,
    evidence_reference text NOT NULL,
    verifier_subject uuid NOT NULL,
    claim_owner text NOT NULL,
    settlement_id uuid,
    UNIQUE (unit_id, id),
    UNIQUE (unit_id, bank_account_id,credit_digest),
    UNIQUE (unit_id, settlement_id),
    CHECK (verified_amount>0)
);
ALTER TABLE fee_bank_credit ENABLE ROW LEVEL SECURITY;
ALTER TABLE fee_bank_credit FORCE ROW LEVEL SECURITY;
CREATE POLICY fee_bank_credit_tenant ON fee_bank_credit
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
CREATE TRIGGER fee_bank_credit_immutable BEFORE UPDATE OR DELETE ON fee_bank_credit
    FOR EACH ROW EXECUTE FUNCTION ledger_refuse_change();
CREATE TRIGGER fee_bank_credit_no_truncate BEFORE TRUNCATE ON fee_bank_credit
    FOR EACH STATEMENT EXECUTE FUNCTION ledger_refuse_change();
GRANT SELECT, INSERT ON fee_bank_credit TO cendekia_app;

CREATE TABLE fee_payment_session (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    created_at timestamptz NOT NULL DEFAULT now(),
    channel text NOT NULL,
    received_on date NOT NULL,
    posted_on date NOT NULL,
    recorder_subject uuid NOT NULL,
    recorder_staff uuid,
    custody_account_id uuid NOT NULL,
    bank_credit_id uuid,
    total_amount bigint NOT NULL,
    pupil_count integer NOT NULL,
    UNIQUE (unit_id, id),
    FOREIGN KEY (unit_id, custody_account_id) REFERENCES ledger_account (unit_id, id),
    FOREIGN KEY (unit_id, bank_credit_id) REFERENCES fee_bank_credit (unit_id, id),
    UNIQUE (unit_id, bank_credit_id),
    CHECK (pupil_count BETWEEN 2 AND 6 AND total_amount>0)
);
ALTER TABLE fee_payment_session ENABLE ROW LEVEL SECURITY;
ALTER TABLE fee_payment_session FORCE ROW LEVEL SECURITY;
CREATE POLICY fee_payment_session_read ON fee_payment_session FOR SELECT
    USING ((SELECT tenancy.readable_units()) = ARRAY[unit_id]);
CREATE POLICY fee_payment_session_tenant ON fee_payment_session
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
CREATE TRIGGER fee_payment_session_immutable BEFORE UPDATE OR DELETE ON fee_payment_session
    FOR EACH ROW EXECUTE FUNCTION ledger_refuse_change();
CREATE TRIGGER fee_payment_session_no_truncate BEFORE TRUNCATE ON fee_payment_session
    FOR EACH STATEMENT EXECUTE FUNCTION ledger_refuse_change();
GRANT SELECT, INSERT ON fee_payment_session TO cendekia_app;

CREATE TABLE fee_payment (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    created_at timestamptz NOT NULL DEFAULT now(),
    channel text NOT NULL,
    received_on date NOT NULL,
    posted_on date NOT NULL,
    recorder_subject uuid NOT NULL,
    recorder_staff uuid,
    custody_account_id uuid NOT NULL,
    bank_credit_id uuid,
    student_id uuid NOT NULL,
    amount bigint NOT NULL,
    session_id uuid,
    journal_id uuid NOT NULL,
    order_id uuid,
    replaces_payment_id uuid,
    origin text NOT NULL,
    UNIQUE (unit_id, id),
    FOREIGN KEY (unit_id, session_id) REFERENCES fee_payment_session (unit_id, id),
    FOREIGN KEY (unit_id, journal_id) REFERENCES ledger_journal (unit_id, id),
    FOREIGN KEY (unit_id, bank_credit_id) REFERENCES fee_bank_credit (unit_id, id),
    FOREIGN KEY (unit_id, custody_account_id) REFERENCES ledger_account (unit_id, id),
    FOREIGN KEY (unit_id, replaces_payment_id) REFERENCES fee_payment (unit_id, id),
    UNIQUE (unit_id, order_id),
    UNIQUE (unit_id, replaces_payment_id),
    UNIQUE (unit_id, journal_id),
    CHECK (amount BETWEEN 1 AND 100000000 AND received_on<=posted_on AND channel IN ('cash','bank_transfer','online') AND (channel<>'bank_transfer' OR bank_credit_id IS NOT NULL))
);
ALTER TABLE fee_payment ENABLE ROW LEVEL SECURITY;
ALTER TABLE fee_payment FORCE ROW LEVEL SECURITY;
CREATE POLICY fee_payment_read ON fee_payment FOR SELECT
    USING ((SELECT tenancy.readable_units()) = ARRAY[unit_id]);
CREATE POLICY fee_payment_tenant ON fee_payment
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
CREATE TRIGGER fee_payment_immutable BEFORE UPDATE OR DELETE ON fee_payment
    FOR EACH ROW EXECUTE FUNCTION ledger_refuse_change();
CREATE TRIGGER fee_payment_no_truncate BEFORE TRUNCATE ON fee_payment
    FOR EACH STATEMENT EXECUTE FUNCTION ledger_refuse_change();
GRANT SELECT, INSERT ON fee_payment TO cendekia_app;

CREATE TABLE fee_payment_allocation (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    created_at timestamptz NOT NULL DEFAULT now(),
    payment_id uuid NOT NULL,
    invoice_id uuid NOT NULL,
    amount bigint NOT NULL,
    UNIQUE (unit_id, id),
    FOREIGN KEY (unit_id, payment_id) REFERENCES fee_payment (unit_id, id),
    FOREIGN KEY (unit_id, invoice_id) REFERENCES fee_invoice (unit_id, id),
    UNIQUE (unit_id, payment_id,invoice_id),
    CHECK (amount BETWEEN 1 AND 100000000)
);
ALTER TABLE fee_payment_allocation ENABLE ROW LEVEL SECURITY;
ALTER TABLE fee_payment_allocation FORCE ROW LEVEL SECURITY;
CREATE POLICY fee_payment_allocation_read ON fee_payment_allocation FOR SELECT
    USING ((SELECT tenancy.readable_units()) = ARRAY[unit_id]);
CREATE POLICY fee_payment_allocation_tenant ON fee_payment_allocation
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
CREATE TRIGGER fee_payment_allocation_immutable BEFORE UPDATE OR DELETE ON fee_payment_allocation
    FOR EACH ROW EXECUTE FUNCTION ledger_refuse_change();
CREATE TRIGGER fee_payment_allocation_no_truncate BEFORE TRUNCATE ON fee_payment_allocation
    FOR EACH STATEMENT EXECUTE FUNCTION ledger_refuse_change();
GRANT SELECT, INSERT ON fee_payment_allocation TO cendekia_app;

CREATE TABLE fee_contribution (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    created_at timestamptz NOT NULL DEFAULT now(),
    channel text NOT NULL,
    received_on date NOT NULL,
    posted_on date NOT NULL,
    recorder_subject uuid NOT NULL,
    recorder_staff uuid,
    custody_account_id uuid NOT NULL,
    bank_credit_id uuid,
    journal_id uuid NOT NULL,
    amount bigint NOT NULL,
    authority_record_id uuid NOT NULL,
    authority_revision integer NOT NULL,
    UNIQUE (unit_id, id),
    FOREIGN KEY (unit_id, bank_credit_id) REFERENCES fee_bank_credit (unit_id, id),
    FOREIGN KEY (unit_id, custody_account_id) REFERENCES ledger_account (unit_id, id),
    FOREIGN KEY (unit_id, journal_id) REFERENCES ledger_journal (unit_id, id),
    UNIQUE (unit_id, journal_id),
    UNIQUE (unit_id, bank_credit_id),
    CHECK (amount BETWEEN 1 AND 100000000 AND received_on<=posted_on AND channel IN ('cash','bank_transfer') AND (channel='bank_transfer')=(bank_credit_id IS NOT NULL))
);
ALTER TABLE fee_contribution ENABLE ROW LEVEL SECURITY;
ALTER TABLE fee_contribution FORCE ROW LEVEL SECURITY;
CREATE POLICY fee_contribution_read ON fee_contribution FOR SELECT
    USING ((SELECT tenancy.readable_units()) = ARRAY[unit_id]);
CREATE POLICY fee_contribution_tenant ON fee_contribution
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
CREATE TRIGGER fee_contribution_immutable BEFORE UPDATE OR DELETE ON fee_contribution
    FOR EACH ROW EXECUTE FUNCTION ledger_refuse_change();
CREATE TRIGGER fee_contribution_no_truncate BEFORE TRUNCATE ON fee_contribution
    FOR EACH STATEMENT EXECUTE FUNCTION ledger_refuse_change();
GRANT SELECT, INSERT ON fee_contribution TO cendekia_app;

CREATE TABLE fee_correction (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    created_at timestamptz NOT NULL DEFAULT now(),
    kind text NOT NULL,
    invoice_id uuid,
    payment_id uuid,
    session_id uuid,
    contribution_id uuid,
    amount bigint,
    reason text NOT NULL,
    evidence_reference text NOT NULL,
    decision_reason text,
    maker_subject uuid NOT NULL,
    maker_staff uuid NOT NULL,
    checker_subject uuid,
    checker_staff uuid,
    status text NOT NULL,
    version integer NOT NULL DEFAULT 1 CHECK (version > 0),
    UNIQUE (unit_id, id),
    FOREIGN KEY (unit_id, invoice_id) REFERENCES fee_invoice (unit_id, id),
    FOREIGN KEY (unit_id, payment_id) REFERENCES fee_payment (unit_id, id),
    FOREIGN KEY (unit_id, session_id) REFERENCES fee_payment_session (unit_id, id),
    FOREIGN KEY (unit_id, contribution_id) REFERENCES fee_contribution (unit_id, id),
    CHECK ((checker_subject IS NULL) = (checker_staff IS NULL) AND maker_subject <> checker_subject AND maker_staff <> checker_staff AND num_nonnulls(invoice_id,payment_id,session_id,contribution_id)=1 AND (amount IS NULL OR amount>0))
);
ALTER TABLE fee_correction ENABLE ROW LEVEL SECURITY;
ALTER TABLE fee_correction FORCE ROW LEVEL SECURITY;
CREATE POLICY fee_correction_read ON fee_correction FOR SELECT
    USING ((SELECT tenancy.readable_units()) = ARRAY[unit_id]);
CREATE POLICY fee_correction_tenant ON fee_correction
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT, UPDATE (status, checker_subject, checker_staff, version, decision_reason) ON fee_correction TO cendekia_app;

CREATE TABLE fee_adjustment (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    created_at timestamptz NOT NULL DEFAULT now(),
    correction_id uuid NOT NULL,
    original_journal_id uuid,
    journal_id uuid NOT NULL,
    amount bigint NOT NULL,
    posted_on date NOT NULL,
    UNIQUE (unit_id, id),
    FOREIGN KEY (unit_id, correction_id) REFERENCES fee_correction (unit_id, id),
    FOREIGN KEY (unit_id, original_journal_id) REFERENCES ledger_journal (unit_id, id),
    FOREIGN KEY (unit_id, journal_id) REFERENCES ledger_journal (unit_id, id),
    UNIQUE (unit_id, journal_id),
    UNIQUE (unit_id, original_journal_id),
    CHECK (amount BETWEEN 1 AND 100000000)
);
ALTER TABLE fee_adjustment ENABLE ROW LEVEL SECURITY;
ALTER TABLE fee_adjustment FORCE ROW LEVEL SECURITY;
CREATE POLICY fee_adjustment_read ON fee_adjustment FOR SELECT
    USING ((SELECT tenancy.readable_units()) = ARRAY[unit_id]);
CREATE POLICY fee_adjustment_tenant ON fee_adjustment
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
CREATE TRIGGER fee_adjustment_immutable BEFORE UPDATE OR DELETE ON fee_adjustment
    FOR EACH ROW EXECUTE FUNCTION ledger_refuse_change();
CREATE TRIGGER fee_adjustment_no_truncate BEFORE TRUNCATE ON fee_adjustment
    FOR EACH STATEMENT EXECUTE FUNCTION ledger_refuse_change();
GRANT SELECT, INSERT ON fee_adjustment TO cendekia_app;

CREATE TABLE fee_applied_refund (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    created_at timestamptz NOT NULL DEFAULT now(),
    payment_id uuid NOT NULL,
    amount bigint NOT NULL,
    posted_on date NOT NULL,
    confirmation_on date NOT NULL,
    maker_staff uuid NOT NULL,
    checker_staff uuid NOT NULL,
    journal_id uuid NOT NULL,
    UNIQUE (unit_id, id),
    FOREIGN KEY (unit_id, payment_id) REFERENCES fee_payment (unit_id, id),
    FOREIGN KEY (unit_id, journal_id) REFERENCES ledger_journal (unit_id, id),
    UNIQUE (unit_id, payment_id),
    UNIQUE (unit_id, journal_id),
    CHECK (amount BETWEEN 1 AND 100000000 AND maker_staff<>checker_staff)
);
ALTER TABLE fee_applied_refund ENABLE ROW LEVEL SECURITY;
ALTER TABLE fee_applied_refund FORCE ROW LEVEL SECURITY;
CREATE POLICY fee_applied_refund_read ON fee_applied_refund FOR SELECT
    USING ((SELECT tenancy.readable_units()) = ARRAY[unit_id]);
CREATE POLICY fee_applied_refund_tenant ON fee_applied_refund
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
CREATE TRIGGER fee_applied_refund_immutable BEFORE UPDATE OR DELETE ON fee_applied_refund
    FOR EACH ROW EXECUTE FUNCTION ledger_refuse_change();
CREATE TRIGGER fee_applied_refund_no_truncate BEFORE TRUNCATE ON fee_applied_refund
    FOR EACH STATEMENT EXECUTE FUNCTION ledger_refuse_change();
GRANT SELECT, INSERT ON fee_applied_refund TO cendekia_app;

CREATE TABLE fee_receipt (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    created_at timestamptz NOT NULL DEFAULT now(),
    number text NOT NULL,
    kind text NOT NULL,
    student_id uuid,
    payment_id uuid,
    contribution_id uuid,
    adjustment_id uuid,
    applied_refund_id uuid,
    original_receipt_id uuid,
    posted_on date NOT NULL,
    amount bigint NOT NULL,
    snapshot jsonb NOT NULL,
    UNIQUE (unit_id, id),
    FOREIGN KEY (unit_id, payment_id) REFERENCES fee_payment (unit_id, id),
    FOREIGN KEY (unit_id, contribution_id) REFERENCES fee_contribution (unit_id, id),
    FOREIGN KEY (unit_id, adjustment_id) REFERENCES fee_adjustment (unit_id, id),
    FOREIGN KEY (unit_id, applied_refund_id) REFERENCES fee_applied_refund (unit_id, id),
    FOREIGN KEY (unit_id, original_receipt_id) REFERENCES fee_receipt (unit_id, id),
    UNIQUE (unit_id, number),
    UNIQUE (unit_id, payment_id),
    UNIQUE (unit_id, contribution_id),
    UNIQUE (unit_id, adjustment_id),
    UNIQUE (unit_id, applied_refund_id),
    CHECK (amount BETWEEN 1 AND 100000000 AND num_nonnulls(payment_id,contribution_id,adjustment_id,applied_refund_id)=1)
);
ALTER TABLE fee_receipt ENABLE ROW LEVEL SECURITY;
ALTER TABLE fee_receipt FORCE ROW LEVEL SECURITY;
CREATE POLICY fee_receipt_read ON fee_receipt FOR SELECT
    USING ((SELECT tenancy.readable_units()) = ARRAY[unit_id]);
CREATE POLICY fee_receipt_tenant ON fee_receipt
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
CREATE TRIGGER fee_receipt_immutable BEFORE UPDATE OR DELETE ON fee_receipt
    FOR EACH ROW EXECUTE FUNCTION ledger_refuse_change();
CREATE TRIGGER fee_receipt_no_truncate BEFORE TRUNCATE ON fee_receipt
    FOR EACH STATEMENT EXECUTE FUNCTION ledger_refuse_change();
GRANT SELECT, INSERT ON fee_receipt TO cendekia_app;

CREATE TABLE fee_reconciliation (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    created_at timestamptz NOT NULL DEFAULT now(),
    through_on date NOT NULL,
    invoice_total bigint NOT NULL,
    ledger_total bigint NOT NULL,
    mismatch_count integer NOT NULL,
    issue_ids uuid[] NOT NULL,
    UNIQUE (unit_id, id),
    CHECK (mismatch_count>=0 AND cardinality(issue_ids)<=200)
);
ALTER TABLE fee_reconciliation ENABLE ROW LEVEL SECURITY;
ALTER TABLE fee_reconciliation FORCE ROW LEVEL SECURITY;
CREATE POLICY fee_reconciliation_read ON fee_reconciliation FOR SELECT
    USING ((SELECT tenancy.readable_units()) = ARRAY[unit_id]);
CREATE POLICY fee_reconciliation_tenant ON fee_reconciliation
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
CREATE TRIGGER fee_reconciliation_immutable BEFORE UPDATE OR DELETE ON fee_reconciliation
    FOR EACH ROW EXECUTE FUNCTION ledger_refuse_change();
CREATE TRIGGER fee_reconciliation_no_truncate BEFORE TRUNCATE ON fee_reconciliation
    FOR EACH STATEMENT EXECUTE FUNCTION ledger_refuse_change();
GRANT SELECT, INSERT ON fee_reconciliation TO cendekia_app;

CREATE TABLE fee_reminder (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    created_at timestamptz NOT NULL DEFAULT now(),
    school_day date NOT NULL,
    recipient_staff_id uuid NOT NULL,
    invoice_count integer NOT NULL,
    UNIQUE (unit_id, id),
    UNIQUE (unit_id, school_day,recipient_staff_id),
    CHECK (invoice_count>0)
);
ALTER TABLE fee_reminder ENABLE ROW LEVEL SECURITY;
ALTER TABLE fee_reminder FORCE ROW LEVEL SECURITY;
CREATE POLICY fee_reminder_read ON fee_reminder FOR SELECT
    USING ((SELECT tenancy.readable_units()) = ARRAY[unit_id]);
CREATE POLICY fee_reminder_tenant ON fee_reminder
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
CREATE TRIGGER fee_reminder_immutable BEFORE UPDATE OR DELETE ON fee_reminder
    FOR EACH ROW EXECUTE FUNCTION ledger_refuse_change();
CREATE TRIGGER fee_reminder_no_truncate BEFORE TRUNCATE ON fee_reminder
    FOR EACH STATEMENT EXECUTE FUNCTION ledger_refuse_change();
GRANT SELECT, INSERT ON fee_reminder TO cendekia_app;

CREATE UNIQUE INDEX fee_occurrence ON fee_invoice(unit_id,student_id,school_year_id,fee_code,occurrence) WHERE plan_id IS NOT NULL;
CREATE UNIQUE INDEX fee_active_relief ON fee_relief_occurrence(unit_id,student_id,school_year_id,fee_code,occurrence) WHERE status='active';
CREATE UNIQUE INDEX fee_active_run ON fee_bill_run(unit_id,plan_id,occurrence) WHERE status IN ('running','paused');
CREATE INDEX fee_plan_year ON fee_plan(unit_id,school_year_id,status,created_at DESC,id DESC);
CREATE INDEX fee_invoice_due ON fee_invoice(unit_id,student_id,due_on,id);
CREATE INDEX fee_invoice_year ON fee_invoice(unit_id,school_year_id,due_on,id);
CREATE INDEX fee_allocations ON fee_payment_allocation(unit_id,invoice_id,payment_id);

-- +goose Down
DROP TABLE fee_reminder;
DROP TABLE fee_reconciliation;
DROP TABLE fee_receipt;
DROP TABLE fee_applied_refund;
DROP TABLE fee_adjustment;
DROP TABLE fee_correction;
DROP TABLE fee_contribution;
DROP TABLE fee_payment_allocation;
DROP TABLE fee_payment;
DROP TABLE fee_payment_session;
DROP TABLE fee_bank_credit;
DROP TABLE fee_invoice_balance;
DROP TABLE fee_opening_arrear_line;
DROP TABLE fee_invoice;
DROP TABLE fee_opening_arrear_batch;
DROP TABLE fee_bill_run_chunk;
DROP TABLE fee_bill_run;
DROP TABLE fee_preview;
DROP TABLE fee_relief_occurrence;
DROP TABLE fee_relief;
DROP TABLE fee_plan;
DROP TABLE fee_command;
