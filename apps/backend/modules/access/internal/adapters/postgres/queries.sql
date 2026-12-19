-- MembershipOf runs after set_config('app.subject', ...) in the same batch: the self policy shows a person only their
-- own memberships, and the subject filter says so again. Roles come in the same round trip.
-- name: MembershipOf :one
SELECT m.read_only, coalesce(m.foundation_id, '00000000-0000-0000-0000-000000000000'::uuid)::uuid AS foundation,
       coalesce(array_agg(r.role ORDER BY r.role) FILTER (WHERE r.role IS NOT NULL), '{}')::text[] AS roles
FROM membership m
LEFT JOIN membership_role r ON r.unit_id = m.unit_id AND r.subject = m.subject
WHERE m.unit_id = @unit_id AND m.subject = tenancy.current_subject()
  AND m.status = 'active'
GROUP BY m.read_only, m.foundation_id;

-- RolesOf is every role the subject holds in any unit, for operations that name no unit. It runs after
-- set_config('app.subject', ...) like MembershipOf.
-- name: RolesOf :many
SELECT DISTINCT role
FROM membership_role r
JOIN membership m USING (unit_id, subject)
WHERE m.subject = tenancy.current_subject() AND m.status = 'active'
ORDER BY role;


-- name: FoundationUnits :many
SELECT unit_id FROM membership
WHERE account_id = @account_id AND foundation_id = @foundation_id
  AND status = 'active' AND subject = tenancy.current_subject()
ORDER BY unit_id;
