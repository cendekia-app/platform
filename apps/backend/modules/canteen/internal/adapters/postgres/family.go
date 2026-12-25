package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/canteen/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/canteen/internal/domain"
)

// ChildPocket asks functions that know the child of the request; the tables themselves are closed to families.
func (s Store) ChildPocket(ctx context.Context, day value.Date, since time.Time) (out a.ChildPocket, err error) {
	err = db.InTenantTx(ctx, s.Pool, "read a child's pocket money", func(tx db.TenantTx) error {
		out.Purse, err = one(db.List(ctx, tx, "read purse", `SELECT balance,spent,school_limit,own_limit,own_set_by FROM canteen.family_purse($1)`, []any{day}, pgx.RowToStructByPos[d.Purse]))
		if err != nil {
			return err
		}
		at := map[value.ID]int{}
		out.Movements, err = db.List(ctx, tx, "read movements", `SELECT id,kind,stall,amount,note,late,day,recorded_at,corrected FROM canteen.family_movements($1)`, []any{since}, func(row pgx.CollectableRow) (a.ChildMovement, error) {
			var m a.ChildMovement
			err := row.Scan(&m.ID, &m.Kind, &m.Stall, &m.Amount, &m.Note, &m.Late, &m.Day, &m.At, &m.Corrected)
			at[m.ID] = len(at)
			return m, db.Doing("scan movement", err)
		})
		if err != nil {
			return err
		}
		_, err = db.List(ctx, tx, "read purchases", `SELECT movement_id,name,price,quantity,learning FROM canteen.family_lines($1)`, []any{since}, func(row pgx.CollectableRow) (value.ID, error) {
			var id value.ID
			var l d.Line
			err := row.Scan(&id, &l.Name, &l.Price, &l.Quantity, &l.Learning)
			if i, ok := at[id]; ok {
				out.Movements[i].Lines = append(out.Movements[i].Lines, l)
			}
			return id, db.Doing("scan purchase", err)
		})
		return err
	})
	return out, err
}

func (s Store) SaveChildLimit(ctx context.Context, p a.Parent, limit *value.Rupiah, c a.Change) error {
	return db.InTenantTx(ctx, s.Pool, "set a child's limit", func(tx db.TenantTx) error {
		x := session{s, tx}
		if err := x.SaveLimit(ctx, p.Child, limit, "guardian", p.Account, p.At); err != nil {
			return err
		}
		return x.Record(ctx, c)
	})
}
