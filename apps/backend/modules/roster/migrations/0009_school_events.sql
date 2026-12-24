-- +goose Up
-- The school calendar's own entries (spec 0007, FR-074). Days off stay in the attendance policy and semesters in
-- school_year, so each fact has one home.
CREATE TABLE school_event (
    id         uuid PRIMARY KEY,
    unit_id    uuid NOT NULL DEFAULT tenancy.current_unit(),
    title      text NOT NULL CHECK (length(title) BETWEEN 1 AND 120),
    kind       text NOT NULL CHECK (kind IN ('activity', 'exam', 'meeting')),
    starts_on  date NOT NULL,
    ends_on    date NOT NULL CHECK (ends_on >= starts_on),
    note       text NOT NULL DEFAULT '' CHECK (length(note) <= 300),
    removed_at timestamptz,
    version    integer NOT NULL DEFAULT 1 CHECK (version > 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (unit_id, id)
);
CREATE INDEX school_event_days_idx ON school_event (unit_id, starts_on, ends_on) WHERE removed_at IS NULL;

ALTER TABLE school_event ENABLE ROW LEVEL SECURITY;
ALTER TABLE school_event FORCE ROW LEVEL SECURITY;
CREATE POLICY school_event_tenant ON school_event
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT, UPDATE ON school_event TO cendekia_app;

-- +goose Down
DROP TABLE school_event;
