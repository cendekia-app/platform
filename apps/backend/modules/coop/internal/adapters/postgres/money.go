package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/coop/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/coop/internal/domain"
)

func (s session) Pots(ctx context.Context) (a.Pots, error) {
	out := a.Pots{Cash: map[value.ID]value.Rupiah{}, Funds: map[value.ID]value.Rupiah{}}
	rows, err := s.tx.Query(ctx, `SELECT kind,holder_id,balance FROM coop.ledger_account WHERE unit_id=tenancy.current_unit() AND holder_kind<>'member'`)
	if err != nil {
		return out, db.Doing("read pots", err)
	}
	var kind string
	var holder *value.ID
	var balance value.Rupiah
	_, err = pgx.ForEachRow(rows, []any{&kind, &holder, &balance}, func() error {
		put(&out, ledger.Kind(kind), holder, balance)
		return nil
	})
	return out, db.Doing("read pots", err)
}

func put(out *a.Pots, kind ledger.Kind, holder *value.ID, balance value.Rupiah) {
	switch kind { //nolint:exhaustive // the table holds no other kind
	case ledger.KindBank:
		out.Bank += balance
	case ledger.KindCoopStock:
		out.Stock += balance
	case ledger.KindCoopResult:
		out.Result += balance
	case ledger.KindCustodyCash:
		out.Cash[*holder] += balance
	case ledger.KindCoopFund:
		out.Funds[*holder] += balance
	}
}

func (s session) Funds(ctx context.Context) ([]a.Fund, error) {
	return db.List(ctx, s.tx, "read funds", `SELECT id,name FROM coop.fund WHERE unit_id=tenancy.current_unit() ORDER BY lower(name),id`, nil, func(row pgx.CollectableRow) (a.Fund, error) {
		var f a.Fund
		return f, db.Doing("scan fund", row.Scan(&f.ID, &f.Name))
	})
}

func (s session) Fund(ctx context.Context, name string) (value.ID, error) {
	if _, err := s.tx.Run(ctx, "open fund", `INSERT INTO coop.fund(id,name) VALUES($1,$2) ON CONFLICT (unit_id,lower(name)) DO NOTHING`, value.NewID(), name); err != nil {
		return value.ID{}, err
	}
	return one(db.List(ctx, s.tx, "find fund", `SELECT id FROM coop.fund WHERE unit_id=tenancy.current_unit() AND lower(name)=lower($1)`, []any{name}, pgx.RowTo[value.ID]))
}

const movements = `SELECT m.id,m.journal_id,m.kind,m.member_id,m.student_id,m.from_staff_id,m.fund_id,m.order_id,m.return_of,coalesce(m.via,''),m.amount,m.note,m.day,m.submission_key,m.place,m.staff_id,m.recorded_by,m.recorded_at,m.counted,
 coalesce((SELECT c.state FROM coop.correction c WHERE c.unit_id=m.unit_id AND c.movement_id=m.id ORDER BY c.requested_at DESC,c.id DESC LIMIT 1),'')
 FROM coop.movement m WHERE m.unit_id=tenancy.current_unit()`

func scanMovement(row pgx.CollectableRow) (a.Kept, error) {
	var m a.Kept
	err := row.Scan(&m.ID, &m.Journal, &m.Kind, &m.Member, &m.Student, &m.From, &m.Fund, &m.Order, &m.ReturnOf, &m.Via, &m.Amount, &m.Note, &m.Day, &m.Key, &m.Place, &m.Staff, &m.Account, &m.At, &m.Counted, &m.Corrected)
	return m, db.Doing("scan movement", err)
}

// withLines adds the goods that moved.
func (s session) withLines(ctx context.Context, rows []a.Kept, err error) ([]a.Kept, error) {
	at := make(map[value.ID]int, len(rows))
	var ids []value.ID
	for i, m := range rows {
		switch m.Kind {
		case d.Goods, d.Count, d.Sale, d.Return:
			at[m.ID], ids = i, append(ids, m.ID)
		}
	}
	if err != nil || len(ids) == 0 {
		return rows, err
	}
	_, err = db.List(ctx, s.tx, "read goods", `SELECT movement_id,variant_id,name,price,quantity,cost FROM coop.movement_line WHERE unit_id=tenancy.current_unit() AND movement_id=ANY($1) ORDER BY movement_id,line`,
		[]any{ids}, func(row pgx.CollectableRow) (value.ID, error) {
			var id value.ID
			var l d.Line
			err := row.Scan(&id, &l.Variant, &l.Name, &l.Price, &l.Quantity, &l.Cost)
			if err == nil {
				rows[at[id]].Lines = append(rows[at[id]].Lines, l)
			}
			return id, db.Doing("scan goods", err)
		})
	return rows, err
}

func (s session) Movements(ctx context.Context, w a.Wanted) ([]a.Kept, error) {
	rows, err := db.List(ctx, s.tx, "read movements", movements+` AND m.recorded_at>=$1 AND ($2::uuid IS NULL OR m.member_id=$2) AND ($3::text[] IS NULL OR m.kind=ANY($3)) ORDER BY m.recorded_at DESC,m.id DESC LIMIT 1000`,
		[]any{w.Since, w.Member, w.Kinds}, scanMovement)
	return s.withLines(ctx, rows, err)
}

func (s session) Movement(ctx context.Context, id value.ID) (a.Kept, error) {
	rows, err := db.List(ctx, s.tx, "read movement", movements+` AND m.id=$1`, []any{id}, scanMovement)
	return one(s.withLines(ctx, rows, err))
}

func (s session) ByKey(ctx context.Context, key string) ([]d.Movement, error) {
	rows, err := db.List(ctx, s.tx, "read movements of a key", movements+` AND m.submission_key=$1 ORDER BY m.place`, []any{key}, scanMovement)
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
	var js []ledger.Journal
	var of []int
	for i, m := range ms {
		legs := m.Legs(scope.Unit)
		if len(legs) == 0 {
			continue
		}
		j := ledger.Journal{Source: m.Source(), SourceRef: m.ID, On: on, RecordedBy: m.Staff}
		for _, l := range legs {
			j.Postings = append(j.Postings, ledger.Posting{Account: accounts[l.Account], Amount: l.Amount})
		}
		js, of = append(js, j), append(of, i)
	}
	if len(js) > 0 {
		journals, err := s.Book.PostAll(ctx, s.tx, js)
		if err != nil {
			return refused(err, scope.Unit, ms, accounts)
		}
		for i, id := range journals {
			ms[of[i]].Journal = &id
		}
	}
	return s.insert(ctx, ms)
}

func (s session) insert(ctx context.Context, ms []d.Movement) error {
	batch := &pgx.Batch{}
	for _, m := range ms {
		batch.Queue(`INSERT INTO coop.movement(id,kind,member_id,student_id,from_staff_id,fund_id,order_id,return_of,via,amount,note,day,submission_key,place,staff_id,recorded_by,recorded_at,journal_id,counted)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,nullif($9,''),$10,$11,$12,$13,$14,$15,$16,$17,$18,nullif($19::jsonb,'null'::jsonb))`,
			m.ID, m.Kind, m.Member, m.Student, m.From, m.Fund, m.Order, m.ReturnOf, m.Via, m.Amount, m.Note, m.Day, m.Key, m.Place, m.Staff, m.Account, m.At, m.Journal, m.Counted)
		for line, l := range m.Lines {
			batch.Queue(`INSERT INTO coop.movement_line(movement_id,line,variant_id,name,price,quantity,cost) VALUES($1,$2,$3,$4,$5,$6,$7)`, m.ID, line+1, l.Variant, l.Name, l.Price, l.Quantity, l.Cost)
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
	holders, out := map[sort][]value.ID{}, map[ledger.AccountSpec]ledger.AccountID{}
	for _, m := range ms {
		for _, l := range m.Legs(unit) {
			if l.Account.Holder == ledger.HolderUnit {
				id, err := s.Book.EnsureAccount(ctx, s.tx, l.Account)
				if err != nil {
					return nil, db.Doing("open account", err)
				}
				out[l.Account] = id
				continue
			}
			k := sort{l.Account.Kind, l.Account.Holder}
			holders[k] = append(holders[k], l.Account.HolderID)
		}
	}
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

// refused says in the words of the cooperative why the ledger wrote nothing.
func refused(err error, unit value.ID, ms []d.Movement, accounts map[ledger.AccountSpec]ledger.AccountID) error {
	if errors.Is(err, ledger.ErrBusy) {
		return d.ErrBusy
	}
	short, ok := errors.AsType[*ledger.InsufficientBalanceError](err)
	if !ok {
		return db.Doing("post money of the cooperative", err)
	}
	for i, m := range ms {
		for _, l := range m.Legs(unit) {
			if l.Account.Holder == ledger.HolderMember && accounts[l.Account] == short.Account {
				return &d.EntryError{Index: i, Err: d.ErrSavingsShort}
			}
		}
	}
	return d.ErrCashShort
}

func (s session) Undo(ctx context.Context, m d.Movement, c d.Correction) error {
	on, err := s.Book.OpenDay(ctx, s.tx)
	if err != nil {
		return db.Doing("choose the day", err)
	}
	_, err = s.Book.Reverse(ctx, s.tx, *m.Journal, c.Reason, on, ledger.Approval{CorrectionID: c.ID, RequestedBy: c.RequestedBy, ApprovedBy: *c.DecidedBy})
	switch _, short := errors.AsType[*ledger.InsufficientBalanceError](err); {
	case short && m.Member != nil && m.Kind != d.Withdrawal:
		return d.ErrSavingsShort
	case short:
		return d.ErrCashShort
	case errors.Is(err, ledger.ErrBusy):
		return d.ErrBusy
	}
	return db.Doing("reverse movement", err)
}
