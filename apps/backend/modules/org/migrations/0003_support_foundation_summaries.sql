-- +goose Up
ALTER TABLE unit
    ADD COLUMN nsm text UNIQUE CHECK (nsm ~ '^[0-9]{12}$'),
    ADD COLUMN time_zone text NOT NULL DEFAULT 'Asia/Jakarta'
        CHECK (time_zone IN ('Asia/Jakarta','Asia/Makassar','Asia/Jayapura')),
    ADD COLUMN version integer NOT NULL DEFAULT 1 CHECK (version > 0);

-- +goose Down
ALTER TABLE unit DROP COLUMN version, DROP COLUMN time_zone, DROP COLUMN nsm;
