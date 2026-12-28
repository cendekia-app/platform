//go:build integration

package integration

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/jpeg"
	"strings"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

const repairsPath = "/procurement/repairs"
const deskReport = `{"place":"Aula","issue":"Kipas macet","danger":false}`

func repairWorld(t *testing.T, buy bool) *supplyWorld {
	t.Helper()
	w := newSupplyWorld(t, buy, false)
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('procurement.repairs',$1,true)`, w.unit)
	w.openDoor()
	return w
}

func TestRepairWork(t *testing.T) {
	t.Parallel()
	w := repairWorld(t, false)
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, image.NewGray(image.Rect(0, 0, 12, 10)), nil); err != nil {
		t.Fatal(err)
	}
	photo := base64.StdEncoding.EncodeToString(buf.Bytes())
	form := fmt.Sprintf(`{"place":"Lab","issue":"Kaca pecah","danger":true,"photo":"%s"}`, photo)
	send := func(key, body string) value.ID {
		return w.id(w.must(w.post("homeroom_a", repairsPath, key, 0, body), 201))
	}
	wantProblem(t, w.post("homeroom_a", repairsPath, "bad", 0, strings.Replace(form, photo, "YWJj", 1)), 422, "repair-photo")
	id := send("emergency", form)
	if id != send("emergency", form) {
		t.Fatal("report repeated")
	}
	wantProblem(t, w.post("homeroom_a", repairsPath, "emergency", 0, deskReport), 422, "idempotency-conflict")
	send("ordinary", deskReport)
	path := repairsPath + "/" + id.String()
	assign := func(worker value.ID) string {
		return fmt.Sprintf(`{"workerId":"%s","due":"2027-03-03","urgent":false}`, worker)
	}
	wantProblem(t, w.post("operator", path+"/parts", "parts", 1, equipmentRequest), 403, "operations-off")
	if w.post("homeroom_a", path+"/assign", "deny", 1, assign(w.staff["homeroom_a"])).Code != 403 {
		t.Fatal("reporter assigns own work")
	}
	wantProblem(t, w.post("operator", path+"/assign", "staff", 1, assign(value.NewID())), 422, "goods-staff")
	w.race("operator", path+"/assign", assign(w.staff["homeroom_b"]), 1)
	if got := w.list("homeroom_b", repairsPath); len(got) != 1 || got[0]["danger"] != true {
		t.Fatal("assigned work scope")
	}
	w.must(w.teacher("homeroom_b", "GET", path+"/photos", ""), 200)
	w.must(w.post("operator", path+"/assign", "reassign", 2, assign(w.staff["operator"])), 201)
	wantProblem(t, w.teacher("homeroom_b", "GET", path+"/photos", ""), 404, "not-found")
	if len(w.list("homeroom_b", repairsPath)) != 0 {
		t.Fatal("old worker retains access")
	}
	plan := fmt.Sprintf(`{"place":"Kelas","issue":"Servis AC","workerId":"%s","due":"2027-03-01"}`, w.staff["operator"])
	w.must(w.post("operator", "/procurement/maintenance", "plan", 0, plan), 201)
	if got := w.list("principal", repairsPath); len(got) != 3 || got[0]["danger"] != true {
		t.Fatal("safety order")
	}
	finish := fmt.Sprintf(`{"result":"Kaca diganti","safe":false,"photo":"%s"}`, photo)
	wantProblem(t, w.post("operator", path+"/close", "check", 3, finish), 422, "operations-fields")
	finish = strings.Replace(finish, "false", "true", 1)
	w.must(w.post("operator", path+"/close", "done", 3, finish), 201)
	wantProblem(t, w.post("operator", path+"/close", "again", 4, finish), 409, "operations-state")
	photos := w.must(w.teacher("homeroom_a", "GET", path+"/photos", ""), 200)
	if photos["before"] == nil || photos["after"] == nil {
		t.Fatal("missing photo")
	}
	if n := w.count(`SELECT count(*) FROM notify.notification WHERE recipient_staff_id=$1 AND template='work_status' AND link_path='/procurement/repairs'`, w.staff["homeroom_a"]); n != 3 {
		t.Fatalf("reporter got %d notices", n)
	}
}

func TestRepairParts(t *testing.T) {
	t.Parallel()
	w := repairWorld(t, true)
	id := w.id(w.must(w.post("operator", repairsPath, "job", 0, deskReport), 201))
	path := repairsPath + "/" + id.String() + "/parts"
	wantProblem(t, w.post("operator", path, "parts", 1, equipmentRequest), 409, "purchase-policy")
	w.must(w.post("principal", "/procurement/rules", "rules", 0, policyForm), 201)
	for range 2 {
		w.must(w.post("operator", path, "parts", 1, equipmentRequest), 201)
	}
	p := w.list("operator", schoolRequests)
	if len(p) != 1 || p[0]["state"] != "pending" || p[0]["id"] != w.list("operator", repairsPath)[0]["purchaseId"] {
		t.Fatal("missing linked purchase")
	}
	wantProblem(t, w.post("operator", path, "more", 2, equipmentRequest), 409, "operations-state")
}

func TestRepairAccess(t *testing.T) {
	t.Parallel()
	w := newSupplyWorld(t, true, true)
	wantProblem(t, w.teacher("operator", "GET", repairsPath, ""), 403, "operations-off")
	if _, err := w.familyCount("a1", w.guardians["a1"], "SELECT count(*) FROM procurement.repair_revision"); err == nil || !strings.Contains(err.Error(), "42501") {
		t.Fatal("family can access photos")
	}
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('procurement.repairs',$1,true)`, w.unit)
	w.exec(`UPDATE entitlement.activation SET ends_on='2027-02-11' WHERE module='procurement' AND unit_id=$1`, w.unit)
	w.openDoor()
	w.must(w.teacher("operator", "GET", repairsPath, ""), 200)
	wantProblem(t, w.post("operator", repairsPath, "late", 0, deskReport), 403, "module-read-only")
}
