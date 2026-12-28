package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/coop/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/coop/internal/domain"
)

// sums adds up what each kind of account gained in the year, by what the journal was for. Balances are walked back from today, so
// an old cooperative reads no more than the years asked for. "until" is the balance at the end.
const sums = `WITH own AS (
 SELECT id,kind,CASE WHEN holder_kind IN ('recipient','staff') THEN holder_id END AS holder,balance,CASE normal_side WHEN 'debit' THEN 1 ELSE -1 END AS side FROM coop.ledger_account WHERE unit_id=tenancy.current_unit()
), moved AS (
 SELECT p.account_id,j.posted_on>$2 AS after,CASE WHEN j.reversal_of IS NOT NULL THEN 'corrected' ELSE m.kind END AS what,sum(p.amount) AS amount
 FROM coop.ledger_journal j JOIN coop.ledger_posting p ON (p.unit_id,p.journal_id)=(j.unit_id,j.id) LEFT JOIN coop.movement m ON (m.unit_id,m.journal_id)=(j.unit_id,j.id)
 WHERE j.unit_id=tenancy.current_unit() AND j.posted_on>=$1 GROUP BY 1,2,3
)
SELECT o.kind,o.holder,'until',sum(o.balance-coalesce((SELECT sum(x.amount*o.side) FROM moved x WHERE x.account_id=o.id AND x.after),0))::bigint FROM own o GROUP BY 1,2
UNION ALL SELECT o.kind,o.holder,x.what,sum(o.side*x.amount)::bigint FROM moved x JOIN own o ON o.id=x.account_id WHERE NOT x.after GROUP BY 1,2,3`

func (s session) Sums(ctx context.Context, year int32) (a.Sums, error) {
	out := a.Sums{Pots: a.Pots{Cash: map[value.ID]value.Rupiah{}, Funds: map[value.ID]value.Rupiah{}}}
	first, last, err := yearDays(year)
	if err != nil {
		return out, err
	}
	rows, err := s.tx.Query(ctx, sums, first, last)
	if err != nil {
		return out, db.Doing("sum year", err)
	}
	var kind, what string
	var holder *value.ID
	var sum value.Rupiah
	_, err = pgx.ForEachRow(rows, []any{&kind, &holder, &what, &sum}, func() error {
		if what == "until" {
			end(&out, ledger.Kind(kind), holder, sum)
		} else {
			gained(&out, ledger.Kind(kind), what, sum)
		}
		return nil
	})
	out.Opening += out.Result
	return out, db.Doing("sum year", err)
}

func yearDays(year int32) (first, last value.Date, err error) {
	if first, err = value.ParseDate(fmt.Sprintf("%04d-01-01", year)); err != nil {
		return first, last, db.Doing("read year", err)
	}
	last, err = value.ParseDate(fmt.Sprintf("%04d-12-31", year))
	return first, last, db.Doing("read year", err)
}

func end(out *a.Sums, kind ledger.Kind, holder *value.ID, sum value.Rupiah) {
	switch kind { //nolint:exhaustive // the others are pots
	case ledger.KindCoopEntry:
		out.Entry = sum
	case ledger.KindCoopRegular:
		out.Regular = sum
	case ledger.KindCoopVoluntary:
		out.Voluntary = sum
	default:
		put(&out.Pots, kind, holder, sum)
	}
}

// gained explains the result of the year. A sale changes a pot by its price and the shelf by its cost.
func gained(out *a.Sums, kind ledger.Kind, what string, sum value.Rupiah) {
	pot := kind == ledger.KindCustodyCash || kind == ledger.KindBank
	switch {
	case what == d.Sale && pot:
		out.Sales += sum
	case what == d.Return && pot:
		out.Returned -= sum
	case (what == d.Sale || what == d.Return) && kind == ledger.KindCoopStock:
		out.Cost -= sum
	}
	if kind != ledger.KindCoopResult {
		return
	}
	out.Opening -= sum
	switch what {
	case d.Count:
		out.Differences += sum
	case d.Income:
		out.Income += sum
	case d.Expense:
		out.Expenses -= sum
	case d.Profit:
		out.Divided -= sum
	case "corrected":
		out.Corrected += sum
	}
}

// Bases reads savings at the end of the year from the ledger, and purchases by the day they were made.
func (s session) Bases(ctx context.Context, year int32) ([]d.Base, error) {
	first, last, err := yearDays(year)
	if err != nil {
		return nil, err
	}
	return db.List(ctx, s.tx, "read bases", `SELECT m.id,
 greatest(coalesce((SELECT sum(l.balance+coalesce((SELECT sum(p.amount) FROM coop.ledger_posting p WHERE p.unit_id=l.unit_id AND p.account_id=l.id AND p.posted_on>$2),0))
  FROM coop.ledger_account l WHERE l.unit_id=m.unit_id AND l.holder_kind='member' AND l.holder_id=m.id),0),0)::bigint,
 greatest(coalesce((SELECT sum(CASE x.kind WHEN 'sale' THEN x.amount ELSE -x.amount END) FROM coop.movement x
  WHERE x.unit_id=m.unit_id AND x.member_id=m.id AND x.kind IN ('sale','return') AND x.day BETWEEN $1 AND $2),0),0)::bigint
 FROM coop.member m WHERE m.unit_id=tenancy.current_unit() AND m.left_on IS NULL ORDER BY m.number`, []any{first, last}, pgx.RowToStructByPos[d.Base])
}

func (s session) Division(ctx context.Context, year int32) (d.Division, error) {
	out, err := one(db.List(ctx, s.tx, "read division", `SELECT year,version,amount,prepared_by,prepared_at,meeting_on,approved_by,approved_at FROM coop.profit WHERE unit_id=tenancy.current_unit() AND year=$1`, []any{year}, func(row pgx.CollectableRow) (d.Division, error) {
		var x d.Division
		return x, db.Doing("scan division", row.Scan(&x.Year, &x.Version, &x.Amount, &x.PreparedBy, &x.PreparedAt, &x.MeetingOn, &x.ApprovedBy, &x.ApprovedAt))
	}))
	if err != nil {
		return out, err
	}
	if out.Parts, err = db.List(ctx, s.tx, "read parts", `SELECT kind,name,permille,amount FROM coop.profit_part WHERE unit_id=tenancy.current_unit() AND year=$1 ORDER BY place`, []any{year}, pgx.RowToStructByPos[d.Part]); err != nil {
		return out, err
	}
	out.Shares, err = db.List(ctx, s.tx, "read shares", `SELECT s.member_id,s.from_savings,s.from_purchases FROM coop.profit_share s JOIN coop.member m ON (m.unit_id,m.id)=(s.unit_id,s.member_id)
 WHERE s.unit_id=tenancy.current_unit() AND s.year=$1 ORDER BY m.number`, []any{year}, pgx.RowToStructByPos[d.Share])
	return out, err
}

func (s session) SaveDivision(ctx context.Context, x d.Division) error {
	for _, table := range []string{"profit_part", "profit_share"} {
		if _, err := s.tx.Run(ctx, "clear division", `DELETE FROM coop.`+table+` WHERE unit_id=tenancy.current_unit() AND year=$1`, x.Year); err != nil {
			return err
		}
	}
	n, err := s.tx.Run(ctx, "save division", `INSERT INTO coop.profit(year,amount,prepared_by,prepared_at) VALUES($1,$2,$3,$4)
 ON CONFLICT (unit_id,year) DO UPDATE SET version=profit.version+1,amount=excluded.amount,prepared_by=excluded.prepared_by,prepared_at=excluded.prepared_at WHERE profit.approved_at IS NULL`, x.Year, x.Amount, x.PreparedBy, x.PreparedAt)
	if err != nil {
		return err
	}
	if n == 0 {
		return d.ErrDivided
	}
	batch := &pgx.Batch{}
	for i, p := range x.Parts {
		batch.Queue(`INSERT INTO coop.profit_part(year,place,kind,name,permille,amount) VALUES($1,$2,$3,$4,$5,$6)`, x.Year, i+1, p.Kind, p.Name, p.Permille, p.Amount)
	}
	for _, h := range x.Shares {
		batch.Queue(`INSERT INTO coop.profit_share(year,member_id,from_savings,from_purchases) VALUES($1,$2,$3,$4)`, x.Year, h.Member, h.FromSavings, h.FromPurchases)
	}
	return db.Doing("save shares", s.tx.SendBatch(ctx, batch).Close())
}

func (s session) ApproveDivision(ctx context.Context, x d.Division, movement value.ID) error {
	n, err := s.tx.Run(ctx, "approve division", `UPDATE coop.profit SET meeting_on=$2,approved_by=$3,approved_at=$4,movement_id=$5 WHERE unit_id=tenancy.current_unit() AND year=$1 AND version=$6 AND approved_at IS NULL`,
		x.Year, x.MeetingOn, x.ApprovedBy, x.ApprovedAt, movement, x.Version)
	if err == nil && n == 0 {
		return d.ErrDivided
	}
	return err
}
