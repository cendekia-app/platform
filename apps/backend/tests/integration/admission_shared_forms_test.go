//go:build integration

package integration

import (
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// AC-004 of 0059: the office shares the form of a wave, the schools of the foundation start from it, and another foundation sees nothing.
func TestTheOfficeSharesAForm(t *testing.T) {
	t.Parallel()
	w := newCentralWorld(t, newFamilyWorld(t, "admission"))
	w.unit = w.next
	made := w.must(w.call(w.operator, "POST", "/admission/intakes", strings.TrimSuffix(w.wave("Umum", false), "}")+`,"track":"Zonasi","information":"Uang pangkal Rp 1.500.000",`+askingForm+`}`), 201)
	const list = "/admission/shared-forms"
	forms := func(unit value.ID) []map[string]any {
		t.Helper()
		w.unit = unit
		return rows(w.must(w.call(w.operator, "GET", list, ""), 200), "items")
	}
	share := func(shared bool) string { return fmt.Sprintf(`{"schoolId":"%s","shared":%t}`, w.next, shared) }
	draft := list + "/" + made["id"].(string)
	w.unit = w.office
	w.refused(w.call(w.operator, "PUT", draft, share(true)), 404, "not-found") // a draft still changes
	w.unit = w.next
	w.must(w.call(w.head, "POST", "/admission/intakes/"+made["id"].(string)+"/open", "", "If-Match", match(made)), 200)

	if all := forms(w.office); len(all) != 3 || all[0]["shared"] != false || all[0]["schoolName"] != "SMP Contoh" {
		t.Errorf("the office can share %v", all)
	}
	if none := forms(w.origin); len(none) != 0 {
		t.Errorf("a school sees forms nobody shared: %v", none)
	}
	w.unit = w.next
	w.refused(w.call(w.operator, "PUT", draft, share(true)), 409, "not-the-office")
	w.unit = w.office
	w.refused(w.call(w.head, "PUT", draft, share(true)), 403, "forbidden")
	w.refused(w.call(w.operator, "PUT", draft, strings.Replace(share(true), w.next.String(), w.origin.String(), 1)), 404, "not-found")
	for range 2 { // sharing twice is sharing
		w.must(w.call(w.operator, "PUT", draft, share(true)), 200)
	}
	got := forms(w.origin)
	if len(got) != 1 || got[0]["id"] != made["id"] || got[0]["track"] != "Zonasi" || got[0]["information"] != nil || mustJSON(t, got[0]["form"]) != mustJSON(t, made["form"]) {
		t.Fatalf("a school of the foundation reads %v", got)
	}

	stranger, unit := value.NewID().String(), value.NewID()
	w.exec(`INSERT INTO org.foundation(id,name) VALUES($1,'Yayasan Lain')`, unit)
	w.exec(`INSERT INTO org.institution(id,name,foundation_id) VALUES($1,'Lembaga Lain',$1)`, unit)
	w.exec(`INSERT INTO org.unit(id,name,institution_id,level) VALUES($1,'SMP Lain',$1,'smp')`, unit)
	w.exec(`INSERT INTO entitlement.activation(id,agreement_id,unit_id,module,starts_on,ends_on,created_by)
 SELECT gen_random_uuid(),agreement_id,$1,module,starts_on,ends_on,created_by FROM entitlement.activation WHERE unit_id=$2`, unit, w.origin)
	w.exec(`INSERT INTO auth.account(id,clerk_user_id,kind,staff_id,foundation_id) VALUES ($1,'stranger','staff',$2,$2)`, stranger, unit)
	w.exec(`INSERT INTO access.membership(unit_id,account_id,foundation_id,read_only) VALUES ($1,$2,$1,false)`, unit, stranger)
	w.exec(`INSERT INTO access.membership_role(unit_id,account_id,role) VALUES ($1,$2,'operator')`, unit, stranger)
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('admission.central',$1,true)`, unit)
	w.unit = unit
	if theirs := rows(w.must(w.call(stranger, "GET", list, ""), 200), "items"); len(theirs) != 0 {
		t.Errorf("another foundation reads %v", theirs)
	}

	w.unit = w.office
	w.must(w.call(w.operator, "PUT", draft, share(false)), 200)
	if left := forms(w.origin); len(left) != 0 {
		t.Errorf("the school still sees %v", left)
	}
	if n := w.count(`SELECT count(*) FROM audit.entry WHERE target_type='admission.shared_form'`); n != 2 {
		t.Errorf("%d audit events", n)
	}
}

// AC-002 of 0059 (FR-022): free seats go to another track of the wave, with a reason and never twice.
func TestSeatsMoveBetweenTracks(t *testing.T) {
	t.Parallel()
	w := newCentralWorld(t, newFamilyWorld(t, "admission"))
	w.unit = w.next
	track := func(name, track string) string {
		t.Helper()
		made := w.must(w.call(w.operator, "POST", "/admission/intakes", strings.TrimSuffix(w.wave(name, false), "}")+`,"track":"`+track+`"}`), 201)
		return w.must(w.call(w.head, "POST", "/admission/intakes/"+made["id"].(string)+"/open", "", "If-Match", match(made)), 200)["id"].(string)
	}
	read := func(id string) map[string]any {
		t.Helper()
		return w.must(w.call(w.operator, "GET", "/admission/intakes/"+id, ""), 200)
	}
	from, to, other := track("Gelombang 1", "Zonasi"), track("Gelombang 1", "Prestasi"), track("Gelombang 2", "Prestasi")
	move := func(to string, seats int, reason string) string {
		return fmt.Sprintf(`{"toIntakeId":"%s","seats":%d,"reason":"%s"}`, to, seats, reason)
	}
	path, version := "/admission/intakes/"+from+"/seats", match(read(from))
	w.refused(w.call(w.operator, "POST", path, move(to, 2, "Zonasi sepi"), "If-Match", version), 403, "forbidden")
	w.refused(w.call(w.head, "POST", path, move(other, 2, "Zonasi sepi"), "If-Match", version), 422, "validation-failed")
	w.refused(w.call(w.head, "POST", path, move(from, 2, "Zonasi sepi"), "If-Match", version), 422, "validation-failed")
	w.refused(w.call(w.head, "POST", path, move(to, 2, " "), "If-Match", version), 422, "validation-failed")
	w.refused(w.call(w.head, "POST", path, move(to, 5, "Zonasi sepi"), "If-Match", version), 409, "no-seat-to-move")
	w.refused(w.call(w.head, "POST", path, move(value.NewID().String(), 1, "Zonasi sepi"), "If-Match", version), 404, "not-found")

	// Two principals move at once, in opposite directions and with the versions they read.
	codes := make([]int, 2)
	var office sync.WaitGroup
	back := match(read(to))
	for n, call := range []struct{ at, to, version string }{{from, to, version}, {to, from, back}} {
		one := *w.savingsWorld
		office.Go(func() {
			codes[n] = one.call(w.head, "POST", "/admission/intakes/"+call.at+"/seats", move(call.to, 2, "Zonasi sepi"), "If-Match", call.version).Code
		})
	}
	office.Wait()
	if codes[0]+codes[1] != 200+412 {
		t.Errorf("two moves at once: %v", codes)
	}
	a, b := read(from), read(to)
	if number(a, "seats")+number(b, "seats") != 10 || number(a, "seats") == number(b, "seats") {
		t.Errorf("seats %v and %v", a["seats"], b["seats"])
	}
	history := rows(a, "seatMoves")
	if len(history) != 1 || number(history[0], "seats") != number(a, "seats")-5 || history[0]["track"] != "Prestasi" || history[0]["reason"] != "Zonasi sepi" || history[0]["by"].(map[string]any)["name"] == nil {
		t.Errorf("the history of the track: %v", history)
	}
	if n := w.count(`SELECT count(*) FROM admission.seat_move`); n != 1 {
		t.Errorf("%d moves kept", n)
	}
}
