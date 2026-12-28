-- +goose Up
-- Legal rates, the same for every school. A new rule is a new row with its first day in a new migration: a row in use never changes.
-- Rates are whole hundredths of a percent; upTo 0 means no upper end.
CREATE TABLE national_rate (
    kind       text NOT NULL CHECK (kind IN ('income_tax', 'health', 'work')),
    valid_from date NOT NULL,
    source     text NOT NULL,
    url        text NOT NULL,
    rules      jsonb NOT NULL,
    PRIMARY KEY (kind, valid_from)
);

INSERT INTO national_rate (kind, valid_from, source, url, rules) VALUES
    ('income_tax', '2024-01-01', 'PP 58/2023, PMK 168/2023, UU 7/2021', 'https://peraturan.go.id/files/pp-no-58-tahun-2023.pdf', $json${"self":54000000,"married":4500000,"dependant":4500000,"jobCostRate":500,"jobCostMonth":500000,"yearly":[{"upTo":60000000,"rate":500},{"upTo":250000000,"rate":1500},{"upTo":500000000,"rate":2500},{"upTo":5000000000,"rate":3000},{"upTo":0,"rate":3500}],
"monthly":{"A":[{"upTo":5400000,"rate":0},{"upTo":5650000,"rate":25},{"upTo":5950000,"rate":50},{"upTo":6300000,"rate":75},{"upTo":6750000,"rate":100},{"upTo":7500000,"rate":125},{"upTo":8550000,"rate":150},{"upTo":9650000,"rate":175},{"upTo":10050000,"rate":200},{"upTo":10350000,"rate":225},{"upTo":10700000,"rate":250},{"upTo":11050000,"rate":300},{"upTo":11600000,"rate":350},{"upTo":12500000,"rate":400},{"upTo":13750000,"rate":500},{"upTo":15100000,"rate":600},{"upTo":16950000,"rate":700},{"upTo":19750000,"rate":800},{"upTo":24150000,"rate":900},{"upTo":26450000,"rate":1000},{"upTo":28000000,"rate":1100},{"upTo":30050000,"rate":1200},{"upTo":32400000,"rate":1300},{"upTo":35400000,"rate":1400},{"upTo":39100000,"rate":1500},{"upTo":43850000,"rate":1600},{"upTo":47800000,"rate":1700},{"upTo":51400000,"rate":1800},{"upTo":56300000,"rate":1900},{"upTo":62200000,"rate":2000},{"upTo":68600000,"rate":2100},{"upTo":77500000,"rate":2200},{"upTo":89000000,"rate":2300},{"upTo":103000000,"rate":2400},{"upTo":125000000,"rate":2500},{"upTo":157000000,"rate":2600},{"upTo":206000000,"rate":2700},{"upTo":337000000,"rate":2800},{"upTo":454000000,"rate":2900},{"upTo":550000000,"rate":3000},{"upTo":695000000,"rate":3100},{"upTo":910000000,"rate":3200},{"upTo":1400000000,"rate":3300},{"upTo":0,"rate":3400}],
"B":[{"upTo":6200000,"rate":0},{"upTo":6500000,"rate":25},{"upTo":6850000,"rate":50},{"upTo":7300000,"rate":75},{"upTo":9200000,"rate":100},{"upTo":10750000,"rate":150},{"upTo":11250000,"rate":200},{"upTo":11600000,"rate":250},{"upTo":12600000,"rate":300},{"upTo":13600000,"rate":400},{"upTo":14950000,"rate":500},{"upTo":16400000,"rate":600},{"upTo":18450000,"rate":700},{"upTo":21850000,"rate":800},{"upTo":26000000,"rate":900},{"upTo":27700000,"rate":1000},{"upTo":29350000,"rate":1100},{"upTo":31450000,"rate":1200},{"upTo":33950000,"rate":1300},{"upTo":37100000,"rate":1400},{"upTo":41100000,"rate":1500},{"upTo":45800000,"rate":1600},{"upTo":49500000,"rate":1700},{"upTo":53800000,"rate":1800},{"upTo":58500000,"rate":1900},{"upTo":64000000,"rate":2000},{"upTo":71000000,"rate":2100},{"upTo":80000000,"rate":2200},{"upTo":93000000,"rate":2300},{"upTo":109000000,"rate":2400},{"upTo":129000000,"rate":2500},{"upTo":163000000,"rate":2600},{"upTo":211000000,"rate":2700},{"upTo":374000000,"rate":2800},{"upTo":459000000,"rate":2900},{"upTo":555000000,"rate":3000},{"upTo":704000000,"rate":3100},{"upTo":957000000,"rate":3200},{"upTo":1405000000,"rate":3300},{"upTo":0,"rate":3400}],
"C":[{"upTo":6600000,"rate":0},{"upTo":6950000,"rate":25},{"upTo":7350000,"rate":50},{"upTo":7800000,"rate":75},{"upTo":8850000,"rate":100},{"upTo":9800000,"rate":125},{"upTo":10950000,"rate":150},{"upTo":11200000,"rate":175},{"upTo":12050000,"rate":200},{"upTo":12950000,"rate":300},{"upTo":14150000,"rate":400},{"upTo":15550000,"rate":500},{"upTo":17050000,"rate":600},{"upTo":19500000,"rate":700},{"upTo":22700000,"rate":800},{"upTo":26600000,"rate":900},{"upTo":28100000,"rate":1000},{"upTo":30100000,"rate":1100},{"upTo":32600000,"rate":1200},{"upTo":35400000,"rate":1300},{"upTo":38900000,"rate":1400},{"upTo":43000000,"rate":1500},{"upTo":47400000,"rate":1600},{"upTo":51200000,"rate":1700},{"upTo":55800000,"rate":1800},{"upTo":60400000,"rate":1900},{"upTo":66700000,"rate":2000},{"upTo":74500000,"rate":2100},{"upTo":83200000,"rate":2200},{"upTo":95600000,"rate":2300},{"upTo":110000000,"rate":2400},{"upTo":134000000,"rate":2500},{"upTo":169000000,"rate":2600},{"upTo":221000000,"rate":2700},{"upTo":390000000,"rate":2800},{"upTo":463000000,"rate":2900},{"upTo":561000000,"rate":3000},{"upTo":709000000,"rate":3100},{"upTo":965000000,"rate":3200},{"upTo":1419000000,"rate":3300},{"upTo":0,"rate":3400}]}}$json$),
    ('health', '2024-05-08', 'Perpres 64/2020 pasal 30, Perpres 59/2024 pasal 32', 'https://peraturan.go.id/files/perpres-no-59-tahun-2024.pdf', $json${"employer":400,"worker":100,"ceiling":12000000}$json$),
    ('work', '2015-07-01', 'PP 44/2015, PP 45/2015, PP 46/2015', 'https://peraturan.go.id/files3/pp-no-44-tahun-2015_asli.pdf', $json${"accident":[24,54,89,127,174],"death":30,"oldAge":{"employer":370,"worker":200},"pension":{"employer":200,"worker":100}}$json$);

CREATE TABLE school_rate (
    unit_id         uuid NOT NULL DEFAULT tenancy.current_unit(),
    valid_from      date NOT NULL CHECK (extract(day FROM valid_from) = 1),
    accident_rate   smallint NOT NULL CHECK (accident_rate > 0),
    pension_ceiling bigint NOT NULL CHECK (pension_ceiling > 0),
    minimum_wage    bigint NOT NULL CHECK (minimum_wage > 0),
    source          text NOT NULL CHECK (length(source) BETWEEN 1 AND 300),
    recorded_by     uuid NOT NULL,
    version         integer NOT NULL CHECK (version > 0),
    PRIMARY KEY (unit_id, valid_from)
);

CREATE TABLE component (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    name           text NOT NULL CHECK (length(name) BETWEEN 1 AND 100),
    kind           text NOT NULL CHECK (kind IN ('fixed', 'variable', 'lesson', 'deduction', 'zakat')),
    archived       boolean NOT NULL DEFAULT false,
    recorded_by    uuid NOT NULL,
    submission_key text NOT NULL,
    version        integer NOT NULL DEFAULT 1 CHECK (version > 0),
    UNIQUE (unit_id, id),
    UNIQUE (unit_id, recorded_by, submission_key)
);
CREATE UNIQUE INDEX component_name ON component (unit_id, lower(name));

-- Staff are named by ID only. The people module knows the name.
CREATE TABLE setup (
    unit_id         uuid NOT NULL DEFAULT tenancy.current_unit(),
    staff_id        uuid NOT NULL,
    tax_status      text NOT NULL CHECK (tax_status ~ '^(TK|K)/[0-3]$'),
    permanent       boolean NOT NULL,
    health          boolean NOT NULL,
    accident        boolean NOT NULL,
    old_age         boolean NOT NULL,
    pension         boolean NOT NULL,
    opening_year    smallint NOT NULL DEFAULT 0 CHECK (opening_year = 0 OR opening_year BETWEEN 2024 AND 2200),
    opening_months  smallint NOT NULL DEFAULT 0 CHECK (opening_months BETWEEN 0 AND 11),
    opening_gross   bigint NOT NULL DEFAULT 0 CHECK (opening_gross >= 0),
    opening_pension bigint NOT NULL DEFAULT 0 CHECK (opening_pension >= 0),
    opening_zakat   bigint NOT NULL DEFAULT 0 CHECK (opening_zakat >= 0),
    opening_tax     bigint NOT NULL DEFAULT 0 CHECK (opening_tax >= 0),
    recorded_by     uuid NOT NULL,
    version         integer NOT NULL CHECK (version > 1),
    PRIMARY KEY (unit_id, staff_id)
);

CREATE TABLE setup_amount (
    unit_id      uuid NOT NULL DEFAULT tenancy.current_unit(),
    staff_id     uuid NOT NULL,
    component_id uuid NOT NULL,
    amount       bigint NOT NULL CHECK (amount > 0),
    PRIMARY KEY (unit_id, staff_id, component_id),
    FOREIGN KEY (unit_id, staff_id) REFERENCES setup (unit_id, staff_id),
    FOREIGN KEY (unit_id, component_id) REFERENCES component (unit_id, id)
);

CREATE TABLE run (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    month          date NOT NULL CHECK (extract(day FROM month) = 1),
    state          text NOT NULL DEFAULT 'draft' CHECK (state IN ('draft', 'submitted', 'approved', 'paid', 'void')),
    created_by     uuid NOT NULL,
    submission_key text NOT NULL,
    submitted_by   uuid,
    decided_by     uuid,
    note           text NOT NULL DEFAULT '' CHECK (length(note) <= 300),
    paid_on        date CHECK (paid_on >= month),
    version        integer NOT NULL DEFAULT 1 CHECK (version > 0),
    UNIQUE (unit_id, id),
    UNIQUE (unit_id, created_by, submission_key),
    -- FR-013: who prepared or submitted a run never approves it.
    CHECK (decided_by <> submitted_by AND decided_by <> created_by),
    CHECK ((submitted_by IS NULL) = (state = 'draft')),
    CHECK ((decided_by IS NULL) = (state IN ('draft', 'submitted'))),
    CHECK ((paid_on IS NULL) = (state <> 'paid'))
);
CREATE UNIQUE INDEX run_month ON run (unit_id, month) WHERE state <> 'void';

CREATE TABLE slip (
    unit_id           uuid NOT NULL DEFAULT tenancy.current_unit(),
    run_id            uuid NOT NULL,
    staff_id          uuid NOT NULL,
    tax_status        text NOT NULL CHECK (tax_status ~ '^(TK|K)/[0-3]$'),
    permanent         boolean NOT NULL,
    health            boolean NOT NULL,
    accident          boolean NOT NULL,
    old_age           boolean NOT NULL,
    pension           boolean NOT NULL,
    final             boolean NOT NULL,
    lines             jsonb NOT NULL,
    earnings          bigint NOT NULL CHECK (earnings >= 0),
    wage              bigint NOT NULL CHECK (wage >= 0),
    employer_health   bigint NOT NULL CHECK (employer_health >= 0),
    employer_accident bigint NOT NULL CHECK (employer_accident >= 0),
    employer_death    bigint NOT NULL CHECK (employer_death >= 0),
    employer_old_age  bigint NOT NULL CHECK (employer_old_age >= 0),
    employer_pension  bigint NOT NULL CHECK (employer_pension >= 0),
    worker_health     bigint NOT NULL CHECK (worker_health >= 0),
    worker_old_age    bigint NOT NULL CHECK (worker_old_age >= 0),
    worker_pension    bigint NOT NULL CHECK (worker_pension >= 0),
    deductions        bigint NOT NULL CHECK (deductions >= 0),
    zakat             bigint NOT NULL CHECK (zakat >= 0),
    tax_gross         bigint NOT NULL,
    tax_rate          smallint NOT NULL CHECK (tax_rate >= 0),
    tax               bigint NOT NULL,
    net               bigint NOT NULL,
    year              jsonb,
    PRIMARY KEY (unit_id, run_id, staff_id),
    FOREIGN KEY (unit_id, run_id) REFERENCES run (unit_id, id),
    CHECK (tax_gross = earnings + employer_health + employer_accident + employer_death),
    CHECK (net = earnings - worker_health - worker_old_age - worker_pension - deductions - zakat - tax),
    CHECK (tax >= 0 OR year IS NOT NULL)
);
CREATE INDEX slip_of_staff ON slip (unit_id, staff_id);

-- FR-013: only the slips of a draft can be written, whoever asks. The run is locked, so its state cannot move meanwhile.
-- +goose StatementBegin
CREATE FUNCTION slip_of_draft() RETURNS trigger LANGUAGE plpgsql SET search_path = pg_catalog AS $$
DECLARE held text;
BEGIN
    SELECT state INTO held FROM payroll.run
        WHERE unit_id = coalesce(NEW.unit_id, OLD.unit_id) AND id = coalesce(NEW.run_id, OLD.run_id) FOR SHARE;
    IF held IS DISTINCT FROM 'draft' THEN
        RAISE EXCEPTION 'payroll: slips of a run that is not a draft never change' USING ERRCODE = 'check_violation';
    END IF;
    RETURN coalesce(NEW, OLD);
END
$$;
-- +goose StatementEnd
CREATE TRIGGER slip_of_draft BEFORE INSERT OR UPDATE OR DELETE ON slip FOR EACH ROW EXECUTE FUNCTION slip_of_draft();

-- +goose StatementBegin
DO $$
DECLARE t text;
BEGIN
    FOREACH t IN ARRAY ARRAY['school_rate', 'component', 'setup', 'setup_amount', 'run', 'slip'] LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
        EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
        EXECUTE format('CREATE POLICY %I ON %I
            USING (unit_id = (SELECT tenancy.current_unit())
            OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
            WITH CHECK (unit_id = (SELECT tenancy.current_unit()))', t || '_tenant', t);
    END LOOP;
END
$$;
-- +goose StatementEnd

GRANT USAGE ON SCHEMA payroll TO cendekia_app;
GRANT SELECT ON national_rate TO cendekia_app;
GRANT SELECT, INSERT ON school_rate, component, setup, setup_amount, run, slip TO cendekia_app;
GRANT UPDATE (accident_rate, pension_ceiling, minimum_wage, source, recorded_by, version) ON school_rate TO cendekia_app;
GRANT UPDATE (name, archived, version) ON component TO cendekia_app;
GRANT UPDATE (tax_status, permanent, health, accident, old_age, pension, opening_year, opening_months, opening_gross,
    opening_pension, opening_zakat, opening_tax, recorded_by, version) ON setup TO cendekia_app;
GRANT DELETE ON setup_amount, slip TO cendekia_app;
GRANT UPDATE (state, submitted_by, decided_by, note, paid_on, version) ON run TO cendekia_app;

-- +goose Down
DROP TABLE slip, run, setup_amount, setup, component, school_rate, national_rate;
DROP FUNCTION slip_of_draft();
REVOKE USAGE ON SCHEMA payroll FROM cendekia_app;
