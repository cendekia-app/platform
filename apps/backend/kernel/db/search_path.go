package db

import "github.com/jackc/pgx/v5/pgconn"

// useSchema makes schema the search_path of every connection opened with cfg. It goes in the options startup
// parameter: Neon's proxy drops a search_path parameter, and a SET after connecting does not stay with the client
// behind a transaction pooler. Such a pooler refuses options instead, so the connection fails rather than running
// in another schema.
func useSchema(cfg *pgconn.Config, schema string) {
	options := "-c search_path=" + schema
	if given := cfg.RuntimeParams["options"]; given != "" {
		options = given + " " + options
	}
	cfg.RuntimeParams["options"] = options
	delete(cfg.RuntimeParams, "search_path") // a parameter of its own would override options
}
