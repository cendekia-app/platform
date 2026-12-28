-- +goose Up
-- A guardian reads the report cards issued to one child (0036 FR-011). Scores, drafts and notes in progress stay closed.
GRANT USAGE ON SCHEMA grading TO cendekia_family;
GRANT SELECT (unit_id, student_id, semester_id, class_group_id, revision, issued_on, content) ON report_card TO cendekia_family;
CREATE POLICY report_card_family ON report_card FOR SELECT TO cendekia_family
    USING (unit_id = (SELECT tenancy.family_unit()) AND student_id = (SELECT tenancy.family_child()));

-- +goose Down
DROP POLICY report_card_family ON report_card;
REVOKE ALL ON report_card FROM cendekia_family;
REVOKE USAGE ON SCHEMA grading FROM cendekia_family;
