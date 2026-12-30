package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/coop/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/coop/internal/domain"
)

// ChildCoop asks functions that know the child of the request; the tables themselves are closed to families.
func (s Store) ChildCoop(ctx context.Context, since time.Time, schoolwear bool) (out a.ChildCoop, err error) {
	err = db.InTenantTx(ctx, s.Pool, "read a child's cooperative", func(tx db.TenantTx) error {
		x := family{tx}
		if out.Member, err = x.member(ctx); err != nil {
			return err
		}
		if out.Movements, err = x.movements(ctx, since); err != nil {
			return err
		}
		if out.Products, err = x.products(ctx, schoolwear); err != nil {
			return err
		}
		out.Orders, err = x.orders(ctx)
		return err
	})
	return out, err
}

type family struct{ tx db.TenantTx }

func (f family) member(ctx context.Context) (*a.Membership, error) {
	m, err := one(db.List(ctx, f.tx, "read membership", `SELECT number,joined_on,entry,regular,voluntary FROM coop.family_member()`, nil, func(row pgx.CollectableRow) (a.Membership, error) {
		var m a.Membership
		return m, db.Doing("scan membership", row.Scan(&m.Number, &m.JoinedOn, &m.Entry, &m.Regular, &m.Voluntary))
	}))
	if errors.Is(err, d.ErrNotFound) {
		return nil, nil //nolint:nilnil // a child who is no member
	}
	return &m, err
}

func (f family) movements(ctx context.Context, since time.Time) ([]a.ChildMovement, error) {
	at := map[value.ID]int{}
	out, err := db.List(ctx, f.tx, "read movements", `SELECT id,kind,amount,note,recorded_at,corrected FROM coop.family_movements($1)`, []any{since}, func(row pgx.CollectableRow) (a.ChildMovement, error) {
		var m a.ChildMovement
		err := row.Scan(&m.ID, &m.Kind, &m.Amount, &m.Note, &m.At, &m.Corrected)
		at[m.ID] = len(at)
		return m, db.Doing("scan movement", err)
	})
	if err != nil {
		return nil, err
	}
	_, err = db.List(ctx, f.tx, "read purchases", `SELECT movement_id,name,price,quantity FROM coop.family_lines($1)`, []any{since}, func(row pgx.CollectableRow) (value.ID, error) {
		var id value.ID
		var l d.Line
		err := row.Scan(&id, &l.Name, &l.Price, &l.Quantity)
		if i, ok := at[id]; ok {
			out[i].Lines = append(out[i].Lines, l)
		}
		return id, db.Doing("scan purchase", err)
	})
	return out, err
}

func (f family) products(ctx context.Context, schoolwear bool) ([]a.Offered, error) {
	var out []a.Offered
	_, err := db.List(ctx, f.tx, "read offers", `SELECT product_id,name,kind,about,variant_id,label,price,in_stock FROM coop.family_products($1)`, []any{schoolwear}, func(row pgx.CollectableRow) (value.ID, error) {
		var p a.Offered
		var v a.Offer
		err := row.Scan(&p.ID, &p.Name, &p.Kind, &p.About, &v.ID, &v.Label, &v.Price, &v.InStock)
		if len(out) == 0 || out[len(out)-1].ID != p.ID {
			out = append(out, p)
		}
		last := &out[len(out)-1]
		last.Offers = append(last.Offers, v)
		return v.ID, db.Doing("scan offer", err)
	})
	return out, err
}

func (f family) orders(ctx context.Context) ([]d.Order, error) {
	var out []d.Order
	_, err := db.List(ctx, f.tx, "read orders", `SELECT id,state,reason,ordered_at,name,price,quantity FROM coop.family_orders()`, nil, func(row pgx.CollectableRow) (value.ID, error) {
		var o d.Order
		var l d.OrderLine
		err := row.Scan(&o.ID, &o.State, &o.Reason, &o.At, &l.Name, &l.Price, &l.Quantity)
		if len(out) == 0 || out[len(out)-1].ID != o.ID {
			out = append(out, o)
		}
		last := &out[len(out)-1]
		last.Lines = append(last.Lines, l)
		return o.ID, db.Doing("scan order", err)
	})
	return out, err
}

func (s Store) PlaceOrder(ctx context.Context, p a.Parent, order value.ID, picks []d.Pick, schoolwear bool, c a.Change) (replay bool, err error) {
	variants, quantities := make([]value.ID, len(picks)), make([]int32, len(picks))
	for i, x := range picks {
		variants[i], quantities[i] = x.Variant, x.Quantity
	}
	err = db.InTenantTx(ctx, s.Pool, "place an order", func(tx db.TenantTx) error {
		before, err := db.List(ctx, tx, "read an order sent before", `SELECT variant_id,quantity FROM coop.family_ordered($1)`, []any{order}, pgx.RowToStructByPos[d.Pick])
		if err != nil {
			return err
		}
		if len(before) > 0 {
			if replay = d.SamePicks(before, picks); !replay {
				return d.ErrKeyReused
			}
			return nil
		}
		n, err := one(db.List(ctx, tx, "place order", `SELECT coop.family_order($1,$2,$3,$4,$5,$6)`, []any{order, variants, quantities, schoolwear, p.Account, p.At}, pgx.RowTo[int32]))
		switch {
		case broke(err, "order_line_order_id_variant_id_key"):
			return d.ErrNotFound
		case err != nil:
			return err
		case n < 0:
			return d.ErrManyOrders
		case int(n) != len(picks):
			return d.ErrNotFound
		}
		return session{s, tx}.Record(ctx, c)
	})
	return replay, err
}

func (s Store) CancelOrder(ctx context.Context, p a.Parent, order value.ID, c a.Change) error {
	return db.InTenantTx(ctx, s.Pool, "cancel an order", func(tx db.TenantTx) error {
		_, err := one(db.List(ctx, tx, "cancel order", `SELECT id FROM coop.family_cancel_order($1,$2)`, []any{order, p.At}, pgx.RowTo[value.ID]))
		if errors.Is(err, d.ErrNotFound) {
			return d.ErrOrderChanged
		}
		if err != nil {
			return err
		}
		return session{s, tx}.Record(ctx, c)
	})
}
