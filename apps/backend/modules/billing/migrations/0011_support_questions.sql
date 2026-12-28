-- +goose Up
-- Questions that staff of a school send from the app (spec 0030). They are support tickets, so there is one queue.
ALTER TABLE support_ticket
    DROP CONSTRAINT support_ticket_channel_check,
    DROP CONSTRAINT support_ticket_reporter_role_check;
ALTER TABLE support_ticket
    ADD COLUMN asked_by uuid,
    ADD COLUMN page text CHECK (page ~ '^/[a-z/-]{0,99}$'),
    ADD CONSTRAINT support_ticket_channel_check CHECK (channel IN ('whatsapp', 'email', 'phone', 'in_person', 'app')),
    ADD CONSTRAINT support_ticket_reporter_role_check CHECK (reporter_role IN ('operator', 'treasurer', 'teller',
        'homeroom_teacher', 'teacher', 'principal', 'foundation_board', 'guardian', 'other')),
    ADD CONSTRAINT support_ticket_asked_check CHECK ((channel = 'app') = (asked_by IS NOT NULL)
        AND (channel <> 'app' OR unit_id IS NOT NULL));
CREATE INDEX support_ticket_asked_idx ON support_ticket (unit_id, asked_by, id DESC) WHERE asked_by IS NOT NULL;

-- A person of a school reaches the tickets they sent themself, in the unit they work in. The grants name columns: what
-- Cendekia writes for itself (incident, resolution, minutes) stays out of reach.
CREATE POLICY support_ticket_asker ON support_ticket TO cendekia_app
    USING (asked_by::text = (SELECT tenancy.current_subject())
        AND (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[])))
    WITH CHECK (channel = 'app' AND asked_by::text = (SELECT tenancy.current_subject()) AND created_by = asked_by
        AND unit_id = (SELECT tenancy.current_unit()) AND foundation_id = (SELECT tenancy.current_foundation()));
GRANT SELECT (id, unit_id, asked_by, summary, page, status, received_at, version),
    INSERT (id, foundation_id, unit_id, channel, category, reporter_role, summary, page, asked_by, received_at, created_by, created_at),
    UPDATE (status, responded_at, first_response_working_minutes, resolved_at, resolution, version)
    ON support_ticket TO cendekia_app;

CREATE TABLE support_message (
    id             uuid PRIMARY KEY,
    ticket_id      uuid NOT NULL REFERENCES support_ticket (id),
    unit_id        uuid NOT NULL,
    from_school    boolean NOT NULL,
    account_id     uuid NOT NULL,
    body           text NOT NULL CHECK (length(body) BETWEEN 1 AND 2000),
    submission_key text NOT NULL CHECK (length(submission_key) BETWEEN 1 AND 64),
    sent_at        timestamptz NOT NULL,
    UNIQUE (ticket_id, account_id, submission_key)
);
CREATE INDEX support_message_ticket_idx ON support_message (ticket_id, sent_at, id);

ALTER TABLE support_message ENABLE ROW LEVEL SECURITY;
ALTER TABLE support_message FORCE ROW LEVEL SECURITY;
CREATE POLICY support_message_asker ON support_message TO cendekia_app
    USING ((unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
        AND EXISTS (SELECT FROM support_ticket t WHERE t.id = ticket_id AND t.unit_id = support_message.unit_id))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()) AND from_school
        AND account_id::text = (SELECT tenancy.current_subject())
        AND EXISTS (SELECT FROM support_ticket t WHERE t.id = ticket_id AND t.unit_id = support_message.unit_id));
CREATE POLICY support_message_console ON support_message TO cendekia_console
    USING ((SELECT tenancy.console_scope())) WITH CHECK ((SELECT tenancy.console_scope()) AND NOT from_school);
GRANT SELECT (id, ticket_id, unit_id, from_school, body, submission_key, sent_at), INSERT ON support_message TO cendekia_app;
GRANT SELECT, INSERT ON support_message TO cendekia_console;

-- +goose Down
DROP TABLE support_message;
DROP POLICY support_ticket_asker ON support_ticket;
REVOKE SELECT (id, unit_id, asked_by, summary, page, status, received_at, version),
    INSERT (id, foundation_id, unit_id, channel, category, reporter_role, summary, page, asked_by, received_at, created_by, created_at),
    UPDATE (status, responded_at, first_response_working_minutes, resolved_at, resolution, version)
    ON support_ticket FROM cendekia_app;
DELETE FROM support_transition WHERE ticket_id IN (SELECT id FROM support_ticket WHERE channel = 'app');
DELETE FROM support_ticket WHERE channel = 'app';
UPDATE support_ticket SET reporter_role = 'other' WHERE reporter_role = 'teacher';
DROP INDEX support_ticket_asked_idx;
ALTER TABLE support_ticket
    DROP CONSTRAINT support_ticket_asked_check,
    DROP CONSTRAINT support_ticket_channel_check,
    DROP CONSTRAINT support_ticket_reporter_role_check,
    DROP COLUMN page,
    DROP COLUMN asked_by;
ALTER TABLE support_ticket
    ADD CONSTRAINT support_ticket_channel_check CHECK (channel IN ('whatsapp', 'email', 'phone', 'in_person')),
    ADD CONSTRAINT support_ticket_reporter_role_check CHECK (reporter_role IN ('operator', 'treasurer', 'teller',
        'homeroom_teacher', 'principal', 'foundation_board', 'guardian', 'other'));
