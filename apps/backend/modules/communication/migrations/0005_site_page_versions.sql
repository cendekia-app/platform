-- +goose Up
ALTER TABLE site_page
    ADD COLUMN page_id uuid NOT NULL DEFAULT gen_random_uuid(),
    ADD COLUMN version integer NOT NULL DEFAULT 1;
GRANT UPDATE (version) ON site_page TO cendekia_app;

-- +goose Down
ALTER TABLE site_page DROP COLUMN version, DROP COLUMN page_id;
