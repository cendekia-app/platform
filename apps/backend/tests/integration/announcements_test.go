//go:build integration

package integration

import (
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type noticeWorld struct {
	reportWorld
	other, treasurer string
}

func newNoticeWorld(t *testing.T) noticeWorld {
	t.Helper()
	w := noticeWorld{reportWorld: reportWorld{savingsWorld: savingsWorldOn(t, nil, "communication")}}
	w.operator, w.head, w.home, w.other = w.subjects["operator"], w.principal("ketua"), w.subjects["homeroom_a"], w.subjects["homeroom_b"]
	w.treasurer = w.subjects["treasurer"]
	return w
}

func (w noticeWorld) on() {
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('communication.announcements',$1,true)`, w.unit)
}

func notice(audience, class string) string {
	if class != "" {
		class = `,"classGroupId":"` + class + `"`
	}
	return fmt.Sprintf(`{"title":"Rapat wali murid","body":"Senin pukul 08.00\nDi aula sekolah.","audience":"%s"%s}`, audience, class)
}

const notices = "/communication/announcements"

func (w noticeWorld) draft(who, audience, class string) string {
	w.t.Helper()
	return notices + "/" + w.id(w.must(w.call(who, "POST", notices, notice(audience, class)), 201)).String()
}

// sees counts what somebody reads in the list, and checks that the single read agrees.
func (w noticeWorld) sees(who, path string, want bool) {
	w.t.Helper()
	list := rows(w.must(w.call(who, "GET", notices, ""), 200), "items")
	listed := false
	for _, r := range list {
		listed = listed || strings.HasSuffix(path, fmt.Sprint(r["id"]))
	}
	rec := w.call(who, "GET", path, "")
	if listed != want || (rec.Code == 200) != want || !want && rec.Code != 404 {
		w.t.Errorf("listed %v, read %d, want %v", listed, rec.Code, want)
	}
}

func TestAnnouncementsAreOffByDefault(t *testing.T) {
	t.Parallel()
	w := newNoticeWorld(t)
	w.refused(w.call(w.operator, "GET", notices, ""), 403, "announcements-off")
}

// Spec 0034 AC-001 to AC-004.
func TestAnnouncementsReachTheirReaders(t *testing.T) {
	t.Parallel()
	w := newNoticeWorld(t)
	w.on()

	school := w.draft(w.operator, "school", "")
	w.sees(w.head, school, true)
	w.sees(w.treasurer, school, false)
	w.sees(w.home, school, false)
	w.must(w.write(w.operator, "PATCH", school, "", strings.Replace(notice("school", ""), "08.00", "09.00", 1)), 200)
	out := w.must(w.write(w.head, "POST", school, "/publish", ""), 200)
	if out["status"] != "published" || out["authorName"] == nil || !strings.Contains(fmt.Sprint(out["body"]), "09.00\nDi aula") {
		t.Errorf("published: %v", out)
	}
	for _, who := range []string{w.treasurer, w.home, w.other} {
		w.sees(who, school, true)
	}
	w.refused(w.write(w.operator, "PATCH", school, "", notice("school", "")), 409, "announcement-state")
	w.refused(w.write(w.operator, "POST", school, "/publish", ""), 409, "announcement-state")
	w.refused(w.call(w.operator, "POST", school+"/withdraw", `{"reason":"Salah tanggal"}`, "If-Match", `"1"`), 412, "version-conflict")
	for _, unexplained := range []string{`{}`, `{"reason":"     "}`, `{"reason":" ab  "}`} {
		w.refused(w.write(w.operator, "POST", school, "/withdraw", unexplained), 422, "validation-failed")
	}
	// Reading is not writing.
	if rec := w.call(w.treasurer, "POST", notices, notice("staff", "")); rec.Code != 403 {
		t.Errorf("a treasurer wrote an announcement: %d", rec.Code)
	}
	if got := w.must(w.call(w.home, "GET", school, ""), 200)["editable"]; got != false {
		t.Errorf("a homeroom teacher may edit the school's announcement: %v", got)
	}
	w.refused(w.write(w.home, "POST", school, "/withdraw", `{"reason":"Salah tanggal"}`), 403, "audience-forbidden")
	w.must(w.write(w.operator, "POST", school, "/withdraw", `{"reason":"Salah tanggal"}`), 200)
	w.sees(w.treasurer, school, false)
	w.sees(w.head, school, true)
	w.refused(w.write(w.operator, "POST", school, "/publish", ""), 409, "announcement-state")

	// A homeroom teacher writes to their own class only, and no colleague outside it reads that.
	a, b := w.classes["homeroom_a"].String(), w.classes["homeroom_b"].String()
	for _, body := range []string{notice("class", b), notice("school", ""), notice("staff", "")} {
		w.refused(w.call(w.home, "POST", notices, body), 403, "audience-forbidden")
	}
	w.refused(w.call(w.operator, "POST", notices, notice("class", value.NewID().String())), 422, "validation-failed")
	w.refused(w.call(w.operator, "POST", notices, notice("class", "")), 422, "validation-failed")
	class := w.draft(w.home, "class", a)
	if out := w.must(w.write(w.home, "POST", class, "/publish", ""), 200); out["classGroupName"] != "7A" {
		t.Errorf("class announcement: %v", out)
	}
	w.sees(w.head, class, true)
	w.sees(w.other, class, false)
	w.sees(w.treasurer, class, false)
	w.refused(w.write(w.home, "PATCH", class, "", notice("class", b)), 403, "audience-forbidden")

	// One submission, one draft; pages follow each other without a gap.
	send := func(body string) *httptest.ResponseRecorder {
		return w.call(w.operator, "POST", notices, body, "Idempotency-Key", "sekali")
	}
	first, again := send(notice("staff", "")), send(notice("staff", ""))
	if w.id(w.must(first, 201)) != w.id(w.must(again, 201)) || again.Header().Get("Idempotent-Replayed") != "true" {
		t.Errorf("a retry wrote another draft: %s", again.Body)
	}
	w.refused(send(strings.Replace(notice("staff", ""), "Rapat", "Libur", 1)), 422, "idempotency-key-reused")
	seen, cursor := map[string]bool{}, ""
	for range 5 {
		page := w.must(w.call(w.operator, "GET", notices+"?limit=1&cursor="+cursor, ""), 200)
		for _, r := range rows(page, "items") {
			seen[fmt.Sprint(r["id"])] = true
		}
		if page["nextCursor"] == nil {
			break
		}
		cursor = fmt.Sprint(page["nextCursor"])
	}
	if len(seen) != 3 {
		t.Errorf("pages show %d announcements, want 3", len(seen))
	}
	w.refused(w.call(w.operator, "GET", notices+"?cursor=abc", ""), 422, "invalid-cursor")
	toClass := func(id string) *httptest.ResponseRecorder {
		return w.call(w.head, "POST", notices, notice("class", id), "Idempotency-Key", "satu-kelas")
	}
	if first, again := w.must(toClass(a), 201), w.must(toClass(a), 201); first["id"] != again["id"] {
		t.Errorf("a retry wrote another class draft: %v", again)
	}
	w.refused(toClass(b), 422, "idempotency-key-reused")

	if n := w.count(`SELECT count(*) FROM audit.entry WHERE unit_id=$1 AND action LIKE 'communication.%'`, w.unit); n != 8 {
		t.Errorf("%d audit entries, want 8", n)
	}
	if n := w.count(`SELECT count(*) FROM audit.entry WHERE unit_id=$1 AND action LIKE 'communication.%' AND (changes::text LIKE '%Rapat%' OR changes::text LIKE '%Salah%' OR changes::text ILIKE '%redacted%')`, w.unit); n != 0 {
		t.Errorf("%d audit entries carry the text", n)
	}
	if strings.Contains(w.logs.String(), "Rapat wali murid") {
		t.Error("the log carries an announcement")
	}
	draft := w.draft(w.operator, "school", "")
	w.refused(w.write(w.operator, "POST", draft, "/withdraw", `{"reason":" ab  "}`), 422, "validation-failed")
}

// Spec 0034 AC-005: the database holds the text of a published announcement and hides it from other units.
func TestAnnouncementIsolation(t *testing.T) {
	t.Parallel()
	w := newNoticeWorld(t)
	w.on()
	path := w.draft(w.operator, "school", "")
	w.must(w.write(w.operator, "POST", path, "/publish", ""), 200)
	app, err := pgxpool.New(t.Context(), w.db.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	for unit, want := range map[string]int{w.unit.String(): 1, value.NewID().String(): 0} {
		tx, err := app.Begin(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		var seen int
		if _, err = tx.Exec(t.Context(), `SELECT set_config('app.unit_id',$1,true)`, unit); err == nil {
			err = tx.QueryRow(t.Context(), `SELECT count(*) FROM communication.announcement`).Scan(&seen)
		}
		if err != nil || seen != want {
			t.Errorf("a unit sees %d rows, want %d: %v", seen, want, err)
		}
		if want == 1 {
			if _, err = tx.Exec(t.Context(), `UPDATE communication.announcement SET body='lain'`); err == nil || !strings.Contains(err.Error(), "keeps its text") {
				t.Errorf("a published text changed: %v", err)
			}
		}
		_ = tx.Rollback(t.Context())
	}
	if _, err := app.Exec(t.Context(), `DELETE FROM communication.announcement`); err == nil || !strings.Contains(err.Error(), "permission denied") {
		t.Errorf("delete: %v", err)
	}
}
