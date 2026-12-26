-- +goose Up
-- When a pupil leaves, the account keeps the day, the status entry and the class until its money is handed back.
ALTER TABLE savings_account
    ADD COLUMN left_on date,
    ADD COLUMN left_entry_id uuid,
    ADD COLUMN left_reason text CHECK (left_reason IN ('graduated','withdrawn','transferred_out')),
    ADD COLUMN left_class_id uuid,
    ADD COLUMN left_at timestamptz,
    ADD CONSTRAINT savings_account_left_check CHECK (num_nonnulls(left_on, left_entry_id, left_reason, left_at) IN (0, 4)),
    ADD CONSTRAINT savings_account_left_class_check CHECK (left_class_id IS NULL OR left_on IS NOT NULL);
GRANT UPDATE (left_on, left_entry_id, left_reason, left_class_id, left_at) ON savings_account TO cendekia_app;
CREATE INDEX savings_account_left ON savings_account (unit_id, left_at) WHERE left_on IS NOT NULL AND status <> 'closed';

CREATE TABLE payout_batch (
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    id uuid PRIMARY KEY,
    pay_on date NOT NULL,
    status text NOT NULL DEFAULT 'waiting' CHECK (status IN ('waiting','open','closed','rejected','cancelled')),
    requested_by uuid NOT NULL,
    requested_at timestamptz NOT NULL,
    decided_by uuid CHECK (decided_by <> requested_by),
    decided_at timestamptz,
    ended_by uuid,
    ended_at timestamptz,
    reason text CHECK (length(reason) BETWEEN 3 AND 200),
    version integer NOT NULL DEFAULT 1 CHECK (version > 0),
    UNIQUE (unit_id, id),
    CHECK ((decided_by IS NULL) = (decided_at IS NULL)),
    CHECK ((ended_by IS NULL) = (ended_at IS NULL)),
    CHECK (status NOT IN ('open','closed','rejected') OR decided_by IS NOT NULL),
    CHECK ((status IN ('closed','cancelled')) = (ended_by IS NOT NULL)),
    CHECK (status <> 'rejected' OR reason IS NOT NULL)
);
CREATE INDEX payout_batch_running ON payout_batch (unit_id, pay_on) WHERE status IN ('waiting','open');

CREATE TABLE payout_batch_class (
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    batch_id uuid NOT NULL,
    class_group_id uuid NOT NULL,
    PRIMARY KEY (unit_id, batch_id, class_group_id),
    FOREIGN KEY (unit_id, batch_id) REFERENCES payout_batch (unit_id, id)
);

CREATE TABLE payout (
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    id uuid PRIMARY KEY,
    batch_id uuid,
    account_id uuid NOT NULL,
    student_id uuid NOT NULL,
    class_group_id uuid,
    reason text NOT NULL CHECK (reason IN ('scheduled','graduated','withdrawn','transferred_out')),
    amount bigint NOT NULL CHECK (amount BETWEEN 1 AND 1000000000000),
    paid_from_account_id uuid NOT NULL,
    posting_date date NOT NULL,
    journal_id uuid NOT NULL,
    receipt_number text NOT NULL,
    guardian_id uuid NOT NULL,
    paid_by uuid NOT NULL,
    paid_at timestamptz NOT NULL,
    closed_account boolean NOT NULL,
    UNIQUE (unit_id, id),
    UNIQUE (unit_id, batch_id, account_id),
    UNIQUE (unit_id, journal_id),
    UNIQUE (unit_id, receipt_number),
    CHECK (reason <> 'scheduled' OR batch_id IS NOT NULL),
    FOREIGN KEY (unit_id, batch_id) REFERENCES payout_batch (unit_id, id),
    FOREIGN KEY (unit_id, account_id) REFERENCES savings_account (unit_id, id),
    FOREIGN KEY (unit_id, paid_from_account_id) REFERENCES ledger_account (unit_id, id),
    FOREIGN KEY (unit_id, journal_id) REFERENCES ledger_journal (unit_id, id)
);
CREATE INDEX payout_account ON payout (unit_id, account_id);

CREATE TABLE payout_pin_failure (
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    id uuid PRIMARY KEY,
    account_id uuid NOT NULL,
    guardian_id uuid NOT NULL,
    desk_staff_id uuid NOT NULL,
    outcome text NOT NULL CHECK (outcome IN ('incorrect','locked','not_set')),
    at timestamptz NOT NULL,
    FOREIGN KEY (unit_id, account_id) REFERENCES savings_account (unit_id, id)
);
CREATE INDEX payout_pin_failure_staff ON payout_pin_failure (unit_id, desk_staff_id, at);

ALTER TABLE payout_batch ENABLE ROW LEVEL SECURITY;
ALTER TABLE payout_batch FORCE ROW LEVEL SECURITY;
CREATE POLICY payout_batch_tenant ON payout_batch
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT, UPDATE (status, decided_by, decided_at, ended_by, ended_at, reason, version) ON payout_batch TO cendekia_app;

ALTER TABLE payout_batch_class ENABLE ROW LEVEL SECURITY;
ALTER TABLE payout_batch_class FORCE ROW LEVEL SECURITY;
CREATE POLICY payout_batch_class_tenant ON payout_batch_class
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT ON payout_batch_class TO cendekia_app;

ALTER TABLE payout ENABLE ROW LEVEL SECURITY;
ALTER TABLE payout FORCE ROW LEVEL SECURITY;
CREATE POLICY payout_tenant ON payout
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT ON payout TO cendekia_app;

ALTER TABLE payout_pin_failure ENABLE ROW LEVEL SECURITY;
ALTER TABLE payout_pin_failure FORCE ROW LEVEL SECURITY;
CREATE POLICY payout_pin_failure_tenant ON payout_pin_failure
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT ON payout_pin_failure TO cendekia_app;

-- A pupil's return can be delivered before the departure it reverses.
CREATE TABLE savings_reinstatement (
    unit_id    uuid NOT NULL DEFAULT tenancy.current_unit(),
    student_id uuid NOT NULL,
    entry_id   uuid NOT NULL,
    PRIMARY KEY (unit_id, student_id, entry_id)
);

ALTER TABLE savings_reinstatement ENABLE ROW LEVEL SECURITY;
ALTER TABLE savings_reinstatement FORCE ROW LEVEL SECURITY;
CREATE POLICY savings_reinstatement_tenant ON savings_reinstatement
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT ON savings_reinstatement TO cendekia_app;

-- +goose Down
DROP TABLE savings_reinstatement, payout_pin_failure, payout, payout_batch_class, payout_batch;
ALTER TABLE savings_account
    DROP COLUMN left_on, DROP COLUMN left_entry_id, DROP COLUMN left_reason, DROP COLUMN left_class_id, DROP COLUMN left_at;
