package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/canteen/internal/domain"
)

func (s session) Stalls(ctx context.Context) ([]d.Stall, error) {
	out, err := db.List(ctx, s.tx, "read stalls", `SELECT id,name,outside,archived,version FROM canteen.stall WHERE unit_id=tenancy.current_unit() ORDER BY lower(name),id`, nil, func(row pgx.CollectableRow) (d.Stall, error) {
		var x d.Stall
		return x, db.Doing("scan stall", row.Scan(&x.ID, &x.Name, &x.Outside, &x.Archived, &x.Version))
	})
	if err != nil {
		return nil, err
	}
	at := make(map[value.ID]int, len(out))
	for i, x := range out {
		at[x.ID] = i
	}
	if _, err = db.List(ctx, s.tx, "read cashiers", `SELECT stall_id,staff_id FROM canteen.stall_cashier WHERE unit_id=tenancy.current_unit() ORDER BY stall_id,staff_id`, nil, func(row pgx.CollectableRow) (value.ID, error) {
		var stall, staff value.ID
		err := row.Scan(&stall, &staff)
		if err == nil {
			out[at[stall]].Cashiers = append(out[at[stall]].Cashiers, staff)
		}
		return staff, db.Doing("scan cashier", err)
	}); err != nil {
		return nil, err
	}
	_, err = db.List(ctx, s.tx, "read menus", `SELECT stall_id,id,name,price,learning FROM canteen.menu_item WHERE unit_id=tenancy.current_unit() AND NOT archived ORDER BY stall_id,place,id`, nil, func(row pgx.CollectableRow) (value.ID, error) {
		var stall value.ID
		var x d.Item
		err := row.Scan(&stall, &x.ID, &x.Name, &x.Price, &x.Learning)
		if err == nil {
			out[at[stall]].Menu = append(out[at[stall]].Menu, x)
		}
		return x.ID, db.Doing("scan menu", err)
	})
	return out, err
}

func (s session) SaveStall(ctx context.Context, x d.Stall) error {
	sql := `UPDATE canteen.stall SET name=$2,outside=$3,archived=$4,version=$5 WHERE unit_id=tenancy.current_unit() AND id=$1 AND version=$5-1`
	if x.Version == 1 {
		sql = `INSERT INTO canteen.stall(id,name,outside,archived,version) VALUES($1,$2,$3,$4,$5)`
	}
	n, err := s.tx.Run(ctx, "save stall", sql, x.ID, x.Name, x.Outside, x.Archived, x.Version)
	if broke(err, "stall_name") {
		return d.ErrNameTaken
	}
	if err != nil {
		return err
	}
	if n == 0 {
		return s.stale(ctx, x.ID)
	}
	if _, err := s.tx.Run(ctx, "clear cashiers", `DELETE FROM canteen.stall_cashier WHERE unit_id=tenancy.current_unit() AND stall_id=$1`, x.ID); err != nil {
		return err
	}
	_, err = s.tx.Run(ctx, "name cashiers", `INSERT INTO canteen.stall_cashier(stall_id,staff_id) SELECT DISTINCT $1::uuid,unnest($2::uuid[])`, x.ID, x.Cashiers)
	return err
}

// stale tells which version a stall has now.
func (s session) stale(ctx context.Context, stall value.ID) error {
	now, err := one(db.List(ctx, s.tx, "read stall version", `SELECT version FROM canteen.stall WHERE unit_id=tenancy.current_unit() AND id=$1`, []any{stall}, pgx.RowTo[int32]))
	if err != nil {
		return err
	}
	return &d.VersionError{Current: now}
}

func (s session) SaveMenu(ctx context.Context, x d.Stall) error {
	n, err := s.tx.Run(ctx, "move stall on", `UPDATE canteen.stall SET version=$2 WHERE unit_id=tenancy.current_unit() AND id=$1 AND version=$2-1`, x.ID, x.Version)
	if err != nil {
		return err
	}
	if n == 0 {
		return s.stale(ctx, x.ID)
	}
	if _, err := s.tx.Run(ctx, "clear menu", `UPDATE canteen.menu_item SET archived=true WHERE unit_id=tenancy.current_unit() AND stall_id=$1 AND NOT archived`, x.ID); err != nil {
		return err
	}
	for place, item := range x.Menu {
		if _, err := s.tx.Run(ctx, "save menu item", `INSERT INTO canteen.menu_item(id,stall_id,name,price,learning,place) VALUES($1,$2,$3,$4,$5,$6)
 ON CONFLICT (id) DO UPDATE SET name=excluded.name,price=excluded.price,learning=excluded.learning,place=excluded.place,archived=false`, item.ID, x.ID, item.Name, item.Price, item.Learning, place); err != nil {
			return err
		}
	}
	return nil
}
