-- +goose Up
-- A notice to the staff, the whole school or one class. Its text never changes once it is published.
CREATE TABLE announcement (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    title          text NOT NULL CHECK (length(title) BETWEEN 3 AND 120 AND title = btrim(title)),
    body           text NOT NULL CHECK (length(body) BETWEEN 1 AND 4000),
    audience       text NOT NULL CHECK (audience IN ('staff', 'school', 'class')),
    class_group_id uuid,
    class_name     text CHECK (length(class_name) BETWEEN 1 AND 50),
    status         text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published', 'withdrawn')),
    author_id      uuid NOT NULL,
    submission_key text NOT NULL CHECK (length(submission_key) BETWEEN 1 AND 128),
    published_by   uuid,
    published_at   timestamptz,
    withdrawn_by   uuid,
    withdrawn_at   timestamptz,
    withdrawn_note text CHECK (length(withdrawn_note) BETWEEN 5 AND 200),
    version        integer NOT NULL DEFAULT 1 CHECK (version > 0),
    created_at     timestamptz NOT NULL DEFAULT now(),
    UNIQUE (unit_id, id),
    UNIQUE (unit_id, author_id, submission_key),
    CHECK ((audience = 'class') = (class_group_id IS NOT NULL)),
    CHECK ((class_group_id IS NULL) = (class_name IS NULL)),
    CHECK ((published_at IS NULL) = (published_by IS NULL)),
    CHECK ((status = 'withdrawn') = (withdrawn_at IS NOT NULL)),
    CHECK ((withdrawn_at IS NULL) = (withdrawn_by IS NULL)),
    CHECK (status <> 'published' OR published_at IS NOT NULL),
    CHECK (status <> 'draft' OR published_at IS NULL),
    CHECK (status <> 'withdrawn' OR published_at IS NULL OR withdrawn_note IS NOT NULL)
);
CREATE INDEX announcement_newest ON announcement (unit_id, (coalesce(published_at, created_at)) DESC, id DESC);

ALTER TABLE announcement ENABLE ROW LEVEL SECURITY;
ALTER TABLE announcement FORCE ROW LEVEL SECURITY;
CREATE POLICY announcement_tenant ON announcement
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));

-- +goose StatementBegin
CREATE FUNCTION announcement_keeps_its_text() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF OLD.status = 'withdrawn' THEN
        RAISE EXCEPTION 'a withdrawn announcement does not change' USING ERRCODE = '23514';
    END IF;
    IF OLD.status = 'published' AND (NEW.title, NEW.body, NEW.audience, NEW.class_group_id, NEW.published_by, NEW.published_at)
        IS DISTINCT FROM (OLD.title, OLD.body, OLD.audience, OLD.class_group_id, OLD.published_by, OLD.published_at) THEN
        RAISE EXCEPTION 'a published announcement keeps its text' USING ERRCODE = '23514';
    END IF;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER announcement_keeps_its_text BEFORE UPDATE ON announcement FOR EACH ROW EXECUTE FUNCTION announcement_keeps_its_text();

GRANT USAGE ON SCHEMA communication TO cendekia_app;
GRANT SELECT, INSERT ON announcement TO cendekia_app;
GRANT UPDATE (title, body, audience, class_group_id, class_name, status, published_by, published_at, withdrawn_by, withdrawn_at, withdrawn_note, version)
    ON announcement TO cendekia_app;

-- +goose Down
DROP TABLE announcement;
DROP FUNCTION announcement_keeps_its_text();
REVOKE USAGE ON SCHEMA communication FROM cendekia_app;
