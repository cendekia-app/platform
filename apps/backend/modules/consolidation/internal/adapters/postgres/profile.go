package postgres

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	d "github.com/cendekia-app/platform/apps/backend/modules/consolidation/internal/domain"
)

func (s session) Profile(ctx context.Context) (d.Profile, error) {
	rows, err := db.List(ctx, s.tx, "read the foundation's profile", `SELECT deed_number,deed_on,decree_number,decree_on,tax_number,address,phone,email,website,members,version
 FROM consolidation.foundation_profile`, nil, func(row pgx.CollectableRow) (d.Profile, error) {
		var p d.Profile
		var members []byte
		if err := row.Scan(&p.Deed.Number, &p.Deed.On, &p.Decree.Number, &p.Decree.On, &p.TaxNumber, &p.Address, &p.Phone, &p.Email, &p.Website, &members, &p.Version); err != nil {
			return p, db.Doing("scan the foundation's profile", err)
		}
		return p, db.Doing("read members", json.Unmarshal(members, &p.Members))
	})
	if err != nil || len(rows) == 0 {
		return d.Profile{Members: []d.Member{}}, err
	}
	return rows[0], nil
}

// SaveProfile writes the first version as version 2, because the client reads a profile nobody wrote as version 1.
func (s session) SaveProfile(ctx context.Context, p d.Profile) error {
	members, err := json.Marshal(p.Members)
	if err != nil {
		return db.Doing("write members", err)
	}
	n, err := s.tx.Run(ctx, "save the foundation's profile", `INSERT INTO consolidation.foundation_profile AS now(deed_number,deed_on,decree_number,decree_on,tax_number,address,phone,email,website,members,version)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
 ON CONFLICT (unit_id) DO UPDATE SET deed_number=excluded.deed_number,deed_on=excluded.deed_on,decree_number=excluded.decree_number,decree_on=excluded.decree_on,tax_number=excluded.tax_number,
 address=excluded.address,phone=excluded.phone,email=excluded.email,website=excluded.website,members=excluded.members,version=excluded.version WHERE now.version=excluded.version-1`,
		p.Deed.Number, p.Deed.On, p.Decree.Number, p.Decree.On, p.TaxNumber, p.Address, p.Phone, p.Email, p.Website, members, p.Version)
	return saved(n, err, p.Version)
}
