//go:build integration

package integration

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/server"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/billing"
	"github.com/cendekia-app/platform/apps/backend/modules/notify"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

const (
	questionsPath = "/billing/questions"
	ticketsPath   = "/billing/console/support-tickets"
)

// questionWorld is a school whose staff ask, and somebody at Cendekia who answers.
type questionWorld struct {
	*studentWorld
	cendekia http.Handler
	staffer  value.ID
}

func newQuestionWorld(t *testing.T) *questionWorld {
	t.Helper()
	w := &questionWorld{studentWorld: newStudentWorld(t), staffer: value.NewID()}
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('billing.support_questions',$1,true)`, w.unit)
	w.openDoor()
	w.subjects["principal"] = w.principal("kepala")
	w.exec(`INSERT INTO access.console_member(account_id,created_by) VALUES($1,$1)`, w.staffer)
	cfg := testConfig(w.db.AppURL)
	cfg.ConsoleDatabaseURL = w.db.ConsoleURL
	signIn := server.Middleware(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(rw, r.WithContext(tenancy.WithConsoleIdentity(tenancy.WithSubject(r.Context(), w.staffer.String()))))
		})
	})
	// Without the module that signs people in, the middleware above says who calls.
	a := fx.New(fx.NopLogger, app.Kernel(t.Context(), cfg, slog.New(slog.DiscardHandler)), access.Module, audit.Module, billing.Module, org.Module, people.Module,
		app.Handler(&w.cendekia), fx.Replace(fx.Annotate(w.clock, fx.As(new(value.Clock)))), fx.Supply(fx.Annotated{Group: "api_middleware", Target: signIn}))
	if err := a.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = a.Stop(context.Background()) })
	return w
}

func (w *questionWorld) modules() []fx.Option {
	mods := make([]fx.Option, 0, len(servingModules)+7) // deliver adds four
	mods = append(mods, fx.NopLogger, modules.BindRelations, fx.Replace(fx.Annotate(w.clock, fx.As(new(value.Clock)))))
	for _, m := range servingModules {
		mods = append(mods, m)
	}
	return mods
}

func (w *questionWorld) console(method, path, body string, version int) *httptest.ResponseRecorder {
	w.t.Helper()
	req := httptest.NewRequestWithContext(w.t.Context(), method, "/api/v1"+ticketsPath+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", value.NewID().String())
	if version > 0 {
		req.Header.Set("If-Match", fmt.Sprintf(`"%d"`, version))
	}
	rec := httptest.NewRecorder()
	w.cendekia.ServeHTTP(rec, req)
	return rec
}

func (w *questionWorld) ask(role, subject, text string) *httptest.ResponseRecorder {
	w.t.Helper()
	return w.teacher(role, "POST", questionsPath, fmt.Sprintf(`{"subject":"%s","text":"%s","page":"/savings/class-deposit"}`, subject, text))
}

func (w *questionWorld) write(role, id, text string) *httptest.ResponseRecorder {
	w.t.Helper()
	return w.teacher(role, "POST", questionsPath+"/"+id+"/messages", fmt.Sprintf(`{"text":"%s"}`, text))
}

// deliver hands billing's events to the handlers of the worker.
func (w *questionWorld) deliver() {
	w.t.Helper()
	log := slog.New(slog.NewJSONHandler(w.logs, nil))
	relay := event.Relay{Log: log, Schemas: []string{"billing"}}
	worker := fx.New(append(w.modules(), app.Kernel(w.t.Context(), testConfig(w.db.WorkerURL), log), testAuth, notify.RelayConsumers, fx.Populate(&relay.Bus))...)
	if err := worker.Start(w.t.Context()); err != nil {
		w.t.Fatal(err)
	}
	defer func() { _ = worker.Stop(w.t.Context()) }()
	pool, err := pgxpool.New(w.t.Context(), w.db.WorkerURL)
	if err != nil {
		w.t.Fatal(err)
	}
	defer pool.Close()
	relay.Pool = pool
	for n := 1; n > 0; {
		if n, err = relay.RunOnce(w.t.Context()); err != nil {
			w.t.Fatal(err)
		}
	}
	if n := w.count(`SELECT count(*) FROM billing.outbox WHERE published_at IS NULL`); n != 0 {
		w.t.Fatalf("%d events wait\n%s", n, w.logs)
	}
}

// Spec 0030 AC-003 to AC-005: a question becomes a ticket, the answer comes back with one notice, and a new message opens
// a solved question again.
func TestQuestionsReachCendekiaAndBack(t *testing.T) {
	t.Parallel()
	w := newQuestionWorld(t)
	asked := w.must(w.ask("homeroom_a", "Setoran kelas tidak terkirim", "Tombol Simpan setoran tidak menjawab sejak pagi."), 201)
	id := fmt.Sprint(asked["id"])
	if got := rows(asked, "messages"); asked["status"] != "open" || len(got) != 1 || got[0]["fromSchool"] != true {
		t.Fatalf("question %v", asked)
	}
	ticket := w.must(w.console("GET", "/"+id, "", 0), 200)
	if ticket["channel"] != "app" || ticket["unitId"] != w.unit.String() || ticket["reporterRole"] != "homeroom_teacher" || ticket["page"] != "/savings/class-deposit" || ticket["foundationId"] != w.foundation.String() {
		t.Errorf("ticket %v", ticket)
	}
	wantProblem(t, w.console("POST", "/"+id+"/respond", fmt.Sprintf(`{"respondedAt":"%s"}`, w.clock.now.Format(time.RFC3339)), 1), 409, "answer-in-the-app")

	w.clock.now = w.clock.now.Add(20 * time.Minute)
	answered := w.must(w.console("POST", "/"+id+"/messages", `{"text":"Sudah kami perbaiki. Coba kirim lagi."}`, 0), 201)
	if answered["status"] != "responded" || answered["firstResponseWorkingMinutes"] == nil {
		t.Errorf("answered ticket %v", answered)
	}
	if got := rows(w.must(w.console("GET", "/"+id+"/messages", "", 0), 200), "items"); len(got) != 2 || got[1]["fromSchool"] != false {
		t.Errorf("the console reads %v", got)
	}
	if out := w.teacher("homeroom_a", "GET", questionsPath+"/"+id, "").Body.String(); !strings.Contains(out, "Coba kirim lagi") || strings.Contains(out, w.staffer.String()) {
		t.Errorf("the person reads %s", out)
	}
	w.deliver()
	if n := w.count(`SELECT count(*) FROM notify.notification WHERE link_path=$1`, "/help/questions/"+id); n != 1 {
		t.Errorf("%d notices", n)
	}
	if n := w.count(`SELECT count(*) FROM notify.notification WHERE link_path=$1 AND recipient_staff_id=$2`, "/help/questions/"+id, w.staff["homeroom_a"]); n != 1 {
		t.Errorf("the person who asked has %d notices", n)
	}

	// Cendekia closes it while the person writes: the old version is refused, so nobody misses the message.
	version := int(answered["version"].(float64))
	w.must(w.write("homeroom_a", id, "Masih sama."), 201)
	wantProblem(t, w.console("POST", "/"+id+"/resolve", `{"resolution":"Sudah selesai."}`, version), 412, "version-conflict")
	w.must(w.console("POST", "/"+id+"/resolve", `{"resolution":"Kami perbaiki di sisi server."}`, version+1), 200)
	wantProblem(t, w.console("POST", "/"+id+"/messages", `{"text":"Satu hal lagi."}`, 0), 409, "ticket-resolved")
	solved := w.must(w.teacher("homeroom_a", "GET", questionsPath+"/"+id, ""), 200)
	if got := rows(solved, "messages"); solved["status"] != "resolved" || len(got) != 4 || got[3]["text"] != "Kami perbaiki di sisi server." {
		t.Errorf("solved question %v", solved)
	}
	if again := w.must(w.write("homeroom_a", id, "Hari ini muncul lagi."), 201); again["status"] != "open" {
		t.Errorf("a solved question after a new message is %v", again["status"])
	}
	if open := w.must(w.console("GET", "/"+id, "", 0), 200); open["respondedAt"] != nil || open["firstResponseWorkingMinutes"] != nil || open["resolvedAt"] != nil {
		t.Errorf("the waiting time did not start over: %v", open)
	}
	other := w.must(w.console("POST", "", fmt.Sprintf(`{"foundationId":"%s","channel":"phone","category":"question","reporterRole":"teacher","summary":"Bertanya lewat telepon","receivedAt":"%s"}`, w.foundation, w.clock.now.Format(time.RFC3339)), 0), 201)
	wantProblem(t, w.console("POST", "/"+fmt.Sprint(other["id"])+"/messages", `{"text":"Halo"}`, 0), 409, "not-from-the-app")
	if rec := w.console("POST", "", fmt.Sprintf(`{"foundationId":"%s","channel":"app","category":"question","reporterRole":"teacher","summary":"Bukan dari sekolah","receivedAt":"%s"}`, w.foundation, w.clock.now.Format(time.RFC3339)), 0); rec.Code != 422 {
		t.Errorf("the console invents a question of a school: %d", rec.Code)
	}
}

// AC-007: what may not be sent.
func TestQuestionsHaveLimits(t *testing.T) {
	t.Parallel()
	w := newQuestionWorld(t)
	wantProblem(t, w.ask("treasurer", "Murid tidak muncul", "NISN 0098765432 tidak ada di daftar."), 422, "personal-data-in-text")
	wantProblem(t, w.ask("treasurer", "Hubungi 081234567890", "Tolong telepon saya hari ini."), 422, "personal-data-in-text")
	wantProblem(t, w.teacher("treasurer", "POST", questionsPath, `{"subject":"Murid tidak muncul","text":"Daftar murid kosong.","page":"/students/01a2a850-0000-7000-8000-000000000001"}`), 422, "validation-failed")

	// The same key twice, at once, is one question.
	body := `{"subject":"Laporan kosong","text":"Laporan mingguan saya kosong."}`
	var wait sync.WaitGroup
	ids := make([]any, 2)
	for i := range ids {
		wait.Go(func() {
			ids[i] = w.must(w.as(w.subjects["treasurer"], "POST", questionsPath, body, tenancy.Header, w.unit.String(), "Idempotency-Key", "satu"), 201)["id"]
		})
	}
	wait.Wait()
	if ids[0] != ids[1] {
		t.Errorf("a retry asked twice: %v", ids)
	}
	wantProblem(t, w.as(w.subjects["treasurer"], "POST", questionsPath, strings.Replace(body, "mingguan", "bulanan", 1), tenancy.Header, w.unit.String(), "Idempotency-Key", "satu"), 422, "idempotency-key-reused")
	for i := range 4 {
		w.must(w.ask("treasurer", fmt.Sprintf("Pertanyaan %d", i), "Bagaimana cara menutup kas hari ini?"), 201)
	}
	wantProblem(t, w.ask("treasurer", "Pertanyaan keenam", "Bagaimana cara menutup kas hari ini?"), 409, "too-many-questions")
	w.must(w.ask("teller", "Pertanyaan lain", "Bagaimana cara menerima setoran?"), 201)
	for range 25 {
		w.must(w.write("treasurer", fmt.Sprint(ids[0]), "Satu hal lagi"), 201)
	}
	wantProblem(t, w.write("treasurer", fmt.Sprint(ids[0]), "Satu hal lagi"), 429, "rate-limited")
	w.clock.now = w.clock.now.Add(61 * time.Minute)
	w.must(w.write("treasurer", fmt.Sprint(ids[0]), "Satu hal lagi"), 201)

	// Switched off, a question stays readable and nothing new goes out.
	w.exec(`UPDATE flag.feature_flags SET enabled=false WHERE key='billing.support_questions'`)
	w.openDoor()
	wantProblem(t, w.write("treasurer", fmt.Sprint(ids[0]), "Satu hal lagi"), 403, "support-questions-off")
	wantProblem(t, w.ask("operator", "Pertanyaan baru", "Bagaimana cara mengundang guru?"), 403, "support-questions-off")
	if got := rows(w.must(w.teacher("treasurer", "GET", questionsPath, ""), 200), "items"); len(got) != 5 {
		t.Errorf("%d questions stay readable", len(got))
	}
	w.must(w.console("POST", "/"+fmt.Sprint(ids[0])+"/messages", `{"text":"Kami periksa."}`, 0), 201)
}

// AC-006 and the threats: nobody but the person who asked reads a question, in the API or in the database.
func TestQuestionsStayWithTheirAuthor(t *testing.T) {
	t.Parallel()
	w := newQuestionWorld(t)
	id := fmt.Sprint(w.must(w.ask("homeroom_a", "Setoran kelas tidak terkirim", "Tombol Simpan setoran tidak menjawab."), 201)["id"])
	for _, role := range []string{"principal", "operator", "treasurer", "homeroom_b"} {
		if got := rows(w.must(w.teacher(role, "GET", questionsPath, ""), 200), "items"); len(got) != 0 {
			t.Errorf("%s reads %v", role, got)
		}
		wantProblem(t, w.teacher(role, "GET", questionsPath+"/"+id, ""), 404, "not-found")
		wantProblem(t, w.write(role, id, "Saya ikut bertanya"), 404, "not-found")
	}
	if rec := w.as("ibu", "GET", questionsPath, "", tenancy.Header, w.unit.String()); rec.Code != 403 {
		t.Errorf("a guardian gets %d", rec.Code)
	}
	if rec := w.about("ibu", "a1", questionsPath); rec.Code < 400 {
		t.Errorf("a guardian about a child gets %d", rec.Code)
	}
	if rec := w.teacher("operator", "GET", ticketsPath, ""); rec.Code != 403 {
		t.Errorf("the school reads the queue of Cendekia: %d", rec.Code)
	}

	pool, err := pgxpool.New(t.Context(), w.db.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	in := func(unit value.ID, subject, sql string, into ...any) error {
		return pgx.BeginFunc(t.Context(), pool, func(tx pgx.Tx) error {
			if _, err := tx.Exec(t.Context(), `SELECT set_config('app.unit_id',$1,true),set_config('app.tenant_foundation_id',$2,true),set_config('app.subject',$3,true)`, unit.String(), w.foundation.String(), subject); err != nil {
				return err
			}
			if len(into) == 0 {
				_, err := tx.Exec(t.Context(), sql)
				return err
			}
			return tx.QueryRow(t.Context(), sql).Scan(into...)
		})
	}
	author := w.subjects["homeroom_a"]
	for _, c := range []struct {
		name    string
		unit    value.ID
		subject string
		want    int
	}{{"the author", w.unit, author, 1}, {"a colleague", w.unit, w.subjects["homeroom_b"], 0}, {"nobody", w.unit, "", 0}, {"the author in another unit", value.NewID(), author, 0}} {
		var tickets, messages int
		if err := in(c.unit, c.subject, `SELECT (SELECT count(id) FROM billing.support_ticket),(SELECT count(id) FROM billing.support_message)`, &tickets, &messages); err != nil || tickets != c.want || messages != c.want {
			t.Errorf("%s reads %d tickets and %d messages (%v), want %d", c.name, tickets, messages, err, c.want)
		}
	}
	insert := `INSERT INTO billing.support_message(id,ticket_id,unit_id,from_school,account_id,body,submission_key,sent_at) VALUES(gen_random_uuid(),'` + id + `','` + w.unit.String() + `',%s,'%s','x','k',now())`
	colleague := w.subjects["homeroom_b"]
	for what, attempt := range map[string]func() error{
		"a colleague writes in the question": func() error { return in(w.unit, colleague, fmt.Sprintf(insert, "true", colleague)) },
		"the author writes as Cendekia":      func() error { return in(w.unit, author, fmt.Sprintf(insert, "false", author)) },
		"the author writes as a colleague":   func() error { return in(w.unit, author, fmt.Sprintf(insert, "true", colleague)) },
		"a message is changed":               func() error { return in(w.unit, author, `UPDATE billing.support_message SET body='x'`) },
		"a message is deleted":               func() error { return in(w.unit, author, `DELETE FROM billing.support_message`) },
		"a question moves to a colleague": func() error {
			return in(w.unit, author, `UPDATE billing.support_ticket SET asked_by=gen_random_uuid()`)
		},
		"notes of Cendekia are read": func() error {
			var x any
			return in(w.unit, author, `SELECT resolution FROM billing.support_ticket`, &x)
		},
		"who answered is read": func() error {
			var x any
			return in(w.unit, author, `SELECT account_id FROM billing.support_message`, &x)
		},
	} {
		if attempt() == nil {
			t.Errorf("allowed: %s", what)
		}
	}
}
