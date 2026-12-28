-- +goose Up
-- FR-013. A non-login owner erases what a wave no longer needs: every application that did not become a student, 180
-- days after the wave closed, with the hash of its form and the free-text reasons beside it. Numbers, dates and
-- outcomes stay.
-- +goose StatementBegin
DO $$
BEGIN
    CREATE ROLE cendekia_admission_erase NOLOGIN;
EXCEPTION WHEN duplicate_object OR unique_violation THEN NULL;
END
$$;
-- +goose StatementEnd
-- +goose StatementBegin
DO $$
BEGIN
    EXECUTE format('GRANT cendekia_admission_erase TO %I WITH SET TRUE', current_user);
END
$$;
-- +goose StatementEnd
GRANT USAGE ON SCHEMA admission TO cendekia_reconcile, cendekia_admission_erase;
GRANT USAGE ON SCHEMA tenancy TO cendekia_admission_erase;
GRANT SELECT (id, unit_id, status, closed_at) ON intake TO cendekia_admission_erase;
GRANT SELECT (id, unit_id, intake_id, status, erased_at) ON application TO cendekia_admission_erase;
GRANT UPDATE (child_name, name_key, gender, birth_date, birth_place, nisn, previous_school, guardian_name, relationship,
    phone_ciphertext, phone_key_version, score, fingerprint, erased_at) ON application TO cendekia_admission_erase;
GRANT SELECT (unit_id, application_id), UPDATE (reason) ON application_event TO cendekia_admission_erase;

-- Discovery returns only unit IDs. Updates still require the transaction's write unit.
CREATE POLICY erase_discovery ON intake FOR SELECT TO cendekia_admission_erase USING (true);
CREATE POLICY erase_discovery ON application FOR SELECT TO cendekia_admission_erase USING (true);
CREATE POLICY erase_write ON application AS RESTRICTIVE FOR UPDATE TO cendekia_admission_erase
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()) AND erased_at IS NOT NULL);

-- +goose StatementBegin
CREATE FUNCTION erasable_units() RETURNS SETOF uuid LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = pg_catalog, pg_temp AS $$
    SELECT DISTINCT a.unit_id FROM admission.application a
    JOIN admission.intake i ON (i.unit_id, i.id) = (a.unit_id, a.intake_id)
    WHERE a.erased_at IS NULL AND a.status <> 'enrolled' AND i.closed_at <= now() - interval '180 days'
$$;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE FUNCTION erase_applications() RETURNS void LANGUAGE sql SECURITY DEFINER
SET search_path = pg_catalog, pg_temp AS $$
    WITH gone AS (
        UPDATE admission.application a
        SET child_name = NULL, name_key = NULL, gender = NULL, birth_date = NULL, birth_place = NULL, nisn = NULL,
            previous_school = NULL, guardian_name = NULL, relationship = NULL, phone_ciphertext = NULL,
            phone_key_version = NULL, score = NULL, fingerprint = repeat('0', 64), erased_at = now()
        FROM admission.intake i
        WHERE (i.unit_id, i.id) = (a.unit_id, a.intake_id) AND a.unit_id = (SELECT tenancy.current_unit())
          AND a.erased_at IS NULL AND a.status <> 'enrolled' AND i.closed_at <= now() - interval '180 days'
        RETURNING a.unit_id, a.id
    )
    UPDATE admission.application_event e SET reason = ''
    FROM gone WHERE (e.unit_id, e.application_id) = (gone.unit_id, gone.id)
$$;
-- +goose StatementEnd
-- The new owner needs CREATE on the schema unless the migrating role is a superuser (it is not on Neon).
GRANT CREATE ON SCHEMA admission TO cendekia_admission_erase;
ALTER FUNCTION erasable_units() OWNER TO cendekia_admission_erase;
ALTER FUNCTION erase_applications() OWNER TO cendekia_admission_erase;
REVOKE CREATE ON SCHEMA admission FROM cendekia_admission_erase;
REVOKE ALL ON FUNCTION erasable_units(), erase_applications() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION erasable_units(), erase_applications() TO cendekia_reconcile;

-- +goose Down
DROP FUNCTION erase_applications();
DROP FUNCTION erasable_units();
DROP POLICY erase_write ON application;
DROP POLICY erase_discovery ON application;
DROP POLICY erase_discovery ON intake;
REVOKE ALL ON intake, application, application_event FROM cendekia_admission_erase;
REVOKE USAGE ON SCHEMA admission FROM cendekia_reconcile, cendekia_admission_erase;
REVOKE USAGE ON SCHEMA tenancy FROM cendekia_admission_erase;
