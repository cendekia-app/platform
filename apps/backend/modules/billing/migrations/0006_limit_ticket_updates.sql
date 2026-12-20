-- +goose Up
REVOKE UPDATE ON support_ticket FROM cendekia_console;
GRANT UPDATE (unit_id, category, summary, incident_id, status, responded_at, resolved_at,
              first_response_working_minutes, version, resolution) ON support_ticket TO cendekia_console;
CREATE INDEX console_idempotency_created ON console_idempotency(created_at);

-- +goose Down
DROP INDEX console_idempotency_created;
REVOKE UPDATE (unit_id, category, summary, incident_id, status, responded_at, resolved_at,
               first_response_working_minutes, version, resolution) ON support_ticket FROM cendekia_console;
GRANT UPDATE ON support_ticket TO cendekia_console;
