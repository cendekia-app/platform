-- +goose Up
CREATE TABLE trail_export (
 id uuid PRIMARY KEY,
 unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
 requester text NOT NULL,
 request_key text NOT NULL,
 first_day date NOT NULL,
 last_day date NOT NULL CHECK (last_day-first_day BETWEEN 0 AND 365),
 action text NOT NULL,
 actor text NOT NULL,
 cutoff bigint NOT NULL,
 source_ip inet,
 created_at timestamptz NOT NULL DEFAULT now(),
 completed_at timestamptz,
 UNIQUE(unit_id,requester,request_key)
);
ALTER TABLE trail_export ENABLE ROW LEVEL SECURITY;
ALTER TABLE trail_export FORCE ROW LEVEL SECURITY;
CREATE POLICY trail_export_tenant ON trail_export TO cendekia_app
 USING (unit_id=(SELECT tenancy.current_unit())) WITH CHECK (unit_id=(SELECT tenancy.current_unit()));
GRANT SELECT,INSERT,UPDATE(completed_at) ON trail_export TO cendekia_app;
-- +goose StatementBegin
CREATE FUNCTION csv_cell(v text) RETURNS text LANGUAGE sql IMMUTABLE STRICT AS $$
SELECT CASE WHEN v ~ '^[[:space:]]*[=+@-]' OR v ~ '^[[:cntrl:]]' THEN chr(39)||v ELSE v END
$$;
-- +goose StatementEnd
-- +goose Down
DROP FUNCTION csv_cell(text);
DROP TABLE trail_export;
