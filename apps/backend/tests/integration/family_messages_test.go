//go:build integration

package integration

import (
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

const (
	familyMessages  = "/communication/family/messages"
	teacherMessages = "/communication/guardian-messages"
)

// messageWorld is portalWorld with messages switched on. Its clock stands at Friday 12 February 2027, 10:00 in Jakarta.
func messageWorld(t *testing.T) *familyWorld {
	t.Helper()
	w := portalWorld(t)
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('communication.family_messages',$1,true)`, w.unit)
	w.openDoor()
	return w
}

// tell sends a guardian's message about child.
func (w *familyWorld) tell(user, child, text string, headers ...string) *httptest.ResponseRecorder {
	w.t.Helper()
	target := strings.Repeat("0", 64) // no inbox when the feature is off or nobody leads the class
	if rec := w.about(user, child, familyMessages); rec.Code == 200 {
		if conversation, ok := w.must(rec, 200)["conversation"].(string); ok {
			target = conversation
		}
	}
	body := fmt.Sprintf(`{"body":"%s","conversation":"%s"}`, text, target)
	return w.as(user, "POST", familyMessages, body, append(headers, tenancy.ChildHeader, w.students[child].String())...)
}

// teacher sends a staff member's own request through the door.
func (w *familyWorld) teacher(role, method, path, body string) *httptest.ResponseRecorder {
	w.t.Helper()
	return w.as(w.subjects[role], method, path, body, tenancy.Header, w.unit.String())
}

func (w *familyWorld) conversation(child string) string {
	return fmt.Sprintf("?studentId=%s&guardianId=%s", w.students[child], w.guardians[child])
}

func (w *familyWorld) answer(role, child, text string) *httptest.ResponseRecorder {
	w.t.Helper()
	return w.teacher(role, "POST", teacherMessages, fmt.Sprintf(`{"studentId":"%s","guardianId":"%s","body":"%s"}`, w.students[child], w.guardians[child], text))
}

// lead gives class to another teacher today, or to nobody.
func (w *familyWorld) lead(class string, staff any) {
	w.t.Helper()
	w.exec(`INSERT INTO roster.homeroom_assignment(id,unit_id,class_group_id,staff_id,effective_from,created_at,reason,recorded_by) VALUES($1,$2,$3,$4,'2027-02-12','2027-02-12T03:00:01Z',CASE WHEN $4::uuid IS NULL THEN 'staff_left' ELSE 'assigned' END,'test')`, value.NewID(), w.unit, w.classes[class], staff)
}

func texts(page map[string]any) string {
	items := rows(page, "items")
	out := make([]string, 0, len(items))
	for _, m := range items {
		out = append(out, fmt.Sprint(m["body"]))
	}
	return strings.Join(out, ",")
}

func TestFamilyMessagesAreOffByDefault(t *testing.T) {
	t.Parallel()
	w := portalWorld(t)
	wantProblem(t, w.about("ibu", "a1", familyMessages), 403, "messages-off")
	wantProblem(t, w.tell("ibu", "a1", "Halo"), 403, "messages-off")
	wantProblem(t, w.teacher("homeroom_a", "GET", "/communication/guardian-threads", ""), 403, "messages-off")
}

// AC-001 of spec 0037: the evening message waits for the morning, the answer does not.
func TestGuardianMessageWaitsForServiceHours(t *testing.T) {
	t.Parallel()
	w := messageWorld(t)
	w.clock.now = time.Date(2027, 2, 12, 12, 30, 0, 0, time.UTC) // Friday 19:30
	sent := w.must(w.tell("ibu", "a1", "Izin bertanya, Bu"), 201)
	if sent["reachesAt"] != "2027-02-15T00:00:00Z" && sent["reachesAt"] != "2027-02-15T07:00:00+07:00" {
		t.Errorf("reaches the teacher at %v, want Monday 07:00", sent["reachesAt"])
	}
	inbox := w.must(w.about("ibu", "a1", familyMessages), 200)
	if texts(inbox) != "Izin bertanya, Bu" || inbox["teacherName"] != "Staf homeroom_a" || inbox["new"] != false {
		t.Errorf("the guardian's own side %v", inbox)
	}
	hours := inbox["serviceHours"].(map[string]any)
	if hours["opensAt"] != "07:00" || hours["closesAt"] != "16:00" || hours["timeZone"] != "Asia/Jakarta" {
		t.Errorf("service hours %v", hours)
	}
	held := func(want int, text string) {
		t.Helper()
		if got := rows(w.must(w.teacher("homeroom_a", "GET", "/communication/guardian-threads", ""), 200), "items"); len(got) != want {
			t.Errorf("%d conversations, want %d: %v", len(got), want, got)
		}
		if got := texts(w.must(w.teacher("homeroom_a", "GET", teacherMessages+w.conversation("a1"), ""), 200)); got != text {
			t.Errorf("the teacher reads %q, want %q", got, text)
		}
	}
	held(0, "")
	w.clock.now = time.Date(2027, 2, 14, 23, 59, 59, 0, time.UTC) // Monday 06:59:59
	held(0, "")
	w.clock.now = w.clock.now.Add(time.Second)
	held(1, "Izin bertanya, Bu")
	thread := rows(w.must(w.teacher("homeroom_a", "GET", "/communication/guardian-threads", ""), 200), "items")[0]
	if thread["studentName"] != "Siswa a1" || thread["guardianName"] != "Wali a1" || thread["classGroupName"] != "7A" || thread["new"] != true {
		t.Errorf("conversation in the list %v", thread)
	}
	w.clock.now = w.clock.now.Add(12 * time.Hour) // Monday 19:00
	w.must(w.answer("homeroom_a", "a1", "Silakan, Bu"), 201)
	inbox = w.must(w.about("ibu", "a1", familyMessages), 200)
	if texts(inbox) != "Silakan, Bu,Izin bertanya, Bu" || inbox["new"] != true {
		t.Errorf("the answer %v", inbox)
	}
	if n := w.count(`SELECT count(*) FROM audit.entry WHERE unit_id=$1 AND action='communication.message.create' AND actor_kind='guardian' AND changes::text NOT LIKE '%Izin%'`, w.unit); n != 1 {
		t.Errorf("%d entries for the guardian's message", n)
	}
	if n := w.count(`SELECT count(*) FROM audit.read_entry WHERE unit_id=$1 AND operation='listGuardianMessages' AND target_ids=ARRAY[$2::uuid]`, w.unit, w.students["a1"]); n != 3 {
		t.Errorf("%d readings by the teacher logged, want 3", n)
	}
}

func TestGuardianMessageNeedsAnOpening(t *testing.T) {
	t.Parallel()
	w := messageWorld(t)
	w.lead("homeroom_a", nil)
	wantProblem(t, w.tell("ibu", "a1", "Halo"), 409, "no-homeroom-teacher")
	if inbox := w.must(w.about("ibu", "a1", familyMessages), 200); inbox["teacherName"] != nil || inbox["serviceHours"] != nil {
		t.Errorf("a class without a teacher %v", inbox)
	}
	wantProblem(t, w.tell("lain", "b1", " \\n "), 422, "validation-failed")
}

// AC-002: a conversation lasts as long as the child is in the teacher's class and the guardian may see the child.
func TestConversationEnds(t *testing.T) {
	t.Parallel()
	talk := func(w *familyWorld) {
		w.must(w.tell("ibu", "a1", "Halo"), 201)
		w.must(w.answer("homeroom_a", "a1", "Halo juga"), 201)
	}
	ended := func(t *testing.T, w *familyWorld) {
		t.Helper()
		wantProblem(t, w.teacher("homeroom_a", "GET", teacherMessages+w.conversation("a1"), ""), 404, "conversation-not-found")
		wantProblem(t, w.answer("homeroom_a", "a1", "Masih di sana?"), 404, "conversation-not-found")
		if got := rows(w.must(w.teacher("homeroom_a", "GET", "/communication/guardian-threads", ""), 200), "items"); len(got) != 0 {
			t.Errorf("the ended conversation is listed: %v", got)
		}
	}
	t.Run("the child changes class", func(t *testing.T) {
		w := messageWorld(t)
		talk(w)
		w.exec(`UPDATE roster.placement SET class_group_id=$3 WHERE unit_id=$1 AND enrolment_id IN (SELECT id FROM roster.enrolment WHERE student_id=$2)`, w.unit, w.students["a1"], w.classes["homeroom_b"])
		ended(t, w)
		if inbox := w.must(w.about("ibu", "a1", familyMessages), 200); inbox["teacherName"] != "Staf homeroom_b" || texts(inbox) != "" {
			t.Errorf("the new conversation %v", inbox)
		}
		if got := texts(w.must(w.teacher("homeroom_b", "GET", teacherMessages+w.conversation("a1"), ""), 200)); got != "" {
			t.Errorf("the new teacher reads %q", got)
		}
	})
	t.Run("the teacher changes", func(t *testing.T) {
		w := messageWorld(t)
		talk(w)
		w.lead("homeroom_a", w.staff["teller"])
		ended(t, w)
		if inbox := w.must(w.about("ibu", "a1", familyMessages), 200); texts(inbox) != "" {
			t.Errorf("the guardian still reads %v", inbox)
		}
	})
	t.Run("consent ends", func(t *testing.T) {
		w := messageWorld(t)
		talk(w)
		w.consent("a1", w.guardians["a1"], w.unit, "withdrawn")
		ended(t, w)
		wantProblem(t, w.about("ibu", "a1", familyMessages), 404, "child-not-found")
	})
}

// AC-003 and AC-004: nobody else reads or writes, whatever their role.
func TestConversationIsPrivate(t *testing.T) {
	t.Parallel()
	w := messageWorld(t)
	w.must(w.tell("ibu", "a1", "Rahasia"), 201)
	w.subjects["principal"] = w.principal("kepala")
	for _, role := range []string{"principal", "operator", "treasurer", "teller"} {
		for _, path := range []string{"/communication/guardian-threads", teacherMessages + w.conversation("a1"), "/communication/guardian-contacts?studentId=" + w.students["a1"].String()} {
			if rec := w.teacher(role, "GET", path, ""); rec.Code != 403 {
				t.Errorf("%s gets %d from %s", role, rec.Code, path)
			}
		}
	}
	wantProblem(t, w.teacher("homeroom_b", "GET", teacherMessages+w.conversation("a1"), ""), 404, "conversation-not-found")
	wantProblem(t, w.answer("homeroom_b", "a1", "Halo"), 404, "conversation-not-found")
	wantProblem(t, w.about("lain", "a1", familyMessages), 404, "child-not-found")
	if inbox := w.must(w.about("lain", "b1", familyMessages), 200); texts(inbox) != "" {
		t.Errorf("another family reads %v", inbox)
	}

	mother := w.guardians["a1"]
	father := w.guardian("a1", w.unit) // not in the portal yet
	contacts := func() []map[string]any {
		return rows(w.must(w.teacher("homeroom_a", "GET", "/communication/guardian-contacts?studentId="+w.students["a1"].String(), ""), 200), "items")
	}
	if got := contacts(); len(got) != 1 || got[0]["guardianId"] != mother.String() {
		t.Errorf("contacts %v, want the mother only", got)
	}
	wantProblem(t, w.answer("homeroom_a", "a1", "Halo"), 404, "conversation-not-found")
	w.idp.email["ayah"] = "ayah@example.test"
	w.must(w.accept("ayah", w.invite(father, "ayah@example.test", w.unit), familyPIN), 200)
	if got := contacts(); len(got) != 2 {
		t.Errorf("contacts %v, want both parents", got)
	}
	if inbox := w.must(w.about("ayah", "a1", familyMessages), 200); texts(inbox) != "" || inbox["new"] != false {
		t.Errorf("the father reads the mother's conversation: %v", inbox)
	}
	if n, err := w.familyCount("a1", father, `SELECT count(*) FROM communication.guardian_message`); err != nil || n != 0 {
		t.Errorf("the database gives the father %d messages, %v", n, err)
	}
	if n, err := w.familyCount("a1", mother, `SELECT count(*) FROM communication.guardian_message`); err != nil || n != 1 {
		t.Errorf("the database gives the mother %d messages, %v", n, err)
	}
	if n, err := w.familyCount("a1", father, `SELECT count(*) FROM communication.message_submission`); err != nil || n != 0 {
		t.Errorf("the database gives the other guardian %d receipts, %v", n, err)
	}
	for _, sql := range []string{
		`SELECT count(teacher_seen_at) FROM communication.guardian_thread`,
		`WITH x AS (UPDATE communication.guardian_message SET body='lain' RETURNING 1) SELECT count(*) FROM x`,
		`WITH x AS (DELETE FROM communication.guardian_message RETURNING 1) SELECT count(*) FROM x`,
	} {
		if _, err := w.familyCount("a1", mother, sql); err == nil || !strings.Contains(err.Error(), "42501") {
			t.Errorf("%s: %v, want permission denied", sql, err)
		}
	}
}

// familyCount runs sql as the database role of a guardian's request.
func (w *familyWorld) familyCount(child string, guardian value.ID, sql string) (int, error) {
	w.t.Helper()
	return w.scopedCount(tenancy.Scope{Subject: "x", Unit: w.unit, Foundation: w.foundation, Child: w.students[child], ChildClass: w.classes["homeroom_a"], Guardian: guardian, Write: true}, sql)
}

// scopedCount runs sql as the application does for a request with this scope.
func (w *familyWorld) scopedCount(scope tenancy.Scope, sql string) (n int, err error) {
	w.t.Helper()
	pool, err := pgxpool.New(w.t.Context(), w.db.AppURL)
	if err != nil {
		w.t.Fatal(err)
	}
	defer pool.Close()
	ctx := tenancy.With(w.t.Context(), scope)
	err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(ctx, tx); err != nil {
			return err
		}
		return tx.QueryRow(ctx, sql).Scan(&n)
	})
	return n, err
}

// AC-005: one message per key, and what is new for each side.
func TestMessagesOnceAndNew(t *testing.T) {
	t.Parallel()
	w := messageWorld(t)
	first := w.must(w.tell("ibu", "a1", "Halo", "Idempotency-Key", "satu"), 201)
	again := w.tell("ibu", "a1", "Halo", "Idempotency-Key", "satu")
	if out := w.must(again, 201); out["id"] != first["id"] || again.Header().Get("Idempotent-Replayed") != "true" {
		t.Errorf("a repeated send %v", out)
	}
	wantProblem(t, w.tell("ibu", "a1", "Lain", "Idempotency-Key", "satu"), 422, "idempotency-key-reused")
	wantProblem(t, w.tell("ibu", "a1", " Halo ", "Idempotency-Key", "satu"), 422, "idempotency-key-reused")

	isNew := func() any {
		return rows(w.must(w.teacher("homeroom_a", "GET", "/communication/guardian-threads", ""), 200), "items")[0]["new"]
	}
	seen := func(until any) {
		t.Helper()
		body := fmt.Sprintf(`{"studentId":"%s","guardianId":"%s","until":"%v"}`, w.students["a1"], w.guardians["a1"], until)
		w.must(w.teacher("homeroom_a", "POST", teacherMessages+"/seen", body), 204)
	}
	w.clock.now = w.clock.now.Add(time.Minute)
	w.must(w.tell("ibu", "a1", "Satu lagi"), 201)
	seen(first["reachesAt"])
	if isNew() != true {
		t.Error("a message that arrived while the teacher was reading counts as read")
	}
	seen("2099-01-01T00:00:00Z")
	if isNew() != false {
		t.Error("the conversation is still new after reading")
	}
	w.clock.now = w.clock.now.Add(time.Minute)
	w.must(w.tell("ibu", "a1", "Dan ini"), 201)
	if isNew() != true {
		t.Error("a mark in the future hides later messages")
	}

	reply := w.must(w.answer("homeroom_a", "a1", "Baik"), 201)
	page := w.must(w.about("ibu", "a1", familyMessages+"?limit=1"), 200)
	if page["new"] != true || texts(page) != "Baik" {
		t.Errorf("first page %v", page)
	}
	if older := w.must(w.about("ibu", "a1", familyMessages+"?limit=3&cursor="+fmt.Sprint(page["nextCursor"])), 200); texts(older) != "Dan ini,Satu lagi,Halo" || older["nextCursor"] != nil {
		t.Errorf("older messages %v", older)
	}
	w.must(w.as("ibu", "POST", familyMessages+"/seen", fmt.Sprintf(`{"until":"%v"}`, reply["reachesAt"]), tenancy.ChildHeader, w.students["a1"].String()), 204)
	if page := w.must(w.about("ibu", "a1", familyMessages), 200); page["new"] != false {
		t.Errorf("still new for the guardian: %v", page)
	}
	if rec := w.teacher("homeroom_a", "GET", teacherMessages+w.conversation("a1"), ""); strings.Contains(strings.ToLower(rec.Body.String()), "seen") {
		t.Errorf("the teacher learns what the guardian read: %s", rec.Body)
	}
}

// AC-006: one opening per guardian, and a number for whoever may change the text.
func TestAnnouncementOpenings(t *testing.T) {
	t.Parallel()
	w := portalWorld(t)
	const path = "/communication/announcements"
	post := func(audience, class string) string {
		body := fmt.Sprintf(`{"title":"Libur sekolah","body":"Isi","audience":"%s"%s}`, audience, class)
		id := w.id(w.must(w.teacher("operator", "POST", path, body), 201)).String()
		w.must(w.as(w.subjects["operator"], "POST", path+"/"+id+"/publish", "", tenancy.Header, w.unit.String(), "If-Match", `"1"`), 200)
		return id
	}
	school, staff := post("school", ""), post("staff", "")
	other := post("class", `,"classGroupId":"`+w.classes["homeroom_b"].String()+`"`)
	open := func(user, child, id string) *httptest.ResponseRecorder {
		return w.as(user, "POST", "/communication/family/announcements/"+id+"/open", "", tenancy.ChildHeader, w.students[child].String())
	}
	for _, by := range [][2]string{{"ibu", "a1"}, {"ibu", "a1"}, {"lain", "b1"}} {
		w.must(open(by[0], by[1], school), 204)
	}
	wantProblem(t, open("ibu", "a1", staff), 404, "not-found")
	wantProblem(t, open("ibu", "a1", other), 404, "not-found")
	wantProblem(t, open("ibu", "b1", school), 404, "child-not-found")
	opened := map[string]any{}
	for _, a := range rows(w.must(w.about("lain", "b1", "/communication/family/announcements"), 200), "items") {
		opened[fmt.Sprint(a["id"])] = a["opened"]
	}
	if opened[school] != true || opened[other] != false {
		t.Errorf("opened %v", opened)
	}
	if got := w.must(w.teacher("operator", "GET", path+"/"+school, ""), 200)["openedBy"]; got != float64(2) {
		t.Errorf("opened by %v guardians, want 2", got)
	}
	if got := w.must(w.teacher("homeroom_a", "GET", path+"/"+school, ""), 200)["openedBy"]; got != nil {
		t.Errorf("a colleague sees %v", got)
	}
	if got := w.must(w.teacher("operator", "GET", path+"/"+staff, ""), 200)["openedBy"]; got != nil {
		t.Errorf("a text for the staff counts guardians: %v", got)
	}
}

// A lost response must never redirect a message to the next homeroom teacher.
func TestGuardianMessageRetryAfterReassignment(t *testing.T) {
	t.Parallel()
	for _, change := range []string{"teacher", "class"} {
		t.Run(change, func(t *testing.T) {
			w := messageWorld(t)
			inbox := w.must(w.about("ibu", "a1", familyMessages), 200)
			send := func(key, text string) *httptest.ResponseRecorder {
				body := fmt.Sprintf(`{"body":"%s","conversation":"%s"}`, text, inbox["conversation"])
				return w.as("ibu", "POST", familyMessages, body, "Idempotency-Key", key, tenancy.ChildHeader, w.students["a1"].String())
			}
			first := w.must(send("same", "Halo"), 201)
			if change == "teacher" {
				w.lead("homeroom_a", w.staff["teller"])
			} else {
				w.exec(`UPDATE roster.placement SET class_group_id=$3 WHERE unit_id=$1 AND enrolment_id IN (SELECT id FROM roster.enrolment WHERE student_id=$2)`, w.unit, w.students["a1"], w.classes["homeroom_b"])
			}
			again := send("same", "Halo")
			if got := w.must(again, 201); got["id"] != first["id"] || again.Header().Get("Idempotent-Replayed") != "true" {
				t.Error("the retry did not return the original receipt")
			}
			if got := texts(w.must(w.about("ibu", "a1", familyMessages), 200)); got != "" {
				t.Error("a retried message reached the new conversation")
			}
			wantProblem(t, send("same", "Lain"), 422, "idempotency-key-reused")
			wantProblem(t, send("other", "Halo"), 404, "conversation-not-found")
			if n := w.count(`SELECT count(*) FROM communication.guardian_thread WHERE unit_id=$1`, w.unit); n != 1 {
				t.Errorf("%d conversations, want one", n)
			}
			if n := w.count(`SELECT count(*) FROM audit.entry WHERE unit_id=$1 AND action='communication.message.create'`, w.unit); n != 1 {
				t.Errorf("%d message audits, want one", n)
			}
			w.must(w.tell("ibu", "a1", "Selamat pagi", "Idempotency-Key", "other"), 201)
		})
	}
}

func TestGuardianMessageKeyExpires(t *testing.T) {
	t.Parallel()
	w := messageWorld(t)
	first := w.must(w.tell("ibu", "a1", "Halo", "Idempotency-Key", "same"), 201)
	w.clock.now = w.clock.now.Add(7*24*time.Hour - time.Second)
	wantProblem(t, w.tell("ibu", "a1", "Lain", "Idempotency-Key", "same"), 422, "idempotency-key-reused")
	w.clock.now = w.clock.now.Add(time.Second)
	if next := w.must(w.tell("ibu", "a1", "Lain", "Idempotency-Key", "same"), 201); next["id"] == first["id"] {
		t.Error("a key can be used again after seven days")
	}
}
