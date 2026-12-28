package postgres

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

// feeOffice names staff and says who decides a difference. Without it nobody sees an amount that is still being counted.
type feeOffice interface {
	StaffNames(context.Context, []value.ID) (map[value.ID]string, error)
	DecidesDifferences(context.Context, value.ID) (bool, error)
}

type feeReader struct {
	own, decides bool
	office       feeOffice
}

func (f *feeTx) cash(ctx context.Context) (any, error) {
	if f.Desk == nil {
		return nil, a.FeeCustodyUnavailable
	}
	r, err := f.reader(ctx)
	if err != nil {
		return nil, err
	}
	switch in := f.c.Input.(type) {
	case a.FeeHandoverQuery:
		return f.handovers(ctx, r, in)
	case a.FeeDepositQuery:
		return f.deposits(ctx, in)
	case a.FeeHandoverCreate:
		return f.submitCash(ctx, r, in)
	case a.FeeHandoverCount:
		return f.changeHandover(ctx, r, func(h *a.FeeHandover) error { return h.Count(f.c.Staff, f.c.Version, in.CountedAmount) })
	case a.FeeHandoverResolve:
		return f.changeHandover(ctx, r, func(h *a.FeeHandover) error { return h.Resolve(f.c.Staff, f.c.Version, in) })
	case a.FeeDepositCreate:
		return f.deposit(ctx, in)
	}
	return f.pockets(ctx, r)
}

func (f *feeTx) reader(ctx context.Context) (feeReader, error) {
	var r feeReader
	var err error
	if r.own, err = f.Desk.OwnOnly(ctx, f.tx, f.c.Staff); err != nil {
		return r, err
	}
	if office, ok := f.Desk.(feeOffice); ok {
		r.office = office
		r.decides, err = office.DecidesDifferences(ctx, f.c.Staff)
	}
	return r, err
}

func (r feeReader) names(ctx context.Context, staff []value.ID) (map[value.ID]string, error) {
	if r.office == nil || len(staff) == 0 {
		return nil, nil
	}
	return r.office.StaffNames(ctx, staff)
}

func feeStreamKinds(stream string) (cash, bank ledger.Kind) {
	if stream == "contributions" {
		return ledger.KindContributionCash, ledger.KindContributionBank
	}
	return ledger.KindFeeCash, ledger.KindFeeBank
}

func (f *feeTx) pockets(ctx context.Context, r feeReader) (any, error) {
	rows, err := f.tx.Query(ctx, `SELECT l.id,CASE WHEN l.kind LIKE 'fee%' THEN 'fees' ELSE 'contributions' END,
 CASE l.holder_kind WHEN 'bank_account' THEN 'bank' ELSE l.holder_kind END,l.holder_id,coalesce(b.label,CASE l.holder_kind WHEN 'safe' THEN 'Brankas' ELSE 'Kas petugas' END),
 CASE WHEN l.holder_kind='staff' AND l.holder_id<>$1 THEN NULL ELSE l.balance END
 FROM ledger_account l LEFT JOIN bank_account b ON (b.unit_id,b.id)=(l.unit_id,l.holder_id) AND l.holder_kind='bank_account'
 WHERE l.kind IN ('fee_cash','fee_bank','contribution_cash','contribution_bank') AND (NOT $2 OR l.holder_kind='staff' AND l.holder_id=$1)
 AND (l.holder_kind<>'staff' OR l.balance>0 OR l.holder_id=$1)
 ORDER BY 2 DESC,array_position(ARRAY['staff','safe','bank_account'],l.holder_kind),l.id LIMIT 500`, f.c.Staff, r.own)
	if err != nil {
		return nil, feeStorageError("list cash", err)
	}
	defer rows.Close()
	out := a.FeeCashList{Items: []a.FeeCashPocket{}}
	var staff []value.ID
	for rows.Next() {
		var p a.FeeCashPocket
		var holder *value.ID
		if err = rows.Scan(&p.ID, &p.Stream, &p.Kind, &holder, &p.Label, &p.Balance); err != nil {
			return nil, feeStorageError("list cash", err)
		}
		switch p.Kind {
		case "staff":
			p.HolderStaffID = holder
			staff = append(staff, *holder)
		case "bank":
			p.BankAccountID = holder
		}
		f.targets = append(f.targets, p.ID)
		out.Items = append(out.Items, p)
	}
	if err = rows.Err(); err != nil {
		return nil, feeStorageError("list cash", err)
	}
	names, err := r.names(ctx, staff)
	if err != nil {
		return nil, err
	}
	for i, p := range out.Items {
		if p.HolderStaffID != nil && names[*p.HolderStaffID] != "" {
			out.Items[i].Label = names[*p.HolderStaffID]
		}
	}
	return out, nil
}

const feeHandoverSelect = `SELECT h.id,h.stream,h.holder_staff_id,h.business_date::text,h.status,h.expected_amount,c.counted_amount,c.counted_by,h.note,h.created_at,h.closed_at,h.version,h.custody_account_id,h.reviewed_by,l.balance>0
 FROM fee_handover h JOIN ledger_account l ON l.id=h.custody_account_id LEFT JOIN LATERAL (SELECT counted_amount,counted_by FROM fee_handover_count n WHERE n.handover_id=h.id ORDER BY n.version DESC LIMIT 1) c ON true`

type feeHandoverRow struct {
	a.FeeHandover
	account     value.ID
	reviewed    []value.ID
	outstanding bool
}

func scanFeeHandover(row pgx.Row) (feeHandoverRow, error) {
	var h feeHandoverRow
	err := row.Scan(&h.ID, &h.Stream, &h.HolderStaffID, &h.BusinessDate, &h.Status, &h.ExpectedAmount, &h.CountedAmount, &h.CountedBy, &h.Note, &h.CreatedAt, &h.ClosedAt, &h.Version, &h.account, &h.reviewed, &h.outstanding)
	return h, feeStorageError("scan handover", err)
}

// prepareFor reports whether showing this row disqualifies a new reviewer from a recount.
func (h *feeHandoverRow) prepareFor(staff value.ID, decides bool) bool {
	if staff == h.HolderStaffID {
		return false
	}
	if h.outstanding && (h.Status == "returned" || h.Status == "settled_short") {
		h.ExpectedAmount = nil
		h.Note = nil
	}
	h.CountExcluded = slices.Contains(h.reviewed, staff)
	if h.CountExcluded || !decides || h.Status != "disputed" {
		return false
	}
	h.CountExcluded = true
	return true
}

func (h feeHandoverRow) revealsAmount(decides bool) bool {
	return h.Status == "disputed" && decides || h.Status == "settled_short" || h.Status == "returned"
}

func (f *feeTx) handovers(ctx context.Context, r feeReader, q a.FeeHandoverQuery) (any, error) {
	cursor, err := feeCursor(q.Cursor)
	if err != nil {
		return nil, err
	}
	rows, err := f.tx.Query(ctx, feeHandoverSelect+` WHERE (NOT $1 OR h.holder_staff_id=$2) AND ($3::text='' OR h.status=$3) AND ($4::uuid IS NULL OR h.id<$4) ORDER BY h.id DESC LIMIT $5`,
		r.own, f.c.Staff, q.Status, optionalFeeID(cursor), q.Limit+1)
	if err != nil {
		return nil, feeStorageError("list handovers", err)
	}
	defer rows.Close()
	page := a.FeeHandoverPage{Items: []a.FeeHandover{}}
	var staff, seen []value.ID
	for rows.Next() {
		h, err := scanFeeHandover(rows)
		if err != nil {
			return nil, err
		}
		if f.page(h.ID, q.Limit, &page.NextCursor) {
			break
		}
		staff = append(staff, h.HolderStaffID)
		if h.prepareFor(f.c.Staff, r.decides) {
			seen = append(seen, h.ID)
		}
		page.Items = append(page.Items, h.Blind(f.c.Staff, r.decides))
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return nil, feeStorageError("list handovers", err)
	}
	if len(seen) > 0 {
		// Persist the exclusion before returning any amount, even if this person later changes roles.
		if _, err := f.tx.Exec(ctx, `UPDATE fee_handover SET reviewed_by=array_append(reviewed_by,$1::uuid)
 WHERE id=ANY($2::uuid[]) AND NOT $1=ANY(reviewed_by)`, f.c.Staff, seen); err != nil {
			return nil, feeStorageError("record cash review", err)
		}
	}
	names, err := r.names(ctx, staff)
	for i, h := range page.Items {
		page.Items[i].HolderName = names[h.HolderStaffID]
	}
	return page, err
}

func (f *feeTx) shown(ctx context.Context, r feeReader, h a.FeeHandover) (any, error) {
	names, err := r.names(ctx, []value.ID{h.HolderStaffID})
	h.HolderName = names[h.HolderStaffID]
	return h.Blind(f.c.Staff, r.decides), err
}

// submitCash offers everything the caller holds in one stream. Money taken after this waits for the next handover.
func (f *feeTx) submitCash(ctx context.Context, r feeReader, in a.FeeHandoverCreate) (any, error) {
	day, err := f.book().OpenDayShared(ctx, f.tx)
	if err != nil {
		return nil, err
	}
	kind, _ := feeStreamKinds(in.Stream)
	account, err := f.book().EnsureAccount(ctx, f.tx, ledger.AccountSpec{Kind: kind, Holder: ledger.HolderStaff, HolderID: f.c.Staff})
	if err != nil {
		return nil, err
	}
	var held value.Rupiah
	if err = f.tx.QueryRow(ctx, "SELECT balance FROM ledger_account WHERE id=$1 FOR NO KEY UPDATE", account).Scan(&held); err != nil {
		return nil, feeStorageError("read desk cash", err)
	}
	if held < 1 {
		return nil, a.FeeCashEmpty
	}
	h := a.FeeHandover{ID: value.NewID(), Stream: in.Stream, HolderStaffID: f.c.Staff, BusinessDate: day.String(), Status: "open", ExpectedAmount: &held, CreatedAt: f.clock.Now(), Version: 1}
	f.c.Target = h.ID
	tag, err := f.tx.Exec(ctx, `INSERT INTO fee_handover(id,stream,custody_account_id,holder_staff_id,business_date,expected_amount,created_at,through_posting_id,reviewed_by)
 SELECT $1,$2,$3,$4,$5,$6,$7,l.last_posting_id,coalesce((
 SELECT CASE WHEN h.status IN ('returned','settled_short') THEN h.reviewed_by END
 FROM fee_handover h WHERE h.custody_account_id=l.id ORDER BY h.id DESC LIMIT 1),'{}')
 FROM ledger_account l WHERE l.id=$3 ON CONFLICT DO NOTHING`,
		h.ID, h.Stream, account, h.HolderStaffID, day, held, h.CreatedAt)
	if err != nil {
		return nil, feeStorageError("submit handover", err)
	}
	if tag.RowsAffected() != 1 {
		return nil, a.FeeHandoverOpen
	}
	return f.shown(ctx, r, h)
}

func (f *feeTx) changeHandover(ctx context.Context, r feeReader, change func(*a.FeeHandover) error) (any, error) {
	// The period lock comes first, as in every posting, so a day close cannot pass between the check and the journal.
	open, err := f.book().OpenDayShared(ctx, f.tx)
	if err != nil {
		return nil, err
	}
	h, err := scanFeeHandover(f.tx.QueryRow(ctx, feeHandoverSelect+" WHERE h.id=$1 FOR UPDATE OF h", f.c.Target))
	if err != nil {
		return nil, err
	}
	h.CountExcluded = slices.Contains(h.reviewed, f.c.Staff)
	counted := h.CountedAmount
	if err = change(&h.FeeHandover); err != nil {
		return nil, err
	}
	if h.CountedAmount != counted {
		if _, err = f.tx.Exec(ctx, `INSERT INTO fee_handover_count(id,handover_id,version,counted_amount,counted_by,counted_at) VALUES($1,$2,$3,$4,$5,$6)`,
			value.NewID(), h.ID, h.Version, *h.CountedAmount, f.c.Staff, f.clock.Now()); err != nil {
			return nil, feeStorageError("record count", err)
		}
	}
	var journal, closer *value.ID
	if h.Status == "settled" || h.Status == "settled_short" {
		id, err := f.toSafe(ctx, h, open)
		if err != nil {
			return nil, err
		}
		journal = &id
	}
	if h.Status != "disputed" {
		now := f.clock.Now().UTC().Truncate(time.Microsecond)
		h.ClosedAt, closer = &now, &f.c.Staff
	}
	if h.revealsAmount(r.decides) && !h.CountExcluded {
		h.reviewed = append(h.reviewed, f.c.Staff)
		h.CountExcluded = true
	}
	if _, err = f.tx.Exec(ctx, `UPDATE fee_handover SET status=$2,version=$3,note=$4,closed_by=$5,closed_at=$6,journal_id=$7,reviewed_by=$8 WHERE id=$1`,
		h.ID, h.Status, h.Version, h.Note, closer, h.ClosedAt, journal, h.reviewed); err != nil {
		return nil, feeStorageError("advance handover", err)
	}
	return f.shown(ctx, r, h.FeeHandover)
}

// toSafe books the counted cash on the day it was handed over, or on the open day when that day is closed by now.
func (f *feeTx) toSafe(ctx context.Context, h feeHandoverRow, open value.Date) (value.ID, error) {
	on, err := value.ParseDate(h.BusinessDate)
	if err != nil {
		return value.ID{}, feeStorageError("read handover day", err)
	}
	locked, ok, err := f.book().LockedThrough(ctx, f.tx)
	if err != nil {
		return value.ID{}, err
	}
	if ok && !on.After(locked) {
		on = open
	}
	kind, _ := feeStreamKinds(h.Stream)
	safe, err := f.book().EnsureAccount(ctx, f.tx, ledger.AccountSpec{Kind: kind, Holder: ledger.HolderSafe})
	if err != nil {
		return value.ID{}, err
	}
	return f.move(ctx, ledger.SourceFeeHandover, h.ID, h.account, safe, *h.CountedAmount, on)
}

func (f *feeTx) move(ctx context.Context, source ledger.Source, ref, from, to value.ID, amount value.Rupiah, on value.Date) (value.ID, error) {
	id, err := f.book().Post(ctx, f.tx, ledger.Journal{Source: source, SourceRef: ref, On: on, RecordedBy: f.c.Staff, Postings: []ledger.Posting{{Account: from, Amount: -amount}, {Account: to, Amount: amount}}})
	var short *ledger.InsufficientBalanceError
	if errors.As(err, &short) {
		return id, a.FeeCustodyUnavailable
	}
	return id, err
}

func (f *feeTx) deposit(ctx context.Context, in a.FeeDepositCreate) (any, error) {
	day, err := f.book().OpenDayShared(ctx, f.tx)
	if err != nil {
		return nil, err
	}
	stream := "fee"
	if in.Stream == "contributions" {
		stream = "contribution"
	}
	bank, err := f.Desk.Pocket(ctx, f.tx, f.c.Staff, stream, "bank_transfer", &in.BankAccountID)
	if err != nil {
		return nil, err
	}
	cash, account := feeStreamKinds(in.Stream)
	if !bank.Valid() || bank.Kind != account || bank.Holder != ledger.HolderBankAccount {
		return nil, a.FeeCustodyUnavailable
	}
	safe, err := f.book().EnsureAccount(ctx, f.tx, ledger.AccountSpec{Kind: cash, Holder: ledger.HolderSafe})
	if err != nil {
		return nil, err
	}
	to, err := f.book().EnsureAccount(ctx, f.tx, bank)
	if err != nil {
		return nil, err
	}
	d := a.FeeDeposit{ID: value.NewID(), Stream: in.Stream, BankAccountID: bank.HolderID, Amount: in.Amount, Reference: strings.ToUpper(in.Reference), BusinessDate: day.String(), RecordedAt: f.clock.Now()}
	f.c.Target = d.ID
	journal, err := f.move(ctx, ledger.SourceFeeDeposit, d.ID, safe, to, in.Amount, day)
	if err != nil {
		return nil, err
	}
	tag, err := f.tx.Exec(ctx, `INSERT INTO fee_deposit(id,stream,from_account_id,to_account_id,bank_account_id,amount,reference,business_date,journal_id,recorded_by,recorded_at)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11) ON CONFLICT (unit_id,bank_account_id,reference) DO NOTHING`, d.ID, d.Stream, safe, to, d.BankAccountID, d.Amount, d.Reference, day, journal, f.c.Staff, d.RecordedAt)
	if err != nil {
		return nil, feeStorageError("record deposit", err)
	}
	if tag.RowsAffected() != 1 {
		return nil, a.FeeError("bank-credit-duplicate")
	}
	return d, nil
}

func (f *feeTx) deposits(ctx context.Context, q a.FeeDepositQuery) (any, error) {
	cursor, err := feeCursor(q.Cursor)
	if err != nil {
		return nil, err
	}
	rows, err := f.tx.Query(ctx, `SELECT id,stream,bank_account_id,amount,reference,business_date::text,recorded_at FROM fee_deposit WHERE $1::uuid IS NULL OR id<$1 ORDER BY id DESC LIMIT $2`, optionalFeeID(cursor), q.Limit+1)
	if err != nil {
		return nil, feeStorageError("list deposits", err)
	}
	defer rows.Close()
	page := a.FeeDepositPage{Items: []a.FeeDeposit{}}
	for rows.Next() {
		var d a.FeeDeposit
		if err = rows.Scan(&d.ID, &d.Stream, &d.BankAccountID, &d.Amount, &d.Reference, &d.BusinessDate, &d.RecordedAt); err != nil {
			return nil, feeStorageError("list deposits", err)
		}
		if f.page(d.ID, q.Limit, &page.NextCursor) {
			break
		}
		page.Items = append(page.Items, d)
	}
	return page, feeStorageError("list deposits", rows.Err())
}
