//go:build integration

package postgres_test

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

// The latest review is the staff notice (0020 FR-012c). Only the batch ID
// and the missing amount identify the discrepancy, never the bank reference.
func TestGatewayReviewNotice(t *testing.T) {
	t.Parallel()
	f, n, _ := excessFixture(t)
	report := providerEvidence(n)
	for _, key := range []string{"report", "refresh"} {
		f.retryReport(t, report, key)
	}
	history := f.reconciliations(t, true)
	if len(history) != 2 || history[0].ID == history[1].ID {
		t.Fatal("expected two distinct checks")
	}
	c := f.checker
	c.Operation, c.Permission, c.Read = "listGatewayReconciliations", "finance.gateway_reconciliation.read", true
	c.Input = a.GatewayReconciliationQuery{GatewayHistoryQuery: a.GatewayHistoryQuery{Limit: 1}}
	raw, err := f.repo.ExecuteFee(f.ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	// Check the wire fields too. Decoding into the response type alone ignores extra fields.
	var page struct {
		Items []struct {
			ID         value.ID     `json:"id"`
			ThroughOn  string       `json:"throughOn"`
			CheckedAt  string       `json:"checkedAt"`
			Source     string       `json:"source"`
			Status     string       `json:"status"`
			Captured   value.Rupiah `json:"captured"`
			Applied    value.Rupiah `json:"applied"`
			Refunded   value.Rupiah `json:"refunded"`
			Gross      value.Rupiah `json:"gross"`
			Cost       value.Rupiah `json:"cost"`
			Withheld   value.Rupiah `json:"withheld"`
			Bank       value.Rupiah `json:"bank"`
			IssueCount int          `json:"issueCount"`
			Issues     []struct {
				Kind      string       `json:"kind"`
				Reference value.ID     `json:"reference"`
				Wanted    value.Rupiah `json:"wanted"`
			} `json:"issues"`
		} `json:"items"`
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&page); err != nil || len(page.Items) != 1 {
		t.Fatal("expected one staff notice with no extra fields or next page", err)
	}
	item := page.Items[0]
	if item.ID != history[0].ID || item.ThroughOn != report.Day.String() || item.Status != "review" || item.Source != "retry" || item.IssueCount != 1 || len(item.Issues) != 1 {
		t.Fatal("wrong review")
	}
	issue := item.Issues[0]
	if issue.Kind != "bank" || issue.Reference != report.Batches[0].ID || issue.Wanted != report.Batches[0].Net {
		t.Fatal("wrong batch discrepancy")
	}
}
