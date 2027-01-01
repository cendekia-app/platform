//go:build integration

package integration

import (
	"fmt"
	"strings"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
)

func TestAidRegisterOffByDefault(t *testing.T) {
	t.Parallel()
	w := newReportWorld(t, "affairs")
	for _, who := range []string{w.operator, w.head} {
		w.refused(w.call(who, "GET", "/affairs/aid", ""), 403, "affairs-off")
	}
}

// The aid register over HTTP: AC-009 and AC-011.
func TestAidRegister(t *testing.T) {
	t.Parallel()
	w := newAffairsWorld(t)
	student := "/people/students/" + w.students["a1"].String()
	current := w.must(w.call(w.operator, "GET", student, ""), 200)
	identity := `{"nisn":"0012345678","identityChecks":[{"kind":"nisn","source":"verval_pd","checkedOn":"2027-02-12","result":"confirmed"}]}`
	if res := w.call(w.operator, "PATCH", student, identity, "If-Match", fmt.Sprintf(`"%v"`, current["version"])); res.Code != 200 {
		t.Fatalf("confirm synthetic identity: status %d", res.Code)
	}
	const list = "/affairs/aid"
	progress := func(decision, rest string) string {
		return fmt.Sprintf(`{"ground":"Pemegang KIP","proposedOn":"2027-01-11","decision":"%s"%s}`, decision, rest)
	}
	proposal := func(pupil, source, period string) string {
		return fmt.Sprintf(`{"studentId":"%s","source":"%s","period":"%s",%s`, w.students[pupil], source, period, progress("pending", "")[1:])
	}

	first := w.must(w.call(w.post(w.operator, list, "one", proposal("a1", "kemendikdasmen", "2027"))), 201)
	again := w.must(w.call(w.post(w.operator, list, "one", proposal("a1", "kemendikdasmen", "2027"))), 201)
	id := first["id"].(string)
	if again["id"] != id || first["nisn"] != "0012345678" || first["name"] != "Siswa a1" || first["decidedOn"] != nil || first["amount"] != nil {
		t.Error("proposal identity, initial state or retry did not match")
	}
	w.refused(w.call(w.post(w.operator, list, "one", proposal("a2", "kemendikdasmen", "2027"))), 422, "idempotency-key-reused")
	w.refused(w.call(w.post(w.operator, list, "two", proposal("a1", "kemendikdasmen", "2027"))), 422, "validation-failed")
	second := w.must(w.call(w.post(w.operator, list, "three", proposal("a1", "kemenag", "2027"))), 201)
	other := second["id"].(string)
	if other == id {
		t.Fatal("two sources share a record")
	}

	// An award carries its day and the exact amount; receipt and activation stay blank until reported.
	award := progress("awarded", `,"decidedOn":"2027-02-01","amount":450000`)
	w.refused(w.call(w.put(w.operator, list+"/"+id, 1, progress("awarded", `,"decidedOn":"2027-02-01"`))), 422, "validation-failed")
	w.refused(w.call(w.put(w.operator, list+"/"+id, 1, progress("declined", `,"decidedOn":"2027-02-01","amount":450000`))), 422, "validation-failed")
	saved := w.must(w.call(w.put(w.operator, list+"/"+id, 1, award)), 200)
	if saved["amount"] != float64(450000) || saved["activeOn"] != nil || saved["receivedOn"] != nil || saved["version"] != float64(2) {
		t.Error("award amount, version or unreported dates did not match")
	}
	w.refused(w.call(w.put(w.operator, list+"/"+id, 1, award)), 412, "version-conflict")
	saved = w.must(w.call(w.put(w.operator, list+"/"+id, 2, progress("awarded", `,"decidedOn":"2027-02-01","amount":450000,"receivedOn":"2027-02-05"`))), 200)
	if saved["activeOn"] != nil || saved["receivedOn"] != "2027-02-05" {
		t.Error("activation was inferred or receipt day did not match")
	}

	// The principal reads and changes nothing; nobody else reads.
	if got := rows(w.must(w.call(w.head, "GET", list, ""), 200), "items"); len(got) != 2 {
		t.Errorf("principal reads %d records", len(got))
	} else if (got[0]["id"] != id || got[1]["id"] != other) && (got[0]["id"] != other || got[1]["id"] != id) {
		t.Error("principal did not receive the two recorded proposals")
	}
	w.refused(w.call(w.put(w.head, list+"/"+id, 3, award)), 403, "forbidden")
	w.refused(w.call(w.post(w.head, list, "four", proposal("a2", "kemendikdasmen", "2027"))), 403, "forbidden")
	for _, who := range []string{w.maths, w.home, w.member("bd", "foundation_board")} {
		w.refused(w.call(who, "GET", list, ""), 403, "forbidden")
	}

	// Pages of the pupil say nothing of it, and logs name records, never the pupil or the ground.
	record := w.call(w.head, "GET", "/affairs/pupils/"+w.students["a1"].String()+"/record", "")
	w.must(record, 200)
	if body := record.Body.String(); strings.Contains(body, "Pemegang KIP") || strings.Contains(body, "450000") || strings.Contains(body, id) || strings.Contains(body, other) {
		t.Error("the pupil's record tells of aid")
	}
	checkAidAudit(t, w, id, other)
}

func checkAidAudit(t *testing.T, w reportWorld, id, other string) {
	t.Helper()
	ctx := tenancy.With(t.Context(), tenancy.Scope{Unit: w.unit, Subject: w.head})
	const private = "Pemegang KIP|450000|0012345678|Siswa a1"
	err := db.InTenantTx(ctx, w.app(), "check aid audit", func(tx db.TenantTx) error {
		var total, firstCreate, secondCreate, updates, leaked int
		if err := tx.QueryRow(ctx, `SELECT
 count(*) FILTER (WHERE action LIKE 'affairs.aid.%' OR target_type='affairs.aid_record'),
 count(*) FILTER (WHERE action='affairs.aid.create' AND target_type='affairs.aid_record' AND target_id=$1),
 count(*) FILTER (WHERE action='affairs.aid.create' AND target_type='affairs.aid_record' AND target_id=$2),
 count(*) FILTER (WHERE action='affairs.aid.update' AND target_type='affairs.aid_record' AND target_id=$1),
 count(*) FILTER (WHERE changes::text ~ $3 OR note ~ $3 OR
    ((action LIKE 'affairs.aid.%' OR target_type='affairs.aid_record') AND
     (target_id=$4 OR changes::text LIKE '%'||$4::text||'%' OR note LIKE '%'||$4::text||'%')))
 FROM audit.entry`, id, other, private, w.students["a1"]).Scan(&total, &firstCreate, &secondCreate, &updates, &leaked); err != nil {
			return err
		}
		if total != 4 || firstCreate != 1 || secondCreate != 1 || updates != 2 || leaked != 0 {
			t.Errorf("audit writes: total %d, creates %d/%d, first record updates %d, disclosures %d", total, firstCreate, secondCreate, updates, leaked)
		}
		var reads, exact, pupil int
		if err := tx.QueryRow(ctx, `SELECT count(*),
 count(*) FILTER (WHERE operation='listAidRecords' AND purpose='view' AND target_type='affairs.aid_record'
    AND target_count=2 AND cardinality(target_ids)=2 AND target_ids @> ARRAY[$1::uuid,$2::uuid]),
 count(*) FILTER (WHERE $3=ANY(target_ids))
 FROM audit.read_entry WHERE operation='listAidRecords' OR target_type='affairs.aid_record'`, id, other, w.students["a1"]).Scan(&reads, &exact, &pupil); err != nil {
			return err
		}
		if reads != 1 || exact != 1 || pupil != 0 {
			t.Errorf("register reads: %d, exact pairs %d, pupil references %d", reads, exact, pupil)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, text := range strings.Split(private, "|") {
		if strings.Contains(w.logs.String(), text) {
			t.Error("private aid data reached the log")
		}
	}
}
