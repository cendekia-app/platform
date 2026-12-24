-- +goose Up
-- A guardian reads what is published for the school or for the child's class today (0036 FR-011). Drafts, notices to the
-- staff, withdrawn texts and authors stay closed.
GRANT USAGE ON SCHEMA communication TO cendekia_family;
GRANT SELECT (id, unit_id, title, body, audience, class_group_id, class_name, status, published_at) ON announcement TO cendekia_family;
CREATE POLICY announcement_family ON announcement FOR SELECT TO cendekia_family
    USING (unit_id = (SELECT tenancy.family_unit()) AND status = 'published'
        AND (audience = 'school' OR audience = 'class' AND class_group_id = (SELECT tenancy.family_class())));

-- +goose Down
DROP POLICY announcement_family ON announcement;
REVOKE ALL ON announcement FROM cendekia_family;
REVOKE USAGE ON SCHEMA communication FROM cendekia_family;
