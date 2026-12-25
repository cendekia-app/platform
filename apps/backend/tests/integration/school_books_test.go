//go:build integration

package integration

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// booksWorld is a school whose treasurer keeps books since January 2027. Today is 12 February.
type booksWorld struct {
	reportWorld
	treasurer      string
	accounts       map[string]string
	general, grant string
}

func newBooksWorld(t *testing.T, also ...string) *booksWorld {
	t.Helper()
	w := &booksWorld{reportWorld: newReportWorld(t, append(also, "accounting")...), accounts: map[string]string{}}
	w.treasurer = w.subjects["treasurer"]
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('accounting.books',$1,true)`, w.unit)
	return w
}

const booksForm = `{"firstMonth":7,"since":"2027-01-01"}`

func (w *booksWorld) open() {
	w.t.Helper()
	books := w.must(w.call(w.post(w.treasurer, "/accounting/books", "open", booksForm)), 201)
	for _, a := range rows(books, "accounts") {
		w.accounts[a["code"].(string)] = a["id"].(string)
	}
	for _, f := range rows(books, "funds") {
		if f["general"] == true {
			w.general = f["id"].(string)
		} else {
			w.grant = f["id"].(string)
		}
	}
}

// entry moves an amount from one account to another inside a fund.
func (w *booksWorld) entry(day, to, from, fund string, amount int) string {
	return fmt.Sprintf(`{"day":"%s","memo":"Rahasia nota","proof":"N-1","opening":false,"lines":[{"accountId":"%s","fundId":"%s","amount":%d},{"accountId":"%s","fundId":"%s","amount":%d}]}`,
		day, w.accounts[to], fund, amount, w.accounts[from], fund, -amount)
}

func (w *booksWorld) record(key, body string) map[string]any {
	w.t.Helper()
	return w.must(w.call(w.post(w.treasurer, "/accounting/entries", key, body)), 201)
}

// bill posts a fee bill and its payment by transfer in finance.
func (w *booksWorld) bill(day string, amount value.Rupiah) {
	w.t.Helper()
	pool, err := db.OpenPool(w.t.Context(), w.db.AppURL, "finance", 2)
	if err != nil {
		w.t.Fatal(err)
	}
	defer pool.Close()
	book := ledger.NewBook(pool, value.FixedClock{T: time.Date(2027, 2, 12, 3, 0, 0, 0, time.UTC)})
	ctx := tenancy.With(w.t.Context(), tenancy.Scope{Subject: "test", Unit: w.unit, Write: true})
	if err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(ctx, tx); err != nil {
			return err
		}
		var ids []ledger.AccountID
		for _, s := range []ledger.AccountSpec{
			{Kind: ledger.KindFeeReceivable, Holder: ledger.HolderStudent, HolderID: w.students["a1"]},
			{Kind: ledger.KindFeeIncome, Holder: ledger.HolderUnit},
			{Kind: ledger.KindFeeBank, Holder: ledger.HolderBankAccount, HolderID: w.unit},
		} {
			id, err := book.EnsureAccount(ctx, tx, s)
			if err != nil {
				return err
			}
			ids = append(ids, id)
		}
		for _, j := range []ledger.Journal{
			{Source: ledger.SourceFeeInvoice, Postings: []ledger.Posting{{Account: ids[0], Amount: amount}, {Account: ids[1], Amount: -amount}}},
			{Source: ledger.SourceFeePayment, Postings: []ledger.Posting{{Account: ids[2], Amount: amount / 2}, {Account: ids[0], Amount: -amount / 2}}},
		} {
			j.SourceRef, j.On = value.NewID(), mustDay(w.t, day)
			if _, err := book.Post(ctx, tx, j); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		w.t.Fatal(err)
	}
}

func number(in map[string]any, path ...string) float64 {
	for _, p := range path[:len(path)-1] {
		in, _ = in[p].(map[string]any)
	}
	n, _ := in[path[len(path)-1]].(float64)
	return n
}

// lineOf finds the row of a list by the value of a field.
func lineOf(list []map[string]any, field, want string) map[string]any {
	for _, r := range list {
		if r[field] == want {
			return r
		}
	}
	return map[string]any{}
}

// AC-001 and AC-002: the books open once, entries balance, and nobody posts where finance does.
func TestBooksOpenAndRecord(t *testing.T) {
	t.Parallel()
	w := newBooksWorld(t)
	if empty := w.must(w.call(w.treasurer, "GET", "/accounting/books", ""), 200); empty["calendar"] != nil || len(rows(empty, "accounts")) != 0 {
		t.Errorf("before the books open: %v", empty)
	}
	w.refused(w.call(w.treasurer, "GET", "/accounting/entries?from=2027-01-01&to=2027-01-31", ""), 409, "books-missing")
	w.refused(w.call(w.post(w.head, "/accounting/books", "open", booksForm)), 403, "forbidden")
	w.open()
	w.open() // the same key again
	w.refused(w.call(w.post(w.treasurer, "/accounting/books", "again", booksForm)), 409, "books-open")
	w.refused(w.call(w.maths, "GET", "/accounting/books", ""), 403, "forbidden")

	opening := fmt.Sprintf(`{"day":"2027-02-01","memo":"Saldo awal","proof":"","opening":true,"lines":[{"accountId":"%s","fundId":"%s","amount":900000},{"accountId":"%s","fundId":"%s","amount":400000}]}`,
		w.accounts["1130"], w.general, w.accounts["1140"], w.grant)
	first := w.record("opening", opening)
	if first["day"] != "2026-12-31" || len(rows(first, "lines")) != 4 || first["number"] != "JU/2026/0001" {
		t.Errorf("opening = %v", first)
	}
	if again := w.record("opening", opening); again["id"] != first["id"] {
		t.Error("a retry recorded the opening twice")
	}
	w.refused(w.call(w.post(w.treasurer, "/accounting/entries", "opening-2", opening)), 409, "opening-exists")

	buy := w.entry("2027-02-10", "5350", "1140", w.grant, 150_000)
	w.refused(w.call(w.post(w.head, "/accounting/entries", "x", buy)), 403, "forbidden")
	w.refused(w.call(w.post(w.treasurer, "/accounting/entries", "x", strings.Replace(buy, "-150000", "-149999", 1))), 422, "entry-unbalanced")
	w.refused(w.call(w.post(w.treasurer, "/accounting/entries", "x", w.entry("2027-02-10", "2310", "1130", w.general, 5))), 422, "validation-failed")
	w.refused(w.call(w.post(w.treasurer, "/accounting/entries", "x", w.entry("2027-02-13", "5350", "1130", w.general, 5))), 422, "validation-failed")
	entry := w.record("buy", buy)
	w.refused(w.call(w.post(w.treasurer, "/accounting/entries", "buy", w.entry("2027-02-10", "5350", "1140", w.grant, 1))), 422, "idempotency-key-reused")

	// The database holds the same rules, and an entry never changes.
	line := `INSERT INTO accounting.entry_line(unit_id,entry_id,position,account_id,fund_id,amount) VALUES($1,$2,9,$3,$4,1)`
	for name, run := range map[string]func() error{
		"a later line": func() error {
			_, err := w.db.Owner.Exec(t.Context(), line, w.unit, entry["id"], w.accounts["1130"], w.general)
			return err
		},
		"a changed entry": func() error {
			_, err := w.db.Owner.Exec(t.Context(), `UPDATE accounting.entry SET memo='Lain' WHERE unit_id=$1`, w.unit)
			return err
		},
		"a removed line": func() error {
			_, err := w.db.Owner.Exec(t.Context(), `DELETE FROM accounting.entry_line WHERE unit_id=$1`, w.unit)
			return err
		},
		"an entry without lines": func() error { return w.rawEntry("1130", 0) },
		"savings that pay":       func() error { return w.rawEntry("2310", 5) },
	} {
		if run() == nil {
			t.Errorf("the database let through %s", name)
		}
	}

	w.keepsBooksQuiet("Rahasia nota", "150000")
}

// rawEntry writes past the service, with an amount on the account and its opposite on another.
func (w *booksWorld) rawEntry(code string, amount int) error {
	return pgx.BeginFunc(w.t.Context(), w.db.Owner, func(tx pgx.Tx) error { //nolint:wrapcheck // the test reads the refusal
		id := value.NewID()
		if _, err := tx.Exec(w.t.Context(), `INSERT INTO accounting.entry(id,unit_id,number,day,memo,recorded_by,submission_key) VALUES($1,$2,$3,'2027-02-01','x',$2,$3)`, id, w.unit, id.String()); err != nil || amount == 0 {
			return err
		}
		_, err := tx.Exec(w.t.Context(), `INSERT INTO accounting.entry_line(unit_id,entry_id,position,account_id,fund_id,amount) VALUES($1,$2,0,$3,$5,$6),($1,$2,1,$4,$5,-$6::bigint)`,
			w.unit, id, w.accounts[code], w.accounts["1130"], w.general, amount)
		return err
	})
}

// keepsBooksQuiet checks AC-008 and that another unit reads nothing.
func (w *booksWorld) keepsBooksQuiet(texts ...string) {
	w.t.Helper()
	var trail string
	if err := w.db.Owner.QueryRow(w.t.Context(), `SELECT coalesce(string_agg(e::text,' '),'') FROM audit.entry e WHERE unit_id=$1 AND action LIKE 'accounting.%'`, w.unit).Scan(&trail); err != nil {
		w.t.Fatal(err)
	}
	if !strings.Contains(trail, "accounting.entry.create") {
		w.t.Error("the entry was not audited")
	}
	for _, text := range texts {
		if strings.Contains(trail, text) || strings.Contains(w.logs.String(), text) {
			w.t.Errorf("%q reached the audit trail or the log", text)
		}
	}
	other := value.NewID()
	w.exec(`INSERT INTO org.unit SELECT (jsonb_populate_record(u, jsonb_build_object('id',$2::uuid,'npsn',NULL,'nsm',NULL))).* FROM org.unit u WHERE id=$1`, w.unit, other)
	pool := w.app()
	ctx := tenancy.With(w.t.Context(), tenancy.Scope{Subject: "test", Unit: other})
	if err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(ctx, tx); err != nil {
			return err
		}
		for _, table := range []string{"book", "account", "fund", "entry", "entry_line", "budget", "budget_line"} {
			n := 1
			if err := tx.QueryRow(ctx, `SELECT count(*) FROM accounting.`+table).Scan(&n); err != nil || n != 0 {
				w.t.Errorf("another unit reads %d rows of %s: %v", n, table, err)
			}
		}
		return nil
	}); err != nil {
		w.t.Error(err)
	}
}

// AC-003 to AC-005: a cancelled entry nets to zero, finance shows without typing, and a month closes behind finance.
func TestBooksCancelAndClose(t *testing.T) {
	t.Parallel()
	w := newBooksWorld(t)
	w.open()
	w.bill("2027-01-20", 600_000)
	bought := w.record("buy", w.entry("2027-01-21", "5310", "1120", w.general, 100_000))
	path := "/accounting/entries/" + bought["id"].(string) + "/reverse"
	wrong := w.record("wrong", w.entry("2027-01-22", "5310", "1120", w.general, 7_000))
	undo := "/accounting/entries/" + wrong["id"].(string) + "/reverse"
	mirror := w.must(w.call(w.post(w.treasurer, undo, "undo", `{"reason":"Dicatat dua kali"}`)), 201)
	if mirror["day"] != "2027-01-22" || mirror["reverses"] != wrong["id"] || number(rows(mirror, "lines")[0], "amount") != -7_000 {
		t.Errorf("mirror = %v", mirror)
	}
	if again := w.must(w.call(w.post(w.treasurer, undo, "undo", `{"reason":"Dicatat dua kali"}`)), 201); again["id"] != mirror["id"] {
		t.Error("a retry cancelled twice")
	}
	w.refused(w.call(w.post(w.treasurer, undo, "other", `{"reason":"Lagi"}`)), 409, "entry-reversed")

	january := "from=2027-01-01&to=2027-01-31"
	if list := rows(w.must(w.call(w.head, "GET", "/accounting/entries?"+january, ""), 200), "items"); len(list) != 3 || list[1]["reversedBy"] != mirror["id"] {
		t.Errorf("entries = %v", list)
	}
	posted := rows(w.must(w.call(w.treasurer, "GET", "/accounting/finance-entries?"+january, ""), 200), "items")
	if len(posted) != 2 || posted[0]["source"] != "finance.fee_invoice" || posted[1]["source"] != "finance.fee_payment" {
		t.Fatalf("finance entries = %v", posted)
	}
	bank := w.must(w.call(w.treasurer, "GET", "/accounting/accounts/"+w.accounts["1120"]+"/ledger?"+january, ""), 200)
	if got := rows(bank, "rows"); len(got) != 4 || number(bank, "end") != 200_000 || number(got[0], "balance") != 300_000 || got[0]["source"] != "finance.fee_payment" {
		t.Errorf("ledger of the bank = %v", bank)
	}

	body := `{"through":"2027-01-31"}`
	w.refused(w.call(w.step(w.head, "/accounting/closes", 1, body)), 403, "forbidden")
	w.refused(w.call(w.step(w.treasurer, "/accounting/closes", 1, body)), 409, "finance-day-open")
	w.exec(`INSERT INTO finance.ledger_period(unit_id,locked_through) VALUES($1,'2027-01-20') ON CONFLICT (unit_id) DO UPDATE SET locked_through='2027-01-20'`, w.unit)
	closed := w.must(w.call(w.step(w.treasurer, "/accounting/closes", 1, body)), 200)
	if closed["closedThrough"] != "2027-01-31" || closed["nextClose"] != "2027-02-28" {
		t.Errorf("closed = %v", closed)
	}
	w.refused(w.call(w.step(w.treasurer, "/accounting/closes", 2, `{"through":"2027-02-28"}`)), 409, "month-not-ended")
	w.refused(w.call(w.post(w.treasurer, "/accounting/entries", "late", w.entry("2027-01-30", "5310", "1130", w.general, 5))), 409, "month-closed")
	if w.rawEntryOn("2027-01-30") == nil {
		t.Error("the database let an entry into a closed month")
	}
	// Cancelling an entry of a closed month happens today.
	if today := w.must(w.call(w.post(w.treasurer, path, "after", `{"reason":"Salah akun"}`)), 201); today["day"] != "2027-02-12" {
		t.Errorf("mirror of a closed month = %v", today)
	}
	w.refused(w.call(w.step(w.treasurer, "/accounting/closes/reopen", 2, `{"reason":"Nota susulan"}`)), 403, "forbidden")
	opened := w.must(w.call(w.step(w.head, "/accounting/closes/reopen", 2, `{"reason":"Nota susulan"}`)), 200)
	if opened["closedThrough"] != nil || opened["reopenReason"] != "Nota susulan" {
		t.Errorf("reopened = %v", opened)
	}
	w.record("late", w.entry("2027-01-30", "5310", "1130", w.general, 5))
	w.refused(w.call(w.step(w.head, "/accounting/closes/reopen", 3, `{"reason":"Lagi"}`)), 409, "month-open")
}

func (w *booksWorld) rawEntryOn(day string) error {
	id := value.NewID()
	_, err := w.db.Owner.Exec(w.t.Context(), `INSERT INTO accounting.entry(id,unit_id,number,day,memo,recorded_by,submission_key) VALUES($1,$2,$3,$4,'x',$2,$3)`, id, w.unit, id.String(), day)
	return err //nolint:wrapcheck // the test reads the refusal
}

// NFR-003: whoever wins, no entry stays in a closed month without having been there before it closed.
func TestBooksCloseWhileRecording(t *testing.T) {
	t.Parallel()
	w := newBooksWorld(t)
	w.open()
	var wg sync.WaitGroup
	codes := make([]int, 6)
	for i := range codes {
		wg.Go(func() {
			if i == 3 {
				codes[i] = w.call(w.step(w.treasurer, "/accounting/closes", 1, `{"through":"2027-01-31"}`)).Code
				return
			}
			codes[i] = w.call(w.post(w.treasurer, "/accounting/entries", fmt.Sprintf("k%d", i), w.entry("2027-01-15", "5310", "1130", w.general, 1000))).Code
		})
	}
	wg.Wait()
	recorded := 0
	for i, code := range codes {
		if i == 3 && code != 200 || i != 3 && code != 201 && code != 409 {
			t.Errorf("request %d answered %d", i, code)
		}
		if i != 3 && code == 201 {
			recorded++
		}
	}
	var n, gaps int
	if err := w.db.Owner.QueryRow(context.WithoutCancel(t.Context()), `SELECT count(*), max(right(number,4)::int)-count(*) FROM accounting.entry WHERE unit_id=$1`, w.unit).Scan(&n, &gaps); err == nil && (n != recorded || gaps != 0) {
		t.Errorf("%d entries, %d answered, %d numbers missing", n, recorded, gaps)
	}
}

// AC-006 and AC-007: statements come from entries and finance together, and a plan stands beside them.
func TestStatementsAndBudget(t *testing.T) {
	t.Parallel()
	w := newBooksWorld(t)
	w.open()
	w.record("opening", fmt.Sprintf(`{"day":"2027-01-01","memo":"Saldo awal","proof":"","opening":true,"lines":[{"accountId":"%s","fundId":"%s","amount":900000}]}`, w.accounts["1130"], w.general))
	w.bill("2027-01-20", 600_000)
	w.record("bos", w.entry("2027-01-10", "1140", "4130", w.grant, 500_000))
	w.record("books", w.entry("2027-01-12", "5350", "1140", w.grant, 200_000))
	w.record("chairs", w.entry("2027-02-01", "1530", "1130", w.general, 300_000))
	w.record("pay", w.entry("2027-02-05", "5110", "1120", w.general, 250_000))

	w.refused(w.call(w.head, "GET", "/accounting/statements?from=2027-06-01&to=2027-07-31", ""), 422, "period-invalid")
	all := w.must(w.call(w.head, "GET", "/accounting/statements?from=2026-07-01&to=2027-06-30", ""), 200)
	s := all["current"].(map[string]any)
	if all["previous"] != nil || s["from"] != "2027-01-01" {
		t.Errorf("period = %v, previous %v", s["from"], all["previous"])
	}
	position, activity, flow := rows(s, "position"), rows(s, "activities"), rows(s, "cashFlows")
	for name, tc := range map[string]struct{ got, want float64 }{
		"cash":             {number(lineOf(position, "line", "cash"), "amount"), 900_000 + 300_000 + 500_000 - 200_000 - 300_000 - 250_000},
		"receivable":       {number(lineOf(position, "line", "receivable"), "amount"), 300_000},
		"equipment":        {number(lineOf(position, "line", "fixed"), "amount"), 300_000},
		"fees":             {number(lineOf(activity, "line", "service"), "free"), 600_000},
		"grant":            {number(lineOf(activity, "line", "donation"), "restricted"), 500_000},
		"books":            {number(lineOf(activity, "line", "administrative"), "free"), 200_000},
		"released":         {number(s, "released"), 200_000},
		"free at start":    {number(s, "netStart", "free"), 900_000},
		"free at end":      {number(s, "netEnd", "free"), 900_000 + 600_000 - 200_000 - 250_000 + 200_000},
		"restricted":       {number(s, "netEnd", "restricted"), 300_000},
		"cash at start":    {number(s, "cashStart"), 900_000},
		"cash at end":      {number(s, "cashEnd"), 950_000},
		"cash from pupils": {number(lineOf(flow, "flow", "pupils"), "amount"), 300_000},
		"cash for assets":  {number(lineOf(flow, "flow", "assets"), "amount"), -300_000},
		"cash for staff":   {number(lineOf(flow, "flow", "staff"), "amount"), -250_000},
	} {
		if tc.got != tc.want {
			t.Errorf("%s = %.0f, want %.0f", name, tc.got, tc.want)
		}
	}

	const year = "/accounting/budgets/2026"
	plan := func(amount int) string {
		return fmt.Sprintf(`{"lines":[{"accountId":"%s","amount":%d}]}`, w.accounts["5110"], amount)
	}
	if none := w.must(w.call(w.treasurer, "GET", year, ""), 200); none["version"] != float64(1) || none["state"] != "draft" || none["from"] != "2026-07-01" {
		t.Errorf("nothing planned = %v", none)
	}
	w.refused(w.call(w.put(w.head, year, 1, plan(1))), 403, "forbidden")
	w.must(w.call(w.put(w.treasurer, year, 1, plan(1_000_000))), 200)
	w.refused(w.call(w.put(w.treasurer, year, 1, plan(2))), 412, "version-conflict")
	saved := w.must(w.call(w.put(w.treasurer, year, 2, plan(1_200_000))), 200)
	if number(rows(saved, "planned")[0], "amount") != 1_200_000 || number(lineOf(rows(saved, "actual"), "accountId", w.accounts["5110"]), "amount") != 250_000 {
		t.Errorf("budget = %v", saved)
	}
	w.refused(w.call(w.step(w.treasurer, year+"/approve", 3, "")), 403, "forbidden")
	w.refused(w.call(w.step(w.head, year+"/reopen", 3, "")), 409, "budget-draft")
	w.must(w.call(w.step(w.head, year+"/approve", 3, "")), 200)
	w.refused(w.call(w.put(w.treasurer, year, 4, plan(5))), 409, "budget-approved")
	w.must(w.call(w.step(w.head, year+"/reopen", 4, "")), 200)
	w.must(w.call(w.put(w.treasurer, year, 5, plan(5))), 200)
	w.refused(w.call(w.treasurer, "GET", "/accounting/budgets/2025", ""), 422, "period-invalid")
}

// AC-001: the chart is the school's own, except where finance posts.
// Income and expenses count from the start of the year of the books, cash goes on.
func TestExpensesStartEveryYearFromNothing(t *testing.T) {
	t.Parallel()
	w := newBooksWorld(t)
	books := w.must(w.call(w.post(w.treasurer, "/accounting/books", "open", `{"firstMonth":1,"since":"2026-11-01"}`)), 201)
	for _, a := range rows(books, "accounts") {
		w.accounts[a["code"].(string)] = a["id"].(string)
	}
	for _, f := range rows(books, "funds") {
		if f["general"] == true {
			w.general = f["id"].(string)
		}
	}
	w.record("old", w.entry("2026-12-10", "5310", "1130", w.general, 70_000))
	w.record("new", w.entry("2027-01-10", "5310", "1130", w.general, 30_000))
	const february = "from=2027-02-01&to=2027-02-12"
	for code, want := range map[string]float64{"5310": 30_000, "1130": -100_000} {
		got := w.must(w.call(w.treasurer, "GET", "/accounting/accounts/"+w.accounts[code]+"/ledger?"+february, ""), 200)
		if got["start"] != want {
			t.Errorf("%s starts February with %v, want %v", code, got["start"], want)
		}
		all := w.must(w.call(w.treasurer, "GET", "/accounting/statements?"+february, ""), 200)
		for _, a := range rows(all["current"].(map[string]any), "accounts") {
			if a["accountId"] == w.accounts[code] && a["start"] != want {
				t.Errorf("%s starts at %v in the statements, want %v", code, a["start"], want)
			}
		}
	}
}

func TestBookAccountsAndFunds(t *testing.T) {
	t.Parallel()
	w := newBooksWorld(t)
	w.open()
	account := `{"code":"5360","name":"Seragam","line":"administrative","archived":false}`
	made := w.must(w.call(w.post(w.treasurer, "/accounting/accounts", "a", account)), 201)
	if again := w.must(w.call(w.post(w.treasurer, "/accounting/accounts", "a", account)), 201); again["id"] != made["id"] {
		t.Error("a retry made a second account")
	}
	w.refused(w.call(w.post(w.treasurer, "/accounting/accounts", "b", account)), 409, "account-code-taken")
	one := "/accounting/accounts/" + made["id"].(string)
	w.accounts["5360"] = made["id"].(string)
	w.record("use", w.entry("2027-02-01", "5360", "1130", w.general, 10))
	w.refused(w.call(w.put(w.treasurer, one, 1, strings.Replace(account, "administrative", "other_income", 1))), 409, "account-in-use")
	w.must(w.call(w.put(w.treasurer, one, 1, strings.Replace(account, `"archived":false`, `"archived":true`, 1))), 200)
	w.refused(w.call(w.post(w.treasurer, "/accounting/entries", "x", w.entry("2027-02-01", "5360", "1130", w.general, 10))), 422, "validation-failed")
	fees := `{"code":"1210","name":"Piutang SPP","line":"receivable","archived":false}`
	w.must(w.call(w.put(w.treasurer, "/accounting/accounts/"+w.accounts["1210"], 1, fees)), 200)
	w.refused(w.call(w.put(w.treasurer, "/accounting/accounts/"+w.accounts["1210"], 2, strings.Replace(fees, `"archived":false`, `"archived":true`, 1))), 409, "account-in-use")

	fund := w.must(w.call(w.post(w.treasurer, "/accounting/funds", "f", `{"name":"Wakaf","restricted":true}`)), 201)
	w.refused(w.call(w.post(w.treasurer, "/accounting/funds", "g", `{"name":"Wakaf","restricted":true}`)), 409, "fund-name-taken")
	w.must(w.call(w.put(w.treasurer, "/accounting/funds/"+fund["id"].(string), 1, `{"name":"Wakaf buku","archived":true}`)), 200)
	w.refused(w.call(w.put(w.treasurer, "/accounting/funds/"+w.general, 1, `{"name":"Umum","archived":true}`)), 422, "validation-failed")
}

// AC-008: a school that has the module but not the flag gets nothing.
func TestBooksAreOffByDefault(t *testing.T) {
	t.Parallel()
	w := newReportWorld(t, "accounting")
	w.refused(w.call(w.subjects["treasurer"], "GET", "/accounting/books", ""), 403, "accounting-off")
	w.refused(w.call(w.post(w.subjects["treasurer"], "/accounting/books", "open", booksForm)), 403, "accounting-off")
}
