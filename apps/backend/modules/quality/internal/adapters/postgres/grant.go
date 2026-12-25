package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/quality/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/quality/internal/domain"
)

const grantColumns = `g.id,g.year,g.programme,g.state_school,g.granted,g.carried,g.approved,g.met_on,g.reason,g.half_sent_on,g.year_sent_on,g.version`

func grantFields(g *d.Grant) []any {
	return []any{&g.ID, &g.Year, &g.Programme, &g.State, &g.Granted, &g.Carried, &g.Approved, &g.MetOn, &g.Reason, &g.Half, &g.Full, &g.Version}
}

func (s session) Grants(ctx context.Context) ([]a.GrantSummary, error) {
	return db.List(ctx, s.tx, "read grants", `SELECT `+grantColumns+`,
  (SELECT coalesce(sum(quantity*price*(last_month-first_month+1)),0)::bigint FROM quality.grant_item i WHERE (i.unit_id,i.grant_id)=(g.unit_id,g.id)),r.received,r.first,r.spent
 FROM quality.grant_plan g CROSS JOIN LATERAL (SELECT coalesce(sum(amount) FILTER (WHERE item_id IS NULL),0)::bigint received,
   coalesce(sum(amount) FILTER (WHERE item_id IS NULL AND stage=1),0)::bigint first,coalesce(sum(amount) FILTER (WHERE item_id IS NOT NULL),0)::bigint spent
  FROM quality.grant_record WHERE (unit_id,grant_id)=(g.unit_id,g.id)) r
 WHERE g.unit_id=`+db.ReadableUnit+` ORDER BY g.year DESC,array_position(ARRAY['regular','performance','affirmation','regional'],g.programme)`, nil,
		func(row pgx.CollectableRow) (a.GrantSummary, error) {
			var g a.GrantSummary
			err := row.Scan(append(grantFields(&g.Grant), &g.Planned, &g.Received, &g.First, &g.Spent)...)
			return g, db.Doing("scan grant", err)
		})
}

func (s session) Grant(ctx context.Context, id value.ID, hold bool) (d.Grant, error) {
	query := `SELECT ` + grantColumns + ` FROM quality.grant_plan g WHERE g.unit_id=` + db.ReadableUnit + ` AND g.id=$1`
	if hold {
		query += ` FOR UPDATE`
	}
	g, err := first(db.List(ctx, s.tx, "read grant", query, []any{id}, func(row pgx.CollectableRow) (d.Grant, error) {
		var g d.Grant
		err := row.Scan(grantFields(&g)...)
		return g, db.Doing("scan grant", err)
	}))
	if err != nil {
		return g, err
	}
	g.Items, err = db.List(ctx, s.tx, "read planned items", `SELECT id,component,name,books,quantity,unit,price,first_month,last_month,improvement_id FROM quality.grant_item
 WHERE unit_id=`+db.ReadableUnit+` AND grant_id=$1 ORDER BY position`, []any{id}, func(row pgx.CollectableRow) (d.GrantItem, error) {
		var i d.GrantItem
		err := row.Scan(&i.ID, &i.Component, &i.Name, &i.Books, &i.Quantity, &i.Unit, &i.Price, &i.First, &i.Last, &i.Serves)
		return i, db.Doing("scan planned item", err)
	})
	return g, err
}

const recordQuery = `SELECT r.id,r.day,r.amount,r.item_id,r.stage,r.party,r.proof,r.cash,r.reverses,m.id,r.reason,r.recorded_by
 FROM quality.grant_record r LEFT JOIN quality.grant_record m ON (m.unit_id,m.reverses)=(r.unit_id,r.id) WHERE r.unit_id=` + db.ReadableUnit + ` AND r.grant_id=$1`

func scanRecord(row pgx.CollectableRow) (d.Record, error) {
	var r d.Record
	err := row.Scan(&r.ID, &r.Day, &r.Amount, &r.Item, &r.Stage, &r.Party, &r.Proof, &r.Cash, &r.Reverses, &r.ReversedBy, &r.Reason, &r.By)
	return r, db.Doing("scan record", err)
}

func (s session) Book(ctx context.Context, grant value.ID) (d.Book, error) {
	return db.List(ctx, s.tx, "read the cash book", recordQuery+` ORDER BY r.day,r.id`, []any{grant}, scanRecord)
}

func (s session) Earlier(ctx context.Context, grant, by value.ID, key string) (d.Record, error) {
	return first(db.List(ctx, s.tx, "find what the key recorded", recordQuery+` AND r.recorded_by=$2 AND r.submission_key=$3`, []any{grant, by, key}, scanRecord))
}

func (s session) AddGrant(ctx context.Context, g d.Grant, key string) (value.ID, bool, error) {
	return s.once(ctx, "add grant", `INSERT INTO quality.grant_plan(id,submission_key,year,programme,state_school,granted,carried) VALUES($1,$2,$3,$4,$5,$6,$7)
 ON CONFLICT ON CONSTRAINT grant_plan_key DO NOTHING`, `SELECT id FROM quality.grant_plan WHERE unit_id=tenancy.current_unit() AND submission_key=$1`,
		key, g.ID, g.Year, g.Programme, g.State, g.Granted, g.Carried)
}

func (s session) SaveGrant(ctx context.Context, g d.Grant) error {
	n, err := s.tx.Run(ctx, "save grant", `UPDATE quality.grant_plan SET state_school=$2,granted=$3,carried=$4,approved=$5,met_on=$6,reason=$7,half_sent_on=$8,year_sent_on=$9,version=$10
 WHERE unit_id=tenancy.current_unit() AND id=$1 AND version=$10-1`, g.ID, g.State, g.Granted, g.Carried, g.Approved, g.MetOn, g.Reason, g.Half, g.Full, g.Version)
	return saved(n, err, g.Version)
}

// SaveItems replaces the items in two statements, because the sums are checked once for each.
func (s session) SaveItems(ctx context.Context, g d.Grant) error {
	n := len(g.Items)
	ids, components, names, units, serves := make([]value.ID, n), make([]string, n), make([]string, n), make([]string, n), make([]*value.ID, n)
	books, quantities, prices, firsts, lasts := make([]bool, n), make([]int64, n), make([]value.Rupiah, n), make([]int32, n), make([]int32, n)
	for i, item := range g.Items {
		ids[i], components[i], names[i], units[i], serves[i] = item.ID, item.Component, item.Name, item.Unit, item.Serves
		books[i], quantities[i], prices[i], firsts[i], lasts[i] = item.Books, item.Quantity, item.Price, item.First, item.Last
	}
	if _, err := s.tx.Run(ctx, "drop planned items", `DELETE FROM quality.grant_item WHERE unit_id=tenancy.current_unit() AND grant_id=$1 AND id<>ALL($2::uuid[])`, g.ID, ids); err != nil {
		return err
	}
	_, err := s.tx.Run(ctx, "save planned items", `INSERT INTO quality.grant_item(grant_id,position,id,component,name,books,quantity,unit,price,first_month,last_month,improvement_id)
 SELECT $1,n-1,id,component,name,books,quantity,unit,price,first_month,last_month,improvement_id
 FROM unnest($2::uuid[],$3::text[],$4::text[],$5::bool[],$6::bigint[],$7::text[],$8::bigint[],$9::int[],$10::int[],$11::uuid[])
  WITH ORDINALITY AS t(id,component,name,books,quantity,unit,price,first_month,last_month,improvement_id,n)
 ON CONFLICT (id) DO UPDATE SET position=excluded.position,component=excluded.component,name=excluded.name,books=excluded.books,quantity=excluded.quantity,unit=excluded.unit,
  price=excluded.price,first_month=excluded.first_month,last_month=excluded.last_month,improvement_id=excluded.improvement_id`,
		g.ID, ids, components, names, books, quantities, units, prices, firsts, lasts, serves)
	return err
}

func (s session) AddRecord(ctx context.Context, grant value.ID, r d.Record, key string) error {
	_, err := s.tx.Run(ctx, "add record", `INSERT INTO quality.grant_record(id,grant_id,item_id,day,amount,stage,party,proof,cash,reverses,reason,recorded_by,submission_key)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)`, r.ID, grant, r.Item, r.Day, r.Amount, r.Stage, r.Party, r.Proof, r.Cash, r.Reverses, r.Reason, r.By, key)
	return err
}
