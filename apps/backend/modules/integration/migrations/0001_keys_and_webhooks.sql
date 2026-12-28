-- +goose Up
-- Who may read a school from outside, and where its messages go (spec 0058).
CREATE TABLE api_key (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    receiver       text NOT NULL CHECK (length(receiver) BETWEEN 1 AND 100),
    purpose        text NOT NULL CHECK (length(purpose) BETWEEN 1 AND 300),
    data           text[] NOT NULL CHECK (cardinality(data) > 0 AND data <@ ARRAY['classes', 'students', 'attendance']),
    test           boolean NOT NULL,
    -- SHA-256 of 256 random bits. The key itself is nowhere.
    digest         bytea NOT NULL UNIQUE CHECK (length(digest) = 32),
    tail           text NOT NULL CHECK (length(tail) = 4),
    expires_on     date NOT NULL,
    asked_by       uuid NOT NULL,
    asked_staff    uuid,
    asked_at       timestamptz NOT NULL,
    approved_by    uuid,
    approved_staff uuid,
    approved_at    timestamptz,
    ended_by       uuid,
    ended_staff    uuid,
    ended_at       timestamptz,
    last_used_on   date,
    submission_key text NOT NULL,
    CHECK ((approved_by IS NULL) = (approved_at IS NULL) AND (ended_by IS NULL) = (ended_at IS NULL)),
    -- FR-002: two people, whatever the application does.
    CONSTRAINT api_key_two_people CHECK (approved_by <> asked_by),
    UNIQUE (unit_id, id),
    CONSTRAINT api_key_submission UNIQUE (unit_id, submission_key)
);

CREATE TABLE api_call (
    id           uuid PRIMARY KEY,
    unit_id      uuid NOT NULL DEFAULT tenancy.current_unit(),
    key_id       uuid NOT NULL,
    called_at    timestamptz NOT NULL,
    operation    text NOT NULL CHECK (operation ~ '^[A-Za-z]{1,60}$'),
    status       integer NOT NULL CHECK (status BETWEEN 100 AND 599),
    milliseconds integer NOT NULL CHECK (milliseconds >= 0),
    FOREIGN KEY (unit_id, key_id) REFERENCES api_key (unit_id, id)
);
CREATE INDEX api_call_key ON api_call (unit_id, key_id, called_at DESC);
CREATE INDEX api_call_age ON api_call (called_at);

CREATE TABLE webhook (
    id                 uuid PRIMARY KEY,
    unit_id            uuid NOT NULL DEFAULT tenancy.current_unit(),
    address            text NOT NULL CHECK (address LIKE 'https://%' AND length(address) <= 500),
    events             text[] NOT NULL CHECK (cardinality(events) > 0),
    secret_ciphertext  bytea NOT NULL,
    secret_key_version smallint NOT NULL,
    is_on              boolean NOT NULL DEFAULT true,
    failed             boolean NOT NULL DEFAULT false,
    created_at         timestamptz NOT NULL,
    submission_key     text NOT NULL,
    CHECK (NOT (is_on AND failed)),
    UNIQUE (unit_id, id),
    CONSTRAINT webhook_submission UNIQUE (unit_id, submission_key)
);

CREATE TABLE webhook_delivery (
    id         uuid PRIMARY KEY,
    unit_id    uuid NOT NULL DEFAULT tenancy.current_unit(),
    webhook_id uuid NOT NULL,
    event_type text NOT NULL CHECK (event_type ~ '^[a-z_.]{1,60}$'),
    created_at timestamptz NOT NULL,
    data       jsonb NOT NULL,
    attempts   integer NOT NULL DEFAULT 0 CHECK (attempts >= 0),
    status     integer NOT NULL DEFAULT 0 CHECK (status BETWEEN 0 AND 999),
    outcome    text NOT NULL DEFAULT 'pending' CHECK (outcome IN ('pending', 'delivered', 'failed')),
    next_at    timestamptz NOT NULL,
    FOREIGN KEY (unit_id, webhook_id) REFERENCES webhook (unit_id, id)
);
CREATE INDEX webhook_delivery_due ON webhook_delivery (webhook_id, next_at) WHERE outcome = 'pending';
CREATE INDEX webhook_delivery_list ON webhook_delivery (unit_id, webhook_id, created_at DESC);
CREATE INDEX webhook_delivery_age ON webhook_delivery (created_at);

CREATE TABLE inbox (
    event_id     uuid NOT NULL,
    handler      text NOT NULL,
    unit_id      uuid NOT NULL DEFAULT tenancy.current_unit(),
    processed_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (event_id, handler)
);

-- +goose StatementBegin
DO $$
DECLARE t text;
BEGIN
    FOREACH t IN ARRAY ARRAY['api_key', 'api_call', 'webhook', 'webhook_delivery', 'inbox'] LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
        EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
        EXECUTE format('CREATE POLICY %I ON %I TO cendekia_app USING (unit_id = (SELECT tenancy.current_unit())
            OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
            WITH CHECK (unit_id = (SELECT tenancy.current_unit()))', t || '_tenant', t);
    END LOOP;
END
$$;
-- +goose StatementEnd
GRANT USAGE ON SCHEMA integration TO cendekia_app;
GRANT SELECT, INSERT ON api_key, api_call, webhook, webhook_delivery, inbox TO cendekia_app;
GRANT UPDATE (digest, tail, approved_by, approved_staff, approved_at, ended_by, ended_staff, ended_at, last_used_on) ON api_key TO cendekia_app;
GRANT UPDATE (is_on, failed) ON webhook TO cendekia_app;
GRANT UPDATE (attempts, status, outcome, next_at) ON webhook_delivery TO cendekia_app;

-- A request with a key has no unit yet. The api becomes this role for one statement and names a digest; the role reads the key
-- with that digest and nothing else.
-- +goose StatementBegin
DO $$
BEGIN
    CREATE ROLE cendekia_integration NOLOGIN;
EXCEPTION WHEN duplicate_object OR unique_violation THEN NULL;
END
$$;
-- +goose StatementEnd
-- +goose StatementBegin
DO $$
BEGIN
    IF NOT EXISTS (SELECT FROM pg_auth_members WHERE roleid = 'cendekia_integration'::regrole AND member = 'cendekia_app'::regrole) THEN
        GRANT cendekia_integration TO cendekia_app WITH INHERIT FALSE, SET TRUE;
    END IF;
END
$$;
-- +goose StatementEnd
CREATE FUNCTION asked_digest() RETURNS bytea LANGUAGE sql STABLE PARALLEL SAFE
    AS $$ SELECT decode(NULLIF(current_setting('app.integration_key', true), ''), 'hex') $$;
GRANT USAGE ON SCHEMA integration TO cendekia_integration;
GRANT SELECT ON api_key TO cendekia_integration;
CREATE POLICY api_key_bearer ON api_key FOR SELECT TO cendekia_integration USING (digest = (SELECT integration.asked_digest()));

-- The worker looks over every school for messages whose time has come, and gets IDs only. What is older than 30 days goes (FR-006).
-- +goose StatementBegin
DO $$
BEGIN
    CREATE ROLE cendekia_integration_worker NOLOGIN;
EXCEPTION WHEN duplicate_object OR unique_violation THEN NULL;
END
$$;
-- +goose StatementEnd
-- +goose StatementBegin
DO $$
BEGIN
    EXECUTE format('GRANT cendekia_integration_worker TO %I WITH SET TRUE', current_user);
END
$$;
-- +goose StatementEnd
GRANT USAGE ON SCHEMA integration TO cendekia_relay, cendekia_integration_worker;
GRANT SELECT (id, is_on) ON webhook TO cendekia_integration_worker;
GRANT SELECT (id, unit_id, webhook_id, outcome, next_at, created_at), DELETE ON webhook_delivery TO cendekia_integration_worker;
GRANT SELECT (called_at), DELETE ON api_call TO cendekia_integration_worker;
CREATE POLICY webhook_worker ON webhook FOR SELECT TO cendekia_integration_worker USING (true);
CREATE POLICY webhook_delivery_worker ON webhook_delivery FOR SELECT TO cendekia_integration_worker USING (true);
CREATE POLICY webhook_delivery_old ON webhook_delivery FOR DELETE TO cendekia_integration_worker USING (created_at < now() - interval '30 days');
CREATE POLICY api_call_worker ON api_call FOR SELECT TO cendekia_integration_worker USING (true);
CREATE POLICY api_call_old ON api_call FOR DELETE TO cendekia_integration_worker USING (called_at < now() - interval '30 days');
-- +goose StatementBegin
CREATE FUNCTION due_deliveries(moment timestamptz, busy uuid[], most integer) RETURNS TABLE (unit_id uuid, webhook_id uuid, id uuid) LANGUAGE sql STABLE
SECURITY DEFINER SET search_path = pg_catalog, pg_temp AS $$
    SELECT x.unit_id, w.id, x.id FROM integration.webhook w CROSS JOIN LATERAL (
        SELECT v.unit_id, v.id, v.next_at FROM integration.webhook_delivery v
        WHERE v.webhook_id = w.id AND v.outcome = 'pending' AND v.next_at <= moment ORDER BY v.next_at, v.id LIMIT 1
    ) x WHERE w.is_on AND w.id <> ALL (busy) ORDER BY x.next_at LIMIT most
$$;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE FUNCTION prune() RETURNS void LANGUAGE sql SECURITY DEFINER SET search_path = pg_catalog, pg_temp AS $$
    DELETE FROM integration.webhook_delivery WHERE created_at < now() - interval '30 days';
    DELETE FROM integration.api_call WHERE called_at < now() - interval '30 days';
$$;
-- +goose StatementEnd
-- The new owner needs CREATE on the schema unless the migrating role is a superuser (it is not on Neon).
GRANT CREATE ON SCHEMA integration TO cendekia_integration_worker;
ALTER FUNCTION due_deliveries(timestamptz, uuid[], integer) OWNER TO cendekia_integration_worker;
ALTER FUNCTION prune() OWNER TO cendekia_integration_worker;
REVOKE CREATE ON SCHEMA integration FROM cendekia_integration_worker;
REVOKE ALL ON FUNCTION due_deliveries(timestamptz, uuid[], integer), prune() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION due_deliveries(timestamptz, uuid[], integer), prune() TO cendekia_relay;

-- +goose Down
DROP FUNCTION prune();
DROP FUNCTION due_deliveries(timestamptz, uuid[], integer);
DROP TABLE inbox, webhook_delivery, webhook, api_call, api_key;
DROP FUNCTION asked_digest();
REVOKE USAGE ON SCHEMA integration FROM cendekia_app, cendekia_integration, cendekia_relay, cendekia_integration_worker;
