package postgres

import (
	"bytes"
	"context"
	"slices"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

// FeeDesk resolves the actor's own approved pocket. Transfers require a
// treasurer and the bank-specific canonical, keyed statement credit digest.
type FeeDesk interface {
	Pocket(context.Context, pgx.Tx, value.ID, string, string, *value.ID) (ledger.AccountSpec, error)
	BankDigest(context.Context, pgx.Tx, value.ID, string) ([]byte, error)
	ReceiptHeader(context.Context, pgx.Tx, value.ID, *value.ID) (a.FeeReceipt, error)
	NextNumber(context.Context, pgx.Tx, string, value.Date) (string, error)
	OwnOnly(context.Context, pgx.Tx, value.ID) (bool, error)
}
type collection struct {
	amount                          value.Rupiah
	channel                         string
	received, posted                value.Date
	bank, credit, session, replaces *value.ID
	reference, evidence             *string
	checked                         *bool
	account                         value.ID
}

func (f *feeTx) collect(ctx context.Context) (any, error) {
	var m collection
	var pupils []a.FeePaymentSessionPupil
	var received string
	switch in := f.c.Input.(type) {
	case a.FeePaymentCreate:
		m = collection{amount: in.Amount, channel: in.Channel, bank: in.BankAccountID, reference: in.BankCreditReference, evidence: in.EvidenceReference, checked: in.BankCreditChecked, replaces: in.ReplacesPaymentID}
		received = in.ReceivedOn
		pupils = []a.FeePaymentSessionPupil{{Amount: in.Amount, Allocations: in.Allocations}}
	case a.FeePaymentSessionCreate:
		if len(in.Pupils) < 2 {
			return nil, a.FeeAllocationInvalid
		}
		id := value.NewID()
		m = collection{amount: in.TotalAmount, channel: in.Channel, bank: in.BankAccountID, reference: in.BankCreditReference, evidence: in.EvidenceReference, checked: in.BankCreditChecked, session: &id}
		received = in.ReceivedOn
		pupils = in.Pupils
	}

	var e error
	if e = f.collectionDay(ctx, &m, received); e != nil {
		return nil, e
	}
	ids, invoices, e := f.lockAllocations(ctx, pupils, m.posted)
	if e != nil {
		return nil, e
	}
	if f.c.Operation == "confirmFeeStatementLine" && f.c.Version != invoices[ids[0]].Version {
		return nil, a.FeeVersion
	}
	if m.session == nil {
		pupils[0].StudentID = invoices[ids[0]].StudentID
	}
	if e = a.ValidateFeeAllocations(m.amount, pupils, invoices); e != nil {
		return nil, e
	}
	if m.replaces == nil {
		if e = f.custody(ctx, &m, "fee"); e != nil {
			return nil, e
		}
	}
	if e = f.checkReplacement(ctx, &m, ids); e != nil {
		return nil, e
	}
	for _, p := range pupils {
		if e = f.fitsHeldMoney(ctx, p.StudentID, p.Amount, m.replaces); e != nil {
			return nil, e
		}
	}
	return f.postCollection(ctx, m, pupils, invoices)
}
func (f *feeTx) lockAllocations(ctx context.Context, pupils []a.FeePaymentSessionPupil, posted value.Date) ([]value.ID, map[value.ID]a.FeeInvoice, error) {
	var ids []value.ID
	for _, p := range pupils {
		for _, l := range p.Allocations {
			ids = append(ids, l.FeeInvoiceID)
		}
	}
	if len(ids) == 0 || len(ids) > 24 {
		return nil, nil, a.FeeAllocationInvalid
	}
	slices.SortFunc(ids, func(x, y value.ID) int { return bytes.Compare(x[:], y[:]) })
	invoices := map[value.ID]a.FeeInvoice{}
	for _, id := range ids {
		i, err := scanInvoice(f.tx.QueryRow(ctx, invoiceSelect+" WHERE i.id=$1 FOR UPDATE OF b", id), f.today)
		if err != nil {
			return nil, nil, feeStorageError("lock allocations", err)
		}
		// An old debt was approved under the kind it had in the old books.
		kind, opening := i.Kind, i.Kind == "opening_arrear"
		if opening {
			kind = i.FeeCode
		}
		if _, err = f.rule(ctx, kind, posted, true, opening); err != nil {
			return nil, nil, err
		}
		pupil, err := f.Basis.Child(ctx, f.tx, i.StudentID, i.SchoolYearID, f.today)
		if err != nil {
			return nil, nil, err
		}
		if !pupil.Permitted {
			return nil, nil, a.FeeError("child-processing-refused")
		}
		invoices[id] = i
	}
	return ids, invoices, nil
}
func (f *feeTx) postCollection(ctx context.Context, m collection, pupils []a.FeePaymentSessionPupil, invoices map[value.ID]a.FeeInvoice) (any, error) {
	var e error
	received := m.received.String()
	if m.session != nil && m.replaces == nil {
		_, e = f.tx.Exec(ctx, `INSERT INTO fee_payment_session(id,channel,received_on,posted_on,recorder_subject,recorder_staff,custody_account_id,bank_credit_id,total_amount,pupil_count) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`, *m.session, m.channel, m.received, m.posted, f.c.Subject, f.c.Staff, m.account, m.credit, m.amount, len(pupils))
		if e != nil {
			return nil, feeStorageError("post collection", e)
		}
	}
	payments := make([]a.FeePayment, 0, len(pupils))
	for _, p := range pupils {
		payment, err := f.postPupil(ctx, m, p, invoices)
		if err != nil {
			return nil, err
		}
		payments = append(payments, payment)
	}
	if m.session == nil || m.replaces != nil {
		f.c.Target = payments[0].ID
		return payments[0], nil
	}
	f.c.Target = *m.session
	return a.FeePaymentSession{ID: *m.session, TotalAmount: m.amount, Channel: m.channel, ReceivedOn: received, PostedOn: m.posted.String(), StampReviewRequired: m.amount > 5000000, Payments: payments}, nil
}
func (f *feeTx) collectionDay(ctx context.Context, m *collection, day string) error {
	if f.Desk == nil {
		return a.FeeCustodyUnavailable
	}
	received, e := value.ParseDate(day)
	if e != nil || received.After(f.today) || m.amount < 1 || m.amount > 100000000 {
		return a.FeeAllocationInvalid
	}
	if e = m.checkChannel(received, f.today); e != nil {
		return e
	}
	m.received = received
	m.posted, e = f.book().OpenDayShared(ctx, f.tx)
	return e
}
func (m collection) checkChannel(received, today value.Date) error {
	switch {
	case m.replaces != nil:
		// The first payment already says where the money is and which bank credit it came with.
		if m.bank != nil || m.reference != nil || m.evidence != nil || m.checked != nil {
			return a.FeeAllocationInvalid
		}
	case m.channel == "cash":
		if received != today || m.bank != nil || m.reference != nil || m.evidence != nil || m.checked != nil {
			return a.FeeAllocationInvalid
		}
	case m.channel == "bank_transfer":
		return m.checkTransfer()
	default:
		return a.FeeAllocationInvalid
	}
	return nil
}
func (m collection) checkTransfer() error {
	if m.bank == nil || m.reference == nil || *m.reference == "" || m.evidence == nil || *m.evidence == "" || m.checked == nil || !*m.checked {
		return a.FeeError("bank-credit-unverified")
	}
	return nil
}
func (f *feeTx) custody(ctx context.Context, m *collection, stream string) error {
	spec, e := f.Desk.Pocket(ctx, f.tx, f.c.Staff, stream, m.channel, m.bank)
	if e != nil {
		return e
	}
	cash, bank := ledger.KindFeeCash, ledger.KindFeeBank
	if stream == "contribution" {
		cash, bank = ledger.KindContributionCash, ledger.KindContributionBank
	}
	if !spec.Valid() {
		return a.FeeCustodyUnavailable
	}
	if m.bank == nil {
		if spec.Kind != cash || spec.Holder == ledger.HolderStaff && spec.HolderID != f.c.Staff {
			return a.FeeCustodyUnavailable
		}
	} else {
		if spec.Kind != bank || spec.Holder != ledger.HolderBankAccount {
			return a.FeeCustodyUnavailable
		}
		m.bank = &spec.HolderID
		if err := f.reserveCredit(ctx, m, stream); err != nil {
			return err
		}
	}
	m.account, e = f.book().EnsureAccount(ctx, f.tx, spec)
	return e
}
func (f *feeTx) reserveCredit(ctx context.Context, m *collection, stream string) error {
	var dedicated bool
	if err := f.tx.QueryRow(ctx, "SELECT EXISTS (SELECT FROM collection_instruction WHERE bank_account_id=$1)", *m.bank).Scan(&dedicated); err != nil {
		return feeStorageError("check merchant account", err)
	}
	if dedicated {
		return a.FeeError("bank-for-settlement")
	}
	digest, err := f.Desk.BankDigest(ctx, f.tx, *m.bank, *m.reference)
	if err != nil || len(digest) != 32 {
		return a.FeeError("bank-credit-unverified")
	}
	id := value.NewID()
	tag, err := f.tx.Exec(ctx, `INSERT INTO fee_bank_credit(id,bank_account_id,credit_digest,verified_amount,verified_on,evidence_reference,verifier_subject,claim_owner)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8) ON CONFLICT(unit_id,bank_account_id,credit_digest) DO NOTHING`, id, *m.bank, digest, m.amount, m.received, *m.evidence, f.c.Subject, stream)
	if err != nil {
		return feeStorageError("reserve credit", err)
	}
	if tag.RowsAffected() != 1 {
		return a.FeeError("bank-credit-duplicate")
	}
	m.credit = &id
	return f.linkStatement(ctx, *m.bank, digest)
}
func (f *feeTx) postPupil(ctx context.Context, m collection, p a.FeePaymentSessionPupil, rows map[value.ID]a.FeeInvoice) (a.FeePayment, error) {
	out := a.FeePayment{ID: value.NewID(), SessionID: m.session, StudentID: p.StudentID, Amount: p.Amount, Allocations: p.Allocations, Channel: m.channel, PostedOn: m.posted.String(), ReceivedOn: m.received.String()}
	b := f.book()
	ar, e := b.EnsureAccount(ctx, f.tx, ledger.AccountSpec{Kind: ledger.KindFeeReceivable, Holder: ledger.HolderStudent, HolderID: p.StudentID})
	if e != nil {
		return out, e
	}
	source, origin, by, staff := ledger.SourceFeePayment, "counter", f.c.Staff, &f.c.Staff
	if m.channel == "online" {
		source, origin, by, staff = ledger.SourceGatewayApplication, "gateway", f.c.Subject, nil
	}
	j, e := b.Post(ctx, f.tx, ledger.Journal{Source: source, SourceRef: out.ID, On: m.posted, RecordedBy: by, Postings: []ledger.Posting{{Account: m.account, Amount: p.Amount}, {Account: ar, Amount: -p.Amount}}})
	if e != nil {
		return out, e
	}
	if m.replaces != nil {
		if e = f.reallocate(ctx, out.ID, m.account, -p.Amount, m.posted); e != nil {
			return out, e
		}
	}
	_, e = f.tx.Exec(ctx, `INSERT INTO fee_payment(id,channel,received_on,posted_on,recorder_subject,recorder_staff,custody_account_id,bank_credit_id,student_id,amount,session_id,journal_id,replaces_payment_id,origin) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)`, out.ID, m.channel, m.received, m.posted, f.c.Subject, staff, m.account, m.credit, p.StudentID, p.Amount, m.session, j, m.replaces, origin)
	if e != nil {
		return out, feeStorageError("post pupil", e)
	}
	var lines []a.FeeReceiptLine
	for _, l := range p.Allocations {
		i := rows[l.FeeInvoiceID]
		_, e = f.tx.Exec(ctx, "INSERT INTO fee_payment_allocation(id,payment_id,invoice_id,amount) VALUES($1,$2,$3,$4)", value.NewID(), out.ID, i.ID, l.Amount)
		if e != nil {
			return out, feeStorageError("post pupil", e)
		}
		var left value.Rupiah
		e = f.tx.QueryRow(ctx, `UPDATE fee_invoice_balance SET paid_amount=paid_amount+$2,balance=balance-$2,version=version+1 WHERE invoice_id=$1 AND balance>=$2 RETURNING balance`, i.ID, l.Amount).Scan(&left)
		if e != nil {
			return out, feeStorageError("post pupil", e)
		}
		status := "partial"
		if left == 0 {
			status = "paid"
		}
		lines = append(lines, a.FeeReceiptLine{Description: i.Title, Amount: l.Amount, InvoiceID: &i.ID, RemainingBalanceAfter: &left, StatusAfter: &status})
	}
	receipt, e := f.number(ctx, a.FeeReceipt{Kind: "payment", StudentID: &p.StudentID, SessionID: m.session, ReceivedOn: &out.ReceivedOn, PostedOn: out.PostedOn, Amount: p.Amount, Channel: &m.channel, Lines: lines}, &out.ID, nil, nil)
	if e != nil {
		return out, e
	}
	out.ReceiptID = receipt.ID
	scope, _ := tenancy.From(ctx)
	return out, f.publish(ctx, f.tx, "finance.fee_payment_recorded", map[string]any{"unit_id": scope.Unit, "payment_id": out.ID, "receipt_id": out.ReceiptID, "session_id": m.session, "posted_on": m.posted, "amount": p.Amount, "origin": origin})
}
func (f *feeTx) number(ctx context.Context, r a.FeeReceipt, payment, contribution, adjustment *value.ID) (a.FeeReceipt, error) {
	if f.Desk == nil {
		return r, a.FeeCustodyUnavailable
	}
	h, e := f.Desk.ReceiptHeader(ctx, f.tx, f.c.Staff, r.StudentID)
	if e != nil {
		return r, e
	}
	r.UnitName, r.UnitAddress, r.IssuedBy = h.UnitName, h.UnitAddress, h.IssuedBy
	if r.StudentID != nil {
		r.StudentDisplay, r.SchoolYearLabel, r.ClassGroupName = h.StudentDisplay, h.SchoolYearLabel, h.ClassGroupName
	}
	if r.UnitName == "" || r.IssuedBy == "" || r.StudentID != nil && r.StudentDisplay == nil {
		return r, a.FeeDependency
	}
	on, e := value.ParseDate(r.PostedOn)
	if e != nil {
		return r, e
	}
	r.Number, e = f.Desk.NextNumber(ctx, f.tx, "finance.receipt", on)
	if e != nil {
		return r, e
	}
	r.ID, r.PaymentID, r.ContributionID = value.NewID(), payment, contribution
	r.IssuedOn = f.today.String()
	r.AmountInWords = a.RupiahWords(r.Amount)
	r.StampReviewRequired = r.Amount > 5000000
	_, e = f.tx.Exec(ctx, `INSERT INTO fee_receipt(id,number,kind,student_id,payment_id,contribution_id,adjustment_id,original_receipt_id,posted_on,amount,snapshot) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`, r.ID, r.Number, r.Kind, r.StudentID, payment, contribution, adjustment, r.OriginalReceiptID, on, r.Amount, r)
	return r, feeStorageError("number", e)
}
