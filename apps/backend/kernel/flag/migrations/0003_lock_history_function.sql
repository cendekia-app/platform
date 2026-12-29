-- +goose Up
-- A function that runs as its owner looks up temporary objects last and is called only by its trigger.
ALTER FUNCTION record_feature_flag_change() SET search_path = pg_catalog, pg_temp;
REVOKE ALL ON FUNCTION record_feature_flag_change() FROM PUBLIC;

-- +goose Down
GRANT EXECUTE ON FUNCTION record_feature_flag_change() TO PUBLIC;
ALTER FUNCTION record_feature_flag_change() SET search_path = pg_catalog;
