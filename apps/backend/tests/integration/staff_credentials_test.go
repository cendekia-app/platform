//go:build integration

package integration

import (
	"fmt"
	"strings"
	"sync"
	"testing"
)

func TestStaffCredentials(t *testing.T) {
	t.Parallel()
	w := newStaffOffice(t)
	a, b := w.staff["maths"].String(), w.staff["homeroom_a"].String()
	path := func(id string) string { return "/hr/employees/" + id + "/credentials" }
	link := func(id string) string {
		return fmt.Sprintf(`{"kind":"superior","superiorId":"%s","startsOn":"2027-03-01"}`, id)
	}
	w.refused(w.call(w.put(w.maths, path(a), 1, link(b))), 403, "forbidden")
	w.refused(w.call(w.put(w.operator, path(a), 1, link(a))), 409, "hr-circle")
	w.must(w.call(w.put(w.operator, path(a), 1, link(b))), 200)
	w.refused(w.call(w.put(w.operator, path(b), 1, link(a))), 409, "hr-circle")
	for day, want := range map[string]bool{"2027-02-28": false, "2027-03-01": true} {
		found := false
		for _, r := range rows(w.must(w.call(w.head, "GET", "/hr/chart?on="+day, ""), 200), "items") {
			if r["staffId"] == a {
				found = true
				if (r["superiorId"] == b) != want {
					t.Error("wrong reporting line", day)
				}
			}
		}
		if !found {
			t.Error("missing teacher", day)
		}
	}
	const list = "/hr/credentials"
	w.refused(w.call(w.maths, "GET", list+"?staffId="+b, ""), 404, "not-found")
	for _, kind := range []string{"health", "employment"} {
		body := fmt.Sprintf(`{"kind":"%s","startsOn":"2027-03-01","endsOn":"2027-03-31","number":"DEMO123456"}`, kind)
		saved := w.must(w.call(w.put(w.operator, path(a), 1, body)), 200)
		if saved["masked"] != "****3456" || saved["number"] != nil {
			t.Error("expected a masked membership")
		}
		w.refused(w.call(w.put(w.operator, path(a), 1, body)), 412, "version-conflict")
		w.refused(w.call(w.put(w.operator, path(a), 1, strings.Replace(body, "03-01", "03-31", 1))), 409, "hr-period-conflict")
		one := list + "/" + saved["id"].(string)
		w.refused(w.call(w.home, "GET", one, ""), 404, "not-found")
		if w.must(w.call(w.maths, "GET", one, ""), 200)["number"] != "DEMO123456" {
			t.Error("wrong membership")
		}
	}
	if len(rows(w.must(w.call(w.maths, "GET", list, ""), 200), "items")) != 3 {
		t.Error("missing periods")
	}
	if w.count(`SELECT count(*) FROM hr.credential WHERE unit_id=$1 AND sealed IS NOT NULL AND position('DEMO123456'::bytea in sealed)=0`, w.unit) != 2 {
		t.Error("missing sealed numbers")
	}
	if w.count(`SELECT count(*) FROM audit.entry WHERE unit_id=$1 AND action='hr.credential.update'`, w.unit) != 3 {
		t.Error("missing writes")
	}
	if w.count(`SELECT count(*) FROM audit.read_entry WHERE unit_id=$1 AND operation='readStaffNumber'`, w.unit) != 2 {
		t.Error("missing reads")
	}
	if w.count(`SELECT count(*) FROM audit.read_entry WHERE unit_id=$1 AND operation='getStaffCredentials'`, w.unit) != 1 {
		t.Error("missing masked read")
	}
	if w.count(`SELECT count(*) FROM audit.entry e WHERE unit_id=$1 AND to_jsonb(e)::text LIKE '%DEMO123456%'`, w.unit) != 0 {
		t.Error("membership number in audit")
	}
}

// AC-008: the office can close a line after the superior has left, and cannot give anyone that superior again.
func TestClosingTheLineOfASuperiorWhoLeft(t *testing.T) {
	t.Parallel()
	w := newStaffOffice(t)
	left := w.staff["homeroom_a"]
	path := "/hr/employees/" + w.staff["maths"].String() + "/credentials"
	line := func(more string) string {
		return fmt.Sprintf(`{"kind":"superior","superiorId":"%s",%s}`, left, more)
	}
	w.must(w.call(w.put(w.operator, path, 1, line(`"startsOn":"2027-01-04"`))), 200)
	w.exec(`UPDATE people.staff_assignment SET ends_on=starts_on WHERE staff_id=$1`, left)
	w.must(w.call(w.put(w.operator, path, 2, line(`"startsOn":"2027-01-04","endsOn":"2027-01-29"`))), 200)
	w.refused(w.call(w.put(w.operator, path, 1, line(`"startsOn":"2027-02-01"`))), 404, "not-found")
	held := rows(w.must(w.call(w.operator, "GET", "/hr/credentials?staffId="+w.staff["maths"].String(), ""), 200), "items")
	if len(held) != 1 || held[0]["endsOn"] != "2027-01-29" {
		t.Errorf("the closed line reads %v", held)
	}
}

func TestStaffCredentialRace(t *testing.T) {
	t.Parallel()
	w := newStaffOffice(t)
	ids := []string{w.staff["maths"].String(), w.staff["homeroom_a"].String()}
	var all sync.WaitGroup
	var codes [2]int
	for i, id := range ids {
		all.Go(func() {
			body := fmt.Sprintf(`{"kind":"superior","superiorId":"%s","startsOn":"2027-03-01"}`, ids[1-i])
			codes[i] = w.call(w.put(w.operator, "/hr/employees/"+id+"/credentials", 1, body)).Code
		})
	}
	all.Wait()
	if codes != [2]int{200, 409} && codes != [2]int{409, 200} {
		t.Fatalf("opposing reporting lines returned %v", codes)
	}
}
