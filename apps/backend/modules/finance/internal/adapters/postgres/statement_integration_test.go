//go:build integration

package postgres_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	pgfees "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/adapters/postgres"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

type statementDesk struct{ testCounter }

func (statementDesk) BankDigest(ctx context.Context, tx pgx.Tx, bank value.ID, reference string) ([]byte, error) {
	return (pgfees.FeeSources{}).BankDigest(ctx, tx, bank, reference)
}

func statementFixture(t *testing.T) *feeFixture {
	t.Helper()
	f := newFees(t)
	scope, _ := tenancy.From(f.ctx)
	clearFixture(t, f.owner, scope.Unit, f.repo.SavingsRepository)
	return f
}

func (f *feeFixture) statementBank(t *testing.T) value.ID {
	t.Helper()
	t.Helper()
	f.repo.Desk = statementDesk{}
	r := f.repo.SavingsRepository
	store := pgfees.CashStore{Repo: r, Clearance: r.RequireClearance, Audit: cashAudit{}, Entitlement: cashAccess{}, Flags: cashFlags{on: true}}
	actor := domain.CashActor{Staff: value.NewID(), Principal: true}
	account, _, err := store.CreateBank(f.ctx, actor, domain.BankCommand{Key: value.NewID().String(), Label: "Rekening iuran", Bank: "Bank Contoh", Last4: "4821"})
	if err != nil {
		t.Fatal(err)
	}
	var id value.ID
	if err = f.owner.QueryRow(f.ctx, "SELECT id FROM finance.bank_account WHERE ledger_account_id=$1", account.ID).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func (f *feeFixture) queue(t *testing.T, status string) []a.FeeStatementLine {
	t.Helper()
	c := f.checker
	c.Operation = "listFeeStatementLines"
	c.Permission = "finance.gateway_bank_import.read"
	c.Read = true
	c.Input = a.FeeStatementQuery{Limit: 50, Status: status}
	scope, _ := tenancy.From(f.ctx)
	scope.Write = false
	raw, err := f.repo.ExecuteFee(tenancy.With(f.ctx, scope), c)
	var page a.FeeStatementPage
	if err != nil || json.Unmarshal(raw, &page) != nil {
		t.Fatal("list statement", err)
	}
	return page.Items
}

func statementInput(bank value.ID, ref string, amount value.Rupiah) a.FeeStatementImport {
	return a.FeeStatementImport{BankAccountID: bank, Lines: []a.FeeStatementCredit{{AccountLast4: "4821", ReceivedOn: "2026-12-10", Reference: ref, Amount: amount}}}
}

func TestStatementReview(t *testing.T) {
	f := statementFixture(t)
	invoice := f.bill(t).InvoiceIDs[0]
	bank := f.statementBank(t)
	in := statementInput(bank, "TEST-1203", 150003)
	second := in.Lines[0]
	second.Reference = "test1203"
	in.Lines = append(in.Lines, second)
	var result a.FeeStatementResult
	c := f.maker
	c.Key = "import"
	for range 2 {
		f.call(t, c, "importFeeStatement", value.ID{}, 0, in, &result, nil)
		if result.Added != 1 || result.Repeated != 1 {
			t.Fatal("canonical import and replay", result)
		}
	}
	bad := statementInput(bank, "OTHER123", 20)
	f.call(t, c, "importFeeStatement", value.ID{}, 0, bad, nil, a.FeeError("idempotency-conflict"))
	second.Amount++
	bad.Lines = append(bad.Lines, second)
	f.call(t, f.maker, "importFeeStatement", value.ID{}, 0, bad, nil, a.FeeStatementConflict)
	lines := f.queue(t, "pending")
	if len(lines) != 1 || lines[0].Suggested == nil || lines[0].Suggested.ID != invoice || lines[0].Suggested.StudentDisplay != "Nama murid dibatasi" || lines[0].ReferenceSuffix != "1203" || f.invoice(t, invoice).Balance != 150003 {
		t.Fatal("invalid queue, masking or balance")
	}
	l := lines[0]
	v := l.Suggested.Version
	check := a.FeeStatementConfirmation{FeeInvoiceID: invoice, Reference: "TEST-1203"}
	confirm := func(cmd a.FeeCommand, version int32, out any, want error) {
		t.Helper()
		f.call(t, cmd, "confirmFeeStatementLine", l.ID, version, check, out, want)
	}
	confirm(f.maker, v, nil, a.FeeError("bank-credit-unverified"))
	check.Checked = true
	check.Reference = "FAKE1203"
	confirm(f.maker, v, nil, a.FeeError("bank-credit-unverified"))
	check.Reference = "TEST-1203"
	confirm(f.maker, v+1, nil, a.FeeVersion)
	own := f.ctx
	f.ctx = tenancy.With(own, tenancy.Scope{Unit: value.NewID(), Write: true})
	confirm(f.maker, v, nil, a.FeeNotFound)
	if len(f.queue(t, "all")) != 0 {
		t.Fatal("cross-unit disclosure")
	}
	f.ctx = own
	basis := f.repo.Basis
	f.repo.Basis = blindBasis{basis.(feeBasis)}
	confirm(f.maker, v, nil, a.FeeForbidden)
	f.repo.Basis = basis
	c.Key = "confirm"
	var payment, replay a.FeePayment
	confirm(c, v, &payment, nil)
	confirm(c, v, &replay, nil)
	confirm(f.checker, v, nil, a.FeeError("bank-credit-duplicate"))
	if payment.ID == (value.ID{}) || replay.ID != payment.ID || f.invoice(t, invoice).Balance != 0 || len(f.queue(t, "pending")) != 0 || len(f.queue(t, "claimed")) != 1 {
		t.Fatal("receipt or payment replay")
	}
	var receipts, journals int
	if err := f.owner.QueryRow(f.ctx, "SELECT count(*),count(distinct p.journal_id) FROM finance.fee_payment p JOIN finance.fee_receipt r ON r.payment_id=p.id").Scan(&receipts, &journals); err != nil || receipts != 1 || journals != 1 {
		t.Fatal("receipt count", err, receipts, journals)
	}
	f.statementBank(t)
	f.call(t, f.maker, "importFeeStatement", value.ID{}, 0, in, nil, a.FeeStatementInvalid)
}

func TestStatementCounterRace(t *testing.T) {
	f := statementFixture(t)
	invoice := f.bill(t).InvoiceIDs[0]
	bank := f.statementBank(t)
	ref, evidence, checked := "TRX1234", "SLIP1", true
	in := statementInput(bank, ref, 100)
	f.call(t, f.maker, "importFeeStatement", value.ID{}, 0, in, nil, nil)
	lines := f.queue(t, "pending")
	if len(lines) != 1 || lines[0].Suggested != nil {
		t.Fatal("partial match suggested")
	}
	counter := cashPayment(invoice, 100)
	counter.Channel, counter.BankAccountID, counter.BankCreditReference, counter.EvidenceReference, counter.BankCreditChecked = "bank_transfer", &bank, &ref, &evidence, &checked
	desk, confirm := f.checker, f.maker
	desk.Operation, desk.Input = "recordFeePayment", counter
	confirm.Operation, confirm.Target, confirm.Version, confirm.Input = "confirmFeeStatementLine", lines[0].ID, f.invoice(t, invoice).Version, a.FeeStatementConfirmation{FeeInvoiceID: invoice, Reference: ref, Checked: true}
	start := make(chan struct{})
	done := make(chan error, 2)
	for _, c := range []a.FeeCommand{desk, confirm} {
		go func() {
			<-start
			c.Permission = "finance.fee_payment.record"
			c.Key = value.NewID().String()
			_, e := f.repo.ExecuteFee(f.ctx, c)
			done <- e
		}()
	}
	close(start)
	var successes int
	for range 2 {
		if err := <-done; err == nil {
			successes++
		} else if !errors.Is(err, a.FeeError("bank-credit-duplicate")) {
			t.Fatal(err)
		}
	}
	if successes != 1 || f.invoice(t, invoice).Balance != 149903 || len(f.queue(t, "pending")) != 0 {
		t.Fatal("partial credit double count")
	}
	ref = "TRX4321"
	f.call(t, f.maker, "recordFeePayment", value.ID{}, 0, counter, nil, nil)
	f.call(t, f.maker, "importFeeStatement", value.ID{}, 0, statementInput(bank, ref, 110), nil, a.FeeStatementConflict)
	f.call(t, f.maker, "importFeeStatement", value.ID{}, 0, statementInput(bank, ref, 100), nil, nil)
	if len(f.queue(t, "claimed")) != 2 {
		t.Fatal("prior counter claim missing")
	}
	ref = "TRX4322"
	f.call(t, f.maker, "importFeeStatement", value.ID{}, 0, statementInput(bank, ref, 120), nil, nil)
	f.call(t, f.maker, "recordFeePayment", value.ID{}, 0, counter, nil, nil)
	if rows := f.queue(t, "pending"); len(rows) != 1 || rows[0].Status != "conflict" {
		t.Fatal("conflict hidden")
	}
}

func TestStatementAmbiguousAndScoped(t *testing.T) {
	f := statementFixture(t)
	f.publish(t)
	_, issue := f.previewRun(t, pupilsOf(2))
	var run a.FeeBillRun
	f.call(t, f.maker, "issueFeeBillRun", value.ID{}, 0, issue, &run, nil)
	bank := f.statementBank(t)
	in := statementInput(bank, "BANK0123", 150003)
	f.call(t, f.maker, "importFeeStatement", value.ID{}, 0, in, nil, nil)
	lines := f.queue(t, "pending")
	if len(lines) != 1 || lines[0].Suggested != nil {
		t.Fatal("equal balances must wait for a choice")
	}
	wrong := a.FeeStatementConfirmation{FeeInvoiceID: value.NewID(), Reference: "BANK0123", Checked: true}
	f.call(t, f.maker, "confirmFeeStatementLine", lines[0].ID, 1, wrong, nil, a.FeeNotFound)
	c := f.maker
	c.Read = true
	c.Operation = "listFeeStatementLines"
	c.Permission = "finance.gateway_bank_import.read"
	c.Input = a.FeeStatementQuery{Limit: 1, Status: "all", Suffix: "99"}
	raw, err := f.repo.ExecuteFee(f.ctx, c)
	var page a.FeeStatementPage
	if err != nil || json.Unmarshal(raw, &page) != nil || len(page.Items) != 0 {
		t.Fatal("suffix filter", err)
	}
	c.Staff = value.ID{}
	if _, err = f.repo.ExecuteFee(f.ctx, c); !errors.Is(err, a.FeeForbidden) {
		t.Fatal("family scope", err)
	}
}
