-- +goose Up
-- Console scope creates and reads foundations, institutions and units.
-- cendekia_app retains SELECT only via unit/institution/foundation visibility
-- policies.
GRANT USAGE ON SCHEMA org TO cendekia_console;
GRANT SELECT, INSERT ON foundation, institution, unit TO cendekia_console;

CREATE POLICY foundation_console ON foundation
    TO cendekia_console
    USING ((SELECT tenancy.console_scope()))
    WITH CHECK ((SELECT tenancy.console_scope()));

CREATE POLICY institution_console ON institution
    TO cendekia_console
    USING ((SELECT tenancy.console_scope()))
    WITH CHECK ((SELECT tenancy.console_scope()));

CREATE POLICY unit_console ON unit
    TO cendekia_console
    USING ((SELECT tenancy.console_scope()))
    WITH CHECK ((SELECT tenancy.console_scope()));

-- +goose Down
DROP POLICY unit_console ON unit;
DROP POLICY institution_console ON institution;
DROP POLICY foundation_console ON foundation;
REVOKE SELECT, INSERT ON foundation, institution, unit FROM cendekia_console;
REVOKE USAGE ON SCHEMA org FROM cendekia_console;
