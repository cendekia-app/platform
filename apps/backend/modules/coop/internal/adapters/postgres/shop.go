package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/coop/internal/domain"
)

// standing leaves out goods whose record was corrected.
const standing = `NOT EXISTS (SELECT 1 FROM coop.correction c WHERE c.unit_id=l.unit_id AND c.movement_id=l.movement_id AND c.state='approved')`

func (s session) Products(ctx context.Context) ([]d.Product, error) {
	out, err := db.List(ctx, s.tx, "read products", `SELECT id,name,kind,about,archived,version FROM coop.product WHERE unit_id=tenancy.current_unit() ORDER BY lower(name),id`, nil, func(row pgx.CollectableRow) (d.Product, error) {
		var p d.Product
		return p, db.Doing("scan product", row.Scan(&p.ID, &p.Name, &p.Kind, &p.About, &p.Archived, &p.Version))
	})
	if err != nil {
		return nil, err
	}
	at := make(map[value.ID]int, len(out))
	for i, p := range out {
		at[p.ID] = i
	}
	_, err = db.List(ctx, s.tx, "read shelves", `SELECT v.product_id,v.id,v.label,v.price,v.archived,coalesce(sum(l.quantity),0)::int,coalesce(sum(l.cost),0)::bigint
 FROM coop.variant v LEFT JOIN coop.movement_line l ON l.unit_id=v.unit_id AND l.variant_id=v.id AND `+standing+`
 WHERE v.unit_id=tenancy.current_unit() GROUP BY v.id ORDER BY v.product_id,v.place,v.id`, nil, func(row pgx.CollectableRow) (value.ID, error) {
		var product value.ID
		var v d.Variant
		err := row.Scan(&product, &v.ID, &v.Label, &v.Price, &v.Archived, &v.Quantity, &v.Worth)
		if err == nil {
			out[at[product]].Variants = append(out[at[product]].Variants, v)
		}
		return v.ID, db.Doing("scan shelf", err)
	})
	return out, err
}

func (s session) SaveProduct(ctx context.Context, p d.Product) error {
	sql := `UPDATE coop.product SET name=$2,kind=$3,about=$4,archived=$5,version=$6 WHERE unit_id=tenancy.current_unit() AND id=$1 AND version=$6-1`
	if p.Version == 1 {
		sql = `INSERT INTO coop.product(id,name,kind,about,archived,version) VALUES($1,$2,$3,$4,$5,$6)`
	}
	n, err := s.tx.Run(ctx, "save product", sql, p.ID, p.Name, p.Kind, p.About, p.Archived, p.Version)
	if broke(err, "product_name") {
		return d.ErrNameTaken
	}
	if err != nil {
		return err
	}
	if n == 0 {
		now, err := one(db.List(ctx, s.tx, "read product version", `SELECT version FROM coop.product WHERE unit_id=tenancy.current_unit() AND id=$1`, []any{p.ID}, pgx.RowTo[int32]))
		if err != nil {
			return err
		}
		return &d.VersionError{Current: now}
	}
	if _, err := s.tx.Run(ctx, "clear sizes", `UPDATE coop.variant SET archived=true WHERE unit_id=tenancy.current_unit() AND product_id=$1 AND NOT archived`, p.ID); err != nil {
		return err
	}
	for place, v := range p.Variants {
		if _, err := s.tx.Run(ctx, "save size", `INSERT INTO coop.variant(id,product_id,label,price,place) VALUES($1,$2,$3,$4,$5)
 ON CONFLICT (id) DO UPDATE SET label=excluded.label,price=excluded.price,place=excluded.place,archived=false`, v.ID, p.ID, v.Label, v.Price, place); err != nil {
			return err
		}
	}
	return nil
}

func (s session) Returns(ctx context.Context, sale value.ID) ([]d.Line, error) {
	return db.List(ctx, s.tx, "read returns", `SELECT l.variant_id,l.name,l.price,l.quantity,l.cost FROM coop.movement m JOIN coop.movement_line l ON (l.unit_id,l.movement_id)=(m.unit_id,m.id)
 WHERE m.unit_id=tenancy.current_unit() AND m.return_of=$1`, []any{sale}, pgx.RowToStructByPos[d.Line])
}

func (s session) MovedAfter(ctx context.Context, m d.Movement) (bool, error) {
	variants := make([]value.ID, len(m.Lines))
	for i, l := range m.Lines {
		variants[i] = l.Variant
	}
	return one(db.List(ctx, s.tx, "look for later goods", `SELECT EXISTS (SELECT 1 FROM coop.movement_line l JOIN coop.movement m ON (m.unit_id,m.id)=(l.unit_id,l.movement_id)
 WHERE l.unit_id=tenancy.current_unit() AND l.variant_id=ANY($1) AND (m.recorded_at,m.id)>($2,$3) AND `+standing+`)`, []any{variants, m.At, m.ID}, pgx.RowTo[bool]))
}

const orders = `SELECT id,student_id,state,reason,ordered_at FROM coop.customer_order WHERE unit_id=tenancy.current_unit()`

func (s session) orders(ctx context.Context, sql string, args ...any) ([]d.Order, error) {
	out, err := db.List(ctx, s.tx, "read orders", sql, args, func(row pgx.CollectableRow) (d.Order, error) {
		var o d.Order
		return o, db.Doing("scan order", row.Scan(&o.ID, &o.Student, &o.State, &o.Reason, &o.At))
	})
	if err != nil || len(out) == 0 {
		return out, err
	}
	at, ids := make(map[value.ID]int, len(out)), make([]value.ID, len(out))
	for i, o := range out {
		at[o.ID], ids[i] = i, o.ID
	}
	_, err = db.List(ctx, s.tx, "read order lines", `SELECT order_id,variant_id,name,price,quantity FROM coop.order_line WHERE unit_id=tenancy.current_unit() AND order_id=ANY($1) ORDER BY order_id,line`, []any{ids}, func(row pgx.CollectableRow) (value.ID, error) {
		var id value.ID
		var l d.OrderLine
		err := row.Scan(&id, &l.Variant, &l.Name, &l.Price, &l.Quantity)
		if err == nil {
			out[at[id]].Lines = append(out[at[id]].Lines, l)
		}
		return id, db.Doing("scan order line", err)
	})
	return out, err
}

func (s session) Orders(ctx context.Context, since time.Time) ([]d.Order, error) {
	return s.orders(ctx, orders+` AND (state IN ('placed','ready') OR changed_at>=$1) ORDER BY state NOT IN ('placed','ready'),ordered_at DESC,id DESC LIMIT 1000`, since)
}

func (s session) Order(ctx context.Context, id value.ID) (d.Order, error) {
	return one(s.orders(ctx, orders+` AND id=$1`, id))
}

func (s session) SetOrder(ctx context.Context, id value.ID, from []string, to, reason string, at time.Time) error {
	n, err := s.tx.Run(ctx, "change order", `UPDATE coop.customer_order SET state=$3,reason=$4,changed_at=$5 WHERE unit_id=tenancy.current_unit() AND id=$1 AND state=ANY($2)`, id, from, to, reason, at)
	if err == nil && n == 0 {
		return d.ErrOrderChanged
	}
	return err
}
