-- +goose Up
CREATE TABLE aid_record (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    student_id     uuid NOT NULL,
    source         text NOT NULL CHECK (source IN ('kemendikdasmen', 'kemenag')),
    period         text NOT NULL CHECK (length(period) BETWEEN 1 AND 50),
    ground         text NOT NULL CHECK (length(ground) BETWEEN 1 AND 160),
    proposed_on    date NOT NULL,
    decision       text NOT NULL CHECK (decision IN ('pending', 'awarded', 'declined')),
    decided_on     date CHECK (decided_on >= proposed_on),
    amount         bigint CHECK (amount > 0),
    active_on      date,
    received_on    date CHECK (received_on >= decided_on),
    recorded_by    uuid NOT NULL,
    submission_key text NOT NULL,
    request_hash   bytea NOT NULL,
    created_at     timestamptz NOT NULL DEFAULT now(),
    version        integer NOT NULL DEFAULT 1 CHECK (version > 0),
    CHECK ((decision = 'pending') = (decided_on IS NULL)),
    CHECK ((decision = 'awarded') = (amount IS NOT NULL)),
    CHECK (received_on IS NULL OR decision = 'awarded'),
    UNIQUE (unit_id, recorded_by, submission_key)
);
CREATE UNIQUE INDEX aid_record_pupil_period ON aid_record (unit_id, student_id, source, lower(period));
CREATE INDEX aid_record_newest ON aid_record (unit_id, id DESC);

-- Who receives aid tells what a family earns: the unit itself only, so no foundation scope reads it, and only in a
-- transaction that affairs opened for the register.
ALTER TABLE aid_record ENABLE ROW LEVEL SECURITY;
ALTER TABLE aid_record FORCE ROW LEVEL SECURITY;
CREATE POLICY aid_record_tenant ON aid_record
    USING (unit_id = (SELECT tenancy.current_unit())) WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
CREATE POLICY aid_record_register ON aid_record AS RESTRICTIVE
    USING ((SELECT current_setting('affairs.aid', true)) = 'on')
    WITH CHECK ((SELECT current_setting('affairs.aid', true)) = 'on');
GRANT SELECT, INSERT ON aid_record TO cendekia_app;
GRANT UPDATE (ground, proposed_on, decision, decided_on, amount, active_on, received_on, version) ON aid_record TO cendekia_app;

-- +goose Down
DROP TABLE aid_record;
