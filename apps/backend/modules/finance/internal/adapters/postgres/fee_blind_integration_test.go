//go:build integration

package postgres_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

const countPending a.FeeError = "fee-count-pending"

type reportReader struct {
	access.Service
	staff value.ID
}

func (r reportReader) CurrentStaff(context.Context) (value.ID, error) { return r.staff, nil }
func (reportReader) Can(context.Context, string, access.Target) error { return nil }

func TestFeeBlindCount(t *testing.T) {
	f := newFees(t)
	principal := a.FeeCommand{Subject: value.NewID(), Staff: value.NewID()}
	f.repo.Desk = office{teller: f.maker.Staff, principal: principal.Staff}
	f.repo.Week = func(context.Context, value.Date) ([]int32, error) { return []int32{1, 2, 3, 4, 5}, nil }
	f.publish(t)
	_, issue := f.previewRun(t, pupilsOf(3))
	var run a.FeeBillRun
	f.call(t, f.maker, "issueFeeBillRun", value.ID{}, 0, issue, &run, nil)
	first, second, other := f.invoice(t, run.InvoiceIDs[0]), f.invoice(t, run.InvoiceIDs[1]), run.InvoiceIDs[2]
	c := f.checker
	c.Read = true
	// The treasurer made this proposal before the payment. Its replay must respect today's visibility.
	before := f.checker
	before.Key = "credit"
	amount := value.Rupiah(500)
	credit := a.FeeCorrectionCreate{Kind: "invoice_credit", TargetID: first.ID, Amount: &amount, Reason: "billing_error", EvidenceReference: "REF1"}
	var proposed a.FeeCorrection
	f.call(t, before, "proposeFeeCorrection", value.ID{}, 0, credit, &proposed, nil)
	session := a.FeePaymentSessionCreate{TotalAmount: 60000, Channel: "cash", ReceivedOn: "2026-12-10"}
	for _, i := range []a.FeeInvoice{first, second} {
		session.Pupils = append(session.Pupils, a.FeePaymentSessionPupil{StudentID: i.StudentID, Amount: 30000, Allocations: cashPayment(i.ID, 30000).Allocations})
	}
	var paid a.FeePaymentSession
	f.call(t, f.maker, "recordFeePaymentSession", value.ID{}, 0, session, &paid, nil)
	payment := paid.Payments[0]
	t.Run("cash at desk", func(t *testing.T) {
		if f.held(t, c, "staff") != nil {
			t.Error("another desk disclosed its unsubmitted cash")
		}
	})
	var h a.FeeHandover
	f.call(t, f.maker, "submitFeeHandover", value.ID{}, 0, a.FeeHandoverCreate{Stream: "fees"}, &h, nil)
	t.Run("mixed invoices", func(t *testing.T) {
		var page a.FeeInvoicePage
		f.call(t, c, "listFeeInvoices", value.ID{}, 0, a.FeeInvoiceQuery{Limit: 10}, &page, nil)
		if !page.CountPending || len(page.Items) != 1 || page.Items[0].ID != other {
			t.Error("expected only the unrelated bill")
		}
	})
	t.Run("invoice filters", func(t *testing.T) {
		var page a.FeeInvoicePage
		f.call(t, c, "listFeeInvoices", value.ID{}, 0, a.FeeInvoiceQuery{AsOf: "2026-12-10", Status: "partial", StudentID: first.StudentID}, &page, nil)
		if len(page.Items) != 0 || page.NextCursor != nil {
			t.Error("as-of balance visible")
		}
	})
	t.Run("invoice", func(t *testing.T) { f.call(t, c, "getFeeInvoice", first.ID, 0, nil, nil, countPending) })
	for _, q := range []a.FeePaymentQuery{{Limit: 10}, {Limit: 10, SessionID: paid.ID}, {Limit: 10, FeeInvoiceID: first.ID}} {
		t.Run("payments", func(t *testing.T) {
			var page a.FeePaymentPage
			f.call(t, c, "listFeePayments", value.ID{}, 0, q, &page, nil)
			if len(page.Items) != 0 || page.NextCursor != nil {
				t.Error("payment disclosed")
			}
		})
	}
	t.Run("receipts", func(t *testing.T) {
		var page a.FeeReceiptPage
		f.call(t, c, "listFeeReceipts", value.ID{}, 0, a.FeeReceiptQuery{Limit: 10}, &page, nil)
		if len(page.Items) != 0 || page.NextCursor != nil {
			t.Error("receipt disclosed")
		}
	})
	t.Run("receipt detail and PDF", func(t *testing.T) { f.call(t, c, "getFeeReceipt", payment.ReceiptID, 0, nil, nil, countPending) })
	t.Run("corrections", func(t *testing.T) {
		var page a.FeeCorrectionPage
		f.call(t, c, "listFeeCorrections", value.ID{}, 0, a.FeeCorrectionQuery{Limit: 10}, &page, nil)
		if len(page.Items) != 0 {
			t.Error("correction disclosed")
		}
	})
	t.Run("replay", func(t *testing.T) {
		f.call(t, before, "proposeFeeCorrection", value.ID{}, 0, credit, nil, countPending)
	})
	t.Run("correction of session", func(t *testing.T) {
		f.call(t, f.checker, "proposeFeeCorrection", value.ID{}, 0, a.FeeCorrectionCreate{TargetID: paid.ID, Kind: "payment_session_reversal", Reason: "duplicate_record", EvidenceReference: "REF2"}, nil, countPending)
	})
	t.Run("correction decision", func(t *testing.T) {
		f.call(t, principal, "decideFeeCorrection", proposed.ID, 1, a.FeeDecision{Decision: "reject", DecisionReason: "evidence_confirmed"}, nil, countPending)
	})
	t.Run("test remaining amount", func(t *testing.T) {
		f.call(t, f.checker, "recordFeePayment", value.ID{}, 0, cashPayment(first.ID, 150003), nil, countPending)
	})
	t.Run("aging", func(t *testing.T) { f.call(t, c, "getFeeAging", value.ID{}, 0, a.FeeAgingQuery{}, nil, countPending) })
	t.Run("month", func(t *testing.T) {
		f.call(t, c, "getFeeMonthlySummary", value.ID{}, 0, a.FeeMonthlySummaryQuery{Month: "2026-12"}, nil, countPending)
	})
	t.Run("unit ledger in another school year", func(t *testing.T) {
		otherYear := value.NewID()
		f.call(t, c, "getFeeAging", value.ID{}, 0, a.FeeAgingQuery{SchoolYearID: otherYear}, nil, nil)
		f.call(t, c, "getFeeMonthlySummary", value.ID{}, 0, a.FeeMonthlySummaryQuery{SchoolYearID: otherYear, Month: "2026-12"}, nil, countPending)
	})
	for _, monthly := range []bool{false, true} {
		t.Run("export", func(t *testing.T) {
			source := a.FeeExport{Monthly: monthly, Fees: &a.FeeAccess{Store: f.repo, Access: reportReader{staff: c.Staff}, Entitlement: &reminderEntitlement{}}}
			err := source.Rows(tenancy.WithSubject(f.ctx, c.Subject.String()), map[string]string{"month": "2026-12"}, func([]any) error { t.Fatal("export wrote a row"); return nil })
			if !errors.Is(err, countPending) {
				t.Fatal(err)
			}
		})
	}
	t.Run("holder and family", func(t *testing.T) {
		if f.invoice(t, first.ID).Balance != 120003 {
			t.Fatal("holder lost invoice")
		}
		parent := value.NewID()
		f.repo.Links = verifiedFamily{parent: {first.StudentID: "Murid Uji"}}
		raw, err := f.repo.ExecuteFee(f.ctx, a.FeeCommand{Read: true, Subject: parent, Permission: "finance.guardian_fee_invoice.read", Operation: "listGuardianFeeInvoices", Input: a.GuardianFeeQuery{Limit: 5}})
		var list a.GuardianInvoicePage
		if err != nil || json.Unmarshal(raw, &list) != nil || len(list.Items) != 1 || list.Items[0].Balance != 120003 {
			t.Fatal("guardian lost invoice", err)
		}
	})
	t.Run("recount", func(t *testing.T) {
		var counted a.FeeHandover
		f.call(t, f.checker, "countFeeHandover", h.ID, 1, a.FeeHandoverCount{CountedAmount: 59900}, &counted, nil)
		if counted.ExpectedAmount != nil {
			t.Fatal("counter learned expected amount")
		}
		read := principal
		read.Read = true
		var page a.FeeHandoverPage
		f.call(t, read, "listFeeHandovers", value.ID{}, 0, a.FeeHandoverQuery{Limit: 5}, &page, nil)
		if len(page.Items) != 1 || page.Items[0].ExpectedAmount == nil || !page.Items[0].CountExcluded {
			t.Fatal("decision maker cannot compare amounts")
		}
		f.repo.Desk = office{teller: f.maker.Staff, principal: value.NewID()}
		f.call(t, principal, "countFeeHandover", h.ID, 2, a.FeeHandoverCount{CountedAmount: 60000}, nil, a.FeeMaker)
		f.call(t, c, "getFeeInvoice", first.ID, 0, nil, nil, countPending)
		fresh := a.FeeCommand{Subject: value.NewID(), Staff: value.NewID()}
		f.call(t, fresh, "countFeeHandover", h.ID, 2, a.FeeHandoverCount{CountedAmount: 60000}, nil, nil)
	})
	t.Run("after count", func(t *testing.T) {
		var got a.FeeInvoice
		f.call(t, c, "getFeeInvoice", first.ID, 0, nil, &got, nil)
		if got.PaidAmount != 30000 {
			t.Fatal("invoice payment missing")
		}
		f.call(t, c, "getFeeReceipt", payment.ReceiptID, 0, nil, nil, nil)
		f.call(t, before, "proposeFeeCorrection", value.ID{}, 0, credit, nil, nil)
	})
}

func TestFeeBlindRemainder(t *testing.T) {
	f := newFees(t)
	principal := a.FeeCommand{Subject: value.NewID(), Staff: value.NewID()}
	f.repo.Desk = office{teller: f.maker.Staff, principal: principal.Staff}
	id := f.bill(t).InvoiceIDs[0]
	f.call(t, f.maker, "recordFeePayment", value.ID{}, 0, cashPayment(id, 50000), nil, nil)
	var h a.FeeHandover
	f.call(t, f.maker, "submitFeeHandover", value.ID{}, 0, a.FeeHandoverCreate{Stream: "fees"}, &h, nil)
	f.call(t, f.checker, "countFeeHandover", h.ID, 1, a.FeeHandoverCount{CountedAmount: 49000}, nil, nil)
	f.call(t, principal, "resolveFeeHandover", h.ID, 2, a.FeeHandoverResolve{Outcome: "accept_counted", Note: "Satu lembar uang tidak ada"}, nil, nil)
	if f.held(t, f.checker, "staff") != nil || *f.held(t, f.maker, "staff") != 1000 {
		t.Error("remainder must stay with holder only")
	}
	var page a.FeeHandoverPage
	read := f.checker
	read.Read = true
	f.call(t, read, "listFeeHandovers", value.ID{}, 0, a.FeeHandoverQuery{Limit: 5}, &page, nil)
	if len(page.Items) != 1 || page.Items[0].ExpectedAmount != nil {
		t.Error("history disclosed the difference")
	}
	f.call(t, f.maker, "submitFeeHandover", value.ID{}, 0, a.FeeHandoverCreate{Stream: "fees"}, &h, nil)
	f.call(t, principal, "countFeeHandover", h.ID, 1, a.FeeHandoverCount{CountedAmount: 1000}, nil, a.FeeMaker)
	f.call(t, f.checker, "countFeeHandover", h.ID, 1, a.FeeHandoverCount{CountedAmount: 1000}, nil, nil)
}

func TestFeeBlindNextOffer(t *testing.T) {
	f := newFees(t)
	f.repo.Desk = office{teller: f.maker.Staff}
	f.publish(t)
	_, issue := f.previewRun(t, pupilsOf(2))
	var run a.FeeBillRun
	f.call(t, f.maker, "issueFeeBillRun", value.ID{}, 0, issue, &run, nil)
	first, next := run.InvoiceIDs[0], run.InvoiceIDs[1]
	f.call(t, f.maker, "recordFeePayment", value.ID{}, 0, cashPayment(first, 1000), nil, nil)
	var h a.FeeHandover
	f.call(t, f.maker, "submitFeeHandover", value.ID{}, 0, a.FeeHandoverCreate{Stream: "fees"}, &h, nil)
	f.call(t, f.maker, "recordFeePayment", value.ID{}, 0, cashPayment(next, 2000), nil, nil)
	f.call(t, f.checker, "countFeeHandover", h.ID, 1, a.FeeHandoverCount{CountedAmount: 1000}, nil, nil)
	c := f.checker
	c.Read = true
	var bills a.FeeInvoicePage
	f.call(t, c, "listFeeInvoices", value.ID{}, 0, a.FeeInvoiceQuery{Limit: 1}, &bills, nil)
	if !bills.CountPending || len(bills.Items) != 1 || bills.Items[0].ID != first || bills.NextCursor != nil {
		t.Fatal("a match must release only the offered payment before paging")
	}
	f.call(t, c, "getFeeInvoice", next, 0, nil, nil, countPending)
	f.call(t, f.maker, "submitFeeHandover", value.ID{}, 0, a.FeeHandoverCreate{Stream: "fees"}, &h, nil)
	f.call(t, f.checker, "countFeeHandover", h.ID, 1, a.FeeHandoverCount{CountedAmount: 2000}, nil, nil)
	var cleared a.FeeInvoicePage
	f.call(t, c, "listFeeInvoices", value.ID{}, 0, a.FeeInvoiceQuery{Limit: 5}, &cleared, nil)
	if cleared.CountPending || len(cleared.Items) != 2 {
		t.Fatal("the second count must release both bills")
	}
}

func TestFeeBlindContribution(t *testing.T) {
	f := newFees(t)
	f.repo.Desk = office{teller: f.maker.Staff}
	b := f.repo.Basis.(feeBasis)
	f.repo.Week = func(context.Context, value.Date) ([]int32, error) { return []int32{1, 2, 3, 4, 5}, nil }
	b.rule.AcceptVoluntary = true
	b.rule.Ownership = "public"
	f.repo.Basis = b
	var r a.FeeReceipt
	f.call(t, f.maker, "recordFeeContribution", value.ID{}, 0, a.FeeContributionCreate{Channel: "cash", Amount: 20000, ReceivedOn: "2026-12-10"}, &r, nil)
	f.call(t, f.maker, "submitFeeHandover", value.ID{}, 0, a.FeeHandoverCreate{Stream: "contributions"}, nil, nil)
	c := f.checker
	c.Read = true
	f.call(t, c, "getFeeAging", value.ID{}, 0, a.FeeAgingQuery{}, nil, nil)
	t.Run("receipt", func(t *testing.T) { f.call(t, c, "getFeeReceipt", r.ID, 0, nil, nil, countPending) })
	t.Run("month", func(t *testing.T) {
		f.call(t, c, "getFeeMonthlySummary", value.ID{}, 0, a.FeeMonthlySummaryQuery{Month: "2026-12"}, nil, countPending)
	})
}

func TestFeeConcurrentPlan(t *testing.T) {
	f := newFees(t)
	day := int32(1)
	plan := a.FeePlanCreate{Kind: "spp", FeeCode: "spp", Title: "SPP", Amount: 150003, SchoolYearID: value.NewID(), Schedule: a.FeeSchedule{OpensOn: "2026-07-01", ClosesOn: "2027-06-30", EligibilityDay: &day, DueDay: &day}}
	start := make(chan struct{})
	done := make(chan error, 2)
	for _, c := range []a.FeeCommand{f.maker, f.checker} {
		go func() {
			<-start
			c.Operation = "createFeePlan"
			c.Permission = "finance.fee_plan.create"
			c.Key = value.NewID().String()
			c.Input = plan
			_, err := f.repo.ExecuteFee(f.ctx, c)
			done <- err
		}()
	}
	close(start)
	first, second := <-done, <-done
	if first == nil {
		first, second = second, first
	}
	if second != nil || !errors.Is(first, a.FeeError("plan-scope-overlap")) {
		t.Fatalf("concurrent plans: %v %v", first, second)
	}
}

// Statement suggestions must not be a lookup for a bill's remaining balance, including on a read-only scope.
func TestFeeBlindStatement(t *testing.T) {
	f := statementFixture(t)
	id := f.bill(t).InvoiceIDs[0]
	bank := f.statementBank(t)
	f.call(t, f.checker, "importFeeStatement", value.ID{}, 0, statementInput(bank, "TEST-1000", 100003), nil, nil)
	f.repo.Desk = office{teller: f.maker.Staff}
	f.call(t, f.maker, "recordFeePayment", value.ID{}, 0, cashPayment(id, 50000), nil, nil)
	var h a.FeeHandover
	f.call(t, f.maker, "submitFeeHandover", value.ID{}, 0, a.FeeHandoverCreate{Stream: "fees"}, &h, nil)
	if lines := f.queue(t, "pending"); len(lines) != 1 || lines[0].Suggested != nil {
		t.Error("statement revealed unseen balance")
	}
	f.call(t, f.checker, "countFeeHandover", h.ID, h.Version, a.FeeHandoverCount{CountedAmount: 50000}, nil, nil)
	if lines := f.queue(t, "pending"); len(lines) != 1 || lines[0].Suggested == nil || lines[0].Suggested.ID != id {
		t.Error("missing suggestion after count")
	}
}
