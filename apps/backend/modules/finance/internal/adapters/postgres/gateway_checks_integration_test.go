//go:build integration

package postgres_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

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
