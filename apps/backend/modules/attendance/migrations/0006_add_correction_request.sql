-- +goose Up
-- A late correction, or the replacement or voiding of a held register, waits here until a principal other than its
-- maker decides it (spec 0022 FR-003, FR-012). The revisions themselves stay in register_revision.
CREATE TABLE correction_request (
    id                 uuid PRIMARY KEY,
    unit_id            uuid NOT NULL DEFAULT tenancy.current_unit(),
    register_id        uuid NOT NULL,
    class_group_id     uuid NOT NULL,
    school_day         date NOT NULL,
    semester_id        uuid NOT NULL,
    base_revision      integer NOT NULL CHECK (base_revision > 0),
    version            integer NOT NULL DEFAULT 1 CHECK (version > 0),
    kind               text NOT NULL CHECK (kind IN ('amend','rebase','void')),
    reason             text NOT NULL CHECK (reason IN ('entry_error','guardian_confirmation','reviewed_evidence','roster_change','calendar_change')),
    basis              text NOT NULL CHECK (length(basis) = 64),
    status             text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','approved','rejected','stale')),
    marks              jsonb CHECK (jsonb_typeof(marks) = 'array' AND jsonb_array_length(marks) BETWEEN 1 AND 200),
    maker_id           uuid NOT NULL,
    maker_staff_id     uuid,
    request_key        text NOT NULL CHECK (length(request_key) BETWEEN 1 AND 64),
    fingerprint        text NOT NULL CHECK (length(fingerprint) = 64),
    created_at         timestamptz NOT NULL,
    decided_by         uuid,
    decided_at         timestamptz,
    decision_reason    text,
    decide_key         text CHECK (length(decide_key) BETWEEN 1 AND 64),
    decide_fingerprint text CHECK (length(decide_fingerprint) = 64),
    CHECK ((kind = 'void') = (marks IS NULL)),
    CHECK ((status = 'pending') = (decided_by IS NULL)),
    CHECK (num_nulls(decided_by, decided_at, decision_reason, decide_key, decide_fingerprint) IN (0, 5)),
    CHECK (decided_by <> maker_id),
    UNIQUE (unit_id, maker_id, request_key)
);
CREATE UNIQUE INDEX correction_request_one_pending ON correction_request (unit_id, register_id) WHERE status = 'pending';
CREATE INDEX correction_request_recent ON correction_request (unit_id, created_at DESC, id DESC);

ALTER TABLE correction_request ENABLE ROW LEVEL SECURITY;
ALTER TABLE correction_request FORCE ROW LEVEL SECURITY;
CREATE POLICY correction_request_tenant ON correction_request
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT ON correction_request TO cendekia_app;
GRANT UPDATE (status, version, decided_by, decided_at, decision_reason, decide_key, decide_fingerprint) ON correction_request TO cendekia_app;

-- A voided revision keeps the marks it set aside, and counts nowhere.
ALTER TABLE register_revision ADD COLUMN voided boolean NOT NULL DEFAULT false;
-- +goose StatementBegin
DO $$
DECLARE name text;
BEGIN
    SELECT conname INTO STRICT name FROM pg_constraint
    WHERE conrelid = 'register_revision'::regclass AND contype = 'c' AND pg_get_constraintdef(oid) LIKE '%entry_error%';
    EXECUTE format('ALTER TABLE register_revision DROP CONSTRAINT %I', name);
END
$$;
-- +goose StatementEnd
ALTER TABLE register_revision ADD CONSTRAINT register_revision_reason CHECK ((revision = 1 AND reason = '' AND NOT voided) OR
    (revision > 1 AND reason IN ('entry_error','guardian_confirmation','reviewed_evidence','roster_change','calendar_change')));

-- As 0002, without voided days.
CREATE OR REPLACE FUNCTION family_days() RETURNS TABLE (school_day date, status text, late boolean)
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = attendance, pg_temp
    AS $$
WITH newest AS (
    SELECT DISTINCT ON (r.class_group_id, r.school_day) r.school_day, r.semester_id, r.marks, r.created_at, r.voided
    FROM attendance.register_revision r
    WHERE r.unit_id = (SELECT tenancy.family_unit())
    ORDER BY r.class_group_id, r.school_day, r.revision DESC
), mine AS (
    SELECT DISTINCT ON (n.school_day) n.school_day, n.semester_id, m.mark
    FROM newest n CROSS JOIN LATERAL pg_catalog.jsonb_array_elements(n.marks) AS m (mark)
    WHERE NOT n.voided AND m.mark ->> 'studentId' = (SELECT tenancy.family_child())::text
    ORDER BY n.school_day, n.created_at DESC
)
SELECT d.school_day, d.mark ->> 'status', COALESCE((d.mark ->> 'late')::boolean, false)
FROM mine d
WHERE d.semester_id = (SELECT l.semester_id FROM mine l ORDER BY l.school_day DESC LIMIT 1)
ORDER BY d.school_day DESC
$$;

-- +goose Down
SET LOCAL row_security = off;
LOCK TABLE correction_request, register_revision IN ACCESS EXCLUSIVE MODE;
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM correction_request) OR EXISTS (
        SELECT 1 FROM register_revision WHERE voided OR NOT (
            (revision = 1 AND reason = '') OR
            (revision > 1 AND reason IN ('entry_error','guardian_confirmation','reviewed_evidence'))
        )
    ) THEN
        RAISE EXCEPTION 'Attendance history requires migration 0006; roll forward' USING ERRCODE = '55000';
    END IF;
END
$$;
-- +goose StatementEnd
CREATE OR REPLACE FUNCTION family_days() RETURNS TABLE (school_day date, status text, late boolean)
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = attendance, pg_temp
    AS $$
WITH newest AS (
    SELECT DISTINCT ON (r.class_group_id, r.school_day) r.school_day, r.semester_id, r.marks, r.created_at
    FROM attendance.register_revision r
    WHERE r.unit_id = (SELECT tenancy.family_unit())
    ORDER BY r.class_group_id, r.school_day, r.revision DESC
), mine AS (
    SELECT DISTINCT ON (n.school_day) n.school_day, n.semester_id, m.mark
    FROM newest n CROSS JOIN LATERAL pg_catalog.jsonb_array_elements(n.marks) AS m (mark)
    WHERE m.mark ->> 'studentId' = (SELECT tenancy.family_child())::text
    ORDER BY n.school_day, n.created_at DESC
)
SELECT d.school_day, d.mark ->> 'status', COALESCE((d.mark ->> 'late')::boolean, false)
FROM mine d
WHERE d.semester_id = (SELECT l.semester_id FROM mine l ORDER BY l.school_day DESC LIMIT 1)
ORDER BY d.school_day DESC
$$;
ALTER TABLE register_revision DROP CONSTRAINT register_revision_reason,
    DROP COLUMN voided,
    ADD CHECK ((revision = 1 AND reason = '') OR
        (revision > 1 AND reason IN ('entry_error','guardian_confirmation','reviewed_evidence')));
DROP TABLE correction_request;
