//go:build e2e

package live

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/tests/testpg"
)

// Opening accounts is fixture preparation. The treasurer uses the same API as
// the office, so each ledger and membership check is in force at collection.
func openSavings(t *testing.T, d *testpg.Database, s packed, treasurer value.ID) {
	t.Helper()
	rows, err := d.Owner.Query(t.Context(), "SELECT id FROM people.student WHERE unit_id=$1 ORDER BY id", s.unit)
	if err != nil {
		t.Fatal(err)
	}
	pupils, err := pgx.CollectRows(rows, pgx.RowTo[value.ID])
	if err != nil {
		t.Fatal(err)
	}
	if len(pupils) != 1000 {
		t.Fatalf("got %d pupils", len(pupils))
	}
	for _, id := range pupils {
		s.create(treasurer, s.unit, "/finance/savings/accounts", fmt.Sprintf(`{"studentId":%q}`, id))
	}
}

func collections(t *testing.T, s packed, out school, classes [40]value.ID) [40]map[string]any {
	t.Helper()
	var lists, deposits, replays, prints, balances, submits [40]time.Duration
	var slips [40]map[string]any
	start := time.Now()
	t.Run("desks", func(t *testing.T) {
		for i, class := range classes {
			t.Run(fmt.Sprint(i), func(t *testing.T) {
				t.Parallel()
				desk := s.seeder
				desk.t = t
				teacher := out.accounts[fmt.Sprint(i)]
				before := time.Now()
				list := desk.get(teacher, s.unit, "/finance/savings/accounts?classGroupId="+class.String())["items"].([]any)
				lists[i] = time.Since(before)
				if len(list) != 25 {
					t.Fatalf("got %d savings accounts", len(list))
				}
				lines := make([]string, 0, len(list))
				for _, row := range list {
					lines = append(lines, fmt.Sprintf(`{"accountId":%q,"amount":5000}`, row.(map[string]any)["id"]))
				}
				body := fmt.Sprintf(`{"classGroupId":%q,"lines":[%s]}`, class, strings.Join(lines, ","))
				record := func(key string) map[string]any {
					t.Helper()
					return desk.post(teacher, s.unit, "/finance/savings/deposits/collective", body, "Idempotency-Key", key)
				}
				key := value.NewID().String()
				before = time.Now()
				first := record(key)
				deposits[i] = time.Since(before)
				before = time.Now()
				replay := record(key)
				replays[i] = time.Since(before)
				if first["id"] == nil || replay["id"] != first["id"] || fmt.Sprint(first["total"]) != "125000" {
					t.Fatal("class deposit or replay did not match")
				}
				before = time.Now()
				pdf := desk.response("GET", teacher, s.unit, fmt.Sprintf("/finance/savings/deposits/%s/receipts", first["id"]), "", "Accept", "application/pdf")
				prints[i] = time.Since(before)
				if !bytes.HasPrefix(pdf.Body.Bytes(), []byte("%PDF-")) {
					t.Fatal("missing PDF receipts")
				}
				before = time.Now()
				cash := desk.get(teacher, s.unit, "/finance/savings/custody-accounts?kind=staff")["items"].([]any)
				balances[i] = time.Since(before)
				if len(cash) != 1 {
					t.Fatalf("got %d staff custody accounts", len(cash))
				}
				before = time.Now()
				slips[i] = desk.post(teacher, s.unit, "/finance/savings/handovers", fmt.Sprintf(`{"custodyAccountId":%q}`, cash[0].(map[string]any)["id"]))
				submits[i] = time.Since(before)
			})
		}
	})
	if t.Failed() {
		return slips
	}
	t.Logf("class collection wall time %s", time.Since(start))
	latencies(t, "accounts", lists[:], ordinaryRead)
	latencies(t, "deposit", deposits[:], moneyWrite)
	latencies(t, "deposit replay", replays[:], moneyWrite)
	latencies(t, "print PDF", prints[:], noBudget)
	latencies(t, "custody", balances[:], ordinaryRead)
	latencies(t, "handover", submits[:], moneyWrite)
	return slips
}

// closeCollections counts what the classes handed over and closes the day.
func closeCollections(t *testing.T, d *testpg.Database, s packed, out school, day value.Date, slips [40]map[string]any, fees int) {
	t.Helper()
	treasurer := out.accounts["treasurer"]
	var counts [40]time.Duration
	start := time.Now()
	for i, h := range slips {
		before := time.Now()
		s.post(treasurer, s.unit, fmt.Sprintf("/finance/savings/handovers/%s/count", h["id"]), `{"countedAmount":125000}`, "If-Match", fmt.Sprintf(`"%v"`, h["version"]))
		counts[i] = time.Since(before)
	}
	t.Logf("treasurer wall time %s", time.Since(start))
	latencies(t, "count", counts[:], moneyWrite)
	start = time.Now()
	closeDay := s.post(treasurer, s.unit, "/finance/savings/day-closes", fmt.Sprintf(`{"businessDate":%q,"denominations":[{"value":5000,"form":"note","quantity":1000}],"streams":[{"stream":"fees","countedAmount":%d}]}`, day, fees))
	// The treasurer records the blind count before seeing a difference.
	locked := s.post(treasurer, s.unit, fmt.Sprintf("/finance/savings/day-closes/%s/lock", closeDay["id"]), `{"note":"Setoran dari 40 kelas sudah dihitung."}`, "If-Match", fmt.Sprintf(`"%v"`, closeDay["version"]))
	t.Logf("create and lock close wall time %s", time.Since(start))
	if locked["lockedAt"] == nil || fmt.Sprint(locked["differenceAmount"]) != "0" {
		t.Fatal("expected a locked day with no cash difference")
	}
	var credited, held, safe int
	if err := d.Owner.QueryRow(t.Context(), `SELECT
 count(*) FILTER (WHERE kind='student_savings' AND balance=5000),
 count(*) FILTER (WHERE kind='custody_cash' AND holder_kind='staff' AND balance=0),
 count(*) FILTER (WHERE kind='custody_cash' AND holder_kind='safe' AND balance=5000000)
 FROM finance.ledger_account WHERE unit_id=$1`, s.unit).Scan(&credited, &held, &safe); err != nil {
		t.Fatal(err)
	}
	if credited != 1000 || held != 40 || safe != 1 {
		t.Fatalf("expected balances on 1000 pupils, 40 desks and one safe, got %d, %d and %d", credited, held, safe)
	}
}
