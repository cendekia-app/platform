-- +goose Up
-- The trigger runs with a dedicated role that can only change wallet totals.
-- +goose StatementBegin
DO $$
BEGIN
    CREATE ROLE cendekia_wallet NOLOGIN;
EXCEPTION WHEN duplicate_object THEN NULL;
END
$$;
-- +goose StatementEnd
-- The migrating role hands apply_credit_entries() to this role below, which a non-superuser can do only with SET on it.
-- +goose StatementBegin
DO $$
BEGIN
    EXECUTE format('GRANT cendekia_wallet TO %I WITH SET TRUE', current_user);
END
$$;
-- +goose StatementEnd
GRANT USAGE ON SCHEMA billing TO cendekia_app, cendekia_console, cendekia_wallet;

CREATE TABLE plan (
    id uuid PRIMARY KEY,
    code text NOT NULL UNIQUE CHECK (code ~ '^[a-z0-9_]{2,40}$'),
    name text NOT NULL CHECK (length(name) BETWEEN 1 AND 100),
    term text NOT NULL CHECK (term IN ('pilot','semester','one_year','two_years')),
    rate_per_student_month bigint NOT NULL CHECK (rate_per_student_month >= 0),
    term_multiplier_bp integer NOT NULL CHECK (term_multiplier_bp BETWEEN 1 AND 100000),
    unit_floor_month bigint NOT NULL CHECK (unit_floor_month >= 0),
    onboarding_fee bigint NOT NULL CHECK (onboarding_fee >= 0),
    active boolean NOT NULL DEFAULT true,
    version integer NOT NULL DEFAULT 1 CHECK (version > 0),
    created_by text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE credit_tariff (
    id uuid PRIMARY KEY,
    feature text NOT NULL CHECK (feature IN ('ai','whatsapp','sms')),
    unit_label text NOT NULL CHECK (unit_label IN ('message','segment','1k_tokens')),
    unit_price bigint NOT NULL CHECK (unit_price > 0),
    effective_from date NOT NULL,
    created_by text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (feature, effective_from),
    UNIQUE (id, feature)
);

CREATE TABLE credit_wallet (
    id uuid PRIMARY KEY,
    foundation_id uuid NOT NULL UNIQUE DEFAULT tenancy.current_foundation(),
    balance bigint NOT NULL DEFAULT 0,
    reserved bigint NOT NULL DEFAULT 0,
    low_balance_alert bigint NOT NULL DEFAULT 0 CHECK (low_balance_alert >= 0),
    low_alerted boolean NOT NULL DEFAULT false,
    version integer NOT NULL DEFAULT 1 CHECK (version > 0),
    CONSTRAINT wallet_available CHECK (reserved >= 0 AND balance >= reserved),
    UNIQUE (id, foundation_id)
);

CREATE TABLE topup_request (
    id uuid PRIMARY KEY,
    foundation_id uuid NOT NULL DEFAULT tenancy.current_foundation(),
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    reference text NOT NULL UNIQUE CHECK (reference ~ '^KRD-[0-9A-Z]{8}$'),
    amount bigint NOT NULL CHECK (amount BETWEEN 10000 AND 50000000),
    status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','verified','cancelled','rejected')),
    requested_by text NOT NULL,
    requested_at timestamptz NOT NULL DEFAULT now(),
    decided_by text,
    decided_at timestamptz,
    funding_id uuid UNIQUE,
    reject_reason text CHECK (length(reject_reason) BETWEEN 10 AND 500),
    version integer NOT NULL DEFAULT 1 CHECK (version > 0),
    CHECK ((status = 'verified') = (funding_id IS NOT NULL)),
    CHECK ((status = 'rejected') = (reject_reason IS NOT NULL)),
    UNIQUE (id, foundation_id)
);
CREATE INDEX topup_request_foundation ON topup_request (foundation_id, status);

CREATE TABLE credit_funding (
    id uuid PRIMARY KEY,
    foundation_id uuid NOT NULL,
    bank_reference text NOT NULL UNIQUE CHECK (bank_reference = upper(bank_reference) AND length(bank_reference) > 0),
    received_amount bigint NOT NULL CHECK (received_amount > 0),
    received_on date NOT NULL,
    topup_request_id uuid UNIQUE,
    recorded_by text NOT NULL,
    recorded_at timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (topup_request_id, foundation_id) REFERENCES topup_request (id, foundation_id),
    UNIQUE (id, topup_request_id, foundation_id)
);
ALTER TABLE topup_request ADD FOREIGN KEY (funding_id, id, foundation_id)
    REFERENCES credit_funding (id, topup_request_id, foundation_id);

CREATE TABLE credit_entry (
    id uuid PRIMARY KEY,
    foundation_id uuid NOT NULL DEFAULT tenancy.current_foundation(),
    wallet_id uuid NOT NULL,
    unit_id uuid DEFAULT tenancy.current_unit(),
    kind text NOT NULL,
    feature text,
    tariff_id uuid,
    quantity integer CHECK (quantity >= 0),
    amount bigint NOT NULL,
    reservation_id uuid REFERENCES credit_entry (id),
    source text NOT NULL CHECK (source ~ '^[a-z]+\.[a-z_]+$' AND length(source) <= 40),
    source_ref text NOT NULL CHECK (length(source_ref) BETWEEN 1 AND 100),
    evidence_ref text CHECK (length(evidence_ref) BETWEEN 1 AND 100),
    reason text CHECK (length(reason) BETWEEN 10 AND 500),
    created_by text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (wallet_id, foundation_id) REFERENCES credit_wallet (id, foundation_id),
    FOREIGN KEY (tariff_id, feature) REFERENCES credit_tariff (id, feature),
    UNIQUE NULLS NOT DISTINCT (wallet_id, kind, unit_id, source, source_ref),
    CHECK (
        (unit_id IS NULL AND feature IS NULL AND tariff_id IS NULL AND reservation_id IS NULL AND
            ((kind = 'topup' AND amount > 0 AND source = 'console.topup') OR
             (kind = 'adjustment' AND amount <> 0 AND reason IS NOT NULL)))
        OR
        (unit_id IS NOT NULL AND feature IS NOT NULL AND tariff_id IS NOT NULL AND
            ((kind = 'reserve' AND amount > 0 AND quantity IS NOT NULL AND quantity BETWEEN 1 AND 1000000
                AND reservation_id IS NULL) OR
             (reservation_id IS NOT NULL AND evidence_ref IS NOT NULL AND
                ((kind = 'consume' AND amount >= 0 AND quantity IS NOT NULL) OR
                 (kind = 'release' AND amount = 0 AND coalesce(quantity, 0) = 0)))))
    )
);
CREATE UNIQUE INDEX credit_entry_settled ON credit_entry (reservation_id) WHERE kind IN ('consume','release');
CREATE INDEX credit_entry_history ON credit_entry (foundation_id, unit_id, created_at DESC, id DESC);

ALTER TABLE plan ENABLE ROW LEVEL SECURITY;
ALTER TABLE plan FORCE ROW LEVEL SECURITY;
ALTER TABLE credit_tariff ENABLE ROW LEVEL SECURITY;
ALTER TABLE credit_tariff FORCE ROW LEVEL SECURITY;
ALTER TABLE credit_wallet ENABLE ROW LEVEL SECURITY;
ALTER TABLE credit_wallet FORCE ROW LEVEL SECURITY;
ALTER TABLE credit_entry ENABLE ROW LEVEL SECURITY;
ALTER TABLE credit_entry FORCE ROW LEVEL SECURITY;
ALTER TABLE credit_funding ENABLE ROW LEVEL SECURITY;
ALTER TABLE credit_funding FORCE ROW LEVEL SECURITY;
ALTER TABLE topup_request ENABLE ROW LEVEL SECURITY;
ALTER TABLE topup_request FORCE ROW LEVEL SECURITY;

CREATE POLICY plan_read ON plan FOR SELECT TO cendekia_app USING (true);
CREATE POLICY tariff_read ON credit_tariff FOR SELECT TO cendekia_app USING (true);
CREATE POLICY wallet_read ON credit_wallet FOR SELECT TO cendekia_app
    USING (foundation_id = (SELECT tenancy.current_foundation()));
CREATE POLICY wallet_open ON credit_wallet FOR INSERT TO cendekia_app
    WITH CHECK (foundation_id = (SELECT tenancy.current_foundation()) AND (SELECT tenancy.current_unit()) IS NOT NULL);
CREATE POLICY entry_read ON credit_entry FOR SELECT TO cendekia_app
    USING (foundation_id = (SELECT tenancy.current_foundation()) AND
        (unit_id IS NULL OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[])));
CREATE POLICY entry_spend ON credit_entry FOR INSERT TO cendekia_app
    WITH CHECK (foundation_id = (SELECT tenancy.current_foundation()) AND unit_id = (SELECT tenancy.current_unit())
        AND kind IN ('reserve','consume','release'));
CREATE POLICY request_read ON topup_request FOR SELECT TO cendekia_app
    USING (foundation_id = (SELECT tenancy.current_foundation()));
CREATE POLICY request_create ON topup_request FOR INSERT TO cendekia_app
    WITH CHECK (foundation_id = (SELECT tenancy.current_foundation()) AND unit_id = (SELECT tenancy.current_unit())
        AND status = 'pending');
CREATE POLICY request_cancel ON topup_request FOR UPDATE TO cendekia_app
    USING (foundation_id = (SELECT tenancy.current_foundation()) AND unit_id = (SELECT tenancy.current_unit())
        AND status = 'pending')
    WITH CHECK (status = 'cancelled');

CREATE POLICY plan_admin ON plan TO cendekia_console USING ((SELECT tenancy.console_scope()));
CREATE POLICY tariff_admin ON credit_tariff TO cendekia_console USING ((SELECT tenancy.console_scope()));
CREATE POLICY wallet_admin ON credit_wallet TO cendekia_console USING ((SELECT tenancy.console_scope()));
CREATE POLICY entry_admin ON credit_entry FOR SELECT TO cendekia_console USING ((SELECT tenancy.console_scope()));
CREATE POLICY entry_fund ON credit_entry FOR INSERT TO cendekia_console
    WITH CHECK ((SELECT tenancy.console_scope()) AND kind IN ('topup','adjustment'));
CREATE POLICY funding_admin ON credit_funding TO cendekia_console USING ((SELECT tenancy.console_scope()));
CREATE POLICY request_admin ON topup_request TO cendekia_console USING ((SELECT tenancy.console_scope()));

GRANT SELECT ON plan, credit_tariff, credit_wallet, credit_entry, topup_request TO cendekia_app;
GRANT INSERT (id) ON credit_wallet TO cendekia_app;
GRANT INSERT (id, reference, amount, requested_by), UPDATE (status, version, decided_at, decided_by)
    ON topup_request TO cendekia_app;
GRANT INSERT ON credit_entry TO cendekia_app;
GRANT SELECT, INSERT, UPDATE ON plan TO cendekia_console;
GRANT SELECT, INSERT ON credit_tariff, credit_entry, credit_funding TO cendekia_console;
GRANT SELECT, INSERT (id, foundation_id, low_balance_alert), UPDATE (low_balance_alert, low_alerted)
    ON credit_wallet TO cendekia_console;
GRANT SELECT, UPDATE (status, decided_by, decided_at, funding_id, reject_reason, version)
    ON topup_request TO cendekia_console;

CREATE POLICY apply_wallet ON credit_wallet TO cendekia_wallet USING (true);
CREATE POLICY apply_entry ON credit_entry FOR SELECT TO cendekia_wallet USING (true);
CREATE POLICY apply_tariff ON credit_tariff FOR SELECT TO cendekia_wallet USING (true);
CREATE POLICY apply_funding ON credit_funding FOR SELECT TO cendekia_wallet USING (true);
GRANT SELECT ON credit_wallet, credit_entry, credit_tariff, credit_funding TO cendekia_wallet;
GRANT UPDATE (balance, reserved, version) ON credit_wallet TO cendekia_wallet;

-- +goose StatementBegin
CREATE FUNCTION refuse_credit_change() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'billing history is append-only' USING ERRCODE = '23514';
END
$$;
-- +goose StatementEnd
CREATE TRIGGER immutable_entry BEFORE UPDATE OR DELETE OR TRUNCATE ON credit_entry
    FOR EACH STATEMENT EXECUTE FUNCTION refuse_credit_change();
CREATE TRIGGER immutable_tariff BEFORE UPDATE OR DELETE OR TRUNCATE ON credit_tariff
    FOR EACH STATEMENT EXECUTE FUNCTION refuse_credit_change();
CREATE TRIGGER immutable_funding BEFORE UPDATE OR DELETE OR TRUNCATE ON credit_funding
    FOR EACH STATEMENT EXECUTE FUNCTION refuse_credit_change();

-- +goose StatementBegin
CREATE FUNCTION apply_credit_entries() RETURNS trigger
LANGUAGE plpgsql SECURITY DEFINER SET search_path = pg_catalog, billing, pg_temp AS $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM appended e
        LEFT JOIN credit_entry r ON r.id = e.reservation_id
        LEFT JOIN credit_tariff t ON t.id = e.tariff_id
        WHERE (e.kind IN ('consume','release') AND
            (r.kind IS DISTINCT FROM 'reserve' OR r.wallet_id IS DISTINCT FROM e.wallet_id
             OR r.unit_id IS DISTINCT FROM e.unit_id OR r.feature IS DISTINCT FROM e.feature
             OR r.tariff_id IS DISTINCT FROM e.tariff_id OR e.quantity > r.quantity))
           OR (e.kind IN ('reserve','consume') AND e.amount <> t.unit_price * e.quantity)
           OR (e.kind = 'topup' AND NOT EXISTS (
               SELECT 1 FROM credit_funding f WHERE f.id = CASE WHEN e.kind = 'topup' THEN e.source_ref::uuid END AND f.id::text = e.source_ref
               AND f.foundation_id = e.foundation_id AND f.received_amount = e.amount))
    ) THEN
        RAISE EXCEPTION 'invalid credit entry' USING ERRCODE = '23514';
    END IF;

    -- Lock in a stable order even when a statement affects multiple wallets.
    PERFORM 1 FROM credit_wallet WHERE id IN (SELECT wallet_id FROM appended)
        ORDER BY id FOR NO KEY UPDATE;
    UPDATE credit_wallet w
    SET balance = w.balance + delta.funded, reserved = w.reserved + delta.held, version = w.version + 1
    FROM (
        SELECT e.wallet_id,
            sum(CASE WHEN e.kind IN ('topup','adjustment') THEN e.amount
                     WHEN e.kind = 'consume' THEN -e.amount ELSE 0 END) AS funded,
            sum(CASE WHEN e.kind = 'reserve' THEN e.amount
                     WHEN e.kind IN ('consume','release') THEN -r.amount ELSE 0 END) AS held
        FROM appended e LEFT JOIN credit_entry r ON r.id = e.reservation_id GROUP BY e.wallet_id
    ) delta WHERE w.id = delta.wallet_id;
    RETURN NULL;
END
$$;
-- +goose StatementEnd
CREATE TRIGGER apply_credit_entries AFTER INSERT ON credit_entry
    REFERENCING NEW TABLE AS appended FOR EACH STATEMENT EXECUTE FUNCTION apply_credit_entries();
REVOKE ALL ON FUNCTION apply_credit_entries() FROM PUBLIC;
GRANT CREATE ON SCHEMA billing TO cendekia_wallet;
ALTER FUNCTION apply_credit_entries() OWNER TO cendekia_wallet;
REVOKE CREATE ON SCHEMA billing FROM cendekia_wallet;

-- +goose Down
-- Keep goose_db_version until goose records the rollback.
DROP TABLE credit_entry, credit_wallet, credit_tariff, plan, topup_request, credit_funding;
DROP FUNCTION apply_credit_entries();
DROP FUNCTION refuse_credit_change();
REVOKE USAGE ON SCHEMA billing FROM cendekia_app, cendekia_console, cendekia_wallet;
