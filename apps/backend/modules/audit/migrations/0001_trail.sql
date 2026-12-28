-- +goose Up
-- The hash-chained audit trail (spec 0009, ST-08.1). One chain per unit plus the platform chain (the nil UUID) for
-- writes that belong to no unit. Entries are appended only through append_entry, a definer-rights function owned by a
-- dedicated non-login role: the application role can call it and read its own units' entries, and can neither insert
-- an entry directly nor touch a chain head, so it cannot forge, skip or reorder a sequence number.
-- +goose StatementBegin
DO $$
BEGIN
    CREATE ROLE cendekia_audit_owner NOLOGIN;
    -- The migrating role must be able to hand the function to this role (ALTER FUNCTION ... OWNER TO).
    EXECUTE format('GRANT cendekia_audit_owner TO %I WITH SET TRUE', current_user);
EXCEPTION WHEN duplicate_object OR unique_violation THEN NULL;
END
$$;
-- +goose StatementEnd
GRANT USAGE ON SCHEMA tenancy TO cendekia_audit_owner;
GRANT USAGE ON SCHEMA audit TO cendekia_app, cendekia_audit_owner;

CREATE TABLE entry (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    seq bigint NOT NULL CHECK (seq > 0),
    prev_hash bytea NOT NULL CHECK (octet_length(prev_hash) = 32),
    hash bytea NOT NULL CHECK (octet_length(hash) = 32),
    occurred_at timestamptz NOT NULL DEFAULT now(),
    actor_kind text NOT NULL CHECK (actor_kind IN ('staff', 'console', 'system', 'guardian_pin')),
    actor_subject text CHECK (length(actor_subject) <= 100),
    role text CHECK (length(role) <= 80),
    source_ip inet,
    user_agent text CHECK (length(user_agent) <= 300),
    action text NOT NULL CHECK (length(action) BETWEEN 1 AND 120),
    target_type text NOT NULL CHECK (length(target_type) BETWEEN 1 AND 80),
    target_id uuid NOT NULL,
    changes jsonb NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(changes) = 'array'),
    note text CHECK (length(note) <= 500),
    UNIQUE (unit_id, seq)
);
CREATE INDEX audit_entry_listing_idx ON entry (unit_id, occurred_at DESC, id);

CREATE TABLE chain_head (
    unit_id uuid PRIMARY KEY,
    last_seq bigint NOT NULL CHECK (last_seq >= 0),
    last_hash bytea NOT NULL CHECK (octet_length(last_hash) = 32)
);

CREATE TABLE read_entry (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    occurred_at timestamptz NOT NULL DEFAULT now(),
    actor_kind text NOT NULL CHECK (actor_kind IN ('staff', 'console', 'system', 'guardian_pin')),
    actor_subject text CHECK (length(actor_subject) <= 100),
    role text CHECK (length(role) <= 80),
    source_ip inet,
    user_agent text CHECK (length(user_agent) <= 300),
    operation text NOT NULL CHECK (length(operation) BETWEEN 1 AND 120),
    purpose text NOT NULL CHECK (purpose IN ('view', 'export', 'print', 'support')),
    target_type text NOT NULL CHECK (length(target_type) BETWEEN 1 AND 80),
    target_ids uuid[] NOT NULL DEFAULT '{}' CHECK (cardinality(target_ids) <= 200),
    target_count integer NOT NULL CHECK (target_count >= cardinality(target_ids)),
    support_grant_id uuid,
    CHECK ((purpose = 'support') = (support_grant_id IS NOT NULL))
);
CREATE INDEX audit_read_listing_idx ON read_entry (unit_id, occurred_at DESC, id);

-- Entries and read entries are append-only for everyone, the table owner included (BR-001). Grants already keep the
-- application role out; these triggers also stop a migration or a manual session.
-- +goose StatementBegin
CREATE FUNCTION refuse_change() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    RAISE EXCEPTION 'audit records are append-only'
        USING ERRCODE = 'insufficient_privilege';
END
$$;
-- +goose StatementEnd
CREATE TRIGGER entry_append_only BEFORE UPDATE OR DELETE ON entry
    FOR EACH ROW EXECUTE FUNCTION refuse_change();
CREATE TRIGGER entry_no_truncate BEFORE TRUNCATE ON entry
    FOR EACH STATEMENT EXECUTE FUNCTION refuse_change();
CREATE TRIGGER read_entry_append_only BEFORE UPDATE OR DELETE ON read_entry
    FOR EACH ROW EXECUTE FUNCTION refuse_change();
CREATE TRIGGER read_entry_no_truncate BEFORE TRUNCATE ON read_entry
    FOR EACH STATEMENT EXECUTE FUNCTION refuse_change();

-- canonical_json writes a JSON value with object keys sorted by code point and no insignificant whitespace, so the
-- same value always hashes the same whatever order its keys were written in.
-- +goose StatementBegin
CREATE FUNCTION canonical_json(j jsonb) RETURNS text
    LANGUAGE sql IMMUTABLE PARALLEL SAFE STRICT
    AS $$
SELECT CASE jsonb_typeof(j)
    WHEN 'object' THEN '{' || COALESCE((
        SELECT string_agg(to_jsonb(e.key)::text || ':' || audit.canonical_json(e.value), ',' ORDER BY e.key COLLATE "C")
        FROM jsonb_each(j) AS e), '') || '}'
    WHEN 'array' THEN '[' || COALESCE((
        SELECT string_agg(audit.canonical_json(a.value), ',' ORDER BY a.ord)
        FROM jsonb_array_elements(j) WITH ORDINALITY AS a (value, ord)), '') || ']'
    ELSE j::text
END
$$;
-- +goose StatementEnd

-- entry_hash is SHA-256 over the previous hash and the entry's canonical content: its fields joined by the unit
-- separator (0x1F), an absent field written as the empty string, the time in UTC with microseconds (spec 0009
-- Behaviour). The nightly verification recomputes every entry with this same function.
-- +goose StatementBegin
CREATE FUNCTION entry_hash(
    prev_hash bytea, unit_id uuid, seq bigint, occurred_at timestamptz, actor_kind text, actor_subject text,
    role text, source_ip inet, user_agent text, action text, target_type text, target_id uuid, changes jsonb,
    note text
) RETURNS bytea
    LANGUAGE sql IMMUTABLE PARALLEL SAFE
    AS $$
SELECT sha256(prev_hash || convert_to(concat_ws(chr(31),
    unit_id::text,
    seq::text,
    to_char(occurred_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS.US"Z"'),
    actor_kind,
    COALESCE(actor_subject, ''),
    COALESCE(role, ''),
    COALESCE(host(source_ip), ''),
    COALESCE(user_agent, ''),
    action,
    target_type,
    target_id::text,
    audit.canonical_json(changes),
    COALESCE(note, '')
), 'UTF8'))
$$;
-- +goose StatementEnd

-- append_entry adds one entry to a chain inside the caller's transaction (FR-001 to FR-004). In a tenant
-- transaction the chain is the scope's unit, and naming another unit is refused. With no unit set, only a console
-- transaction may append, to the unit it names or else the platform chain. The chain head row is locked by the
-- upsert, so concurrent appends to one chain queue behind each other, and a rollback undoes the head with the entry:
-- a chain's sequence never has a gap.
-- +goose StatementBegin
CREATE FUNCTION append_entry(
    p_unit uuid, p_actor_kind text, p_actor_subject text, p_role text, p_source_ip inet, p_user_agent text,
    p_action text, p_target_type text, p_target_id uuid, p_changes jsonb, p_note text
) RETURNS bigint
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path = pg_catalog, pg_temp
    AS $$
DECLARE
    scope_unit uuid := tenancy.current_unit();
    chain uuid;
    at timestamptz := now();
    head_seq bigint;
    head_hash bytea;
    new_hash bytea;
BEGIN
    IF scope_unit IS NOT NULL THEN
        IF p_unit IS NOT NULL AND p_unit <> scope_unit THEN
            RAISE EXCEPTION 'audit: an entry cannot go to another unit''s chain'
                USING ERRCODE = 'insufficient_privilege';
        END IF;
        chain := scope_unit;
    ELSIF audit.console_transaction() THEN
        chain := COALESCE(p_unit, '00000000-0000-0000-0000-000000000000'::uuid);
    ELSE
        RAISE EXCEPTION 'audit: no unit in scope'
            USING ERRCODE = 'insufficient_privilege';
    END IF;

    -- Defence in depth for FR-005: the caller redacts before it calls, and a secret change must never carry a value.
    IF jsonb_typeof(p_changes) <> 'array' OR EXISTS (
        SELECT 1 FROM jsonb_array_elements(p_changes) AS c (v)
        WHERE jsonb_typeof(c.v) <> 'object'
           OR (c.v ->> 'secret' = 'true' AND (c.v ? 'old' OR c.v ? 'new'))
    ) THEN
        RAISE EXCEPTION 'audit: malformed changes'
            USING ERRCODE = 'check_violation';
    END IF;

    INSERT INTO audit.chain_head AS h (unit_id, last_seq, last_hash)
    VALUES (chain, 1, '\x0000000000000000000000000000000000000000000000000000000000000000'::bytea)
    ON CONFLICT (unit_id) DO UPDATE SET last_seq = h.last_seq + 1
    RETURNING h.last_seq, h.last_hash INTO head_seq, head_hash;

    new_hash := audit.entry_hash(head_hash, chain, head_seq, at, p_actor_kind, p_actor_subject, p_role, p_source_ip,
        p_user_agent, p_action, p_target_type, p_target_id, p_changes, p_note);

    INSERT INTO audit.entry (id, unit_id, seq, prev_hash, hash, occurred_at, actor_kind, actor_subject, role,
        source_ip, user_agent, action, target_type, target_id, changes, note)
    VALUES (uuidv7(), chain, head_seq, head_hash, new_hash, at, p_actor_kind, p_actor_subject, p_role, p_source_ip,
        p_user_agent, p_action, p_target_type, p_target_id, p_changes, p_note);

    UPDATE audit.chain_head SET last_hash = new_hash WHERE unit_id = chain;
    RETURN head_seq;
END
$$;
-- +goose StatementEnd

-- console_transaction is true only for a console login (a member of cendekia_console) that has set console scope.
-- The setting alone is not enough: any role may set a custom setting.
-- +goose StatementBegin
CREATE FUNCTION console_transaction() RETURNS boolean
    LANGUAGE sql STABLE
    SET search_path = pg_catalog, pg_temp
    AS $$
SELECT CASE
    WHEN COALESCE(current_setting('app.console', true), '') <> 'on' THEN false
    WHEN NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'cendekia_console') THEN false
    ELSE pg_has_role(session_user, 'cendekia_console', 'MEMBER')
END
$$;
-- +goose StatementEnd

-- The new owner needs CREATE on the schema unless the migrating role is a superuser (it is not on Neon).
GRANT CREATE ON SCHEMA audit TO cendekia_audit_owner;
ALTER FUNCTION append_entry(uuid, text, text, text, inet, text, text, text, uuid, jsonb, text) OWNER TO cendekia_audit_owner;
REVOKE CREATE ON SCHEMA audit FROM cendekia_audit_owner;
REVOKE ALL ON FUNCTION append_entry(uuid, text, text, text, inet, text, text, text, uuid, jsonb, text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION append_entry(uuid, text, text, text, inet, text, text, text, uuid, jsonb, text) TO cendekia_app;
-- Console operations audit their writes too. The console role arrives with the console scope (tenancy 0004); grant
-- only where it already exists, so this migration also runs before that one ships.
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'cendekia_console') THEN
        GRANT USAGE ON SCHEMA audit TO cendekia_console;
        GRANT EXECUTE ON FUNCTION audit.append_entry(uuid, text, text, text, inet, text, text, text, uuid, jsonb, text)
            TO cendekia_console;
    END IF;
END
$$;
-- +goose StatementEnd

ALTER TABLE entry ENABLE ROW LEVEL SECURITY;
ALTER TABLE entry FORCE ROW LEVEL SECURITY;
CREATE POLICY entry_tenant_read ON entry FOR SELECT TO cendekia_app
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]));
CREATE POLICY entry_append ON entry FOR INSERT TO cendekia_audit_owner
    WITH CHECK (unit_id = COALESCE((SELECT tenancy.current_unit()), unit_id));

ALTER TABLE chain_head ENABLE ROW LEVEL SECURITY;
ALTER TABLE chain_head FORCE ROW LEVEL SECURITY;
CREATE POLICY chain_head_append ON chain_head TO cendekia_audit_owner
    USING (unit_id = COALESCE((SELECT tenancy.current_unit()), unit_id))
    WITH CHECK (unit_id = COALESCE((SELECT tenancy.current_unit()), unit_id));

ALTER TABLE read_entry ENABLE ROW LEVEL SECURITY;
ALTER TABLE read_entry FORCE ROW LEVEL SECURITY;
-- A read-only scope (a foundation board member) has no write unit but its reads are still logged, so the insert
-- check accepts any unit the scope may read.
CREATE POLICY read_entry_tenant ON read_entry TO cendekia_app
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]));

GRANT SELECT ON entry TO cendekia_app;
GRANT SELECT, INSERT ON read_entry TO cendekia_app;
GRANT SELECT, INSERT ON entry TO cendekia_audit_owner;
GRANT SELECT, INSERT, UPDATE ON chain_head TO cendekia_audit_owner;

-- +goose Down
DROP TABLE read_entry;
DROP TABLE chain_head;
DROP TABLE entry;
DROP FUNCTION append_entry(uuid, text, text, text, inet, text, text, text, uuid, jsonb, text);
DROP FUNCTION console_transaction();
DROP FUNCTION entry_hash(bytea, uuid, bigint, timestamptz, text, text, text, inet, text, text, text, uuid, jsonb, text);
DROP FUNCTION canonical_json(jsonb);
DROP FUNCTION refuse_change();
