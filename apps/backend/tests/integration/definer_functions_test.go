//go:build integration

package integration

import (
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/modules"
)

// A function that runs with its owner's rights must name its search path, look in pg_temp last and be closed to PUBLIC.
// Otherwise any login could call it, or slip its own table in front of the real one.
func TestOwnerRightsFunctionsAreClosed(t *testing.T) {
	t.Parallel()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, modules.All)
	rows, err := d.Owner.Query(t.Context(), `SELECT p.oid::regprocedure::text FROM pg_proc p JOIN pg_namespace n ON n.oid=p.pronamespace
 WHERE p.prosecdef AND n.nspname NOT LIKE 'pg\_%' AND n.nspname<>'information_schema' AND (
  NOT EXISTS (SELECT FROM unnest(p.proconfig) c WHERE c LIKE 'search_path=%pg_temp')
  OR EXISTS (SELECT FROM aclexplode(coalesce(p.proacl,acldefault('f',p.proowner))) a WHERE a.grantee=0 AND a.privilege_type='EXECUTE'))
 ORDER BY 1`)
	if err != nil {
		t.Fatal(err)
	}
	open, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range open {
		t.Errorf("%s runs as its owner and is open to PUBLIC or to a temporary table", name)
	}
}
