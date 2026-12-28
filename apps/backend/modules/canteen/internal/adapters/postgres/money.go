package postgres

import (
	"context"
	"errors"
	"slices"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/canteen/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/canteen/internal/domain"
)

// A corrected movement gives the limit back.
const purses = `WITH pocket AS (
 SELECT holder_id AS student_id,balance FROM canteen.ledger_account WHERE unit_id=tenancy.current_unit() AND kind='pocket_money' AND ($2::uuid[] IS NULL OR holder_id=ANY($2))
), spent AS (
 SELECT m.student_id,sum(CASE m.kind WHEN 'refund' THEN -m.counted ELSE m.counted END)::bigint AS amount FROM canteen.movement m
 WHERE m.unit_id=tenancy.current_unit() AND m.day=$1 AND m.counted>0 AND ($2::uuid[] IS NULL OR m.student_id=ANY($2))
  AND NOT EXISTS (SELECT 1 FROM canteen.correction c WHERE c.unit_id=m.unit_id AND c.movement_id=m.id AND c.state='approved') GROUP BY m.student_id
), own AS (
 SELECT student_id,daily_limit,set_by FROM canteen.spending_limit WHERE unit_id=tenancy.current_unit() AND ($2::uuid[] IS NULL OR student_id=ANY($2))
)
SELECT student_id,coalesce(balance,0),coalesce(amount,0),daily_limit,coalesce(set_by,'') FROM pocket FULL JOIN spent USING (student_id) FULL JOIN own USING (student_id)`

func (s session) Purses(ctx context.Context, day value.Date, students ...value.ID) (map[value.ID]d.Purse, error) {
	rules, err := s.Rules(ctx)
	if err != nil {
		return nil, err
	}
	out := make(map[value.ID]d.Purse, len(students))
	for _, id := range students {
		out[id] = d.Purse{School: rules.Limit}
	}
	_, err = db.List(ctx, s.tx, "read pocket money", purses, []any{day, students}, func(row pgx.CollectableRow) (value.ID, error) {
		var id value.ID
		p := d.Purse{School: rules.Limit}
		err := row.Scan(&id, &p.Balance, &p.Spent, &p.Own, &p.OwnBy)
		out[id] = p
		return id, db.Doing("scan pocket money", err)
	})
	return out, err
}

func (s session) Pots(ctx context.Context) (a.Pots, error) {
	out := a.Pots{Cash: map[value.ID]value.Rupiah{}, Owed: map[value.ID]value.Rupiah{}}
	var kind string
	var holder *value.ID
	var balance value.Rupiah
	rows, err := s.tx.Query(ctx, `SELECT kind,CASE WHEN kind IN ('custody_cash','payable_recipient') THEN holder_id END,sum(balance)::bigint FROM canteen.ledger_account
 WHERE unit_id=tenancy.current_unit() GROUP BY 1,2`)
	if err != nil {
		return out, db.Doing("read pots", err)
	}
	_, err = pgx.ForEachRow(rows, []any{&kind, &holder, &balance}, func() error {
		switch ledger.Kind(kind) { //nolint:exhaustive // the table holds no other kind
		case ledger.KindBank:
			out.Bank = balance
		case ledger.KindPocketMoney:
			out.Pocket = balance
		case ledger.KindCustodyCash:
			out.Cash[*holder] = balance
		case ledger.KindPayableRecipient:
			out.Owed[*holder] = balance
		}
		return nil
	})
	return out, db.Doing("read pots", err)
}

const movements = `SELECT m.id,m.journal_id,m.kind,m.student_id,m.stall_id,m.from_staff_id,coalesce(m.via,''),m.amount,m.counted,m.note,m.refund_of,m.day,m.late,m.submission_key,m.staff_id,m.recorded_by,m.recorded_at,
 coalesce((SELECT c.state FROM canteen.correction c WHERE c.unit_id=m.unit_id AND c.movement_id=m.id ORDER BY c.requested_at DESC,c.id DESC LIMIT 1),''),
 EXISTS(SELECT 1 FROM canteen.movement r WHERE r.unit_id=m.unit_id AND r.refund_of=m.id)
 FROM canteen.movement m WHERE m.unit_id=tenancy.current_unit()`

func scanMovement(row pgx.CollectableRow) (a.Kept, error) {
	var m a.Kept
	err := row.Scan(&m.ID, &m.Journal, &m.Kind, &m.Student, &m.Stall, &m.From, &m.Via, &m.Amount, &m.Counted, &m.Note, &m.RefundOf, &m.Day, &m.Late, &m.Key, &m.Staff, &m.Account, &m.At, &m.Corrected, &m.Returned)
	return m, db.Doing("scan movement", err)
}

// withLines adds what was bought to purchases.
func (s session) withLines(ctx context.Context, rows []a.Kept, err error) ([]a.Kept, error) {
	at := make(map[value.ID]int, len(rows))
	var sales []value.ID
	for i, m := range rows {
		if m.Kind == d.Sale {
			at[m.ID], sales = i, append(sales, m.ID)
		}
	}
	if err != nil || len(sales) == 0 {
		return rows, err
	}
	_, err = db.List(ctx, s.tx, "read purchases", `SELECT movement_id,item_id,name,price,quantity,learning FROM canteen.sale_line WHERE unit_id=tenancy.current_unit() AND movement_id=ANY($1) ORDER BY movement_id,line`,
		[]any{sales}, func(row pgx.CollectableRow) (value.ID, error) {
			var id value.ID
			var l d.Line
			err := row.Scan(&id, &l.Item, &l.Name, &l.Price, &l.Quantity, &l.Learning)
			if err == nil {
				rows[at[id]].Lines = append(rows[at[id]].Lines, l)
			}
			return id, db.Doing("scan purchase", err)
		})
	return rows, err
}

func (s session) Movements(ctx context.Context, w a.Wanted) ([]a.Kept, error) {
	rows, err := db.List(ctx, s.tx, "read movements", movements+` AND m.recorded_at>=$1 AND ($2::uuid IS NULL OR m.student_id=$2) AND ($3::uuid IS NULL OR m.stall_id=$3)
 AND (NOT $4 OR m.kind IN ('handover','from_bank','to_bank')) AND ($5::uuid IS NULL OR $5 IN (m.staff_id,m.from_staff_id)) ORDER BY m.recorded_at DESC,m.id DESC LIMIT 1000`,
		[]any{w.Since, w.Student, w.Stall, w.Between, w.Of}, scanMovement)
	return s.withLines(ctx, rows, err)
}

func (s session) Movement(ctx context.Context, id value.ID) (a.Kept, error) {
	rows, err := db.List(ctx, s.tx, "read movement", movements+` AND m.id=$1`, []any{id}, scanMovement)
	return one(s.withLines(ctx, rows, err))
}

func (s session) ByKey(ctx context.Context, key string) ([]d.Movement, error) {
	rows, err := db.List(ctx, s.tx, "read movements of a key", movements+` AND m.submission_key=$1`, []any{key}, scanMovement)
	rows, err = s.withLines(ctx, rows, err)
	out := make([]d.Movement, len(rows))
	for i, m := range rows {
		out[i] = m.Movement
	}
	return out, err
}

// Post writes the journals first, so that a movement without money behind it cannot exist.
func (s session) Post(ctx context.Context, ms []d.Movement) error {
	scope, _ := tenancy.From(ctx)
	accounts, err := s.accounts(ctx, scope.Unit, ms)
	if err != nil {
		return err
	}
	on, err := s.Book.OpenDay(ctx, s.tx)
	if err != nil {
		return db.Doing("choose the day", err)
	}
	js := make([]ledger.Journal, len(ms))
	for i, m := range ms {
		debit, credit := m.Between(scope.Unit)
		js[i] = ledger.Journal{Source: m.Source(), SourceRef: m.ID, On: on, RecordedBy: m.Staff, Postings: []ledger.Posting{{Account: accounts[debit], Amount: m.Amount}, {Account: accounts[credit], Amount: -m.Amount}}}
	}
	journals, err := s.Book.PostAll(ctx, s.tx, js)
	if err != nil {
		return refused(err, scope.Unit, ms, accounts)
	}
	batch := &pgx.Batch{}
	for i, m := range ms {
		batch.Queue(`INSERT INTO canteen.movement(id,kind,student_id,stall_id,from_staff_id,via,amount,counted,note,refund_of,day,late,submission_key,staff_id,recorded_by,recorded_at,journal_id)
 VALUES($1,$2,$3,$4,$5,nullif($6,''),$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17)`,
			m.ID, m.Kind, m.Student, m.Stall, m.From, m.Via, m.Amount, m.Counted, m.Note, m.RefundOf, m.Day, m.Late, m.Key, m.Staff, m.Account, m.At, journals[i])
		for line, l := range m.Lines {
			batch.Queue(`INSERT INTO canteen.sale_line(movement_id,line,item_id,name,price,quantity,learning) VALUES($1,$2,$3,$4,$5,$6,$7)`,
				m.ID, line+1, l.Item, l.Name, l.Price, l.Quantity, l.Learning)
		}
	}
	return db.Doing("record movements", s.tx.SendBatch(ctx, batch).Close())
}

// accounts opens or finds every account the movements touch.
func (s session) accounts(ctx context.Context, unit value.ID, ms []d.Movement) (map[ledger.AccountSpec]ledger.AccountID, error) {
	type sort struct {
		kind   ledger.Kind
		holder ledger.HolderKind
	}
	holders := map[sort][]value.ID{}
	for _, m := range ms {
		debit, credit := m.Between(unit)
		for _, x := range []ledger.AccountSpec{debit, credit} {
			k := sort{x.Kind, x.Holder}
			holders[k] = append(holders[k], x.HolderID)
		}
	}
	out := map[ledger.AccountSpec]ledger.AccountID{}
	for k, some := range holders {
		found, err := s.Book.EnsureAccounts(ctx, s.tx, k.kind, k.holder, some)
		if err != nil {
			return nil, db.Doing("open accounts", err)
		}
		for holder, id := range found {
			out[ledger.AccountSpec{Kind: k.kind, Holder: k.holder, HolderID: holder}] = id
		}
	}
	return out, nil
}

// refused says in the words of the canteen why the ledger wrote nothing.
func refused(err error, unit value.ID, ms []d.Movement, accounts map[ledger.AccountSpec]ledger.AccountID) error {
	if errors.Is(err, ledger.ErrBusy) {
		return d.ErrBusy
	}
	short, ok := errors.AsType[*ledger.InsufficientBalanceError](err)
	if !ok {
		return db.Doing("post pocket money", err)
	}
	i := slices.IndexFunc(ms, func(m d.Movement) bool {
		debit, _ := m.Between(unit)
		return debit.Kind == ledger.KindPocketMoney && accounts[debit] == short.Account
	})
	if i < 0 {
		return d.ErrCashShort
	}
	return &d.EntryError{Index: i, Err: d.ErrBalanceShort}
}

func (s session) Undo(ctx context.Context, m d.Movement, c d.Correction) error {
	on, err := s.Book.OpenDay(ctx, s.tx)
	if err != nil {
		return db.Doing("choose the day", err)
	}
	_, err = s.Book.Reverse(ctx, s.tx, m.Journal, c.Reason, on, ledger.Approval{CorrectionID: c.ID, RequestedBy: c.RequestedBy, ApprovedBy: *c.DecidedBy})
	switch _, short := errors.AsType[*ledger.InsufficientBalanceError](err); {
	case short && m.Kind == d.Deposit:
		return d.ErrBalanceShort
	case short:
		return d.ErrCashShort
	case errors.Is(err, ledger.ErrBusy):
		return d.ErrBusy
	}
	return db.Doing("reverse movement", err)
}

// month adds up what each kind of account gained since the first day. Balances are walked back from today, so an old unit reads
// no more than the months asked for.
const month = `WITH own AS (
 SELECT id,kind,CASE WHEN kind='payable_recipient' THEN holder_id END AS stall,balance,CASE normal_side WHEN 'debit' THEN 1 ELSE -1 END AS side FROM canteen.ledger_account WHERE unit_id=tenancy.current_unit()
), moved AS (
 SELECT p.account_id,CASE WHEN j.posted_on>$2 THEN 'after' WHEN j.reversal_of IS NOT NULL THEN 'corrected' ELSE m.kind END AS what,count(*) AS n,sum(p.amount) AS amount
 FROM canteen.ledger_journal j JOIN canteen.ledger_posting p ON (p.unit_id,p.journal_id)=(j.unit_id,j.id) LEFT JOIN canteen.movement m ON (m.unit_id,m.journal_id)=(j.unit_id,j.id)
 WHERE j.unit_id=tenancy.current_unit() AND j.posted_on>=$1 GROUP BY 1,2
)
SELECT kind,stall,'balance',0::int,sum(balance)::bigint FROM own GROUP BY 1,2
UNION ALL SELECT kind,stall,what,sum(n)::int,sum(side*amount)::bigint FROM moved JOIN own ON own.id=account_id GROUP BY 1,2,3 ORDER BY 1,2,3`

func (s session) Month(ctx context.Context, first, last value.Date) (a.Month, error) {
	out := a.Month{Stalls: map[value.ID]a.StallMonth{}}
	rows, err := s.tx.Query(ctx, month, first, last)
	if err != nil {
		return out, db.Doing("sum month", err)
	}
	var kind, what string
	var stall *value.ID
	var n int32
	var sum value.Rupiah
	if _, err = pgx.ForEachRow(rows, []any{&kind, &stall, &what, &n, &sum}, func() error {
		add(&out, ledger.Kind(kind), stall, a.MonthKind{Kind: what, Count: n, Sum: sum})
		return nil
	}); err != nil {
		return out, db.Doing("sum month", err)
	}
	return out, db.Doing("count late purchases", s.tx.QueryRow(ctx, `SELECT count(*)::int FROM canteen.movement m JOIN canteen.ledger_journal j ON (j.unit_id,j.id)=(m.unit_id,m.journal_id)
 WHERE m.unit_id=tenancy.current_unit() AND m.late AND j.posted_on BETWEEN $1 AND $2`, first, last).Scan(&out.Late))
}

// add puts one sum in its place. What happened after the month is taken off the balance of today, and what happened in it
// leads back to the balance at the start.
func add(out *a.Month, kind ledger.Kind, stall *value.ID, x a.MonthKind) {
	switch kind { //nolint:exhaustive // the table holds no other kind
	case ledger.KindPocketMoney:
		opening, closing := walk(x)
		out.Opening += opening
		out.Closing += closing
		if x.Kind != "balance" && x.Kind != "after" {
			out.Kinds = append(out.Kinds, x)
		}
	case ledger.KindCustodyCash:
		_, closing := walk(x)
		out.Cash += closing
	case ledger.KindBank:
		_, closing := walk(x)
		out.Bank += closing
	case ledger.KindPayableRecipient:
		row := out.Stalls[*stall]
		opening, closing := walk(x)
		row.Opening += opening
		row.Closing += closing
		switch x.Kind {
		case d.Sale:
			row.Sold = x.Sum
		case d.Refund:
			row.Refunded = -x.Sum
		case d.StallPayment:
			row.Paid = -x.Sum
		case a.Corrected:
			row.Corrected = x.Sum
		}
		out.Stalls[*stall] = row
	}
}

func walk(x a.MonthKind) (opening, closing value.Rupiah) {
	switch x.Kind {
	case "balance":
		return x.Sum, x.Sum
	case "after":
		return -x.Sum, -x.Sum
	}
	return -x.Sum, 0
}
