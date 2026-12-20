-- +goose Up
-- The first time a receipt slip is printed is the original; every later print is a SALINAN (FR-017). One row per
-- receipt keeps who printed it first and when, and nothing in it can change.
-- Pre-existing immutable lines have no historical directory snapshot.
ALTER TABLE deposit_line ADD COLUMN student_name text, ADD COLUMN staff_name text, ADD COLUMN class_name text;

CREATE TABLE receipt_print (
    unit_id    uuid NOT NULL DEFAULT tenancy.current_unit(),
    receipt_id uuid NOT NULL,
    printed_by text NOT NULL CHECK (length(printed_by) BETWEEN 1 AND 100),
    printed_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (unit_id, receipt_id),
    FOREIGN KEY (unit_id, receipt_id) REFERENCES deposit_line (unit_id, receipt_id)
);

ALTER TABLE receipt_print ENABLE ROW LEVEL SECURITY;
ALTER TABLE receipt_print FORCE ROW LEVEL SECURITY;
CREATE POLICY receipt_print_tenant ON receipt_print
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT ON receipt_print TO cendekia_app;
CREATE TRIGGER receipt_print_immutable BEFORE UPDATE OR DELETE OR TRUNCATE ON receipt_print
    FOR EACH STATEMENT EXECUTE FUNCTION refuse_entry_change();

-- +goose Down
DROP TABLE receipt_print;
ALTER TABLE deposit_line DROP COLUMN student_name, DROP COLUMN staff_name, DROP COLUMN class_name;
