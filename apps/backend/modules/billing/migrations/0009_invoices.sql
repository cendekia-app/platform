-- +goose Up
-- Invoices of Cendekia to a foundation (spec 0051). Only the console writes them. A school reads an invoice when it may
-- read every unit on it.
CREATE TABLE invoice (
    id              uuid PRIMARY KEY,
    number          text NOT NULL UNIQUE CHECK (number ~ '^CDK-[0-9]{4}-[0-9]{4,}$'),
    foundation_id   uuid NOT NULL,
    foundation_name text NOT NULL,
    agreement_id    uuid NOT NULL,
    reference       text NOT NULL,
    plan_name       text NOT NULL,
    unit_ids        uuid[] NOT NULL CHECK (cardinality(unit_ids) > 0),
    from_month      date NOT NULL CHECK (extract(day FROM from_month) = 1),
    to_month        date NOT NULL CHECK (extract(day FROM to_month) = 1 AND to_month >= from_month),
    issued_on       date NOT NULL,
    due_on          date NOT NULL CHECK (due_on >= issued_on),
    total           bigint NOT NULL CHECK (total > 0),
    created_by      text NOT NULL,
    request_key     text NOT NULL,
    created_at      timestamptz NOT NULL,
    cancelled_at    timestamptz,
    cancelled_by    text,
    cancel_reason   text CHECK (length(cancel_reason) BETWEEN 10 AND 500),
    CHECK ((cancelled_at IS NULL) = (cancelled_by IS NULL) AND (cancelled_at IS NULL) = (cancel_reason IS NULL)),
    UNIQUE (created_by, request_key)
);
CREATE INDEX invoice_foundation_idx ON invoice (foundation_id, id DESC);

CREATE TABLE invoice_line (
    invoice_id    uuid NOT NULL REFERENCES invoice (id),
    position      smallint NOT NULL CHECK (position > 0),
    kind          text NOT NULL CHECK (kind IN ('usage', 'floor', 'onboarding')),
    unit_id       uuid,
    unit_name     text,
    month         date,
    days          smallint CHECK (days BETWEEN 1 AND 31),
    student_days  bigint CHECK (student_days >= 0),
    rate          bigint CHECK (rate >= 0),
    multiplier_bp integer CHECK (multiplier_bp > 0),
    amount        bigint NOT NULL CHECK (amount >= 0),
    PRIMARY KEY (invoice_id, position),
    CHECK ((kind = 'onboarding') = (unit_id IS NULL)),
    CHECK ((unit_id IS NULL) = (unit_name IS NULL) AND (unit_id IS NULL) = (month IS NULL) AND (unit_id IS NULL) = (days IS NULL)),
    CHECK ((kind = 'usage') = (student_days IS NOT NULL) AND (kind = 'usage') = (rate IS NOT NULL) AND (kind = 'usage') = (multiplier_bp IS NOT NULL))
);

-- One row per billed month. It is what stops a month from being billed twice.
CREATE TABLE invoice_month (
    agreement_id uuid NOT NULL,
    month        date NOT NULL,
    invoice_id   uuid NOT NULL REFERENCES invoice (id),
    PRIMARY KEY (agreement_id, month)
);

CREATE TABLE invoice_payment (
    id             uuid PRIMARY KEY,
    invoice_id     uuid NOT NULL REFERENCES invoice (id),
    amount         bigint NOT NULL CHECK (amount <> 0),
    received_on    date NOT NULL,
    bank_reference text NOT NULL CHECK (length(bank_reference) BETWEEN 1 AND 100),
    reverses       uuid UNIQUE,
    reason         text CHECK (length(reason) BETWEEN 10 AND 500),
    recorded_by    text NOT NULL,
    request_key    text NOT NULL,
    recorded_at    timestamptz NOT NULL,
    UNIQUE (id, invoice_id),
    UNIQUE (recorded_by, request_key),
    FOREIGN KEY (reverses, invoice_id) REFERENCES invoice_payment (id, invoice_id),
    CHECK ((reverses IS NULL) = (amount > 0) AND (reverses IS NULL) = (reason IS NULL))
);
CREATE INDEX invoice_payment_invoice_idx ON invoice_payment (invoice_id, recorded_at);

CREATE TABLE invoice_counter (
    year smallint PRIMARY KEY,
    last integer NOT NULL CHECK (last > 0)
);

-- +goose StatementBegin
DO $$
DECLARE t text;
BEGIN
    FOREACH t IN ARRAY ARRAY['invoice', 'invoice_line', 'invoice_month', 'invoice_payment', 'invoice_counter'] LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
        EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
        EXECUTE format('CREATE POLICY %I ON %I TO cendekia_console USING ((SELECT tenancy.console_scope()))
            WITH CHECK ((SELECT tenancy.console_scope()))', t || '_console', t);
    END LOOP;
END
$$;
-- +goose StatementEnd

CREATE POLICY invoice_school_read ON invoice FOR SELECT TO cendekia_app
    USING (unit_ids <@ (SELECT tenancy.readable_units()));
CREATE POLICY invoice_line_school_read ON invoice_line FOR SELECT TO cendekia_app
    USING (EXISTS (SELECT 1 FROM invoice i WHERE i.id = invoice_line.invoice_id));
CREATE POLICY invoice_payment_school_read ON invoice_payment FOR SELECT TO cendekia_app
    USING (EXISTS (SELECT 1 FROM invoice i WHERE i.id = invoice_payment.invoice_id));

GRANT SELECT ON invoice, invoice_line, invoice_payment TO cendekia_app;
GRANT SELECT, INSERT ON invoice, invoice_line, invoice_payment TO cendekia_console;
GRANT UPDATE (cancelled_at, cancelled_by, cancel_reason) ON invoice TO cendekia_console;
GRANT SELECT, INSERT, DELETE ON invoice_month TO cendekia_console;
GRANT SELECT, INSERT, UPDATE ON invoice_counter TO cendekia_console;

-- +goose Down
DROP TABLE invoice_counter, invoice_payment, invoice_month, invoice_line, invoice;
