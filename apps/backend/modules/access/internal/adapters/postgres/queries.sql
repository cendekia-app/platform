-- MembershipOf runs after set_config('app.subject', ...) in the same batch: the self policy shows a person only their
-- own memberships, and the subject filter says so again. Roles come in the same round trip.
-- name: MembershipOf :one
SELECT m.read_only,
       coalesce(array_agg(r.role ORDER BY r.role) FILTER (WHERE r.role IS NOT NULL), '{}')::text[] AS roles
FROM membership m
LEFT JOIN membership_role r ON r.unit_id = m.unit_id AND r.subject = m.subject
WHERE m.unit_id = @unit_id AND m.subject = tenancy.current_subject()
  AND m.status = 'active' AND (m.ends_on IS NULL OR m.ends_on > @today::date)
GROUP BY m.read_only;

-- RolesOf is every role the subject holds in any unit, for operations that name no unit. It runs after
-- set_config('app.subject', ...) like MembershipOf.
-- name: RolesOf :many
SELECT DISTINCT role
FROM membership_role r
JOIN membership m USING (unit_id, subject)
WHERE m.subject = tenancy.current_subject() AND m.status = 'active' AND (m.ends_on IS NULL OR m.ends_on > @today::date)
ORDER BY role;
