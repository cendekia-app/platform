-- MembershipOf runs after set_config('app.subject', ...) in the same batch: the self policy shows a person only their
-- own memberships, and the subject filter says so again.
-- name: MembershipOf :one
SELECT read_only
FROM membership
WHERE unit_id = @unit_id AND subject = tenancy.current_subject();
