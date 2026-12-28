-- +goose Up
-- Idempotency inbox for events consumed by people (notify.email_bounced) and
-- delivery-bounce flag on staff (spec 0007, spec 0015).
CREATE TABLE inbox (
    event_id     uuid NOT NULL,
    handler      text NOT NULL,
    unit_id      uuid NOT NULL DEFAULT tenancy.current_unit(),
    processed_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (unit_id, event_id, handler)
);

ALTER TABLE inbox ENABLE ROW LEVEL SECURITY;
ALTER TABLE inbox FORCE ROW LEVEL SECURITY;
CREATE POLICY inbox_tenant ON inbox
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT ON inbox TO cendekia_app;

ALTER TABLE staff
    ADD COLUMN email_bounced_at  timestamptz,
    ADD COLUMN email_bounce_kind text CHECK (email_bounce_kind IN ('hard_bounce', 'complaint'));

GRANT UPDATE (email_bounced_at, email_bounce_kind) ON staff TO cendekia_app;

-- The event relay scopes only app.unit_id (no foundation_id), so a definer
-- function owned by cendekia_people_owner records bounces strictly for staff
-- assigned to the scoped unit without widening tenant update policies.
GRANT UPDATE (email_bounced_at, email_bounce_kind) ON staff TO cendekia_people_owner;
CREATE POLICY staff_bounce_assignment_read ON staff_assignment FOR SELECT TO cendekia_people_owner
    USING (unit_id = (SELECT tenancy.current_unit()));
CREATE POLICY staff_bounce_read ON staff FOR SELECT TO cendekia_people_owner
    USING (EXISTS (SELECT 1 FROM staff_assignment a WHERE a.staff_id = staff.id AND a.unit_id = (SELECT tenancy.current_unit())));
CREATE POLICY staff_bounce_update ON staff FOR UPDATE TO cendekia_people_owner
    USING (EXISTS (SELECT 1 FROM staff_assignment a WHERE a.staff_id = staff.id AND a.unit_id = (SELECT tenancy.current_unit())));

-- +goose StatementBegin
CREATE FUNCTION record_staff_email_bounce(p_staff_id uuid, p_kind text, p_occurred_at timestamptz) RETURNS void
    LANGUAGE plpgsql SECURITY DEFINER SET search_path = people, pg_temp AS $$
DECLARE
    v_unit uuid := tenancy.current_unit();
BEGIN
    IF v_unit IS NULL THEN
        RAISE EXCEPTION 'people: no unit in scope' USING ERRCODE = 'insufficient_privilege';
    END IF;
    IF p_kind NOT IN ('hard_bounce', 'complaint') THEN
        RAISE EXCEPTION 'people: invalid bounce kind' USING ERRCODE = 'check_violation';
    END IF;
    UPDATE people.staff AS s
    SET email_bounced_at = p_occurred_at,
        email_bounce_kind = p_kind
    WHERE s.id = p_staff_id
      AND EXISTS (SELECT 1 FROM people.staff_assignment a WHERE a.staff_id = s.id AND a.unit_id = v_unit)
      AND (s.email_bounced_at IS NULL OR p_occurred_at >= s.email_bounced_at);
END
$$;
-- +goose StatementEnd
-- The new owner needs CREATE on the schema unless the migrating role is a superuser (it is not on Neon).
GRANT CREATE ON SCHEMA people TO cendekia_people_owner;
ALTER FUNCTION record_staff_email_bounce(uuid, text, timestamptz) OWNER TO cendekia_people_owner;
REVOKE CREATE ON SCHEMA people FROM cendekia_people_owner;
REVOKE ALL ON FUNCTION record_staff_email_bounce(uuid, text, timestamptz) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION record_staff_email_bounce(uuid, text, timestamptz) TO cendekia_app;

-- +goose Down
DROP FUNCTION record_staff_email_bounce(uuid, text, timestamptz);
DROP POLICY staff_bounce_update ON staff;
DROP POLICY staff_bounce_read ON staff;
DROP POLICY staff_bounce_assignment_read ON staff_assignment;
REVOKE UPDATE (email_bounced_at, email_bounce_kind) ON staff FROM cendekia_people_owner;
REVOKE UPDATE (email_bounced_at, email_bounce_kind) ON staff FROM cendekia_app;
ALTER TABLE staff
    DROP COLUMN email_bounce_kind,
    DROP COLUMN email_bounced_at;
DROP TABLE inbox;
