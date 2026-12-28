-- +goose Up
ALTER TABLE unit
    ADD COLUMN address jsonb CHECK (jsonb_typeof(address) = 'object'),
    ADD COLUMN phone text CHECK (phone ~ '^\+62[1-9][0-9]{7,11}$'),
    ADD COLUMN email text CHECK (length(email) <= 254),
    ADD COLUMN website text CHECK (website ~ '^https://' AND length(website) <= 200),
    ADD COLUMN letterhead_tagline text CHECK (length(letterhead_tagline) <= 200),
    ADD COLUMN logo_key text CHECK (length(logo_key) <= 300),
    ADD COLUMN logo_type text CHECK (logo_type IN ('image/png','image/jpeg')),
    ADD CONSTRAINT logo_pair CHECK ((logo_key IS NULL) = (logo_type IS NULL));

GRANT UPDATE(address,phone,email,website,letterhead_tagline,logo_key,logo_type,time_zone,version) ON unit TO cendekia_app;

-- +goose Down
REVOKE UPDATE(address,phone,email,website,letterhead_tagline,logo_key,logo_type,time_zone,version) ON unit FROM cendekia_app;
ALTER TABLE unit DROP COLUMN address, DROP COLUMN phone, DROP COLUMN email, DROP COLUMN website,
    DROP COLUMN letterhead_tagline, DROP COLUMN logo_key, DROP COLUMN logo_type;
