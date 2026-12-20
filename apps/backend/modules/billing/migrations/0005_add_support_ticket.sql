-- +goose Up
CREATE TABLE support_ticket (
    id              uuid PRIMARY KEY,
    foundation_id   uuid NOT NULL,
    unit_id         uuid,
    channel         text NOT NULL CHECK (channel IN ('whatsapp', 'email', 'phone', 'in_person')),
    category        text NOT NULL CHECK (category IN ('sign_in', 'data_import', 'savings_flow', 'report', 'bug',
                                                      'question', 'privacy', 'other')),
    reporter_role   text NOT NULL CHECK (reporter_role IN ('operator', 'treasurer', 'teller', 'homeroom_teacher',
                                                           'principal', 'foundation_board', 'guardian', 'other')),
    summary         text NOT NULL CHECK (length(summary) BETWEEN 5 AND 500),
    status          text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'responded', 'resolved')),
    incident_id     uuid,
    received_at     timestamptz NOT NULL,
    responded_at    timestamptz CHECK (responded_at IS NULL OR responded_at >= received_at),
    first_response_working_minutes integer CHECK (first_response_working_minutes >= 0),
    resolved_at     timestamptz CHECK (resolved_at IS NULL OR resolved_at >= received_at),
    resolution      text CHECK (resolution IS NULL OR length(resolution) BETWEEN 5 AND 500),
    created_by      uuid NOT NULL,
    created_at      timestamptz NOT NULL DEFAULT now(),
    version         integer NOT NULL DEFAULT 1 CHECK (version >= 1),
    CHECK ((status = 'resolved') = (resolved_at IS NOT NULL))
);
CREATE INDEX support_ticket_received_idx ON support_ticket (received_at DESC, id DESC);
CREATE INDEX support_ticket_foundation_idx ON support_ticket (foundation_id, received_at DESC, id DESC);
CREATE INDEX support_ticket_open_idx ON support_ticket (status) WHERE status <> 'resolved';

ALTER TABLE support_ticket ENABLE ROW LEVEL SECURITY;
ALTER TABLE support_ticket FORCE ROW LEVEL SECURITY;
CREATE POLICY support_ticket_console ON support_ticket
    TO cendekia_console USING ((SELECT tenancy.console_scope())) WITH CHECK ((SELECT tenancy.console_scope()));
GRANT SELECT, INSERT, UPDATE ON support_ticket TO cendekia_console;

-- Idempotency keys for console creates, kept 7 days.
CREATE TABLE console_idempotency (
    key         text NOT NULL,
    actor       uuid NOT NULL,
    request_sha bytea NOT NULL,
    response jsonb NOT NULL,
    resource_id uuid NOT NULL REFERENCES support_ticket(id),
    created_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (actor, key)
);
ALTER TABLE console_idempotency ENABLE ROW LEVEL SECURITY;
ALTER TABLE console_idempotency FORCE ROW LEVEL SECURITY;
CREATE POLICY console_idempotency_console ON console_idempotency
    TO cendekia_console USING ((SELECT tenancy.console_scope())) WITH CHECK ((SELECT tenancy.console_scope()));
GRANT SELECT, INSERT, DELETE ON console_idempotency TO cendekia_console;

CREATE TABLE support_transition (
    ticket_id uuid NOT NULL REFERENCES support_ticket(id),
    version integer NOT NULL,
    actor uuid NOT NULL,
    action text NOT NULL CHECK (action IN ('create','update','respond','resolve','reopen')),
    occurred_at timestamptz NOT NULL,
    responded_at timestamptz,
    resolved_at timestamptz,
    PRIMARY KEY (ticket_id, version)
);
ALTER TABLE support_transition ENABLE ROW LEVEL SECURITY;
ALTER TABLE support_transition FORCE ROW LEVEL SECURITY;
CREATE POLICY transition_console ON support_transition TO cendekia_console
    USING ((SELECT tenancy.console_scope())) WITH CHECK ((SELECT tenancy.console_scope()));
GRANT SELECT, INSERT ON support_transition TO cendekia_console;

-- +goose Down
DROP TABLE support_transition, console_idempotency, support_ticket;
