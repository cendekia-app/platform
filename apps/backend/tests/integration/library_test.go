//go:build integration

package integration

import (
	"fmt"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type libraryWorld struct {
	reportWorld
	librarian string // a teacher with the position
}

func newLibraryWorld(t *testing.T) libraryWorld {
	t.Helper()
	w := libraryWorld{reportWorld: newReportWorld(t, "library")}
	w.librarian = w.member("pustaka", "teacher")
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('library.circulation',$1,true),('people.cards',$1,true)`, w.unit)
	w.exec(`INSERT INTO people.staff_assignment(id,unit_id,foundation_id,staff_id,position,starts_on) SELECT $1,unit_id,foundation_id,staff_id,'librarian',starts_on FROM people.staff_assignment WHERE staff_id=$2`, value.NewID(), w.staff["pustaka"])
	return w
}

func bookBody(title, copies string) string {
	return fmt.Sprintf(`{"title":"%s","authors":"Andrea Hirata","publisher":"Bentang","year":2005,"isbn":"979-3062-79-7","callNumber":"813 HIR l","subject":"Novel","lendable":true,"copies":{%s}}`, title, copies)
}

func (w libraryWorld) pupil(name string) string {
	return fmt.Sprintf(`{"kind":"student","id":"%s"}`, w.students[name])
}

// lend asks for a loan; more holds further fields of the body.
func (w libraryWorld) lend(who, key, borrower, code, more string) *httptest.ResponseRecorder {
	return w.call(w.post(who, "/library/loans", key, fmt.Sprintf(`{"borrower":%s,"code":"%s","anyway":%s}`, borrower, code, more)))
}

func (w libraryWorld) takeBack(code string) *httptest.ResponseRecorder {
	return w.call(w.librarian, "POST", "/library/returns", fmt.Sprintf(`{"code":"%s"}`, code))
}

// AC-001 and AC-002: titles, codes, search and import.
func TestLibraryCatalogue(t *testing.T) {
	t.Parallel()
	w := newLibraryWorld(t)
	const books = "/library/books"
	w.refused(w.call(w.post(w.maths, books, "x", bookBody("Laskar Pelangi", `"count":1`))), 403, "library-librarians-only")
	added := w.must(w.call(w.post(w.librarian, books, "one", bookBody("Laskar Pelangi", `"count":3`))), 201)
	id := added["id"].(string)
	if again := w.must(w.call(w.post(w.librarian, books, "one", bookBody("Laskar Pelangi", `"count":3`))), 201); again["id"] != id || len(rows(again, "copies")) != 3 {
		t.Errorf("a retry made %v", again)
	}
	w.refused(w.call(w.post(w.librarian, books, "one", bookBody("Bumi", `"count":1`))), 422, "idempotency-key-reused")
	for who, want := range map[string]bool{w.maths: false, w.librarian: true, w.head: true} {
		for _, path := range []string{books, books + "/" + id, "/library/lending-rules"} {
			if got := w.must(w.call(who, "GET", path, ""), 200)["canEdit"]; got != want {
				t.Errorf("%s offers a change: %v, want %v", path, got, want)
			}
		}
	}
	w.refused(w.call(w.post(w.librarian, books, "two", bookBody("Bumi", `"codes":["b000002"]`))), 409, "library-code-taken")
	w.refused(w.call(w.post(w.librarian, books, "two", bookBody("Bumi", `"codes":["=1+1"]`))), 422, "validation-failed")
	if n := w.count(`SELECT count(*) FROM library.book WHERE unit_id=$1`, w.unit); n != 1 {
		t.Errorf("a refused title stayed: %d", n)
	}

	found := func(who, q string) []map[string]any {
		return rows(w.must(w.call(who, "GET", books+"?q="+q, ""), 200), "items")
	}
	for _, q := range []string{"pelangi", "ANDREA", "9793062797", "813", "b000003", ""} {
		if got := found(w.maths, q); len(got) != 1 || got[0]["onShelf"] != float64(3) {
			t.Errorf("search %q = %v", q, got)
		}
	}
	for _, q := range []string{"B00000", "%25", "zzz"} {
		if got := found(w.maths, q); len(got) != 0 {
			t.Errorf("search %q = %v", q, got)
		}
	}

	table := `{"rows":[` + strings.Join([]string{
		bookBody("Bumi", `"codes":["OLD-1","OLD-2"]`), bookBody(" ", `"codes":["OLD-3"]`),
		bookBody("Laskar Pelangi", `"codes":["OLD-4","B000001"]`), bookBody("Bulan", `"codes":["OLD-1","a b"]`), bookBody("Bintang", ``),
	}, ",") + `]}`
	first := w.must(w.call(w.librarian, "POST", books+"/imports", table), 200)
	if first["books"] != float64(3) || first["copies"] != float64(3) || len(rows(first, "skipped")) != 4 {
		t.Errorf("first import = %v", first)
	}
	second := w.must(w.call(w.librarian, "POST", books+"/imports", table), 200)
	if second["books"] != float64(0) || second["copies"] != float64(0) {
		t.Errorf("second import = %v", second)
	}
	if n := w.count(`SELECT count(*) FROM library.copy WHERE unit_id=$1`, w.unit); n != 6 {
		t.Errorf("%d copies, want 6", n)
	}
	var seen []string
	for cursor := ""; ; {
		page := w.must(w.call(w.maths, "GET", books+"?limit=1"+cursor, ""), 200)
		for _, b := range rows(page, "items") {
			seen = append(seen, b["title"].(string))
		}
		next, more := page["nextCursor"].(string)
		if !more {
			break
		}
		cursor = "&cursor=" + next
	}
	if got := strings.Join(seen, "|"); got != "Bintang|Bulan|Bumi|Laskar Pelangi" {
		t.Errorf("pages = %s", got)
	}
	w.refused(w.call(w.put(w.librarian, books+"/"+id, 9, strings.Replace(bookBody("Laskar", ""), `,"copies":{}`, "", 1))), 412, "version-conflict")
	w.tellsNothing("Pelangi|Hirata|OLD-1")
}

// The same key refers to the original request, even after editing a title or extending a loan.
func TestLibraryRetries(t *testing.T) {
	t.Parallel()
	w := newLibraryWorld(t)
	add := func(count string) *httptest.ResponseRecorder {
		return w.call(w.post(w.librarian, "/library/books", "book", bookBody("Bumi", `"count":`+count)))
	}
	book := w.must(add("1"), 201)
	changed := strings.Replace(bookBody("Bulan", ""), `,"copies":{}`, "", 1)
	w.must(w.call(w.put(w.librarian, "/library/books/"+book["id"].(string), 1, changed)), 200)
	w.must(add("1"), 201)
	borrow := func(fields string) *httptest.ResponseRecorder {
		return w.lend(w.librarian, "loan", w.pupil("a1"), "B000001", fields)
	}
	first := rows(w.must(borrow("false"), 201), "loans")[0]
	w.clock.now = w.clock.now.Add(24 * time.Hour)
	w.must(w.call(w.librarian, "POST", fmt.Sprintf("/library/loans/%v/renewals", first["id"]), "", "If-Match", fmt.Sprintf(`"%v"`, first["version"])), 200)
	w.must(borrow("false"), 201)
	for _, tc := range []struct {
		name string
		rec  *httptest.ResponseRecorder
	}{
		{"changed number of copies", add("2")},
		{"changed due date", borrow(`false,"dueOn":"2027-06-30"`)},
		{"changed override", borrow("true")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.rec.Code != 422 {
				t.Fatalf("unchanged key accepted a different request with status %d", tc.rec.Code)
			}
			wantProblem(t, tc.rec, 422, "idempotency-key-reused")
		})
	}
}

// AC-003 to AC-005: a card, a book, every reason to refuse, and the way back.
func TestLibraryLending(t *testing.T) {
	t.Parallel()
	w := newLibraryWorld(t)
	w.must(w.call(w.post(w.operator, "/library/books", "one", bookBody("Laskar Pelangi", `"count":6`))), 201)
	reference := strings.Replace(bookBody("Kamus", `"codes":["KAMUS"]`), `"lendable":true`, `"lendable":false`, 1)
	w.must(w.call(w.post(w.operator, "/library/books", "two", reference)), 201)
	issued := rows(w.must(w.call(w.operator, "POST", "/people/cards", issueBody("student", w.students["a1"])), 200), "items")[0]
	card, _ := issued["card"].(map[string]any)
	lookup := func(who, body string) *httptest.ResponseRecorder {
		return w.call(who, "POST", "/library/borrower-lookups", body)
	}
	byCard := fmt.Sprintf(`{"card":"CDK1:%v"}`, issued["code"])
	w.refused(lookup(w.maths, byCard), 403, "library-librarians-only")
	w.refused(lookup(w.librarian, `{"card":"AAAAAAAAAAAAAAAAAAAAAAAAAA"}`), 404, "library-card-unknown")
	w.refused(lookup(w.librarian, `{}`), 422, "validation-failed")
	open := w.must(lookup(w.librarian, byCard), 200)
	reader, _ := open["reader"].(map[string]any)
	if reader["name"] != "Siswa a1" || reader["className"] != "7A" || reader["id"] != w.students["a1"].String() || open["room"] != float64(2) {
		t.Fatalf("account = %v", open)
	}

	a1 := w.pupil("a1")
	w.refused(w.lend(w.maths, "x", a1, "B000001", "false"), 403, "library-librarians-only")
	w.refused(w.lend(w.librarian, "x", a1, "NOPE", "false"), 404, "library-copy-unknown")
	w.refused(w.lend(w.librarian, "x", a1, "KAMUS", "true"), 409, "library-not-lendable")
	lent := w.must(w.lend(w.librarian, "one", a1, " b000001 ", "false"), 201)
	w.must(w.lend(w.librarian, "one", a1, "B000001", "false"), 201)
	w.refused(w.lend(w.librarian, "one", a1, "B000002", "false"), 422, "idempotency-key-reused")
	loan := rows(lent, "loans")[0]
	if loan["dueOn"] != "2027-02-19" || lent["room"] != float64(1) || len(rows(lent, "loans")) != 1 {
		t.Errorf("loan = %v", lent)
	}
	w.refused(w.lend(w.librarian, "y", w.pupil("b1"), "B000001", "true"), 409, "library-copy-out")
	w.must(w.lend(w.librarian, "two", a1, "B000002", `false,"dueOn":"2027-06-30"`), 201)
	w.refused(w.lend(w.librarian, "three", a1, "B000003", `false,"dueOn":"2020-01-01"`), 422, "validation-failed")
	w.refused(w.lend(w.librarian, "three", a1, "B000003", "false"), 409, "library-limit")
	w.must(w.lend(w.librarian, "three", a1, "B000003", "true"), 201)
	if n := w.count(`SELECT count(*) FROM audit.entry WHERE unit_id=$1 AND action='library.loan.create' AND changes @> '[{"field":"againstRules","new":true}]'`, w.unit); n != 1 {
		t.Errorf("%d loans against the rules in the trail, want 1", n)
	}

	// A late book stops the next loan and cannot be extended. The whole school sees it as late.
	renew := func(loan map[string]any) *httptest.ResponseRecorder {
		return w.call(w.librarian, "POST", fmt.Sprintf("/library/loans/%v/renewals", loan["id"]), "", "If-Match", fmt.Sprintf(`"%v"`, loan["version"]))
	}
	renewable := func(want int, when string) {
		t.Helper()
		if got, _ := w.must(lookup(w.librarian, byCard), 200)["renewable"].([]any); len(got) != want {
			t.Errorf("%s: %d loans can be extended, want %d", when, len(got), want)
		}
	}
	renewable(0, "on the first day")
	w.refused(renew(loan), 409, "library-no-renewal") // seven days from today is no extension on the first day
	w.exec(`UPDATE library.loan SET borrowed_on='2027-02-01',due_on='2027-02-13' WHERE id=$1`, loan["id"])
	renewable(1, "days later")
	extended := w.must(renew(loan), 200)
	if extended["dueOn"] != "2027-02-19" || extended["renewals"] != float64(1) {
		t.Errorf("extended = %v", extended)
	}
	w.exec(`UPDATE library.loan SET renewals=0,due_on='2027-02-10' WHERE id=$1`, loan["id"])
	renewable(0, "when late")
	w.refused(renew(extended), 409, "library-no-renewal")
	w.must(w.takeBack("B000003"), 200)
	w.must(w.takeBack("B000002"), 200)
	w.refused(w.lend(w.librarian, "four", a1, "B000002", "false"), 409, "library-borrower-late")
	staff := fmt.Sprintf(`{"kind":"staff","id":"%s"}`, w.staff["maths"])
	w.must(w.lend(w.librarian, "five", staff, "B000004", "false"), 201)
	count := func(query string) int {
		return len(rows(w.must(w.call(w.head, "GET", "/library/loans"+query, ""), 200), "items"))
	}
	other := w.classes["homeroom_b"].String()
	if a, b, c, d, e := count(""), count("?late=true"), count("?classId="+w.classA), count("?classId="+other), count("?staff=true"); a != 2 || b != 1 || c != 1 || d != 0 || e != 1 {
		t.Errorf("lists: all %d, late %d, 7A %d, other class %d, staff %d", a, b, c, d, e)
	}
	w.refused(w.call(w.maths, "GET", "/library/loans", ""), 403, "library-librarians-only")

	// Whoever brings it, the loan ends once. A borrowed copy that is lost ends its loan as well.
	back := w.must(w.takeBack("b000001"), 200)
	if who, _ := back["reader"].(map[string]any); who["name"] != "Siswa a1" || back["lateDays"] != float64(2) {
		t.Errorf("return = %v", back)
	}
	w.refused(w.takeBack("B000001"), 409, "library-not-out")
	w.exec(`UPDATE people.student SET status='graduated' WHERE id=$1`, w.students["a1"])
	w.refused(w.lend(w.librarian, "six", a1, "B000001", "true"), 409, "library-borrower-left")
	var copyID string
	if err := w.db.Owner.QueryRow(t.Context(), `SELECT id::text FROM library.copy WHERE unit_id=$1 AND code='B000004'`, w.unit).Scan(&copyID); err != nil {
		t.Fatal(err)
	}
	w.refused(w.call(w.put(w.librarian, "/library/copies/"+copyID, 1, `{"state":"damaged"}`)), 409, "library-copy-out")
	w.must(w.call(w.put(w.librarian, "/library/copies/"+copyID, 1, `{"state":"lost"}`)), 200)
	if n := w.count(`SELECT count(*) FROM library.loan WHERE unit_id=$1 AND ended_at IS NULL`, w.unit); n != 0 {
		t.Errorf("%d loans still open", n)
	}
	w.refused(w.lend(w.librarian, "seven", staff, "B000004", "true"), 409, "library-not-lendable")

	w.must(w.call(w.operator, "POST", fmt.Sprintf("/people/cards/%v/block", card["id"]), `{"reason":"lost"}`, "If-Match", `"1"`), 200)
	w.refused(lookup(w.librarian, byCard), 409, "library-card-blocked")
	w.tellsNothing("Pelangi|" + fmt.Sprint(issued["code"]))
}

// AC-004: two desks lend the same copy, and one pupil takes the last allowed book at two desks.
func TestLibraryRaces(t *testing.T) {
	t.Parallel()
	w := newLibraryWorld(t)
	w.must(w.call(w.post(w.operator, "/library/books", "one", bookBody("Laskar Pelangi", `"count":6`))), 201)
	w.must(w.call(w.put(w.librarian, "/library/lending-rules", 1, `{"pupils":{"books":1,"days":7,"renewals":1},"staff":{"books":5,"days":14,"renewals":1}}`)), 200)
	w.refused(w.call(w.put(w.maths, "/library/lending-rules", 2, `{"pupils":{"books":9,"days":7,"renewals":1},"staff":{"books":5,"days":14,"renewals":1}}`)), 403, "library-librarians-only")
	race := func(try func(i int) *httptest.ResponseRecorder) (won int) {
		var all sync.WaitGroup
		codes := make([]int, 4)
		for i := range codes {
			all.Go(func() { codes[i] = try(i).Code })
		}
		all.Wait()
		for _, code := range codes {
			if code == 201 {
				won++
			}
		}
		return won
	}
	staff := fmt.Sprintf(`{"kind":"staff","id":"%s"}`, w.staff["maths"])
	if won := race(func(_ int) *httptest.ResponseRecorder {
		return w.lend(w.librarian, "same-loan", staff, "B000006", "false")
	}); won != 4 {
		t.Errorf("only %d of 4 identical loan requests succeeded", won)
	}
	if won := race(func(i int) *httptest.ResponseRecorder {
		return w.lend(w.librarian, fmt.Sprintf("copy-%d", i), staff, "B000001", "false")
	}); won != 1 {
		t.Errorf("one copy was lent %d times", won)
	}
	if won := race(func(i int) *httptest.ResponseRecorder {
		return w.lend(w.librarian, fmt.Sprintf("pupil-%d", i), w.pupil("a1"), fmt.Sprintf("B00000%d", i+2), "false")
	}); won != 1 {
		t.Errorf("a pupil with room for one book took %d", won)
	}
}

// AC-007: the same connection must lose the first school's rows on a change of unit.
func TestLibraryIsolation(t *testing.T) {
	t.Parallel()
	w := newLibraryWorld(t)
	const title = "Pohon di tepi sungai"
	w.must(w.call(w.post(w.operator, "/library/books", "one", bookBody(title, `"count":1`))), 201)
	w.must(w.call(w.put(w.librarian, "/library/lending-rules", 1, `{"pupils":{"books":1,"days":7,"renewals":1},"staff":{"books":5,"days":14,"renewals":1}}`)), 200)
	w.must(w.lend(w.librarian, "one", w.pupil("a1"), "B000001", "false"), 201)
	w.tellsNothing(title + "|Siswa a1")

	tx, err := w.app().Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(t.Context()) }()
	other := value.NewID().String()
	for _, table := range []string{"library.book", "library.copy", "library.loan", "library.lending_rules"} {
		query := "SELECT count(*) FROM " + table
		if rows := countAs(t, tx, map[string]string{"app.unit_id": w.unit.String()}, query); rows != 1 {
			t.Fatalf("expected one row in %s, got %d", table, rows)
		}
		if rows := countAs(t, tx, map[string]string{"app.unit_id": other}, query); rows != 0 {
			t.Errorf("another school sees %d rows in %s", rows, table)
		}
	}
}
