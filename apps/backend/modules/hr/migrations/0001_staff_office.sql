-- +goose Up
-- Staff are named by ID only. The people module knows the name.
CREATE TABLE employment (
    unit_id     uuid NOT NULL DEFAULT tenancy.current_unit(),
    staff_id    uuid NOT NULL,
    status      text NOT NULL CHECK (status IN ('permanent', 'contract', 'honorary', 'civil_servant')),
    joined_on   date,
    education   text NOT NULL DEFAULT '' CHECK (education IN ('', 'sma', 'diploma', 's1', 's2', 's3')),
    certified   boolean NOT NULL DEFAULT false,
    recorded_by uuid NOT NULL,
    version     integer NOT NULL CHECK (version > 1),
    PRIMARY KEY (unit_id, staff_id)
);

CREATE TABLE contract (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    staff_id       uuid NOT NULL,
    kind           text NOT NULL CHECK (kind IN ('contract', 'decree')),
    number         text NOT NULL DEFAULT '' CHECK (length(number) <= 100),
    duty           text NOT NULL DEFAULT '' CHECK (length(duty) <= 150),
    starts_on      date NOT NULL,
    ends_on        date CHECK (ends_on >= starts_on),
    ended_on       date CHECK (ended_on >= starts_on AND (ends_on IS NULL OR ended_on <= ends_on)),
    end_reason     text NOT NULL DEFAULT '' CHECK (length(end_reason) <= 300),
    recorded_by    uuid NOT NULL,
    submission_key text NOT NULL,
    version        integer NOT NULL DEFAULT 1 CHECK (version > 0),
    -- FR-003 and FR-004: a contract always ends, within five years.
    CHECK (kind = 'decree' OR (ends_on IS NOT NULL AND ends_on < starts_on + interval '5 years')),
    CHECK ((ended_on IS NULL) = (end_reason = '')),
    UNIQUE (unit_id, recorded_by, submission_key)
);
CREATE INDEX contract_of_staff ON contract (unit_id, staff_id, starts_on);

CREATE TABLE leave_rules (
    unit_id      uuid PRIMARY KEY DEFAULT tenancy.current_unit(),
    annual_days  smallint NOT NULL CHECK (annual_days BETWEEN 12 AND 60),
    after_months smallint NOT NULL CHECK (after_months BETWEEN 0 AND 12),
    version      integer NOT NULL CHECK (version > 0)
);

CREATE TABLE leave (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    staff_id       uuid NOT NULL,
    kind           text NOT NULL CHECK (kind IN ('annual', 'sick', 'birth', 'family', 'pilgrimage', 'unpaid', 'other')),
    starts_on      date NOT NULL,
    ends_on        date NOT NULL CHECK (ends_on >= starts_on),
    days           smallint NOT NULL CHECK (days > 0 AND days <= ends_on - starts_on + 1),
    reason         text NOT NULL CHECK (length(reason) BETWEEN 1 AND 500),
    substitute     text NOT NULL DEFAULT '' CHECK (length(substitute) <= 150),
    state          text NOT NULL DEFAULT 'requested' CHECK (state IN ('requested', 'approved', 'declined', 'revoked', 'withdrawn')),
    requested_by   uuid NOT NULL,
    submission_key text NOT NULL,
    decided_by     uuid,
    note           text NOT NULL DEFAULT '' CHECK (length(note) <= 300),
    version        integer NOT NULL DEFAULT 1 CHECK (version > 0),
    -- FR-010: nobody decides on what they recorded, and a refusal says why.
    CHECK (decided_by <> requested_by),
    CHECK ((decided_by IS NULL) = (state IN ('requested', 'withdrawn'))),
    CHECK (state NOT IN ('declined', 'revoked') OR note <> ''),
    UNIQUE (unit_id, requested_by, submission_key)
);
CREATE INDEX leave_of_staff ON leave (unit_id, staff_id, ends_on);
CREATE INDEX leave_by_state ON leave (unit_id, state, id);

-- +goose StatementBegin
DO $$
DECLARE t text;
BEGIN
    FOREACH t IN ARRAY ARRAY['employment', 'contract', 'leave_rules', 'leave'] LOOP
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

GRANT USAGE ON SCHEMA hr TO cendekia_app;
GRANT SELECT, INSERT ON employment, contract, leave_rules, leave TO cendekia_app;
GRANT UPDATE (status, joined_on, education, certified, recorded_by, version) ON employment TO cendekia_app;
GRANT UPDATE (kind, number, duty, starts_on, ends_on, ended_on, end_reason, version) ON contract TO cendekia_app;
GRANT UPDATE (annual_days, after_months, version) ON leave_rules TO cendekia_app;
GRANT UPDATE (state, note, decided_by, version) ON leave TO cendekia_app;

-- +goose Down
DROP TABLE leave, leave_rules, contract, employment;
REVOKE USAGE ON SCHEMA hr FROM cendekia_app;
