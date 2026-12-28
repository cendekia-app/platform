package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	a "github.com/cendekia-app/platform/apps/backend/modules/importer/internal/application"
)

// Only a client submission can add a key to the denominator. The commit path
// retains a correction digest only when the key has already been submitted.
func (s Store) Counts(ctx context.Context) (out []a.KeyCount, err error) {
	err = s.run(ctx, func(tx pgx.Tx, _ string) error {
		rows, e := tx.Query(ctx, `WITH keys AS (
 SELECT k.kind,k.key_digest,bool_or(k.recorded) recorded,
 (array_agg(k.excluded_code ORDER BY i.committed_at DESC,k.id DESC))[1] reason
 FROM importer.import_key k JOIN importer.import i ON (i.unit_id,i.id)=(k.unit_id,k.import_id)
 WHERE i.status='committed'
 GROUP BY k.kind,k.key_digest HAVING bool_or(k.source='client_submission')
 )
 SELECT kind,recorded,CASE WHEN recorded THEN '' ELSE coalesce(reason,'excluded') END,count(*)::int
 FROM keys GROUP BY 1,2,3 ORDER BY 1,3`)
		if e != nil {
			return fmt.Errorf("query submitted keys: %w", e)
		}
		out, e = pgx.CollectRows(rows, func(row pgx.CollectableRow) (a.KeyCount, error) {
			var k a.KeyCount
			if scanErr := row.Scan(&k.Kind, &k.Recorded, &k.Reason, &k.Total); scanErr != nil {
				return k, fmt.Errorf("read submitted key count: %w", scanErr)
			}
			return k, nil
		})
		if e != nil {
			return fmt.Errorf("read submitted keys: %w", e)
		}
		return nil
	})
	return
}
