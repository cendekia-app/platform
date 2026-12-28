//go:build integration

package postgres_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

// gatewayBooks counts everything that online money may leave behind.
type gatewayBooks struct{ Lines, Notices, Captures, Refunds, Settlements, Checks, Journals, Receipts, Commands int }

func (f *feeFixture) gatewayBooks(t *testing.T) (out gatewayBooks) {
	t.Helper()
	if e := f.owner.QueryRow(t.Context(), `SELECT (SELECT count(*) FROM finance.fee_statement_line),(SELECT count(*) FROM finance.gateway_notice),(SELECT count(*) FROM finance.gateway_capture),
 (SELECT count(*) FROM finance.collection_refund),(SELECT count(*) FROM finance.gateway_settlement),(SELECT count(*) FROM finance.gateway_reconciliation),
 (SELECT count(*) FROM finance.ledger_journal),(SELECT count(*) FROM finance.fee_receipt),(SELECT count(*) FROM finance.fee_command)`).
		Scan(&out.Lines, &out.Notices, &out.Captures, &out.Refunds, &out.Settlements, &out.Checks, &out.Journals, &out.Receipts, &out.Commands); e != nil {
		t.Fatal(e)
	}
	return out
}

// Online money is recorded with its audit entry or not at all, and the same request works once the log is back (0020 AC-018).
func TestGatewayWritesLeaveNothingWhenTheAuditFails(t *testing.T) {
	t.Parallel()
	f, n, _ := onlineFixture(t)
	attempt := func(what string, act func(want error)) {
		t.Helper()
		before := f.gatewayBooks(t)
		f.repo.Audit = closedTrail()
		act(feeAuditDown)
		f.repo.Audit = feeAudit{}
		if after := f.gatewayBooks(t); after != before {
			t.Errorf("a failed %s left %+v, want %+v", what, after, before)
		}
		act(nil)
	}
	attempt("capture", func(want error) {
		if e := f.repo.Capture(t.Context(), n, true); (e == nil) != (want == nil) {
			t.Fatalf("capture: %v", e)
		}
	})
	var capture value.ID
	if e := f.owner.QueryRow(t.Context(), "SELECT id FROM finance.gateway_capture WHERE payment_id=$1", n.Payment).Scan(&capture); e != nil {
		t.Fatal(e)
	}
	r := providerEvidence(n)
	command := func(c a.FeeCommand, op string, id value.ID, version int32, in, out any) func(error) {
		c.Key = op
		return func(want error) { f.call(t, c, op, id, version, in, out, want) }
	}
	attempt("statement", command(f.maker, "importFeeStatement", value.ID{}, 0, statementInput(n.Merchant.Bank, "trial1829", r.Batches[0].Net), nil))
	var q a.CollectionRefund
	attempt("refund request", command(f.maker, "createCollectionRefund", value.ID{}, 0, a.CollectionRefundCreate{CaptureID: capture, Reason: "excess", Amount: 5_000}, &q))
	attempt("refund decision", command(f.checker, "decideCollectionRefund", q.ID, q.Version, a.FeeDecision{Decision: "approve", DecisionReason: "evidence_confirmed"}, nil))
	retry := f.maker
	retry.Report = &r
	attempt("report", command(retry, "retryGatewayReconciliation", value.ID{}, 0, a.GatewayReportRequest{Day: r.Day.String()}, nil))
	if got := f.gatewayBooks(t); got.Captures != 1 || got.Settlements != 1 || got.Refunds != 1 || got.Lines != 1 {
		t.Errorf("the second attempts left %+v", got)
	}
}

// Staff read no online money without a log entry, and never the whole reference of a transfer (0020 AC-018).
func TestGatewayReadsNeedTheLog(t *testing.T) {
	t.Parallel()
	f, n, id := excessFixture(t)
	r := providerEvidence(n)
	f.call(t, f.maker, "importFeeStatement", value.ID{}, 0, statementInput(n.Merchant.Bank, "trial1829", r.Batches[0].Net), nil, nil)
	f.approveExcess(t, id)
	f.retryReport(t, r, "report")
	page := a.GatewayHistoryQuery{Limit: 10}
	for op, in := range map[string]any{
		"listFeeStatementLines":      a.FeeStatementQuery{Limit: 10, Status: "all"},
		"listCollectionRefunds":      a.CollectionRefundQuery{GatewayHistoryQuery: page},
		"listGatewaySettlements":     page,
		"listGatewayReconciliations": a.GatewayReconciliationQuery{GatewayHistoryQuery: page, History: true},
	} {
		c := f.checker
		c.Operation, c.Permission, c.Read, c.Input = op, "finance.gateway_settlement.read", true, in
		f.repo.Audit = feeAudit{}
		raw, e := f.repo.ExecuteFee(f.ctx, c)
		if e != nil || bytes.Contains(raw, []byte(`"items":[]`)) {
			t.Errorf("%s has nothing to protect: %v", op, e)
		}
		if op == "listFeeStatementLines" && bytes.Contains(bytes.ToLower(raw), []byte("trial1829")) {
			t.Error("the queue shows the whole reference of a transfer")
		}
		f.repo.Audit = unreadTrail{}
		if raw, e = f.repo.ExecuteFee(f.ctx, c); !errors.Is(e, feeAuditDown) || raw != nil {
			t.Errorf("%s answers %d bytes and %v without a log", op, len(raw), e)
		}
	}
}

// A guardian pays online after the desk cleared the same bill, and the provider confirms twice (0019 AC-012 and AC-013).
func TestOnlineMoneyForABillClearedAtTheDesk(t *testing.T) {
	t.Parallel()
	f, n, bill := onlineFixture(t)
	f.call(t, f.maker, "recordFeePayment", value.ID{}, 0, cashPayment(bill, 150_003), nil, nil)
	second := n
	second.Event = value.NewID()
	other := second
	other.Event, other.Amount = value.NewID(), n.Amount+1
	for _, credit := range []a.ProviderCredit{n, n, second, other} {
		if e := f.repo.Capture(t.Context(), credit, true); e != nil {
			t.Fatal(e)
		}
	}
	if got := f.gatewayBooks(t); got.Captures != 1 || got.Receipts != 1 {
		t.Errorf("one desk payment and one late credit left %+v", got)
	}
	var kept int64
	if e := f.owner.QueryRow(t.Context(), "SELECT balance FROM finance.ledger_account WHERE kind='fee_gateway_suspense'").Scan(&kept); e != nil || kept != int64(n.Amount) {
		t.Errorf("%d of %d waits to be returned: %v", kept, n.Amount, e)
	}
	if i := f.invoice(t, bill); i.Balance != 0 || i.CreditAmount != 0 {
		t.Errorf("the bill has %d open and %d credited", i.Balance, i.CreditAmount)
	}
}
