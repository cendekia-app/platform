-- +goose Up
-- Requests of schools that want to join (spec 0052), and which plans they may see.
ALTER TABLE plan ADD COLUMN published boolean NOT NULL DEFAULT false;

CREATE FUNCTION current_applicant() RETURNS text LANGUAGE sql STABLE
    AS $$ SELECT nullif(current_setting('billing.applicant', true), '') $$;

CREATE TABLE signup (
    id              uuid PRIMARY KEY,
    applicant       text NOT NULL CHECK (applicant ~ '^[0-9a-f]{64}$'),
    state           text NOT NULL DEFAULT 'submitted' CHECK (state IN ('submitted', 'accepted', 'declined', 'cancelled')),
    foundation_name text NOT NULL CHECK (length(foundation_name) BETWEEN 1 AND 200),
    plan_code       text NOT NULL REFERENCES plan (code),
    modules         text[] NOT NULL CHECK (cardinality(modules) BETWEEN 1 AND 12),
    note            text CHECK (length(note) BETWEEN 1 AND 500),
    contact_name    text CHECK (length(contact_name) BETWEEN 1 AND 150),
    contact_role    text CHECK (length(contact_role) BETWEEN 1 AND 100),
    contact_phone   text CHECK (contact_phone ~ '^\+62[1-9][0-9]{7,11}$'),
    contact_email   text CHECK (length(contact_email) BETWEEN 3 AND 254),
    foundation_id   uuid,
    decline_reason  text CHECK (length(decline_reason) BETWEEN 10 AND 500),
    decided_by      text,
    decided_at      timestamptz,
    submitted_at    timestamptz NOT NULL,
    version         integer NOT NULL DEFAULT 1 CHECK (version > 0),
    CHECK ((state IN ('declined', 'cancelled')) = (num_nonnulls(contact_name, contact_role, contact_phone, contact_email) = 0)),
    CHECK (num_nonnulls(contact_name, contact_role, contact_phone, contact_email) IN (0, 4)),
    CHECK ((state = 'accepted') = (foundation_id IS NOT NULL)),
    CHECK ((state = 'declined') = (decline_reason IS NOT NULL)),
    CHECK ((state IN ('accepted', 'declined')) = (decided_by IS NOT NULL) AND (decided_by IS NULL) = (decided_at IS NULL)),
    CHECK (note IS NULL OR state IN ('submitted', 'accepted'))
);
CREATE UNIQUE INDEX signup_open_idx ON signup (applicant) WHERE state = 'submitted';
CREATE INDEX signup_applicant_idx ON signup (applicant, id DESC);

CREATE TABLE signup_unit (
    signup_id uuid NOT NULL REFERENCES signup (id),
    position  smallint NOT NULL CHECK (position BETWEEN 1 AND 10),
    name      text NOT NULL CHECK (length(name) BETWEEN 1 AND 200),
    level     text NOT NULL CHECK (level IN ('tk', 'ra', 'sd', 'mi', 'smp', 'mts', 'sma', 'ma', 'smk', 'pesantren', 'mdt_ula', 'mdt_wustha', 'mdt_ulya', 'pkbm', 'lkp')),
    npsn      text CHECK (npsn ~ '^[0-9A-Z]{8}$'),
    nsm       text CHECK (nsm ~ '^[0-9]{12}$'),
    students  integer NOT NULL CHECK (students BETWEEN 1 AND 100000),
    PRIMARY KEY (signup_id, position),
    CHECK (num_nonnulls(npsn, nsm) > 0)
);

ALTER TABLE signup ENABLE ROW LEVEL SECURITY;
ALTER TABLE signup FORCE ROW LEVEL SECURITY;
ALTER TABLE signup_unit ENABLE ROW LEVEL SECURITY;
ALTER TABLE signup_unit FORCE ROW LEVEL SECURITY;

-- The sender reaches only their own requests and changes only an open one. Deciding is the console's alone.
CREATE POLICY signup_own_read ON signup FOR SELECT TO cendekia_app USING (applicant = (SELECT current_applicant()));
CREATE POLICY signup_own_send ON signup FOR INSERT TO cendekia_app
    WITH CHECK (applicant = (SELECT current_applicant()) AND state = 'submitted');
CREATE POLICY signup_own_change ON signup FOR UPDATE TO cendekia_app
    USING (applicant = (SELECT current_applicant()) AND state = 'submitted')
    WITH CHECK (applicant = (SELECT current_applicant()) AND state IN ('submitted', 'cancelled'));
CREATE POLICY signup_unit_own_read ON signup_unit FOR SELECT TO cendekia_app
    USING (EXISTS (SELECT 1 FROM signup s WHERE s.id = signup_id));
CREATE POLICY signup_unit_own_add ON signup_unit FOR INSERT TO cendekia_app
    WITH CHECK (EXISTS (SELECT 1 FROM signup s WHERE s.id = signup_id AND s.state = 'submitted'));
CREATE POLICY signup_unit_own_remove ON signup_unit FOR DELETE TO cendekia_app
    USING (EXISTS (SELECT 1 FROM signup s WHERE s.id = signup_id AND s.state = 'submitted'));
CREATE POLICY signup_console ON signup TO cendekia_console USING ((SELECT tenancy.console_scope()));
CREATE POLICY signup_unit_console ON signup_unit FOR SELECT TO cendekia_console USING ((SELECT tenancy.console_scope()));

GRANT SELECT, INSERT ON signup TO cendekia_app;
GRANT UPDATE (state, foundation_name, plan_code, modules, note, contact_name, contact_role, contact_phone, contact_email, version)
    ON signup TO cendekia_app;
GRANT SELECT, INSERT, DELETE ON signup_unit TO cendekia_app;
GRANT SELECT ON signup, signup_unit TO cendekia_console;
GRANT UPDATE (state, note, contact_name, contact_role, contact_phone, contact_email, foundation_id, decline_reason, decided_by, decided_at, version)
    ON signup TO cendekia_console;

-- +goose Down
DROP TABLE signup_unit, signup;
DROP FUNCTION current_applicant();
ALTER TABLE plan DROP COLUMN published;
