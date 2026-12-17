package tenancy

import (
	"embed"
	"io/fs"
)

// Schema holds the functions every row-level security policy calls
// (current_unit, readable_units, current_subject, current_foundation). It is
// migrated before any module.
const Schema = "tenancy"

//go:embed migrations/*.sql
var migrations embed.FS

// Migrations returns the migrations of Schema.
func Migrations() fs.FS {
	sub, err := fs.Sub(migrations, "migrations")
	if err != nil {
		panic(err) // the folder is embedded at build time
	}
	return sub
}
