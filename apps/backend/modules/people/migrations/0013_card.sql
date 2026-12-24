-- +goose Up
-- One identity card per student or staff member (spec 0026). The code on it identifies its holder and grants nothing.
CREATE TABLE card (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    holder_kind    text NOT NULL CHECK (holder_kind IN ('student', 'staff')),
    holder_id      uuid NOT NULL,
    code           text NOT NULL UNIQUE CHECK (code ~ '^[A-Z2-7]{26}$'),
    status         text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'blocked')),
    blocked_reason text CHECK (blocked_reason IN ('lost', 'damaged', 'misuse')),
    blocked_at     timestamptz,
    replaces_id    uuid UNIQUE REFERENCES card (id),
    issued_at      timestamptz NOT NULL,
    version        integer NOT NULL DEFAULT 1 CHECK (version > 0),
    CHECK ((status = 'blocked') = (blocked_reason IS NOT NULL)),
    CHECK ((status = 'blocked') = (blocked_at IS NOT NULL))
);
CREATE UNIQUE INDEX card_one_active ON card (unit_id, holder_kind, holder_id) WHERE status = 'active';
CREATE INDEX card_holder ON card (unit_id, holder_kind, holder_id, issued_at DESC);

ALTER TABLE card ENABLE ROW LEVEL SECURITY;
ALTER TABLE card FORCE ROW LEVEL SECURITY;
CREATE POLICY card_tenant ON card
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));

-- +goose StatementBegin
CREATE FUNCTION card_keeps_history() RETURNS trigger LANGUAGE plpgsql SET search_path = pg_catalog, pg_temp AS $$
BEGIN
    IF OLD.status = 'blocked' THEN
        RAISE EXCEPTION 'a blocked card never works again' USING ERRCODE = 'check_violation';
    END IF;
    RETURN NEW;
END
$$;
-- +goose StatementEnd
CREATE TRIGGER card_keeps_history BEFORE UPDATE ON card FOR EACH ROW EXECUTE FUNCTION card_keeps_history();
GRANT SELECT, INSERT, UPDATE (status, blocked_reason, blocked_at, version) ON card TO cendekia_app;

-- +goose Down
DROP TABLE card;
DROP FUNCTION card_keeps_history();
