-- +goose Up
CREATE TABLE billing.client_report (
    id uuid PRIMARY KEY,
    foundation_id uuid NOT NULL,
    month text NOT NULL CHECK (month ~ '^[0-9]{4}-(0[1-9]|1[0-2])$'),
    availability integer NOT NULL CHECK (availability BETWEEN 0 AND 10000),
    backup_days_succeeded integer NOT NULL CHECK (backup_days_succeeded BETWEEN 0 AND 31),
    restore_drill_outcome text NOT NULL CHECK (restore_drill_outcome IN ('passed','failed','not_run')),
    notes text CHECK (length(notes) <= 2000),
    figures jsonb NOT NULL CHECK (jsonb_typeof(figures) = 'object'),
    sent_at timestamptz,
    sent_channel text CHECK (sent_channel IN ('email','whatsapp','in_person')),
    created_by uuid NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    version integer NOT NULL DEFAULT 1 CHECK (version > 0),
    request_key text NOT NULL,
    UNIQUE (created_by, request_key),
    UNIQUE (foundation_id, month),
    CHECK ((sent_at IS NULL) = (sent_channel IS NULL))
);
CREATE INDEX client_report_listing ON billing.client_report (foundation_id, created_at DESC, id DESC);

ALTER TABLE billing.client_report ENABLE ROW LEVEL SECURITY;
ALTER TABLE billing.client_report FORCE ROW LEVEL SECURITY;
CREATE POLICY client_report_console ON billing.client_report TO cendekia_console
    USING ((SELECT tenancy.console_scope())) WITH CHECK ((SELECT tenancy.console_scope()));
GRANT SELECT, INSERT, UPDATE (notes, sent_at, sent_channel, version) ON billing.client_report TO cendekia_console;

-- +goose StatementBegin
CREATE FUNCTION billing.protect_sent_report() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF OLD.sent_at IS NOT NULL THEN
        RAISE EXCEPTION 'a sent report is immutable' USING ERRCODE='23514';
    END IF;
    RETURN NEW;
END
$$;
-- +goose StatementEnd
CREATE TRIGGER protect_sent_report BEFORE UPDATE OR DELETE ON billing.client_report
FOR EACH ROW EXECUTE FUNCTION billing.protect_sent_report();

-- +goose Down
DROP TABLE billing.client_report;
DROP FUNCTION billing.protect_sent_report();
