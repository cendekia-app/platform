-- +goose Up
CREATE TABLE handover (
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    id uuid PRIMARY KEY,
    custody_account_id uuid NOT NULL,
    holder_staff_id uuid NOT NULL,
    created_by uuid NOT NULL,
    business_date date NOT NULL,
    status text NOT NULL DEFAULT 'open' CHECK (status IN ('open','disputed','cancelled','closed','closed_short','closed_over')),
    expected_amount bigint NOT NULL CHECK (expected_amount >= 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    closed_at timestamptz,
    version integer NOT NULL DEFAULT 1,
    correction_count integer NOT NULL DEFAULT 0,
    note text NOT NULL DEFAULT '' CHECK (length(note) <= 200),
    journal_id uuid,
    UNIQUE (unit_id,id),
    FOREIGN KEY (unit_id,custody_account_id) REFERENCES ledger_account(unit_id,id),
    FOREIGN KEY (unit_id,journal_id) REFERENCES ledger_journal(unit_id,id)
);

ALTER TABLE handover ENABLE ROW LEVEL SECURITY;
ALTER TABLE handover FORCE ROW LEVEL SECURITY;
CREATE POLICY handover_tenant ON handover
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT, UPDATE (status, expected_amount, version, closed_at, correction_count, journal_id) ON handover TO cendekia_app;

CREATE UNIQUE INDEX handover_pending ON handover(unit_id,custody_account_id) WHERE status IN ('open','disputed');
CREATE INDEX handover_holder ON handover(unit_id,holder_staff_id,id);
CREATE INDEX handover_day ON handover(unit_id,business_date,status);
CREATE INDEX handover_created ON handover(unit_id,created_at DESC,id DESC);
ALTER TABLE idempotency ADD COLUMN request_hash bytea, ADD COLUMN response jsonb;

-- +goose Down
ALTER TABLE idempotency DROP COLUMN response, DROP COLUMN request_hash;
DROP TABLE handover;
