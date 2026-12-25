-- +goose Up
-- How a foundation governs its schools (spec 0055). unit_id is always the office. A row about one school names it in school_id.

-- What the deed of the foundation says. members lists the people in its organs.
CREATE TABLE foundation_profile (
    unit_id        uuid PRIMARY KEY DEFAULT tenancy.current_unit(),
    foundation_id  uuid NOT NULL DEFAULT tenancy.current_foundation(),
    deed_number    text NOT NULL DEFAULT '' CHECK (length(deed_number) <= 100),
    deed_on        date,
    decree_number  text NOT NULL DEFAULT '' CHECK (length(decree_number) <= 100),
    decree_on      date,
    tax_number     text NOT NULL DEFAULT '' CHECK (tax_number ~ '^([0-9]{15,16})?$'),
    address        text NOT NULL DEFAULT '' CHECK (length(address) <= 500),
    phone          text NOT NULL DEFAULT '' CHECK (length(phone) <= 30),
    email          text NOT NULL DEFAULT '' CHECK (length(email) <= 200),
    website        text NOT NULL DEFAULT '' CHECK (length(website) <= 200),
    members        jsonb NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(members) = 'array' AND jsonb_array_length(members) <= 50),
    version        integer NOT NULL DEFAULT 1 CHECK (version > 0)
);

CREATE TABLE policy (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    foundation_id  uuid NOT NULL DEFAULT tenancy.current_foundation(),
    title          text NOT NULL CHECK (length(title) BETWEEN 1 AND 200),
    number         text NOT NULL DEFAULT '' CHECK (length(number) <= 100),
    body           text NOT NULL CHECK (length(body) BETWEEN 1 AND 20000),
    starts_on      date NOT NULL,
    state          text NOT NULL DEFAULT 'draft' CHECK (state IN ('draft', 'issued', 'withdrawn')),
    issued_on      date,
    reason         text NOT NULL DEFAULT '' CHECK (length(reason) <= 500),
    submission_key text NOT NULL,
    version        integer NOT NULL DEFAULT 1 CHECK (version > 0),
    CHECK (state <> 'issued' OR issued_on IS NOT NULL),
    CHECK ((state = 'withdrawn') = (reason <> '')),
    UNIQUE (id, unit_id),
    CONSTRAINT policy_key UNIQUE (unit_id, submission_key)
);

-- One row for each unit a policy went to. confirmed_on is the day its principal said that they read it.
CREATE TABLE policy_unit (
    policy_id     uuid NOT NULL,
    unit_id       uuid NOT NULL DEFAULT tenancy.current_unit(),
    foundation_id uuid NOT NULL DEFAULT tenancy.current_foundation(),
    school_id     uuid NOT NULL CHECK (school_id <> unit_id),
    confirmed_on  date,
    confirmed_by  uuid,
    CHECK ((confirmed_on IS NULL) = (confirmed_by IS NULL)),
    PRIMARY KEY (policy_id, school_id),
    FOREIGN KEY (policy_id, unit_id) REFERENCES policy (id, unit_id)
);
CREATE INDEX policy_unit_school ON policy_unit (school_id);

CREATE TABLE audit (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    foundation_id  uuid NOT NULL DEFAULT tenancy.current_foundation(),
    school_id      uuid NOT NULL CHECK (school_id <> unit_id),
    subject        text NOT NULL CHECK (length(subject) BETWEEN 1 AND 200),
    checked_from   date NOT NULL,
    checked_to     date NOT NULL CHECK (checked_to >= checked_from),
    starts_on      date NOT NULL,
    ends_on        date NOT NULL CHECK (ends_on >= starts_on),
    lead           text NOT NULL CHECK (length(lead) BETWEEN 1 AND 200),
    closed_on      date,
    conclusion     text NOT NULL DEFAULT '' CHECK (length(conclusion) <= 5000),
    submission_key text NOT NULL,
    version        integer NOT NULL DEFAULT 1 CHECK (version > 0),
    CHECK ((closed_on IS NULL) = (conclusion = '')),
    UNIQUE (id, unit_id, school_id),
    CONSTRAINT audit_key UNIQUE (unit_id, submission_key)
);
CREATE INDEX audit_school ON audit (school_id);

-- sent_on is the day the school got it. Before that the school does not see the row at all.
CREATE TABLE finding (
    id             uuid PRIMARY KEY,
    audit_id       uuid NOT NULL,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    foundation_id  uuid NOT NULL DEFAULT tenancy.current_foundation(),
    school_id      uuid NOT NULL,
    title          text NOT NULL CHECK (length(title) BETWEEN 1 AND 200),
    condition      text NOT NULL CHECK (length(condition) BETWEEN 1 AND 3000),
    criterion      text NOT NULL CHECK (length(criterion) BETWEEN 1 AND 3000),
    cause          text NOT NULL DEFAULT '' CHECK (length(cause) <= 3000),
    effect         text NOT NULL DEFAULT '' CHECK (length(effect) <= 3000),
    recommendation text NOT NULL CHECK (length(recommendation) BETWEEN 1 AND 3000),
    weight         text NOT NULL CHECK (weight IN ('low', 'medium', 'high')),
    due_on         date NOT NULL,
    state          text NOT NULL DEFAULT 'draft' CHECK (state IN ('draft', 'sent', 'answered', 'accepted', 'withdrawn')),
    sent_on        date,
    answer         text NOT NULL DEFAULT '' CHECK (length(answer) <= 3000),
    answered_on    date,
    reason         text NOT NULL DEFAULT '' CHECK (length(reason) <= 500),
    submission_key text NOT NULL,
    version        integer NOT NULL DEFAULT 1 CHECK (version > 0),
    CHECK (state IN ('draft', 'withdrawn') OR sent_on IS NOT NULL),
    CHECK (state NOT IN ('answered', 'accepted') OR (answer <> '' AND answered_on IS NOT NULL)),
    CHECK (state <> 'withdrawn' OR reason <> ''),
    FOREIGN KEY (audit_id, unit_id, school_id) REFERENCES audit (id, unit_id, school_id),
    CONSTRAINT finding_key UNIQUE (unit_id, submission_key)
);
CREATE INDEX finding_audit ON finding (audit_id);
CREATE INDEX finding_school ON finding (school_id);

-- Both sides may update a row, and a column grant cannot tell them apart. So the text of what was sent is fixed here.
-- +goose StatementBegin
CREATE FUNCTION keep_sent_text() RETURNS trigger LANGUAGE plpgsql SET search_path = pg_catalog AS $$
BEGIN
    IF TG_TABLE_NAME = 'policy' THEN
        IF OLD.state <> 'draft' AND (NEW.title, NEW.number, NEW.body, NEW.starts_on) IS DISTINCT FROM (OLD.title, OLD.number, OLD.body, OLD.starts_on) THEN
            RAISE EXCEPTION 'an issued policy keeps its text' USING ERRCODE = 'check_violation';
        END IF;
    ELSIF OLD.state <> 'draft' AND (NEW.title, NEW.condition, NEW.criterion, NEW.cause, NEW.effect, NEW.recommendation, NEW.weight, NEW.due_on)
        IS DISTINCT FROM (OLD.title, OLD.condition, OLD.criterion, OLD.cause, OLD.effect, OLD.recommendation, OLD.weight, OLD.due_on) THEN
        RAISE EXCEPTION 'a sent finding keeps its text' USING ERRCODE = 'check_violation';
    END IF;
    RETURN NEW;
END $$;
-- +goose StatementEnd
CREATE TRIGGER policy_text BEFORE UPDATE ON policy FOR EACH ROW EXECUTE FUNCTION keep_sent_text();
CREATE TRIGGER finding_text BEFORE UPDATE ON finding FOR EACH ROW EXECUTE FUNCTION keep_sent_text();

ALTER TABLE foundation_profile ENABLE ROW LEVEL SECURITY;
ALTER TABLE foundation_profile FORCE ROW LEVEL SECURITY;
ALTER TABLE policy ENABLE ROW LEVEL SECURITY;
ALTER TABLE policy FORCE ROW LEVEL SECURITY;
ALTER TABLE policy_unit ENABLE ROW LEVEL SECURITY;
ALTER TABLE policy_unit FORCE ROW LEVEL SECURITY;
ALTER TABLE audit ENABLE ROW LEVEL SECURITY;
ALTER TABLE audit FORCE ROW LEVEL SECURITY;
ALTER TABLE finding ENABLE ROW LEVEL SECURITY;
ALTER TABLE finding FORCE ROW LEVEL SECURITY;

-- The office owns every row.
CREATE POLICY office ON foundation_profile USING
    (unit_id = (SELECT tenancy.current_unit()) AND foundation_id = (SELECT tenancy.current_foundation()));
CREATE POLICY office ON policy USING
    (unit_id = (SELECT tenancy.current_unit()) AND foundation_id = (SELECT tenancy.current_foundation()));
CREATE POLICY office ON policy_unit USING
    (unit_id = (SELECT tenancy.current_unit()) AND foundation_id = (SELECT tenancy.current_foundation()));
CREATE POLICY office ON audit USING
    (unit_id = (SELECT tenancy.current_unit()) AND foundation_id = (SELECT tenancy.current_foundation()));
CREATE POLICY office ON finding USING
    (unit_id = (SELECT tenancy.current_unit()) AND foundation_id = (SELECT tenancy.current_foundation()));

-- The board only reads, so its scope has no current unit. Reading goes by the units a caller may read.
CREATE POLICY office_reads ON foundation_profile FOR SELECT USING
    (unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]) AND foundation_id = (SELECT tenancy.current_foundation()));
CREATE POLICY office_reads ON policy FOR SELECT USING
    (unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]) AND foundation_id = (SELECT tenancy.current_foundation()));
CREATE POLICY office_reads ON policy_unit FOR SELECT USING
    (unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]) AND foundation_id = (SELECT tenancy.current_foundation()));
CREATE POLICY office_reads ON audit FOR SELECT USING
    (unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]) AND foundation_id = (SELECT tenancy.current_foundation()));
CREATE POLICY office_reads ON finding FOR SELECT USING
    (unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]) AND foundation_id = (SELECT tenancy.current_foundation()));

-- A school reads what concerns it, and writes its confirmation and its answers.
CREATE POLICY school_reads ON policy_unit FOR SELECT USING
    (school_id = ANY ((SELECT tenancy.readable_units())::uuid[]) AND foundation_id = (SELECT tenancy.current_foundation()));
CREATE POLICY school_confirms ON policy_unit FOR UPDATE USING
    (school_id = (SELECT tenancy.current_unit()) AND foundation_id = (SELECT tenancy.current_foundation()) AND confirmed_on IS NULL)
    WITH CHECK (school_id = (SELECT tenancy.current_unit()) AND confirmed_on IS NOT NULL);
CREATE POLICY school_reads ON policy FOR SELECT USING
    (foundation_id = (SELECT tenancy.current_foundation()) AND id IN
        (SELECT u.policy_id FROM policy_unit u WHERE u.school_id = ANY ((SELECT tenancy.readable_units())::uuid[])));
CREATE POLICY school_reads ON audit FOR SELECT USING
    (school_id = ANY ((SELECT tenancy.readable_units())::uuid[]) AND foundation_id = (SELECT tenancy.current_foundation()));
CREATE POLICY school_reads ON finding FOR SELECT USING
    (school_id = ANY ((SELECT tenancy.readable_units())::uuid[]) AND foundation_id = (SELECT tenancy.current_foundation()) AND sent_on IS NOT NULL);
CREATE POLICY school_answers ON finding FOR UPDATE USING
    (school_id = (SELECT tenancy.current_unit()) AND foundation_id = (SELECT tenancy.current_foundation()) AND state = 'sent')
    WITH CHECK (school_id = (SELECT tenancy.current_unit()) AND state = 'answered');

GRANT USAGE ON SCHEMA consolidation TO cendekia_app;
GRANT SELECT, INSERT ON foundation_profile, policy, policy_unit, audit, finding TO cendekia_app;
GRANT UPDATE (deed_number, deed_on, decree_number, decree_on, tax_number, address, phone, email, website, members, version) ON foundation_profile TO cendekia_app;
GRANT UPDATE (title, number, body, starts_on, state, issued_on, reason, version) ON policy TO cendekia_app;
GRANT UPDATE (confirmed_on, confirmed_by) ON policy_unit TO cendekia_app;
GRANT UPDATE (subject, checked_from, checked_to, starts_on, ends_on, lead, closed_on, conclusion, version) ON audit TO cendekia_app;
GRANT UPDATE (title, condition, criterion, cause, effect, recommendation, weight, due_on, state, sent_on, answer, answered_on, reason, version) ON finding TO cendekia_app;

-- +goose Down
DROP TABLE finding, audit, policy_unit, policy, foundation_profile;
DROP FUNCTION keep_sent_text();
REVOKE USAGE ON SCHEMA consolidation FROM cendekia_app;
