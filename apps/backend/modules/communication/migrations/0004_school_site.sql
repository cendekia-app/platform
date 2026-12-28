-- +goose Up
-- The public site of a school (0072). foundation_id and name are copies, because another school of the foundation cannot read org.
CREATE TABLE site (
    unit_id       uuid PRIMARY KEY DEFAULT tenancy.current_unit(),
    foundation_id uuid NOT NULL,
    name          text NOT NULL CHECK (length(name) BETWEEN 1 AND 200),
    address       text NOT NULL CHECK (address ~ '^[a-z0-9][a-z0-9-]{1,38}[a-z0-9]$'),
    tagline       text NOT NULL DEFAULT '' CHECK (length(tagline) <= 200),
    open          boolean NOT NULL DEFAULT false,
    version       integer NOT NULL DEFAULT 1 CHECK (version > 0),
    CONSTRAINT site_address UNIQUE (address)
);

-- What the office writes, and beside it what visitors read since the principal published it.
CREATE TABLE site_page (
    unit_id    uuid NOT NULL DEFAULT tenancy.current_unit(),
    slug       text NOT NULL CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$' AND length(slug) <= 40 AND slug NOT IN ('berita', 'galeri')),
    place      integer NOT NULL CHECK (place >= 0),
    title      text NOT NULL CHECK (length(title) BETWEEN 1 AND 80),
    body       text NOT NULL CHECK (length(body) <= 10000),
    live_title text CHECK (length(live_title) BETWEEN 1 AND 80),
    live_body  text CHECK (length(live_body) BETWEEN 1 AND 10000),
    live_at    timestamptz,
    PRIMARY KEY (unit_id, slug),
    CHECK ((live_title IS NULL) = (live_at IS NULL) AND (live_body IS NULL) = (live_at IS NULL))
);

CREATE TABLE site_news (
    unit_id         uuid NOT NULL DEFAULT tenancy.current_unit(),
    announcement_id uuid NOT NULL,
    added_at        timestamptz NOT NULL,
    PRIMARY KEY (unit_id, announcement_id),
    FOREIGN KEY (unit_id, announcement_id) REFERENCES announcement (unit_id, id)
);

-- The bytes lie in private storage under the ID.
CREATE TABLE site_photo (
    id       uuid PRIMARY KEY,
    unit_id  uuid NOT NULL DEFAULT tenancy.current_unit(),
    caption  text NOT NULL CHECK (length(caption) BETWEEN 1 AND 200),
    width    integer NOT NULL CHECK (width BETWEEN 1 AND 4000),
    height   integer NOT NULL CHECK (height BETWEEN 1 AND 4000),
    live     boolean NOT NULL DEFAULT false,
    added_at timestamptz NOT NULL,
    UNIQUE (unit_id, id)
);
CREATE INDEX site_photo_newest ON site_photo (unit_id, added_at DESC);

-- Whose name or face an item holds. Without consent for any of them the item is hidden.
CREATE TABLE site_child (
    unit_id    uuid NOT NULL DEFAULT tenancy.current_unit(),
    item       text NOT NULL CHECK (length(item) BETWEEN 3 AND 60),
    student_id uuid NOT NULL,
    PRIMARY KEY (unit_id, item, student_id)
);

-- +goose StatementBegin
DO $$
DECLARE t text;
BEGIN
    FOREACH t IN ARRAY ARRAY['site', 'site_page', 'site_news', 'site_photo', 'site_child'] LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
        EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
        EXECUTE format('CREATE POLICY %I ON %I TO cendekia_app USING (unit_id = (SELECT tenancy.current_unit()))
            WITH CHECK (unit_id = (SELECT tenancy.current_unit()))', t || '_tenant', t);
        EXECUTE format('GRANT SELECT, INSERT ON %I TO cendekia_app', t);
    END LOOP;
END
$$;
-- +goose StatementEnd
GRANT UPDATE (foundation_id, name, address, tagline, open, version) ON site TO cendekia_app;
GRANT UPDATE (place, title, body, live_title, live_body, live_at), DELETE ON site_page TO cendekia_app;
GRANT UPDATE (live) ON site_photo TO cendekia_app;
GRANT DELETE ON site_news, site_photo, site_child TO cendekia_app;

-- A visitor has no account. The request names one address, and only what is published under it can be read (NFR-003).
CREATE FUNCTION visited_site() RETURNS uuid LANGUAGE sql STABLE SECURITY DEFINER SET search_path = communication, pg_temp
    AS $$ SELECT unit_id FROM communication.site WHERE open AND address = nullif(current_setting('app.site_address', true), '') $$;
REVOKE ALL ON FUNCTION visited_site() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION visited_site() TO cendekia_applicant;
CREATE POLICY site_visited ON site FOR SELECT TO CURRENT_USER USING (true);

-- The other open sites of the foundation of the caller, for the site of its office.
CREATE FUNCTION open_sites() RETURNS TABLE (address text, name text) LANGUAGE sql STABLE SECURITY DEFINER SET search_path = communication, pg_temp
    AS $$ SELECT s.address, s.name FROM communication.site s JOIN communication.site own USING (foundation_id)
        WHERE own.unit_id = tenancy.current_unit() AND s.open AND s.unit_id <> own.unit_id ORDER BY lower(s.name), s.address LIMIT 200 $$;
REVOKE ALL ON FUNCTION open_sites() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION open_sites() TO cendekia_app;

GRANT USAGE ON SCHEMA communication TO cendekia_applicant;
GRANT SELECT (unit_id, foundation_id, name, address, tagline) ON site TO cendekia_applicant;
GRANT SELECT (unit_id, slug, place, live_title, live_body, live_at) ON site_page TO cendekia_applicant;
GRANT SELECT (unit_id, announcement_id) ON site_news TO cendekia_applicant;
GRANT SELECT (id, unit_id, caption, width, height, live, added_at) ON site_photo TO cendekia_applicant;
GRANT SELECT (id, unit_id, title, body, audience, status, published_at) ON announcement TO cendekia_applicant;
CREATE POLICY site_visitor ON site FOR SELECT TO cendekia_applicant USING (unit_id = (SELECT communication.visited_site()));
CREATE POLICY site_page_visitor ON site_page FOR SELECT TO cendekia_applicant USING (unit_id = (SELECT communication.visited_site()) AND live_at IS NOT NULL);
CREATE POLICY site_news_visitor ON site_news FOR SELECT TO cendekia_applicant USING (unit_id = (SELECT communication.visited_site()));
CREATE POLICY site_photo_visitor ON site_photo FOR SELECT TO cendekia_applicant USING (unit_id = (SELECT communication.visited_site()) AND live);
CREATE POLICY announcement_visitor ON announcement FOR SELECT TO cendekia_applicant
    USING (unit_id = (SELECT communication.visited_site()) AND status = 'published' AND audience = 'school'
        AND EXISTS (SELECT FROM communication.site_news n WHERE (n.unit_id, n.announcement_id) = (announcement.unit_id, announcement.id)));

-- +goose Down
DROP POLICY announcement_visitor ON announcement;
REVOKE ALL ON announcement FROM cendekia_applicant;
DROP TABLE site_child, site_photo, site_news, site_page, site CASCADE;
DROP FUNCTION open_sites(), visited_site();
REVOKE USAGE ON SCHEMA communication FROM cendekia_applicant;
