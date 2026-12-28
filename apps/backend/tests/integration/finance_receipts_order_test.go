//go:build integration

package integration

import (
	"fmt"
	"testing"
)

// The desk shows the last deposits first, and paging neither repeats nor skips a receipt (spec 0001, listReceipts).
func TestReceiptsNewestFirst(t *testing.T) {
	t.Parallel()
	w := newSavingsWorld(t)
	for _, amount := range []int{1000, 2000, 3000} {
		w.must(w.call(w.subjects["homeroom_a"], "POST", "/finance/savings/deposits/collective",
			fmt.Sprintf(`{"classGroupId":"%s","lines":[{"accountId":"%s","amount":%d}]}`, w.classes["homeroom_a"], w.accounts["a1"], amount)), 201)
	}
	var got []any
	path := "/finance/savings/receipts?limit=1"
	for next := path; next != "" && len(got) < 5; {
		page := w.must(w.call(w.subjects["homeroom_a"], "GET", next, ""), 200)
		for _, item := range page["items"].([]any) {
			got = append(got, item.(map[string]any)["amount"])
		}
		next = ""
		if cursor, ok := page["nextCursor"].(string); ok {
			next = path + "&cursor=" + cursor
		}
	}
	if fmt.Sprint(got) != "[3000 2000 1000]" {
		t.Errorf("receipts in order %v, want newest first without repeats", got)
	}
}
