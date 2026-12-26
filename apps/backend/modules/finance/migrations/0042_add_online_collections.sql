-- +goose Up
ALTER TABLE ledger_account DROP CONSTRAINT ledger_account_check,
    ADD CONSTRAINT ledger_account_check CHECK ((kind, holder_kind) IN (('student_savings', 'student'), ('custody_cash', 'staff'), ('custody_cash', 'safe'),
        ('bank', 'bank_account'), ('suspense', 'unit'), ('deposit_clearing', 'unit'), ('staff_receivable', 'staff'), ('payable_recipient', 'recipient'),
        ('student_fee_receivable', 'student'),
        ('fee_income', 'unit'),
        ('fee_bank', 'bank_account'),
        ('fee_cash', 'staff'),
        ('contribution_bank', 'bank_account'),
        ('contribution_cash', 'staff'),
        ('contribution_income', 'unit'),
        ('opening_balance', 'unit'),
        ('fee_unallocated', 'unit'),
        ('fee_clearing', 'unit'),
        ('fee_gateway_suspense', 'unit'),
        ('fee_cash', 'safe'),
        ('contribution_cash', 'safe')));

ALTER TABLE ledger_account DROP CONSTRAINT ledger_account_check2,
    ADD CONSTRAINT ledger_account_check2 CHECK (normal_side = CASE WHEN kind IN ('custody_cash', 'bank', 'staff_receivable', 'fee_clearing', 'fee_bank', 'fee_cash', 'student_fee_receivable', 'contribution_bank', 'contribution_cash') THEN 'debit' ELSE 'credit' END);

CREATE TABLE collection_request (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (unit_id, id),
    guardian_id uuid NOT NULL,
    student_id uuid NOT NULL,
    request_key text NOT NULL CHECK (length(request_key) BETWEEN 1 AND 64),
    invoice_id uuid NOT NULL,
    bill_version integer NOT NULL CHECK (bill_version > 0),
    channel text NOT NULL CHECK (channel IN ('va','qris')),
    UNIQUE (unit_id, guardian_id, request_key),
    FOREIGN KEY (unit_id,invoice_id) REFERENCES fee_invoice(unit_id,id)
);
ALTER TABLE collection_request ENABLE ROW LEVEL SECURITY;
ALTER TABLE collection_request FORCE ROW LEVEL SECURITY;
CREATE POLICY collection_request_read ON collection_request FOR SELECT
    USING ((SELECT tenancy.readable_units()) = ARRAY[unit_id]);
CREATE POLICY collection_request_tenant ON collection_request
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
CREATE TRIGGER collection_request_immutable BEFORE UPDATE OR DELETE ON collection_request
    FOR EACH ROW EXECUTE FUNCTION ledger_refuse_change();
CREATE TRIGGER collection_request_no_truncate BEFORE TRUNCATE ON collection_request
    FOR EACH STATEMENT EXECUTE FUNCTION ledger_refuse_change();
GRANT SELECT, INSERT ON collection_request TO cendekia_app;

CREATE TABLE collection_instruction (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (unit_id, id),
    binding_id uuid NOT NULL,
    bank_account_id uuid NOT NULL,
    merchant text NOT NULL CHECK (length(merchant) BETWEEN 1 AND 200),
    amount bigint NOT NULL CHECK (amount BETWEEN 1 AND 100000000),
    expires_at timestamptz NOT NULL CHECK (expires_at > created_at),
    FOREIGN KEY (unit_id,id) REFERENCES collection_request(unit_id,id)
);
ALTER TABLE collection_instruction ENABLE ROW LEVEL SECURITY;
ALTER TABLE collection_instruction FORCE ROW LEVEL SECURITY;
CREATE POLICY collection_instruction_read ON collection_instruction FOR SELECT
    USING ((SELECT tenancy.readable_units()) = ARRAY[unit_id]);
CREATE POLICY collection_instruction_tenant ON collection_instruction
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
CREATE TRIGGER collection_instruction_immutable BEFORE UPDATE OR DELETE ON collection_instruction
    FOR EACH ROW EXECUTE FUNCTION ledger_refuse_change();
CREATE TRIGGER collection_instruction_no_truncate BEFORE TRUNCATE ON collection_instruction
    FOR EACH STATEMENT EXECUTE FUNCTION ledger_refuse_change();
GRANT SELECT, INSERT ON collection_instruction TO cendekia_app;

CREATE TABLE gateway_notice (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (unit_id, id),
    binding_id uuid NOT NULL,
    event_id uuid NOT NULL,
    payment_id uuid NOT NULL,
    instruction_id uuid NOT NULL,
    amount bigint NOT NULL CHECK (amount BETWEEN 1 AND 100000000),
    received_at timestamptz NOT NULL,
    fingerprint bytea NOT NULL CHECK (octet_length(fingerprint)=32),
    disputed boolean NOT NULL,
    UNIQUE (unit_id, binding_id, event_id, fingerprint)
);
ALTER TABLE gateway_notice ENABLE ROW LEVEL SECURITY;
ALTER TABLE gateway_notice FORCE ROW LEVEL SECURITY;
CREATE POLICY gateway_notice_read ON gateway_notice FOR SELECT
    USING ((SELECT tenancy.readable_units()) = ARRAY[unit_id]);
CREATE POLICY gateway_notice_tenant ON gateway_notice
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
CREATE TRIGGER gateway_notice_immutable BEFORE UPDATE OR DELETE ON gateway_notice
    FOR EACH ROW EXECUTE FUNCTION ledger_refuse_change();
CREATE TRIGGER gateway_notice_no_truncate BEFORE TRUNCATE ON gateway_notice
    FOR EACH STATEMENT EXECUTE FUNCTION ledger_refuse_change();
GRANT SELECT, INSERT ON gateway_notice TO cendekia_app;

CREATE TABLE gateway_capture (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (unit_id, id),
    instruction_id uuid NOT NULL,
    binding_id uuid NOT NULL,
    payment_id uuid NOT NULL,
    notice_id uuid NOT NULL,
    journal_id uuid NOT NULL,
    receipt_id uuid,
    gross bigint NOT NULL CHECK (gross BETWEEN 1 AND 100000000),
    applied bigint NOT NULL CHECK (applied BETWEEN 0 AND gross),
    reason text NOT NULL CHECK (reason IN ('applied','excess','unavailable','expired','duplicate','amount','settled','changed')),
    UNIQUE (unit_id, binding_id, payment_id),
    UNIQUE (unit_id, receipt_id),
    UNIQUE (unit_id, journal_id),
    UNIQUE (unit_id, notice_id),
    FOREIGN KEY (unit_id,notice_id) REFERENCES gateway_notice(unit_id,id),
    FOREIGN KEY (unit_id,instruction_id) REFERENCES collection_instruction(unit_id,id),
    FOREIGN KEY (unit_id,journal_id) REFERENCES ledger_journal(unit_id,id),
    FOREIGN KEY (unit_id,receipt_id) REFERENCES fee_receipt(unit_id,id),
    CHECK ((applied>0)=(receipt_id IS NOT NULL))
);
ALTER TABLE gateway_capture ENABLE ROW LEVEL SECURITY;
ALTER TABLE gateway_capture FORCE ROW LEVEL SECURITY;
CREATE POLICY gateway_capture_read ON gateway_capture FOR SELECT
    USING ((SELECT tenancy.readable_units()) = ARRAY[unit_id]);
CREATE POLICY gateway_capture_tenant ON gateway_capture
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
CREATE TRIGGER gateway_capture_immutable BEFORE UPDATE OR DELETE ON gateway_capture
    FOR EACH ROW EXECUTE FUNCTION ledger_refuse_change();
CREATE TRIGGER gateway_capture_no_truncate BEFORE TRUNCATE ON gateway_capture
    FOR EACH STATEMENT EXECUTE FUNCTION ledger_refuse_change();
GRANT SELECT, INSERT ON gateway_capture TO cendekia_app;

CREATE INDEX collection_request_child ON collection_request(unit_id,student_id,invoice_id,id DESC);
CREATE INDEX gateway_notice_payment ON gateway_notice(unit_id,binding_id,payment_id);
CREATE INDEX gateway_capture_request ON gateway_capture(unit_id,instruction_id,id);
CREATE UNIQUE INDEX gateway_applied_once ON gateway_capture(unit_id,instruction_id) WHERE applied>0;
CREATE UNIQUE INDEX gateway_event_once ON gateway_notice(unit_id,binding_id,event_id) WHERE NOT disputed;

-- The functions below are the only way the family role can reach these rows.
CREATE POLICY fee_invoice_collection_family ON fee_invoice FOR SELECT TO CURRENT_USER
    USING (unit_id = (SELECT tenancy.family_unit()));
CREATE POLICY fee_invoice_balance_collection_family ON fee_invoice_balance FOR SELECT TO CURRENT_USER
    USING (unit_id = (SELECT tenancy.family_unit()));
CREATE POLICY fee_receipt_collection_family ON fee_receipt FOR SELECT TO CURRENT_USER
    USING (unit_id = (SELECT tenancy.family_unit()));
CREATE POLICY collection_request_collection_family ON collection_request FOR SELECT TO CURRENT_USER
    USING (unit_id = (SELECT tenancy.family_unit()));
CREATE POLICY collection_instruction_collection_family ON collection_instruction FOR SELECT TO CURRENT_USER
    USING (unit_id = (SELECT tenancy.family_unit()));
CREATE POLICY gateway_capture_collection_family ON gateway_capture FOR SELECT TO CURRENT_USER
    USING (unit_id = (SELECT tenancy.family_unit()));
CREATE POLICY collection_request_family_insert ON collection_request FOR INSERT TO CURRENT_USER
    WITH CHECK (unit_id=tenancy.family_unit() AND student_id=tenancy.family_child() AND guardian_id=tenancy.family_guardian());

CREATE FUNCTION child_bills(after_id uuid)
RETURNS TABLE (id uuid, title text, due_on date, balance bigint, version integer, instruction_id uuid)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = finance, pg_temp AS $$
    SELECT i.id,i.title,i.due_on,b.balance,b.version,
        (SELECT q.id FROM finance.collection_request q JOIN finance.collection_instruction d USING (unit_id,id)
            WHERE q.unit_id=i.unit_id AND q.student_id=i.student_id AND q.invoice_id=i.id ORDER BY q.id DESC LIMIT 1)
    FROM finance.fee_invoice i JOIN finance.fee_invoice_balance b ON (b.unit_id,b.invoice_id)=(i.unit_id,i.id)
    WHERE i.unit_id=tenancy.family_unit() AND i.student_id=tenancy.family_child()
        AND tenancy.family_guardian() IS NOT NULL AND tenancy.family_pupil() IS NULL AND i.id<after_id
    ORDER BY i.id DESC LIMIT 51
$$;

-- +goose StatementBegin
CREATE FUNCTION request_collection(wanted uuid, bill uuid, expected integer, rail text, retry text, requested_at timestamptz)
RETURNS TABLE (request_id uuid, matches boolean, replayed boolean)
LANGUAGE plpgsql SECURITY DEFINER SET search_path = finance, pg_temp AS $$
BEGIN
    IF tenancy.family_guardian() IS NULL OR tenancy.family_pupil() IS NOT NULL THEN RETURN; END IF;
    PERFORM pg_advisory_xact_lock(hashtextextended('finance.fees/' || tenancy.family_unit()::text,0));
    RETURN QUERY SELECT q.id,(q.invoice_id=bill AND q.bill_version=expected AND q.channel=rail),true
        FROM finance.collection_request q WHERE q.unit_id=tenancy.family_unit() AND q.student_id=tenancy.family_child()
        AND q.guardian_id=tenancy.family_guardian() AND q.request_key=retry;
    IF FOUND THEN RETURN; END IF;
    INSERT INTO finance.collection_request(id,unit_id,guardian_id,student_id,request_key,invoice_id,bill_version,channel,created_at)
    SELECT wanted,i.unit_id,tenancy.family_guardian(),i.student_id,retry,i.id,expected,rail,requested_at
        FROM finance.fee_invoice i
        WHERE i.unit_id=tenancy.family_unit() AND i.student_id=tenancy.family_child() AND i.id=bill
    ON CONFLICT (unit_id,guardian_id,request_key) DO NOTHING;
    IF FOUND THEN RETURN QUERY SELECT wanted,true,false; END IF;
END;
$$;
-- +goose StatementEnd

CREATE FUNCTION child_instruction(wanted uuid)
RETURNS TABLE (invoice_id uuid, channel text, merchant text, amount bigint, expires_at timestamptz,
    binding_id uuid, remaining bigint, changed boolean, captured boolean, receipt jsonb)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = finance, pg_temp AS $$
    SELECT q.invoice_id,q.channel,d.merchant,d.amount,d.expires_at,d.binding_id,b.balance,b.version<>q.bill_version,c.id IS NOT NULL,
           r.snapshot - 'sessionId'
    FROM finance.collection_request q JOIN finance.collection_instruction d USING (unit_id,id)
    JOIN finance.fee_invoice_balance b ON (b.unit_id,b.invoice_id)=(q.unit_id,q.invoice_id)
    LEFT JOIN finance.gateway_capture c ON (c.unit_id,c.instruction_id)=(q.unit_id,q.id)
    LEFT JOIN finance.fee_receipt r ON (r.unit_id,r.id,r.student_id)=(q.unit_id,c.receipt_id,q.student_id)
    WHERE q.unit_id=tenancy.family_unit() AND q.student_id=tenancy.family_child()
        AND tenancy.family_guardian() IS NOT NULL AND tenancy.family_pupil() IS NULL AND q.id=wanted
    ORDER BY c.id LIMIT 1
$$;
REVOKE ALL ON FUNCTION child_bills(uuid), child_instruction(uuid), request_collection(uuid,uuid,integer,text,text,timestamptz) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION child_bills(uuid), child_instruction(uuid), request_collection(uuid,uuid,integer,text,text,timestamptz) TO cendekia_family;

-- +goose Down
DROP FUNCTION child_bills(uuid), child_instruction(uuid), request_collection(uuid,uuid,integer,text,text,timestamptz);
DROP POLICY fee_invoice_collection_family ON fee_invoice;
DROP POLICY fee_invoice_balance_collection_family ON fee_invoice_balance;
DROP POLICY fee_receipt_collection_family ON fee_receipt;
DROP TABLE gateway_capture, gateway_notice, collection_instruction, collection_request;
ALTER TABLE ledger_account DROP CONSTRAINT ledger_account_check,
    ADD CONSTRAINT ledger_account_check CHECK ((kind, holder_kind) IN (('student_savings', 'student'), ('custody_cash', 'staff'), ('custody_cash', 'safe'),
        ('bank', 'bank_account'), ('suspense', 'unit'), ('deposit_clearing', 'unit'), ('staff_receivable', 'staff'), ('payable_recipient', 'recipient'),
        ('student_fee_receivable', 'student'),
        ('fee_income', 'unit'),
        ('fee_bank', 'bank_account'),
        ('fee_cash', 'staff'),
        ('contribution_bank', 'bank_account'),
        ('contribution_cash', 'staff'),
        ('contribution_income', 'unit'),
        ('opening_balance', 'unit'),
        ('fee_unallocated', 'unit'),
        ('fee_cash', 'safe'),
        ('contribution_cash', 'safe')));

ALTER TABLE ledger_account DROP CONSTRAINT ledger_account_check2,
    ADD CONSTRAINT ledger_account_check2 CHECK (normal_side = CASE WHEN kind IN ('custody_cash', 'bank', 'staff_receivable', 'fee_bank', 'fee_cash', 'student_fee_receivable', 'contribution_bank', 'contribution_cash') THEN 'debit' ELSE 'credit' END);
