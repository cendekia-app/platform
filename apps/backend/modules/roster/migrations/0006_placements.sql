-- +goose Up
CREATE TABLE placement (
    id         uuid PRIMARY KEY,
    unit_id    uuid NOT NULL DEFAULT tenancy.current_unit(),
    created_at timestamptz NOT NULL DEFAULT now(),
    enrolment_id uuid NOT NULL,
    class_group_id uuid NOT NULL,
    effective_from date NOT NULL,
    recorded_by text NOT NULL CHECK (length(recorded_by) BETWEEN 1 AND 200),
    revision integer NOT NULL DEFAULT 1 CHECK (revision > 0),
    -- A reopening preserves the exit it reverses, including the gap without a class.
    previous_end date CHECK (previous_end <= effective_from),
    previous_reason text,
    -- The revision orders the placements. A reopening on the day of the placement it follows supersedes it, so
    -- two revisions may share an effective date.
    UNIQUE (unit_id,enrolment_id,revision),
    FOREIGN KEY (unit_id,enrolment_id) REFERENCES enrolment (unit_id,id),
    FOREIGN KEY (unit_id,class_group_id) REFERENCES class_group (unit_id,id)
);
CREATE INDEX placement_class_idx ON placement (unit_id,class_group_id,effective_from);

ALTER TABLE placement ENABLE ROW LEVEL SECURITY;
ALTER TABLE placement FORCE ROW LEVEL SECURITY;
CREATE POLICY placement_tenant ON placement
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT ON placement TO cendekia_app;

-- An exit or later placement closes all earlier revisions, even a planned move.
CREATE VIEW placement_span WITH (security_invoker=true) AS
SELECT p.id, p.unit_id, e.student_id, e.semester_id, p.enrolment_id, p.class_group_id,
       p.effective_from, p.revision,
       least(s.ends_on, e.ended_on - 1,
             min(coalesce(p.previous_end,p.effective_from)) OVER later - 1) AS through_day,
       coalesce(lead(p.previous_reason) OVER later,
                CASE WHEN lead(p.id) OVER later IS NULL THEN e.end_reason END, '') AS reason
FROM placement p
JOIN enrolment e ON (e.unit_id,e.id)=(p.unit_id,p.enrolment_id)
JOIN semester s ON (s.unit_id,s.id)=(e.unit_id,e.semester_id)
WINDOW later AS (PARTITION BY p.unit_id,p.enrolment_id ORDER BY p.revision
                 ROWS BETWEEN 1 FOLLOWING AND UNBOUNDED FOLLOWING);
GRANT SELECT ON placement_span TO cendekia_app;

-- +goose Down
DROP VIEW placement_span;
DROP TABLE placement;
