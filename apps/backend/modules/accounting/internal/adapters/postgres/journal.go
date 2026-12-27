package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/accounting/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/accounting/internal/domain"
)

const entryQuery = `SELECT e.id,e.number,e.day,e.memo,e.proof,e.opening,e.reverses,r.id,e.reason,e.recorded_by,l.accounts,l.funds,l.amounts
 FROM accounting.entry e LEFT JOIN accounting.entry r ON (r.unit_id,r.reverses)=(e.unit_id,e.id)
 CROSS JOIN LATERAL (SELECT array_agg(account_id ORDER BY position) accounts,array_agg(fund_id ORDER BY position) funds,array_agg(amount ORDER BY position) amounts
  FROM accounting.entry_line WHERE (unit_id,entry_id)=(e.unit_id,e.id)) l
 WHERE e.unit_id=` + db.ReadableUnit

func scanEntry(row pgx.CollectableRow) (d.Entry, error) {
	var e d.Entry
	var accounts, funds []value.ID
	var amounts []value.Rupiah
	if err := row.Scan(&e.ID, &e.Number, &e.Day, &e.Memo, &e.Proof, &e.Opening, &e.Reverses, &e.ReversedBy, &e.Reason, &e.By, &accounts, &funds, &amounts); err != nil {
		return e, db.Doing("scan entry", err)
	}
	for i := range accounts {
		e.Lines = append(e.Lines, d.EntryLine{Account: accounts[i], Fund: funds[i], Amount: amounts[i]})
	}
	return e, nil
}

func (s session) Entries(ctx context.Context, f a.EntryFilter) ([]d.Entry, error) {
	return db.List(ctx, s.tx, "read entries", entryQuery+` AND ($1::uuid='00000000-0000-0000-0000-000000000000' OR e.id<$1)
 AND e.day BETWEEN $2 AND $3
 AND ($4='' OR position(lower($4) IN lower(concat_ws(' ',e.number,e.memo,e.proof)))>0) ORDER BY e.id DESC LIMIT $5`,
		[]any{f.Before, f.From, f.To, f.Search, f.Limit}, scanEntry)
}

func (s session) Entry(ctx context.Context, id value.ID) (d.Entry, error) {
	rows, err := db.List(ctx, s.tx, "read entry", entryQuery+` AND e.id=$1`, []any{id}, scanEntry)
	return first(rows, err, d.ErrNotFound)
}

func (s session) Earlier(ctx context.Context, by value.ID, key string) (d.Entry, error) {
	if err := s.hold(ctx, "accounting.key:"+by.String()+":"+key); err != nil {
		return d.Entry{}, err
	}
	rows, err := db.List(ctx, s.tx, "find what the key recorded", entryQuery+` AND e.recorded_by=$1 AND e.submission_key=$2`, []any{by, key}, scanEntry)
	return first(rows, err, d.ErrNotFound)
}

// HasOpening waits for another opening entry that is being recorded.
func (s session) HasOpening(ctx context.Context) (bool, error) {
	if _, err := s.tx.Run(ctx, "wait for another opening", `SELECT pg_advisory_xact_lock(hashtextextended('accounting.opening:'||tenancy.current_unit(),0))`); err != nil {
		return false, err
	}
	var has bool
	err := s.tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM accounting.entry e WHERE e.unit_id=tenancy.current_unit() AND e.opening AND e.reverses IS NULL
 AND NOT EXISTS(SELECT 1 FROM accounting.entry r WHERE (r.unit_id,r.reverses)=(e.unit_id,e.id)))`).Scan(&has)
	return has, db.Doing("find the opening entry", err)
}

func (s session) AddEntry(ctx context.Context, e d.Entry, key string) error {
	batch := &pgx.Batch{}
	batch.Queue(`INSERT INTO accounting.entry(id,number,day,memo,proof,opening,reverses,reason,recorded_by,submission_key) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
		e.ID, e.Number, e.Day, e.Memo, e.Proof, e.Opening, e.Reverses, e.Reason, e.By, key)
	for i, l := range e.Lines {
		batch.Queue(`INSERT INTO accounting.entry_line(entry_id,position,account_id,fund_id,amount) VALUES($1,$2,$3,$4,$5)`, e.ID, i, l.Account, l.Fund, l.Amount)
	}
	return db.Doing("add entry", s.tx.SendBatch(ctx, batch).Close())
}

func (s session) Movements(ctx context.Context, from, to value.Date) ([]d.Movement, error) {
	return db.List(ctx, s.tx, "sum entries", `WITH line AS (
  SELECT e.day,l.account_id,l.fund_id,l.amount,bool_or(a.line='cash') OVER (PARTITION BY e.id) AS moves_cash
  FROM accounting.entry e JOIN accounting.entry_line l ON (l.unit_id,l.entry_id)=(e.unit_id,e.id)
  JOIN accounting.account a ON (a.unit_id,a.id)=(l.unit_id,l.account_id)
  WHERE e.unit_id=`+db.ReadableUnit+` AND e.day<=$2)
 SELECT greatest(day,$1::date-1),account_id,fund_id,sum(amount)::bigint,moves_cash FROM line GROUP BY 1,2,3,5 ORDER BY 1`,
		[]any{from, to}, func(row pgx.CollectableRow) (d.Movement, error) {
			var m d.Movement
			err := row.Scan(&m.Day, &m.Account, &m.Fund, &m.Amount, &m.MovesCash)
			return m, db.Doing("scan sum", err)
		})
}

func (s session) AccountRows(ctx context.Context, account value.ID, from, to value.Date) ([]a.AccountRow, error) {
	return db.List(ctx, s.tx, "read an account", `SELECT e.id,e.day,e.number,e.memo,sum(l.amount)::bigint
 FROM accounting.entry_line l JOIN accounting.entry e ON (e.unit_id,e.id)=(l.unit_id,l.entry_id)
 WHERE l.unit_id=`+db.ReadableUnit+` AND l.account_id=$1 AND e.day BETWEEN $2 AND $3 GROUP BY e.id ORDER BY e.day,e.id`,
		[]any{account, from, to}, func(row pgx.CollectableRow) (a.AccountRow, error) {
			var r a.AccountRow
			err := row.Scan(&r.Entry, &r.Day, &r.Number, &r.Memo, &r.Amount)
			return r, db.Doing("scan a line", err)
		})
}

func (s session) Budget(ctx context.Context, year int32) (d.Budget, error) {
	b := d.NoBudget(year)
	rows, err := db.List(ctx, s.tx, "read the budget", `SELECT state,version FROM accounting.budget WHERE unit_id=`+db.ReadableUnit+` AND year=$1`, []any{year}, func(row pgx.CollectableRow) (d.Budget, error) {
		x := d.Budget{Year: year}
		err := row.Scan(&x.State, &x.Version)
		return x, db.Doing("scan the budget", err)
	})
	if err != nil || len(rows) == 0 {
		return b, err
	}
	b = rows[0]
	b.Lines, err = db.List(ctx, s.tx, "read planned amounts", `SELECT account_id,amount FROM accounting.budget_line WHERE unit_id=`+db.ReadableUnit+` AND year=$1 ORDER BY account_id`, []any{year},
		func(row pgx.CollectableRow) (d.BudgetLine, error) {
			var l d.BudgetLine
			err := row.Scan(&l.Account, &l.Amount)
			return l, db.Doing("scan a planned amount", err)
		})
	return b, err
}

func (s session) SaveBudget(ctx context.Context, b d.Budget) error {
	// The first save of a year is version 2: version 1 is the empty draft everybody sees.
	n, err := s.tx.Run(ctx, "save the budget", `INSERT INTO accounting.budget AS b(year,state,version) VALUES($1,$2,$3)
 ON CONFLICT (unit_id,year) DO UPDATE SET state=$2,version=$3 WHERE b.version=$3-1`, b.Year, b.State, b.Version)
	if err := saved(n, err, b.Version); err != nil {
		return err
	}
	batch := &pgx.Batch{}
	batch.Queue(`DELETE FROM accounting.budget_line WHERE unit_id=tenancy.current_unit() AND year=$1`, b.Year)
	for _, l := range b.Lines {
		batch.Queue(`INSERT INTO accounting.budget_line(year,account_id,amount) VALUES($1,$2,$3)`, b.Year, l.Account, l.Amount)
	}
	return db.Doing("save planned amounts", s.tx.SendBatch(ctx, batch).Close())
}
