//go:build integration

package postgres_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	pgfees "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/adapters/postgres"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

func (f *feeFixture) reconciliations(t *testing.T, history bool) []a.GatewayReconciliation {
	t.Helper()
	c := f.checker
	c.Operation, c.Permission, c.Read, c.Input = "listGatewayReconciliations", "finance.gateway_reconciliation.read", true, a.GatewayReconciliationQuery{GatewayHistoryQuery: a.GatewayHistoryQuery{Limit: 50}, History: history}
	raw, err := f.repo.ExecuteFee(f.ctx, c)
	var page a.GatewayReconciliationPage
	if err != nil || json.Unmarshal(raw, &page) != nil {
		t.Fatal("reconciliation history", err)
	}
	return page.Items
}

func TestNightlyGatewayEvidence(t *testing.T) {
	f, n, id := excessFixture(t)
	q := f.approveExcess(t, id)
	r := providerEvidence(n)
	result := a.RefundResult{Request: q.ID, Payment: n.Payment, Refund: value.NewID(), Status: "completed", Amount: q.Amount}
	r.Refunds = []a.RefundResult{result}
	b := &r.Batches[0]
	b.Refunds = []domain.WithheldRefund{{Refund: result.Refund, Amount: q.Amount}}
	b.Net -= q.Amount
	job, err := db.OpenPool(t.Context(), f.reconcileURL, "finance", 2)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(job.Close)
	clock := value.FixedClock{T: r.Day.AddDays(1).MidnightUTC().Add(time.Hour)}
	run := func(ctx context.Context) {
		t.Helper()
		var logs bytes.Buffer
		if err := pgfees.ReconcileFeesNightly(ctx, job, clock, slog.New(slog.NewTextHandler(&logs, nil))); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(logs.String(), "reconciliation failed") {
			t.Fatal(logs.String())
		}
	}
	for _, stmt := range []string{"SELECT merchant FROM collection_instruction", "SELECT snapshot FROM fee_receipt", "SELECT fingerprint FROM gateway_notice", "SELECT maker_subject FROM collection_refund", "INSERT INTO gateway_refund DEFAULT VALUES", "INSERT INTO gateway_reconciliation(verified_binding) VALUES(NULL)", "UPDATE gateway_reconciliation SET through_on=current_date", "DELETE FROM gateway_reconciliation"} {
		var denied *pgconn.PgError
		if _, e := job.Exec(t.Context(), stmt); !errors.As(e, &denied) || denied.Code != "42501" {
			t.Fatalf("job privilege %q: %v", stmt, e)
		}
	}
	run(t.Context())
	run(t.Context())
	reviews := f.reconciliations(t, false)
	if len(reviews) != 1 || reviews[0].Status != "incomplete" || reviews[0].Captured != n.Amount || reviews[0].Applied != n.Amount-q.Amount || reviews[0].IssueCount != 2 {
		t.Fatal("missing report must keep its one review notice", reviews)
	}
	old := reviews[0].ID
	f.retryReport(t, r, "report")
	f.retryReport(t, r, "report")
	c := f.maker
	c.Key, c.Report = "report", &r
	f.call(t, c, "retryGatewayReconciliation", value.ID{}, 0, a.GatewayReportRequest{Day: r.Day.AddDays(-1).String()}, nil, a.FeeError("idempotency-conflict"))
	waiting := f.reconciliations(t, false)
	if len(waiting) != 1 || waiting[0].Status != "review" || len(waiting[0].Issues) != 1 || waiting[0].Issues[0].Kind != "bank" || waiting[0].Issues[0].Reference != b.ID || waiting[0].Issues[0].Observed != nil {
		t.Fatal("missing bank evidence", waiting)
	}
	f.call(t, f.maker, "importFeeStatement", value.ID{}, 0, statementInput(n.Merchant.Bank, "trial1829", b.Net), nil, nil)
	run(t.Context())
	final := f.reconciliations(t, false)
	if len(final) != 1 || final[0].Status != "matched" || final[0].IssueCount != 0 || final[0].Bank != b.Net || final[0].Withheld != q.Amount || final[0].Cost != 4000 || final[0].Gross != n.Amount {
		t.Fatal("not reconciled after statement", final)
	}
	history := f.reconciliations(t, true)
	if len(history) != 4 {
		t.Fatal("replay appended another snapshot", len(history))
	}
	var preserved bool
	for _, item := range history {
		if item.ID == old && item.Status == "incomplete" {
			preserved = true
		}
	}
	if !preserved {
		t.Fatal("first proof was lost")
	}
	var posted int
	if err = f.owner.QueryRow(f.ctx, "SELECT count(*) FROM finance.gateway_settlement").Scan(&posted); err != nil || posted != 1 {
		t.Fatal("settlement repeated", posted, err)
	}
}

func gatewayExport(t *testing.T, ctx context.Context, f *feeFixture, yield func([]any) error) error {
	t.Helper()
	for _, dataset := range pgfees.FeePaymentDatasets() {
		if dataset.Name == "pemeriksaan-pembayaran-daring" {
			return db.InTenantTx(ctx, f.app, "export gateway checks", func(tx db.TenantTx) error {
				return dataset.Read(ctx, tx, func([]string) error { return nil }, yield)
			})
		}
	}
	t.Fatal("missing gateway reconciliation dataset")
	return nil
}

func TestGatewayExportMatchesReport(t *testing.T) {
	t.Parallel()
	f, n, _ := excessFixture(t)
	r := providerEvidence(n)
	f.retryReport(t, r, "missing-bank")
	f.call(t, f.maker, "importFeeStatement", value.ID{}, 0, statementInput(n.Merchant.Bank, "trial1829", r.Batches[0].Net), nil, nil)
	f.retryReport(t, r, "matched")
	history := f.reconciliations(t, true)
	if len(history) != 2 || history[0].Status != "matched" || history[1].Status != "review" {
		t.Fatal("expected matched and earlier review", history)
	}
	before := f.gatewayBooks(t).Journals
	var rows []a.GatewayReconciliation
	err := gatewayExport(t, f.ctx, f, func(row []any) error {
		var check a.GatewayReconciliation
		if err := json.Unmarshal([]byte(row[3].(string)), &check); err != nil {
			return err
		}
		if row[0] != check.ID.String() || row[1] != check.ThroughOn {
			t.Error("export identifies the wrong check or school day")
		}
		rows = append(rows, check)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	// The school copy orders by ascending ID, the review list by descending ID.
	slices.Reverse(rows)
	if !reflect.DeepEqual(rows, history) {
		t.Fatal("export differs from the scoped reconciliation history", rows, history)
	}
	if after := f.gatewayBooks(t).Journals; after != before {
		t.Fatalf("export changed journal count from %d to %d", before, after)
	}
}

func TestGatewayEvidenceAfterClose(t *testing.T) {
	t.Parallel()
	f, n, _ := onlineFixture(t)
	n.Amount = n.Quoted
	r := providerEvidence(n)
	// Thursday closes before the callback arrives. This school reopens on Monday.
	clock := value.FixedClock{T: n.PaidAt.Add(6 * time.Hour)}
	book := ledger.NewBook(f.app, clock)
	if err := db.InTenantTx(f.ctx, f.app, "close receipt day", func(tx db.TenantTx) error {
		return book.LockThrough(f.ctx, tx, r.Day)
	}); err != nil {
		t.Fatal(err)
	}
	f.repo.SavingsRepository = pgfees.NewSavingsRepository(f.app, clock)
	f.repo.Audit = feeAudit{}
	f.repo.Week = func(context.Context, value.Date) ([]int32, error) { return []int32{1, 2, 3, 4}, nil }
	lockedFigures := func() string {
		t.Helper()
		var figures string
		if err := f.owner.QueryRow(f.ctx, `SELECT jsonb_object_agg(account_id, total)::text FROM
 (SELECT account_id, sum(amount) AS total FROM finance.ledger_posting WHERE posted_on=$1 GROUP BY account_id) balances`, r.Day).Scan(&figures); err != nil {
			t.Fatal(err)
		}
		return figures
	}
	before := lockedFigures()
	initial := f.gatewayBooks(t)
	f.call(t, f.maker, "importFeeStatement", value.ID{}, 0, statementInput(n.Merchant.Bank, "trial1829", r.Batches[0].Net), nil, nil)
	for _, key := range []string{"report", "refresh"} {
		if err := f.repo.Capture(t.Context(), n, true); err != nil {
			t.Fatal(err)
		}
		f.retryReport(t, r, key)
		checks := f.reconciliations(t, false)
		if len(checks) != 1 || checks[0].Status != "matched" || checks[0].Captured != n.Amount || checks[0].Applied != n.Amount {
			t.Fatal(key, checks)
		}
		if got := lockedFigures(); got != before {
			t.Fatalf("%s changed locked figures from %s to %s", key, before, got)
		}
		// Capture, invoice payment and settlement each post exactly once.
		var monday int
		if err := f.owner.QueryRow(f.ctx, "SELECT count(*) FROM finance.ledger_journal WHERE posted_on=$1", r.Day.AddDays(4)).Scan(&monday); err != nil {
			t.Fatal(err)
		}
		if got := f.gatewayBooks(t); monday != 3 || got.Journals != initial.Journals+3 || got.Captures != 1 || got.Receipts != 1 || got.Settlements != 1 {
			t.Fatalf("%s left %d Monday journals and %+v", key, monday, got)
		}
	}
	var page a.GatewayPage
	c := f.checker
	c.Read = true
	f.call(t, c, "listGatewayPayments", value.ID{}, 0, a.GatewayQuery{Limit: 50}, &page, nil)
	if len(page.Items) != 1 || !page.Items[0].ReceivedAt.Equal(n.PaidAt) {
		t.Fatalf("want original received instant %v, got %+v", n.PaidAt, page.Items)
	}
}

func TestGatewayAmountMismatch(t *testing.T) {
	f, n, _ := excessFixture(t)
	r := providerEvidence(n)
	b := r.Batches[0]
	f.call(t, f.maker, "importFeeStatement", value.ID{}, 0, statementInput(n.Merchant.Bank, "trial1829", b.Net+1), nil, nil)
	f.retryReport(t, r, "report")
	checks := f.reconciliations(t, false)
	if len(checks) != 1 || checks[0].Status != "review" {
		t.Fatal("amount mismatch", checks)
	}
	for _, issue := range checks[0].Issues {
		if issue.Kind == "bank" && issue.Reference == b.ID && issue.Wanted != nil && *issue.Wanted == b.Net && issue.Observed != nil && *issue.Observed == b.Net+1 {
			return
		}
	}
	t.Fatal("did not identify conflicting credit", checks[0].Issues)
}
