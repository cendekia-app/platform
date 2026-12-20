-- +goose Up
-- The earliest later boundary closes a placement. A reinstatement remembers
-- the exit date and reason even when a planned move intervened.
CREATE OR REPLACE VIEW placement_span WITH (security_invoker=true) AS
SELECT p.id, p.unit_id, e.student_id, e.semester_id, p.enrolment_id, p.class_group_id,
       p.effective_from, p.revision,
       least(s.ends_on, e.ended_on - 1, boundary.ends_on - 1) AS through_day,
       CASE
           WHEN e.ended_on <= coalesce(boundary.ends_on,e.ended_on)
                AND p.effective_from <= e.ended_on THEN coalesce(e.end_reason,'')
           WHEN boundary.ends_on >= p.effective_from THEN coalesce(boundary.reason,'')
           ELSE ''
       END AS reason
FROM placement p
JOIN enrolment e ON (e.unit_id,e.id)=(p.unit_id,p.enrolment_id)
JOIN semester s ON (s.unit_id,s.id)=(e.unit_id,e.semester_id)
LEFT JOIN LATERAL (
    SELECT coalesce(n.previous_end,n.effective_from) AS ends_on, n.previous_reason AS reason
    FROM placement n
    WHERE (n.unit_id,n.enrolment_id)=(p.unit_id,p.enrolment_id) AND n.revision>p.revision
    ORDER BY ends_on, n.previous_end IS NULL, n.revision
    LIMIT 1
) boundary ON true;

-- +goose Down
CREATE OR REPLACE VIEW placement_span WITH (security_invoker=true) AS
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
