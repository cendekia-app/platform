-- +goose Up
CREATE TABLE subject_request(
 id uuid PRIMARY KEY,
 unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
 subject_type text NOT NULL CHECK(subject_type IN ('student','guardian','staff')),
 subject_id uuid NOT NULL,
 relation text NOT NULL,
 kind text NOT NULL CHECK(kind IN ('access','correction','deletion','restriction','portability','objection','other')),
 identity_check text NOT NULL,
 description text NOT NULL,
 received_at timestamptz NOT NULL,
 due_at timestamptz NOT NULL CHECK(due_at>received_at),
 status text NOT NULL DEFAULT 'received' CHECK(status IN ('received','in_progress','completed','refused')),
 outcome text NOT NULL DEFAULT '',
 closed_at timestamptz,
 version integer NOT NULL DEFAULT 1,
 created_by text NOT NULL,
 submission_key text NOT NULL,
 UNIQUE(unit_id,created_by,submission_key),
 UNIQUE(unit_id,id),
 CHECK ((closed_at IS NOT NULL)=(status IN ('completed','refused')))
);
CREATE INDEX subject_request_due ON subject_request(unit_id,due_at,id);
CREATE TABLE request_transition(
 unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
 request_id uuid NOT NULL,
 version integer NOT NULL,
 actor text NOT NULL,
 recorded_at timestamptz NOT NULL DEFAULT now(),
 status text NOT NULL,
 note text NOT NULL,
 PRIMARY KEY(unit_id,request_id,version),
 FOREIGN KEY(unit_id,request_id) REFERENCES subject_request(unit_id,id)
);
ALTER TABLE subject_request ENABLE ROW LEVEL SECURITY;
ALTER TABLE subject_request FORCE ROW LEVEL SECURITY;
CREATE POLICY request_scope ON subject_request TO cendekia_app
 USING (unit_id=(SELECT tenancy.current_unit())) WITH CHECK (unit_id=(SELECT tenancy.current_unit()));
ALTER TABLE request_transition ENABLE ROW LEVEL SECURITY;
ALTER TABLE request_transition FORCE ROW LEVEL SECURITY;
CREATE POLICY transition_scope ON request_transition TO cendekia_app
 USING (unit_id=(SELECT tenancy.current_unit())) WITH CHECK (unit_id=(SELECT tenancy.current_unit()));
GRANT SELECT,INSERT,UPDATE(status,outcome,closed_at,version) ON subject_request TO cendekia_app;
GRANT SELECT,INSERT ON request_transition TO cendekia_app;

GRANT USAGE ON SCHEMA privacy TO cendekia_reconcile;
GRANT SELECT(id,unit_id,due_at,status) ON subject_request TO cendekia_reconcile;
CREATE POLICY due_job ON subject_request FOR SELECT TO cendekia_reconcile USING (status IN ('received','in_progress'));
GRANT INSERT ON outbox TO cendekia_reconcile;
CREATE POLICY due_event ON outbox FOR INSERT TO cendekia_reconcile WITH CHECK(name='privacy.request_due_soon');
CREATE UNIQUE INDEX due_once ON outbox(unit_id,(payload->>'request_id'),((occurred_at AT TIME ZONE 'Asia/Jakarta')::date))
 WHERE name='privacy.request_due_soon';
-- +goose Down
DROP INDEX due_once;
DROP POLICY due_event ON outbox;
REVOKE INSERT ON outbox FROM cendekia_reconcile;
REVOKE USAGE ON SCHEMA privacy FROM cendekia_reconcile;
DROP TABLE request_transition,subject_request;
