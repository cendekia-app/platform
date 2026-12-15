-- +goose Up
-- Grade levels, class groups and their homeroom history (spec 0007, FR-006 to FR-013). As in 0001, unit_id comes from
-- the transaction's scope, and every foreign key includes unit_id because a foreign key check skips row-level
-- security.
CREATE TABLE grade_level (
    id          uuid PRIMARY KEY,
    unit_id     uuid NOT NULL DEFAULT tenancy.current_unit(),
    code        text NOT NULL CHECK (code ~ '^[a-z0-9_]{1,20}$'),
    name        text NOT NULL CHECK (length(name) BETWEEN 1 AND 50 AND name = btrim(name)),
    position    smallint NOT NULL CHECK (position BETWEEN 1 AND 99),
    archived_at timestamptz,
    version     integer NOT NULL DEFAULT 1 CHECK (version > 0),
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now(),
    UNIQUE (unit_id, id),
    UNIQUE (unit_id, code)
);
-- FR-007: a name is taken only among grade levels that are not archived, ignoring case.
CREATE UNIQUE INDEX grade_level_name ON grade_level (unit_id, lower(name)) WHERE archived_at IS NULL;

CREATE TABLE class_group (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    school_year_id uuid NOT NULL,
    grade_level_id uuid NOT NULL,
    name           text NOT NULL CHECK (length(name) BETWEEN 1 AND 50 AND name = btrim(name)),
    name_key       text NOT NULL GENERATED ALWAYS AS (lower(name)) STORED, -- FR-009: trimmed, case-folded
    capacity       smallint CHECK (capacity BETWEEN 1 AND 100),
    archived_at    timestamptz,
    version        integer NOT NULL DEFAULT 1 CHECK (version > 0),
    created_at     timestamptz NOT NULL DEFAULT now(),
    updated_at     timestamptz NOT NULL DEFAULT now(),
    UNIQUE (unit_id, id),
    UNIQUE (unit_id, school_year_id, name_key),
    FOREIGN KEY (unit_id, school_year_id) REFERENCES school_year (unit_id, id),
    FOREIGN KEY (unit_id, grade_level_id) REFERENCES grade_level (unit_id, id)
);
CREATE INDEX class_group_grade_idx ON class_group (unit_id, grade_level_id) WHERE archived_at IS NULL;

-- Append-only (BR-002). A NULL staff_id clears the homeroom when the teacher leaves (FR-013). staff_id is a people
-- staff id; people owns that table, so there is no foreign key across the schemas.
CREATE TABLE homeroom_assignment (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    class_group_id uuid NOT NULL,
    staff_id       uuid,
    effective_from date NOT NULL,
    reason         text NOT NULL CHECK (reason IN ('assigned', 'staff_left')),
    recorded_by    text NOT NULL CHECK (length(recorded_by) BETWEEN 1 AND 200), -- the scope's subject
    created_at     timestamptz NOT NULL DEFAULT now(),
    CHECK ((staff_id IS NULL) = (reason = 'staff_left')),
    FOREIGN KEY (unit_id, class_group_id) REFERENCES class_group (unit_id, id)
);
CREATE INDEX homeroom_class_idx ON homeroom_assignment (class_group_id, effective_from DESC, created_at DESC);
CREATE INDEX homeroom_staff_idx ON homeroom_assignment (staff_id, effective_from DESC);

-- roster.homeroom_assigned and later roster events, written in the same transaction as the change.
CREATE TABLE outbox (
    id           uuid PRIMARY KEY,
    name         text NOT NULL,
    unit_id      uuid NOT NULL,
    occurred_at  timestamptz NOT NULL,
    payload      jsonb NOT NULL,
    published_at timestamptz
);
CREATE INDEX outbox_unpublished_idx ON outbox (occurred_at) WHERE published_at IS NULL;

ALTER TABLE grade_level ENABLE ROW LEVEL SECURITY;
ALTER TABLE grade_level FORCE ROW LEVEL SECURITY;
CREATE POLICY grade_level_tenant ON grade_level
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));

ALTER TABLE class_group ENABLE ROW LEVEL SECURITY;
ALTER TABLE class_group FORCE ROW LEVEL SECURITY;
CREATE POLICY class_group_tenant ON class_group
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));

ALTER TABLE homeroom_assignment ENABLE ROW LEVEL SECURITY;
ALTER TABLE homeroom_assignment FORCE ROW LEVEL SECURITY;
CREATE POLICY homeroom_assignment_tenant ON homeroom_assignment
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));

ALTER TABLE outbox ENABLE ROW LEVEL SECURITY;
ALTER TABLE outbox FORCE ROW LEVEL SECURITY;
CREATE POLICY outbox_tenant ON outbox
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));

GRANT SELECT, INSERT, UPDATE ON grade_level, class_group TO cendekia_app;
GRANT SELECT, INSERT ON homeroom_assignment, outbox TO cendekia_app;

-- The worker's outbox relay reads and marks every unit's events (kernel/event.Relay).
GRANT USAGE ON SCHEMA roster TO cendekia_relay;
GRANT SELECT, UPDATE (published_at) ON outbox TO cendekia_relay;
CREATE POLICY outbox_relay ON outbox TO cendekia_relay USING (true) WITH CHECK (true);

-- +goose Down
-- Grade levels go, so their replay records go too: a retried seed or create
-- must not return grades that no longer exist. School year records stay. The
-- owner lifts FORCE for the delete because no unit is in scope here.
ALTER TABLE idempotency NO FORCE ROW LEVEL SECURITY;
DELETE FROM idempotency AS i
WHERE EXISTS (
    SELECT 1
    FROM jsonb_array_elements(CASE WHEN jsonb_typeof(i.response) = 'array' THEN i.response ELSE '[]'::jsonb END) AS e (grade)
    JOIN grade_level AS g ON g.unit_id = i.unit_id AND g.id::text = e.grade ->> 'id'
);
ALTER TABLE idempotency FORCE ROW LEVEL SECURITY;
REVOKE SELECT, UPDATE (published_at) ON outbox FROM cendekia_relay;
REVOKE USAGE ON SCHEMA roster FROM cendekia_relay;
DROP TABLE outbox;
DROP TABLE homeroom_assignment;
DROP TABLE class_group;
DROP TABLE grade_level;
