-- +goose Up
CREATE TABLE transfer_offer (
 id uuid PRIMARY KEY,
 unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
 foundation_id uuid NOT NULL DEFAULT tenancy.current_foundation(),
 destination_unit_id uuid NOT NULL CHECK(destination_unit_id<>unit_id),
 source_student_id uuid NOT NULL,
 departure_id uuid UNIQUE NOT NULL REFERENCES student_status_entry(id),
 FOREIGN KEY(source_student_id,unit_id) REFERENCES student(id,unit_id),
 FOREIGN KEY(source_student_id,foundation_id) REFERENCES student(id,foundation_id),
 status text NOT NULL DEFAULT 'pending' CHECK(status IN ('pending','accepted','declined','cancelled','expired')),
 effective_on date NOT NULL, snapshot bytea, accepted_student_id uuid,
 FOREIGN KEY(accepted_student_id,destination_unit_id) REFERENCES student(id,unit_id),
 decline_reason text, created_at timestamptz NOT NULL, expires_at timestamptz NOT NULL,
 decided_at timestamptz, version integer NOT NULL DEFAULT 1,
 CHECK ((status='pending')=(snapshot IS NOT NULL)),
 CHECK ((status='accepted')=(accepted_student_id IS NOT NULL))
);
CREATE INDEX transfer_incoming ON transfer_offer(destination_unit_id,status,created_at DESC,id DESC);
ALTER TABLE transfer_offer ENABLE ROW LEVEL SECURITY;
ALTER TABLE transfer_offer FORCE ROW LEVEL SECURITY;
CREATE POLICY offer_read ON transfer_offer FOR SELECT TO cendekia_app USING
 (foundation_id=tenancy.current_foundation() AND (tenancy.current_unit() IN (unit_id,destination_unit_id) OR destination_unit_id=ANY((SELECT tenancy.readable_units())::uuid[])));
CREATE POLICY offer_create ON transfer_offer FOR INSERT TO cendekia_app WITH CHECK
 (unit_id=tenancy.current_unit() AND foundation_id=tenancy.current_foundation() AND status='pending');
CREATE POLICY offer_decide ON transfer_offer FOR UPDATE TO cendekia_app USING
 (foundation_id=tenancy.current_foundation() AND status='pending' AND tenancy.current_unit() IN (unit_id,destination_unit_id))
 WITH CHECK ((unit_id=tenancy.current_unit() AND status='cancelled') OR
 (destination_unit_id=tenancy.current_unit() AND status IN ('accepted','declined')));
GRANT SELECT, INSERT, UPDATE(status,snapshot,accepted_student_id,decline_reason,decided_at,version) ON transfer_offer TO cendekia_app;
GRANT SELECT(status,expires_at,version), UPDATE(status,snapshot,decided_at,version) ON transfer_offer TO cendekia_identifier_purge;
CREATE POLICY offer_expiry_read ON transfer_offer FOR SELECT TO cendekia_identifier_purge USING(expires_at<=now());
CREATE POLICY offer_expiry ON transfer_offer FOR UPDATE TO cendekia_identifier_purge
 USING(status='pending' AND expires_at<=now()) WITH CHECK(status='expired');
-- +goose StatementBegin
CREATE FUNCTION expire_transfers() RETURNS void LANGUAGE sql SECURITY DEFINER
SET search_path=pg_catalog,pg_temp AS $$
 UPDATE people.transfer_offer SET status='expired',snapshot=NULL,decided_at=now(),version=version+1
 WHERE status='pending' AND expires_at<=now()
$$;
-- +goose StatementEnd
-- The new owner needs CREATE on the schema unless the migrating role is a superuser (it is not on Neon).
GRANT CREATE ON SCHEMA people TO cendekia_identifier_purge;
ALTER FUNCTION expire_transfers() OWNER TO cendekia_identifier_purge;
REVOKE CREATE ON SCHEMA people FROM cendekia_identifier_purge;
REVOKE ALL ON FUNCTION expire_transfers() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION expire_transfers() TO cendekia_reconcile;
-- +goose Down
DROP FUNCTION expire_transfers();
DROP TABLE transfer_offer;
