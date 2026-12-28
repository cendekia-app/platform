-- +goose Up
-- A conversation between one guardian and the homeroom teacher of one child, for as long as the child is in that class
-- (0037). Each side keeps when it last looked; the other side never learns it.
CREATE TABLE guardian_thread (
    id               uuid PRIMARY KEY,
    unit_id          uuid NOT NULL DEFAULT tenancy.current_unit(),
    student_id       uuid NOT NULL,
    guardian_id      uuid NOT NULL,
    teacher_id       uuid NOT NULL,
    class_group_id   uuid NOT NULL,
    guardian_seen_at timestamptz,
    teacher_seen_at  timestamptz,
    created_at       timestamptz NOT NULL,
    UNIQUE (unit_id, id),
    UNIQUE (unit_id, student_id, guardian_id, teacher_id, class_group_id)
);
CREATE INDEX guardian_thread_teacher ON guardian_thread (unit_id, teacher_id, class_group_id);

CREATE TABLE guardian_message (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    thread_id      uuid NOT NULL,
    author         text NOT NULL CHECK (author IN ('guardian', 'teacher')),
    body           text NOT NULL CHECK (length(body) BETWEEN 1 AND 2000),
    sent_at        timestamptz NOT NULL,
    reaches_at     timestamptz NOT NULL,
    UNIQUE (unit_id, id),
    FOREIGN KEY (unit_id, thread_id) REFERENCES guardian_thread (unit_id, id),
    CHECK (reaches_at >= sent_at),
    CHECK (author = 'guardian' OR reaches_at = sent_at)
);
CREATE INDEX guardian_message_newest ON guardian_message (unit_id, thread_id, reaches_at DESC, id DESC);

-- A guardian retries in the child's scope even if the class or teacher changed.
-- A teacher names the child and guardian in the request. No message text is copied here.
CREATE TABLE message_submission (
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    author         text NOT NULL CHECK (author IN ('guardian', 'teacher')),
    author_id      uuid NOT NULL,
    child_id       uuid,
    submission_key text NOT NULL CHECK (length(submission_key) BETWEEN 1 AND 64),
    request_hash   bytea NOT NULL CHECK (octet_length(request_hash) = 32),
    message_id     uuid NOT NULL,
    sent_at        timestamptz NOT NULL,
    reaches_at     timestamptz NOT NULL,
    CHECK ((author = 'guardian') = (child_id IS NOT NULL)),
    UNIQUE NULLS NOT DISTINCT (unit_id, author, author_id, child_id, submission_key),
    FOREIGN KEY (unit_id, message_id) REFERENCES guardian_message (unit_id, id) DEFERRABLE INITIALLY DEFERRED
);

ALTER TABLE message_submission ENABLE ROW LEVEL SECURITY;
ALTER TABLE message_submission FORCE ROW LEVEL SECURITY;
CREATE POLICY message_submission_teacher ON message_submission TO cendekia_app
    USING (unit_id = (SELECT tenancy.current_unit()) AND author = 'teacher')
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()) AND author = 'teacher');
CREATE POLICY message_submission_guardian ON message_submission TO cendekia_family
    USING (unit_id = (SELECT tenancy.family_unit()) AND author = 'guardian'
        AND author_id = (SELECT tenancy.family_guardian()) AND child_id = (SELECT tenancy.family_child()))
    WITH CHECK (unit_id = (SELECT tenancy.family_unit()) AND author = 'guardian'
        AND author_id = (SELECT tenancy.family_guardian()) AND child_id = (SELECT tenancy.family_child()));
GRANT SELECT, INSERT, UPDATE (request_hash, message_id, sent_at, reaches_at) ON message_submission TO cendekia_app, cendekia_family;

-- Which guardian opened an announcement, once.
CREATE TABLE announcement_opening (
    unit_id         uuid NOT NULL DEFAULT tenancy.current_unit(),
    announcement_id uuid NOT NULL,
    guardian_id     uuid NOT NULL,
    opened_at       timestamptz NOT NULL,
    PRIMARY KEY (unit_id, announcement_id, guardian_id),
    FOREIGN KEY (unit_id, announcement_id) REFERENCES announcement (unit_id, id)
);

ALTER TABLE guardian_thread ENABLE ROW LEVEL SECURITY;
ALTER TABLE guardian_thread FORCE ROW LEVEL SECURITY;
ALTER TABLE guardian_message ENABLE ROW LEVEL SECURITY;
ALTER TABLE guardian_message FORCE ROW LEVEL SECURITY;
ALTER TABLE announcement_opening ENABLE ROW LEVEL SECURITY;
ALTER TABLE announcement_opening FORCE ROW LEVEL SECURITY;

-- Conversations are private, so a scope that only reads, such as the board's, gets none of them.
CREATE POLICY guardian_thread_tenant ON guardian_thread TO cendekia_app
    USING (unit_id = (SELECT tenancy.current_unit())) WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
CREATE POLICY guardian_message_tenant ON guardian_message TO cendekia_app
    USING (unit_id = (SELECT tenancy.current_unit())) WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
CREATE POLICY announcement_opening_tenant ON announcement_opening FOR SELECT TO cendekia_app
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]));
GRANT SELECT, INSERT, UPDATE (teacher_seen_at) ON guardian_thread TO cendekia_app;
GRANT SELECT, INSERT ON guardian_message TO cendekia_app;
GRANT SELECT ON announcement_opening TO cendekia_app;

-- A guardian has only their own conversation about the child of the request, in the class the child is in today.
CREATE POLICY guardian_thread_family ON guardian_thread TO cendekia_family
    USING (unit_id = (SELECT tenancy.family_unit()) AND student_id = (SELECT tenancy.family_child())
        AND guardian_id = (SELECT tenancy.family_guardian()) AND class_group_id = (SELECT tenancy.family_class()))
    WITH CHECK (unit_id = (SELECT tenancy.family_unit()) AND student_id = (SELECT tenancy.family_child())
        AND guardian_id = (SELECT tenancy.family_guardian()) AND class_group_id = (SELECT tenancy.family_class()));
GRANT SELECT (id, unit_id, student_id, guardian_id, teacher_id, class_group_id, guardian_seen_at),
    INSERT (id, unit_id, student_id, guardian_id, teacher_id, class_group_id, created_at),
    UPDATE (guardian_seen_at) ON guardian_thread TO cendekia_family;
CREATE POLICY guardian_message_family_read ON guardian_message FOR SELECT TO cendekia_family
    USING (unit_id = (SELECT tenancy.family_unit()) AND thread_id IN (SELECT t.id FROM communication.guardian_thread t));
CREATE POLICY guardian_message_family_write ON guardian_message FOR INSERT TO cendekia_family
    WITH CHECK (unit_id = (SELECT tenancy.family_unit()) AND author = 'guardian'
        AND thread_id IN (SELECT t.id FROM communication.guardian_thread t));
GRANT SELECT, INSERT ON guardian_message TO cendekia_family;
CREATE POLICY announcement_opening_family_read ON announcement_opening FOR SELECT TO cendekia_family
    USING (unit_id = (SELECT tenancy.family_unit()) AND guardian_id = (SELECT tenancy.family_guardian()));
CREATE POLICY announcement_opening_family_write ON announcement_opening FOR INSERT TO cendekia_family
    WITH CHECK (unit_id = (SELECT tenancy.family_unit()) AND guardian_id = (SELECT tenancy.family_guardian())
        AND announcement_id IN (SELECT a.id FROM communication.announcement a));
GRANT SELECT, INSERT ON announcement_opening TO cendekia_family;

-- +goose Down
DROP TABLE announcement_opening, message_submission, guardian_message, guardian_thread;
