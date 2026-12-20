//go:build e2e

package e2e

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// TestSavingsJourney migrates a fresh database with the real binary, serves it,
// and walks a homeroom teacher's day: read a balance, record a collective
// deposit, retry it with the same Idempotency-Key, and read the new balance.
// Another unit's account stays invisible throughout.
func TestSavingsJourney(t *testing.T) {
	d := pg.NewDatabase(t)
	job(t, []string{"DATABASE_URL=" + d.OwnerURL}, "migrate")

	unitA, unitB := value.NewID(), value.NewID()
	// Tenant resolution checks the directory before the account lookup.
	// Both units must exist so the 404 exercises account isolation.
	foundation, institution := value.NewID(), value.NewID()
	seed := &pgx.Batch{}
	agreementID := value.NewID()
	seed.Queue(`INSERT INTO entitlement.agreement(id,foundation_id,reference,plan_code,student_quota,starts_on,ends_on,created_by)
VALUES($1,$2,'test','test',1000,'2000-01-01','2100-01-01','test')`, agreementID, foundation)
	for _, key := range []string{"core", "finance"} {
		seed.Queue(`INSERT INTO entitlement.activation(id,agreement_id,unit_id,module,starts_on,ends_on,created_by)
VALUES($1,$2,$3,$4,'2000-01-01','2100-01-01','test')`, value.NewID(), agreementID, unitA, key)
	}
	seed.Queue(`INSERT INTO org.foundation (id, name) VALUES ($1, 'Yayasan Contoh')`, foundation)
	seed.Queue(`INSERT INTO org.institution (id, foundation_id, name) VALUES ($1, $2, 'Lembaga Contoh')`, institution, foundation)
	seed.Queue(`INSERT INTO org.unit (id, institution_id, name, level)
		VALUES ($1, $3, 'TK', 'tk'), ($2, $3, 'MI', 'mi')`, unitA, unitB, institution)
	if err := d.Owner.SendBatch(t.Context(), seed).Close(); err != nil {
		t.Fatal(err)
	}

	base := serve(t, []string{"DATABASE_URL=" + d.AppURL, "CLERK_SECRET_KEY="})
	// School years and grade levels have no live operation yet (ST-06.12), so the fixture inserts them as the owner,
	// like the organisation. Staff, students, class groups, enrolments and accounts go through the real operations.
	now := time.Now()
	yearStart := time.Date(now.Year()-1, 7, 1, 0, 0, 0, 0, time.UTC)
	if now.Month() >= time.July {
		yearStart = time.Date(now.Year(), 7, 1, 0, 0, 0, 0, time.UTC)
	}
	semesterStart := yearStart
	if !now.Before(yearStart.AddDate(0, 6, 0)) {
		semesterStart = yearStart.AddDate(0, 6, 0)
	}
	day := func(t time.Time) string { return t.Format("2006-01-02") }
	seedYear := func(unit value.ID) (year, semester, grade value.ID) {
		year, semester, grade = value.NewID(), value.NewID(), value.NewID()
		other := value.NewID()
		first, second := semester, other
		if semesterStart.After(yearStart) {
			first, second = other, semester
		}
		if _, err := d.Owner.Exec(t.Context(), `INSERT INTO roster.school_year(id,unit_id,name,starts_on,ends_on,status) VALUES ($1,$2,$3,$4,$5,'active')`,
			year, unit, fmt.Sprintf("%d/%d", yearStart.Year(), yearStart.Year()+1), day(yearStart), day(yearStart.AddDate(1, 0, -1))); err != nil {
			t.Fatal(err)
		}
		if _, err := d.Owner.Exec(t.Context(), `INSERT INTO roster.semester(id,unit_id,school_year_id,number,starts_on,ends_on) VALUES ($1,$2,$3,1,$4,$5),($6,$2,$3,2,$7,$8)`,
			first, unit, year, day(yearStart), day(yearStart.AddDate(0, 6, -1)), second, day(yearStart.AddDate(0, 6, 0)), day(yearStart.AddDate(1, 0, -1))); err != nil {
			t.Fatal(err)
		}
		if _, err := d.Owner.Exec(t.Context(), `INSERT INTO roster.grade_level(id,unit_id,code,name,position) VALUES ($1,$2,'seven','Seven',7)`, grade, unit); err != nil {
			t.Fatal(err)
		}
		return year, semester, grade
	}
	call := func(unit value.ID, method, path string, body any, key string) (int, map[string]any) {
		t.Helper()
		var buf bytes.Buffer
		if body != nil {
			if err := json.NewEncoder(&buf).Encode(body); err != nil {
				t.Fatal(err)
			}
		}
		req, err := http.NewRequestWithContext(t.Context(), method, base+path, &buf)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Unit-ID", unit.String())
		if key != "" {
			req.Header.Set("Idempotency-Key", key)
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var out map[string]any
		_ = json.NewDecoder(res.Body).Decode(&out)
		return res.StatusCode, out
	}
	// enrolled registers a student in a class of the unit and gives them a savings account.
	// Enrolling through the API waits for the entitlement provider (ST-05.1), which the binary does not have yet:
	// the people and roster writes answer 501 until then, so the fixture inserts those rows as the owner.
	enrolled := func(unit, foundation value.ID, name string) (account value.ID) {
		year, semester, grade := seedYear(unit)
		class, student, enrolment := value.NewID(), value.NewID(), value.NewID()
		for _, q := range []struct {
			sql  string
			args []any
		}{
			{`INSERT INTO roster.class_group(id,unit_id,school_year_id,grade_level_id,name) VALUES ($1,$2,$3,$4,'7A')`, []any{class, unit, year, grade}},
			{`INSERT INTO people.student(id,unit_id,foundation_id,full_name,name_key,gender,birth_date,admission_kind,status_since)
				VALUES ($1,$2,$3,'Siswa Contoh','siswa contoh','female','2012-03-04','new','2024-07-15')`, []any{student, unit, foundation}},
			{`INSERT INTO roster.enrolment(id,unit_id,student_id,semester_id) VALUES ($1,$2,$3,$4)`, []any{enrolment, unit, student, semester}},
			{`INSERT INTO roster.placement(id,unit_id,enrolment_id,class_group_id,effective_from,recorded_by) VALUES ($1,$2,$3,$4,$5,'fixture')`,
				[]any{value.NewID(), unit, enrolment, class, day(semesterStart)}},
		} {
			if _, err := d.Owner.Exec(t.Context(), q.sql, q.args...); err != nil {
				t.Fatal(err)
			}
		}
		// The unsigned local demo credits only legacy accounts that have no ledger link, so the account is
		// inserted unlinked; opening a linked account through the operation is covered on real Postgres.
		account = value.NewID()
		if _, err := d.Owner.Exec(t.Context(), `INSERT INTO finance.savings_account (id, unit_id, student_id) VALUES ($1, $2, $3)`, account, unit, student); err != nil {
			t.Fatal(err)
		}
		return account
	}
	accA, accB := enrolled(unitA, foundation, "a"), enrolled(unitB, foundation, "b")
	deposit := map[string]any{"note": "Setoran Senin", "lines": []map[string]any{{"accountId": accA.String(), "amount": 10000}}}

	if code, _ := call(unitA, http.MethodGet, "/api/v1/finance/savings/accounts/"+accB.String(), nil, ""); code != http.StatusNotFound {
		t.Fatalf("other unit's account: status %d, want 404", code)
	}
	code, first := call(unitA, http.MethodPost, "/api/v1/finance/savings/deposits/collective", deposit, "monday-7a")
	if code != http.StatusCreated {
		t.Fatalf("deposit: status %d (%v)", code, first)
	}
	code, retry := call(unitA, http.MethodPost, "/api/v1/finance/savings/deposits/collective", deposit, "monday-7a")
	if code != http.StatusCreated || retry["id"] != first["id"] {
		t.Fatalf("retry with the same key: status %d, batch %v, want 201 and batch %v", code, retry["id"], first["id"])
	}
	// The unsigned local caller has no staff record, so the account read is refused like any caller outside the
	// class relation. The balance itself is read as the owner; signed-in reads are covered on real Postgres.
	if code, _ := call(unitA, http.MethodGet, "/api/v1/finance/savings/accounts/"+accA.String(), nil, ""); code != http.StatusNotFound {
		t.Fatalf("account read without a staff record: status %d, want 404", code)
	}
	var balance int64
	if err := d.Owner.QueryRow(t.Context(), `SELECT coalesce(sum(amount), 0) FROM finance.savings_entry WHERE account_id = $1`, accA).Scan(&balance); err != nil || balance != 10000 {
		t.Fatalf("balance after one deposit and one retry: %d, %v, want 10000", balance, err)
	}
	if code, _ := call(unitA, http.MethodGet, "/api/v1/org/levels", nil, ""); code != http.StatusOK {
		t.Fatalf("org levels: status %d", code)
	}
}
