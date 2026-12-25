-- +goose Up
CREATE TABLE lending_rules (
    unit_id        uuid PRIMARY KEY DEFAULT tenancy.current_unit(),
    pupil_books    smallint NOT NULL CHECK (pupil_books BETWEEN 1 AND 50),
    pupil_days     smallint NOT NULL CHECK (pupil_days BETWEEN 1 AND 365),
    pupil_renewals smallint NOT NULL CHECK (pupil_renewals BETWEEN 0 AND 10),
    staff_books    smallint NOT NULL CHECK (staff_books BETWEEN 1 AND 50),
    staff_days     smallint NOT NULL CHECK (staff_days BETWEEN 1 AND 365),
    staff_renewals smallint NOT NULL CHECK (staff_renewals BETWEEN 0 AND 10),
    version        integer NOT NULL CHECK (version > 0)
);

CREATE TABLE book (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    title          text NOT NULL CHECK (length(title) BETWEEN 1 AND 300),
    authors        text NOT NULL DEFAULT '' CHECK (length(authors) <= 300),
    publisher      text NOT NULL DEFAULT '' CHECK (length(publisher) <= 150),
    year           smallint NOT NULL DEFAULT 0 CHECK (year BETWEEN 0 AND 2100),
    isbn           text NOT NULL DEFAULT '' CHECK (length(isbn) <= 32),
    call_number    text NOT NULL DEFAULT '' CHECK (length(call_number) <= 50),
    subject        text NOT NULL DEFAULT '' CHECK (length(subject) <= 200),
    lendable       boolean NOT NULL DEFAULT true,
    recorded_by    uuid NOT NULL,
    submission_key text NOT NULL,
    version        integer NOT NULL DEFAULT 1 CHECK (version > 0),
    UNIQUE (unit_id, id),
    UNIQUE (unit_id, recorded_by, submission_key)
);
CREATE INDEX book_by_title ON book (unit_id, lower(title), id);

CREATE TABLE copy (
    id      uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    book_id uuid NOT NULL,
    code    text NOT NULL CHECK (code ~ '^[A-Z0-9][A-Z0-9./-]{0,31}$'),
    state   text NOT NULL DEFAULT 'available' CHECK (state IN ('available', 'lost', 'damaged', 'withdrawn')),
    version integer NOT NULL DEFAULT 1 CHECK (version > 0),
    UNIQUE (unit_id, id, book_id),
    UNIQUE (unit_id, code),
    FOREIGN KEY (unit_id, book_id) REFERENCES book (unit_id, id)
);
CREATE INDEX copy_of_book ON copy (unit_id, book_id);

-- A loan names its borrower by ID only. The people module knows the name.
CREATE TABLE loan (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    copy_id        uuid NOT NULL,
    book_id        uuid NOT NULL,
    student_id     uuid,
    staff_id       uuid,
    borrowed_on    date NOT NULL,
    due_on         date NOT NULL CHECK (due_on >= borrowed_on),
    renewals       smallint NOT NULL DEFAULT 0 CHECK (renewals >= 0),
    lent_by        uuid NOT NULL,
    submission_key text NOT NULL,
    ended_at       timestamptz,
    outcome        text CHECK (outcome IN ('returned', 'lost')),
    version        integer NOT NULL DEFAULT 1 CHECK (version > 0),
    CHECK (num_nonnulls(student_id, staff_id) = 1),
    CHECK ((ended_at IS NULL) = (outcome IS NULL)),
    UNIQUE (unit_id, lent_by, submission_key),
    FOREIGN KEY (unit_id, copy_id, book_id) REFERENCES copy (unit_id, id, book_id)
);
-- BR-001: a copy is with one person at a time.
CREATE UNIQUE INDEX loan_open_copy ON loan (unit_id, copy_id) WHERE ended_at IS NULL;
CREATE INDEX loan_open_due ON loan (unit_id, due_on, id) WHERE ended_at IS NULL;
CREATE INDEX loan_open_student ON loan (unit_id, student_id) WHERE ended_at IS NULL;
CREATE INDEX loan_open_staff ON loan (unit_id, staff_id) WHERE ended_at IS NULL;

-- +goose StatementBegin
DO $$
DECLARE t text;
BEGIN
    FOREACH t IN ARRAY ARRAY['lending_rules', 'book', 'copy', 'loan'] LOOP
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

GRANT USAGE ON SCHEMA library TO cendekia_app;
GRANT SELECT, INSERT ON lending_rules, book, copy, loan TO cendekia_app;
GRANT UPDATE (pupil_books, pupil_days, pupil_renewals, staff_books, staff_days, staff_renewals, version) ON lending_rules TO cendekia_app;
GRANT UPDATE (title, authors, publisher, year, isbn, call_number, subject, lendable, version) ON book TO cendekia_app;
GRANT UPDATE (state, version) ON copy TO cendekia_app;
GRANT UPDATE (due_on, renewals, ended_at, outcome, version) ON loan TO cendekia_app;

-- +goose Down
DROP TABLE loan, copy, book, lending_rules;
REVOKE USAGE ON SCHEMA library FROM cendekia_app;
