//go:build integration

package integration

import (
	"context"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// about sends user's request about child.
func (w *familyWorld) about(user, child, path string) *httptest.ResponseRecorder {
	w.t.Helper()
	return w.as(user, "GET", path, "", tenancy.ChildHeader, w.students[child].String())
}

// countCash hands over what role collected and lets the treasurer count it, which credits the accounts.
func (w *familyWorld) countCash(role string, amount int, key string) {
	w.t.Helper()
	var cash value.ID
	if err := w.db.Owner.QueryRow(w.t.Context(), `SELECT id FROM finance.ledger_account WHERE unit_id=$1 AND kind='custody_cash' AND holder_id=$2`, w.unit, w.staff[role]).Scan(&cash); err != nil {
		w.t.Fatal(err)
	}
	h := w.must(w.call(w.subjects[role], "POST", "/finance/savings/handovers", fmt.Sprintf(`{"custodyAccountId":"%s"}`, cash), "Idempotency-Key", key), 201)
	w.must(w.call(w.subjects["treasurer"], "POST", "/finance/savings/handovers/"+w.id(h).String()+"/count", fmt.Sprintf(`{"countedAmount":%d}`, amount),
		"Idempotency-Key", key+"-count", "If-Match", fmt.Sprintf(`"%v"`, h["version"])), 200)
}

func (w *familyWorld) register(class string, day string, revision int, marks ...string) {
	w.t.Helper()
	body := make([]string, 0, len(marks)/2)
	for i := 0; i < len(marks); i += 2 {
		body = append(body, fmt.Sprintf(`{"studentId":"%s","status":"%s","late":%t}`, w.students[marks[i]], strings.TrimSuffix(marks[i+1], "+late"), strings.HasSuffix(marks[i+1], "+late")))
	}
	w.exec(`INSERT INTO attendance.register_revision(id,unit_id,register_id,class_group_id,school_day,semester_id,revision,actor_id,request_key,fingerprint,basis,marks,reason,correct_through,created_at)
 SELECT $1::uuid,$2,$1::uuid,$3,$4::date,s.id,$5,$1::uuid,$1::uuid::text,repeat('0',64),repeat('1',64),$6::jsonb,CASE WHEN $5::int=1 THEN '' ELSE 'entry_error' END,$4::date,now()
 FROM roster.semester s WHERE s.unit_id=$2 AND $4::date BETWEEN s.starts_on AND s.ends_on`, value.NewID(), w.unit, w.classes[class], day, revision, "["+strings.Join(body, ",")+"]")
}

// portalWorld has two families with one child each, in different classes, and something to read about both.
func portalWorld(t *testing.T) *familyWorld {
	t.Helper()
	w := newFamilyWorld(t, "attendance", "grading", "communication")
	for _, key := range []string{"attendance.daily_register", "grading.report_cards", "communication.announcements", "finance.cash_custody"} {
		w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ($1,$2,true) ON CONFLICT DO NOTHING`, key, w.unit)
	}
	w.openDoor()
	w.join("ibu", "a1")
	w.join("lain", "b1")
	return w
}

// AC-007, AC-008 for the family side: who may ask, and that no other child answers.
func TestFamilyPortalRefusesEverybodyElse(t *testing.T) {
	t.Parallel()
	w := portalWorld(t)
	for _, path := range []string{"/finance/family/savings", "/attendance/family/attendance", "/grading/family/report-cards", "/communication/family/announcements"} {
		w.must(w.about("ibu", "a1", path), 200)
		wantProblem(t, w.about("ibu", "b1", path), 404, "child-not-found")
		wantProblem(t, w.about(w.subjects["treasurer"], "a1", path), 404, "child-not-found")
		wantProblem(t, w.about(w.subjects["homeroom_a"], "a1", path), 404, "child-not-found")
		if rec := w.about("", "a1", path); rec.Code != 401 {
			t.Errorf("%s without a session: %d", path, rec.Code)
		}
	}
	w.consent("a1", w.guardians["a1"], w.unit, "withdrawn")
	wantProblem(t, w.about("ibu", "a1", "/finance/family/savings"), 404, "child-not-found")
}

func TestFamilySavings(t *testing.T) {
	t.Parallel()
	w := portalWorld(t)
	deposit := func(role string, lines string) {
		w.must(w.call(w.subjects[role], "POST", "/finance/savings/deposits/collective", fmt.Sprintf(`{"classGroupId":"%s","lines":[%s]}`, w.classes[role], lines)), 201)
	}
	deposit("homeroom_a", fmt.Sprintf(`{"accountId":"%s","amount":10000},{"accountId":"%s","amount":5000}`, w.accounts["a1"], w.accounts["a2"]))
	if got := w.must(w.about("ibu", "a1", "/finance/family/savings"), 200); got["balance"] != float64(0) || len(rows(got, "items")) != 0 {
		t.Errorf("money nobody counted shows: %v", got)
	}
	w.countCash("homeroom_a", 15000, "one")
	deposit("homeroom_a", fmt.Sprintf(`{"accountId":"%s","amount":2500}`, w.accounts["a1"]))
	w.countCash("homeroom_a", 2500, "two")
	deposit("homeroom_b", fmt.Sprintf(`{"accountId":"%s","amount":7000}`, w.accounts["b1"]))
	w.countCash("homeroom_b", 7000, "three")

	got := w.must(w.about("ibu", "a1", "/finance/family/savings?limit=1"), 200)
	first := rows(got, "items")
	if got["balance"] != float64(12500) || len(first) != 1 || first[0]["amount"] != float64(2500) || first[0]["balanceAfter"] != float64(12500) || first[0]["kind"] != "deposit" {
		t.Fatalf("savings %v", got)
	}
	next := fmt.Sprint(got["nextCursor"])
	older := w.must(w.about("ibu", "a1", "/finance/family/savings?limit=1&cursor="+next), 200)
	if r := rows(older, "items"); len(r) != 1 || r[0]["amount"] != float64(10000) || older["nextCursor"] != nil {
		t.Errorf("older movements %v", older)
	}
	if rec := w.about("lain", "b1", "/finance/family/savings?cursor="+next); rec.Code == 200 {
		t.Errorf("another family's cursor works: %s", rec.Body)
	}
	if n := w.count(`SELECT count(*) FROM audit.read_entry WHERE unit_id=$1 AND operation='getChildSavings' AND actor_kind='guardian' AND role='guardian' AND target_ids=ARRAY[$2::uuid]`, w.unit, w.students["a1"]); n != 3 {
		t.Errorf("%d reads logged, want 3", n)
	}
}

func TestFamilyAttendance(t *testing.T) {
	t.Parallel()
	w := portalWorld(t)
	w.register("homeroom_a", "2026-12-01", 1, "a1", "alpa")
	w.register("homeroom_a", "2027-02-08", 1, "a1", "hadir+late", "a2", "alpa")
	w.register("homeroom_a", "2027-02-09", 1, "a1", "alpa", "a2", "hadir")
	w.register("homeroom_a", "2027-02-09", 2, "a1", "sakit", "a2", "hadir")
	w.register("homeroom_a", "2027-02-10", 1, "a1", "izin")
	w.register("homeroom_a", "2027-02-10", 2, "a2", "hadir") // the child left the class list after all
	w.register("homeroom_b", "2027-02-11", 1, "b1", "alpa")
	got := w.must(w.about("ibu", "a1", "/attendance/family/attendance"), 200)
	days := rows(got, "days")
	if len(days) != 2 || days[0]["day"] != "2027-02-09" || days[0]["status"] != "sakit" || days[1]["late"] != true {
		t.Errorf("days %v", days)
	}
	if got["hadir"] != float64(1) || got["late"] != float64(1) || got["sakit"] != float64(1) || got["alpa"] != float64(0) || got["izin"] != float64(0) {
		t.Errorf("totals %v", got)
	}
}

func TestFamilyReportCards(t *testing.T) {
	t.Parallel()
	w := portalWorld(t)
	issue := func(child string, revision int, note, grade string) {
		w.exec(`INSERT INTO grading.report_card(id,unit_id,student_id,semester_id,class_group_id,revision,issued_on,issued_by,issued_at,content)
 SELECT $1,$2,$3,s.id,$4,$5,'2026-12-18',$1,now(),$6::jsonb FROM roster.semester s WHERE s.unit_id=$2 AND s.number=1`, value.NewID(), w.unit, w.students[child], w.classes["homeroom_a"], revision,
			fmt.Sprintf(`{"name":"Siswa %s","schoolYear":"2026/2027","semester":1,"note":"%s","subjects":[{"name":"Fisika","nameEnglish":"Physics","category":"general","reporting":"score","score":80,"grade":"%s","scale":"igcse","description":"Baik.","descriptionEnglish":"Good."}],"activities":[]}`, child, note, grade))
	}
	if got := rows(w.must(w.about("ibu", "a1", "/grading/family/report-cards"), 200), "items"); len(got) != 0 {
		t.Errorf("unpublished cards %v", got)
	}
	issue("a1", 1, "lama", "B")
	issue("a1", 2, "baru", "A")
	issue("b1", 1, "rahasia", "G")
	got := rows(w.must(w.about("ibu", "a1", "/grading/family/report-cards"), 200), "items")
	if len(got) != 1 || got[0]["content"].(map[string]any)["note"] != "baru" {
		t.Fatalf("cards %v", got)
	}
	// AC-006 of spec 0067: the grade of the own child, as issued last.
	if s := firstSubject(got[0]); s["grade"] != "A" || s["nameEnglish"] != "Physics" || s["descriptionEnglish"] != "Good." {
		t.Errorf("subject %v", s)
	}
}

func TestFamilyAnnouncements(t *testing.T) {
	t.Parallel()
	w := portalWorld(t)
	post := func(title, audience, class, status string) {
		var group, name any
		if class != "" {
			group, name = w.classes[class], class
		}
		w.exec(`INSERT INTO communication.announcement(id,unit_id,title,body,audience,class_group_id,class_name,status,author_id,submission_key,published_by,published_at)
 VALUES($1::uuid,$2,$3,'Isi',$4,$5,$6,$7,$1,$1::text,CASE WHEN $7='published' THEN $1::uuid END,CASE WHEN $7='published' THEN now() END)`, value.NewID(), w.unit, title, audience, group, name, status)
	}
	post("Libur sekolah", "school", "", "published")
	post("Kelas sendiri", "class", "homeroom_a", "published")
	post("Kelas lain", "class", "homeroom_b", "published")
	post("Rapat guru", "staff", "", "published")
	post("Masih konsep", "school", "", "draft")
	titles := func(rec *httptest.ResponseRecorder) []string {
		items := rows(w.must(rec, 200), "items")
		out := make([]string, 0, len(items))
		for _, a := range items {
			out = append(out, fmt.Sprint(a["title"]))
		}
		return out
	}
	if got := titles(w.about("ibu", "a1", "/communication/family/announcements")); strings.Join(got, ",") != "Kelas sendiri,Libur sekolah" {
		t.Errorf("announcements %v", got)
	}
	page := w.must(w.about("ibu", "a1", "/communication/family/announcements?limit=1"), 200)
	if got := titles(w.about("ibu", "a1", "/communication/family/announcements?limit=1&cursor="+fmt.Sprint(page["nextCursor"]))); strings.Join(got, ",") != "Libur sekolah" {
		t.Errorf("second page %v", got)
	}
	w.exec(`UPDATE flag.feature_flags SET enabled=false WHERE key='communication.announcements'`)
	w.openDoor()
	wantProblem(t, w.about("ibu", "a1", "/communication/family/announcements"), 403, "announcements-off")
	w.must(w.about("ibu", "a1", "/attendance/family/attendance"), 200) // one part that is off leaves the others
}

// AC-008: whatever the code asks, the database answers about one child only.
func TestFamilyRoleSeesOneChild(t *testing.T) {
	t.Parallel()
	w := portalWorld(t)
	w.register("homeroom_a", "2027-02-09", 1, "a1", "hadir", "a2", "alpa")
	pool, err := pgxpool.New(t.Context(), w.db.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	run := func(sql string, args ...any) (n int, err error) {
		ctx := tenancy.With(t.Context(), tenancy.Scope{Subject: "x", Unit: w.unit, Foundation: w.foundation, Child: w.students["a1"], ChildClass: w.classes["homeroom_a"], Guardian: w.guardians["a1"], Write: true})
		err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			if err := db.ScopeTx(ctx, tx); err != nil {
				return err
			}
			return tx.QueryRow(ctx, sql, args...).Scan(&n)
		})
		return n, err
	}
	for sql, want := range map[string]int{
		`SELECT count(id) FROM finance.savings_account`:                          1,
		`SELECT count(id) FROM finance.ledger_account`:                           1,
		`SELECT count(*) FROM attendance.family_days()`:                          1,
		`SELECT count(id) FROM finance.ledger_account WHERE kind='custody_cash'`: 0,
	} {
		if n, err := run(sql); err != nil || n != want {
			t.Errorf("%s: %d %v, want %d", sql, n, err, want)
		}
	}
	for _, sql := range []string{
		`SELECT count(*) FROM attendance.register_revision`, `SELECT count(marks) FROM attendance.register_revision`, `SELECT count(memo) FROM finance.ledger_journal`,
		`SELECT count(recorded_by) FROM finance.ledger_journal`, `SELECT count(frozen_reason) FROM finance.savings_account`, `SELECT count(*) FROM finance.fee_invoice`,
		`SELECT count(*) FROM grading.score`, `SELECT count(*) FROM grading.pupil_report`, `SELECT count(author_id) FROM communication.announcement`, `SELECT count(*) FROM audit.read_entry`,
	} {
		if _, err := run(sql); err == nil || !strings.Contains(err.Error(), "42501") {
			t.Errorf("%s: %v, want permission denied", sql, err)
		}
	}
	log := `INSERT INTO audit.read_entry(id,unit_id,actor_kind,operation,purpose,target_type,target_ids,target_count) VALUES(gen_random_uuid(),$1,'guardian','x','view','people.student',ARRAY[$2::uuid],1)`
	insert := func(child string) error {
		ctx := tenancy.With(context.WithoutCancel(t.Context()), tenancy.Scope{Subject: "x", Unit: w.unit, Child: w.students["a1"], Guardian: w.guardians["a1"], Write: true})
		return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			if err := db.ScopeTx(ctx, tx); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, log, w.unit, w.students[child])
			return err
		})
	}
	if err := insert("a1"); err != nil {
		t.Errorf("own read: %v", err)
	}
	if err := insert("b1"); err == nil {
		t.Error("a read about another child was logged")
	}
}

// Writing the trail borrows the unit setting that staff policies read; keeping it would open the unit to the family.
func TestFamilyEntryGivesTheUnitBack(t *testing.T) {
	t.Parallel()
	w := portalWorld(t)
	pool, err := pgxpool.New(t.Context(), w.db.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	ctx := tenancy.With(t.Context(), tenancy.Scope{Subject: "x", Unit: w.unit, Child: w.students["a1"], Guardian: w.guardians["a1"], Write: true})
	err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(ctx, tx); err != nil {
			return err
		}
		var before, after string
		const setting = `SELECT coalesce(current_setting('app.unit_id', true), '')`
		if err := tx.QueryRow(ctx, setting).Scan(&before); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `SELECT audit.append_family_entry('x', NULL, NULL, 'people.test', 'people.student', $1, '[]')`, w.students["a1"]); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, setting).Scan(&after); err != nil {
			return err
		}
		if before != "" || after != "" {
			t.Errorf("unit setting %q before and %q after, want none", before, after)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
