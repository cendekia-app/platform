//go:build integration

package integration

import (
	"fmt"
	"strings"
	"testing"
)

// The aid register over HTTP: AC-009 and AC-011.
func TestAidRegister(t *testing.T) {
	t.Parallel()
	w := newAffairsWorld(t)
	w.exec(`UPDATE people.student SET nisn='0012345678' WHERE id=$1`, w.students["a1"])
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
		t.Errorf("proposal = %v, retry = %v", first, again["id"])
	}
	w.refused(w.call(w.post(w.operator, list, "one", proposal("a2", "kemendikdasmen", "2027"))), 422, "idempotency-key-reused")
	w.refused(w.call(w.post(w.operator, list, "two", proposal("a1", "kemendikdasmen", "2027"))), 422, "validation-failed")
	w.must(w.call(w.post(w.operator, list, "three", proposal("a1", "kemenag", "2027"))), 201)

	// An award carries its day and the exact amount; receipt and activation stay blank until reported.
	award := progress("awarded", `,"decidedOn":"2027-02-01","amount":450000`)
	w.refused(w.call(w.put(w.operator, list+"/"+id, 1, progress("awarded", `,"decidedOn":"2027-02-01"`))), 422, "validation-failed")
	w.refused(w.call(w.put(w.operator, list+"/"+id, 1, progress("declined", `,"decidedOn":"2027-02-01","amount":450000`))), 422, "validation-failed")
	saved := w.must(w.call(w.put(w.operator, list+"/"+id, 1, award)), 200)
	if saved["amount"] != float64(450000) || saved["activeOn"] != nil || saved["receivedOn"] != nil || saved["version"] != float64(2) {
		t.Errorf("award = %v", saved)
	}
	w.refused(w.call(w.put(w.operator, list+"/"+id, 1, award)), 412, "version-conflict")
	saved = w.must(w.call(w.put(w.operator, list+"/"+id, 2, progress("awarded", `,"decidedOn":"2027-02-01","amount":450000,"receivedOn":"2027-02-05"`))), 200)
	if saved["activeOn"] != nil || saved["receivedOn"] != "2027-02-05" {
		t.Errorf("a day was guessed: %v", saved)
	}

	// The principal reads and changes nothing; nobody else reads.
	if got := rows(w.must(w.call(w.head, "GET", list, ""), 200), "items"); len(got) != 2 {
		t.Errorf("principal reads %d records", len(got))
	}
	w.refused(w.call(w.put(w.head, list+"/"+id, 3, award)), 403, "forbidden")
	w.refused(w.call(w.post(w.head, list, "four", proposal("a2", "kemendikdasmen", "2027"))), 403, "forbidden")
	for _, who := range []string{w.maths, w.home, w.member("bd", "foundation_board")} {
		w.refused(w.call(who, "GET", list, ""), 403, "forbidden")
	}

	// Pages of the pupil say nothing of it, and logs name records, never the pupil or the ground.
	record := w.call(w.head, "GET", "/affairs/pupils/"+w.students["a1"].String()+"/record", "")
	if body := record.Body.String(); strings.Contains(body, "Pemegang KIP") || strings.Contains(body, "450000") {
		t.Errorf("the pupil's record tells of aid: %s", body)
	}
	if n := w.count(`SELECT count(*) FROM audit.entry WHERE target_type='affairs.aid_record' AND target_id=$1`, id); n != 3 {
		t.Errorf("%d audit entries for the record, want 3", n)
	}
	if n := w.count(`SELECT count(*) FROM audit.read_entry WHERE target_type='affairs.aid_record' AND $1=ANY(target_ids)`, id); n == 0 {
		t.Error("reads left no trace")
	}
	if n := w.count(`SELECT (SELECT count(*) FROM audit.entry WHERE action LIKE 'affairs.aid.%' AND (target_id=$1 OR changes::text LIKE '%'||$1::text||'%'))
 + (SELECT count(*) FROM audit.read_entry WHERE target_type='affairs.aid_record' AND $1=ANY(target_ids))`, w.students["a1"]); n != 0 {
		t.Errorf("%d audit rows of the register name the pupil", n)
	}
	w.tellsNothing("Pemegang KIP|450000|0012345678")
}
