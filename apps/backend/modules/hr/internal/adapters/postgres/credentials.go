package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/hr/internal/domain"
)

// A school-wide query is for reporting lines only. Never load memberships for the chart.
func (s session) Credentials(ctx context.Context, staff, id value.ID) ([]d.Credential, error) {
	return db.List(ctx, s.tx, "read staff credentials", `SELECT id,staff_id,kind,starts_on,ends_on,superior_id,sealed,key_version,last_four,version
 FROM hr.credential WHERE unit_id=`+db.ReadableUnit+` AND
 (($1::uuid IS NULL AND $2::uuid IS NULL AND kind='superior') OR staff_id=$1 OR id=$2)
 ORDER BY starts_on DESC,kind,staff_id`, []any{optional(staff), optional(id)}, func(row pgx.CollectableRow) (d.Credential, error) {
		var r d.Credential
		var end *value.Date
		var superior *value.ID
		err := row.Scan(&r.ID, &r.Staff, &r.Kind, &r.StartsOn, &end, &superior, &r.Sealed, &r.KeyVersion, &r.LastFour, &r.Version)
		if end != nil {
			r.EndsOn = *end
		}
		if superior != nil {
			r.SuperiorID = *superior
		}
		return r, db.Doing("scan staff credential", err)
	})
}

func (s session) SaveCredential(ctx context.Context, c d.Credential) error {
	n, err := s.tx.Run(ctx, "save staff credential", `INSERT INTO hr.credential AS c
 (id,staff_id,kind,starts_on,ends_on,superior_id,sealed,key_version,last_four,version)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
 ON CONFLICT (unit_id,staff_id,kind,starts_on) DO UPDATE SET
 (ends_on,superior_id,sealed,key_version,last_four,version)=
 (excluded.ends_on,excluded.superior_id,excluded.sealed,excluded.key_version,excluded.last_four,excluded.version)
 WHERE c.id=excluded.id AND c.version=excluded.version-1`, c.ID, c.Staff, c.Kind, c.StartsOn, optionalDay(c.EndsOn), optional(c.SuperiorID), c.Sealed, c.KeyVersion, c.LastFour, c.Version)
	return saved(n, err, c.Version)
}
