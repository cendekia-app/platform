package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/accounting/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/accounting/internal/domain"
)

func (s session) Book(ctx context.Context, lock a.Lock) (d.Book, error) {
	query := `SELECT first_month,since,closed_through,reason,version FROM accounting.book WHERE unit_id=` + db.ReadableUnit
	switch lock {
	case a.Reading:
	case a.Recording:
		query += ` FOR SHARE`
	case a.Closing:
		query += ` FOR UPDATE`
	}
	rows, err := db.List(ctx, s.tx, "read the books", query, nil, func(row pgx.CollectableRow) (d.Book, error) {
		var b d.Book
		err := row.Scan(&b.FirstMonth, &b.Since, &b.ClosedThrough, &b.Reason, &b.Version)
		return b, db.Doing("scan the books", err)
	})
	return first(rows, err, d.ErrBooksMissing)
}

func (s session) Chart(ctx context.Context) (d.Chart, error) {
	var c d.Chart
	var err error
	if c.Accounts, err = db.List(ctx, s.tx, "read accounts", `SELECT id,code,name,line,filled,locked,archived,version FROM accounting.account WHERE unit_id=`+db.ReadableUnit+` ORDER BY code`, nil,
		func(row pgx.CollectableRow) (d.Account, error) {
			var x d.Account
			err := row.Scan(&x.ID, &x.Code, &x.Name, &x.Line, &x.Filled, &x.Locked, &x.Archived, &x.Version)
			return x, db.Doing("scan account", err)
		}); err != nil {
		return c, err
	}
	c.Funds, err = db.List(ctx, s.tx, "read funds", `SELECT id,name,restricted,general,archived,version FROM accounting.fund WHERE unit_id=`+db.ReadableUnit+` ORDER BY general DESC,name`, nil,
		func(row pgx.CollectableRow) (d.Fund, error) {
			var f d.Fund
			err := row.Scan(&f.ID, &f.Name, &f.Restricted, &f.General, &f.Archived, &f.Version)
			return f, db.Doing("scan fund", err)
		})
	return c, err
}

func (s session) OpenBook(ctx context.Context, b d.Book, c d.Chart, key string) (bool, error) {
	n, err := s.tx.Run(ctx, "open the books", `INSERT INTO accounting.book(first_month,since,submission_key) VALUES($1,$2,$3) ON CONFLICT (unit_id) DO NOTHING`, b.FirstMonth, b.Since, key)
	if err != nil {
		return false, err
	}
	if n == 0 {
		var same bool
		err := s.tx.QueryRow(ctx, `SELECT submission_key=$1 AND first_month=$2 AND since=$3 FROM accounting.book WHERE unit_id=tenancy.current_unit()`, key, b.FirstMonth, b.Since).Scan(&same)
		if err == nil && !same {
			err = d.ErrBooksOpen
		}
		return false, db.Doing("find who opened the books", err)
	}
	batch := &pgx.Batch{}
	for _, x := range c.Accounts {
		batch.Queue(addAccount, x.ID, x.Code, x.Name, x.Line, filled(x), x.Locked, nil)
	}
	for _, f := range c.Funds {
		batch.Queue(addFund, f.ID, f.Name, f.Restricted, f.General, nil)
	}
	return true, db.Doing("add the first accounts", s.tx.SendBatch(ctx, batch).Close())
}

const (
	addAccount = `INSERT INTO accounting.account(id,code,name,line,filled,locked,submission_key) VALUES($1,$2,$3,$4,$5,$6,$7) ON CONFLICT ON CONSTRAINT account_key DO NOTHING`
	addFund    = `INSERT INTO accounting.fund(id,name,restricted,general,submission_key) VALUES($1,$2,$3,$4,$5) ON CONFLICT ON CONSTRAINT fund_key DO NOTHING`
)

func filled(x d.Account) []string {
	out := make([]string, len(x.Filled))
	for i, k := range x.Filled {
		out[i] = string(k)
	}
	return out
}

func (s session) SaveBook(ctx context.Context, b d.Book) error {
	n, err := s.tx.Run(ctx, "save the books", `UPDATE accounting.book SET closed_through=$1,reason=$2,version=$3 WHERE unit_id=tenancy.current_unit() AND version=$3-1`, b.ClosedThrough, b.Reason, b.Version)
	return saved(n, err, b.Version)
}

func (s session) AddAccount(ctx context.Context, x d.Account, key string) (value.ID, bool, error) {
	// Two requests with one key must not race for the unique code: the second would be told it is taken.
	if err := s.hold(ctx, "accounting.account:"+key); err != nil {
		return x.ID, false, err
	}
	n, err := s.tx.Run(ctx, "add account", addAccount, x.ID, x.Code, x.Name, x.Line, filled(x), x.Locked, key)
	if err != nil || n > 0 {
		return x.ID, err == nil, err
	}
	return s.keyed(ctx, `SELECT id FROM accounting.account WHERE unit_id=tenancy.current_unit() AND submission_key=$1`, key)
}

func (s session) keyed(ctx context.Context, query, key string) (value.ID, bool, error) {
	var id value.ID
	err := s.tx.QueryRow(ctx, query, key).Scan(&id)
	return id, false, db.Doing("find what the key added", err)
}

func (s session) SaveAccount(ctx context.Context, x d.Account) error {
	n, err := s.tx.Run(ctx, "save account", `UPDATE accounting.account SET code=$2,name=$3,line=$4,archived=$5,version=$6 WHERE unit_id=tenancy.current_unit() AND id=$1 AND version=$6-1`,
		x.ID, x.Code, x.Name, x.Line, x.Archived, x.Version)
	return saved(n, err, x.Version)
}

func (s session) AccountUsed(ctx context.Context, id value.ID) (bool, error) {
	var used bool
	err := s.tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM accounting.entry_line WHERE unit_id=tenancy.current_unit() AND account_id=$1)
 OR EXISTS(SELECT 1 FROM accounting.budget_line WHERE unit_id=tenancy.current_unit() AND account_id=$1)`, id).Scan(&used)
	return used, db.Doing("find entries of an account", err)
}

func (s session) AddFund(ctx context.Context, f d.Fund, key string) (value.ID, bool, error) {
	// Two requests with one key must not race for the unique name: the second would be told it is taken.
	if err := s.hold(ctx, "accounting.fund:"+key); err != nil {
		return f.ID, false, err
	}
	n, err := s.tx.Run(ctx, "add fund", addFund, f.ID, f.Name, f.Restricted, f.General, key)
	if err != nil || n > 0 {
		return f.ID, err == nil, err
	}
	return s.keyed(ctx, `SELECT id FROM accounting.fund WHERE unit_id=tenancy.current_unit() AND submission_key=$1`, key)
}

func (s session) SaveFund(ctx context.Context, f d.Fund) error {
	n, err := s.tx.Run(ctx, "save fund", `UPDATE accounting.fund SET name=$2,archived=$3,version=$4 WHERE unit_id=tenancy.current_unit() AND id=$1 AND version=$4-1`, f.ID, f.Name, f.Archived, f.Version)
	return saved(n, err, f.Version)
}
