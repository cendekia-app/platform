//go:build integration

package integration_test

import (
	"context"
	"crypto/x509"
	"io"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/integration"
	"github.com/cendekia-app/platform/apps/backend/modules/integration/internal/adapters/messaging"
	"github.com/cendekia-app/platform/apps/backend/modules/integration/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/integration/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/integration/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/tests/testpg"
)

var pg *testpg.Server

func TestMain(m *testing.M) { os.Exit(testpg.Main(m, &pg)) }

type quiet struct{}

func (quiet) Record(context.Context, pgx.Tx, audit.Entry) error { return nil }

// plain keeps the secret as it is; the vault of people has its own tests.
type plain struct{}

func (plain) Seal(_ context.Context, _ value.ID, secret string) (application.Sealed, error) {
	return application.Sealed{Text: []byte(secret), Version: 1}, nil
}
func (plain) Open(_ context.Context, _ value.ID, s application.Sealed) (string, error) {
	return string(s.Text), nil
}

type everywhere struct{}

func (everywhere) On(context.Context, value.ID) (bool, error)                { return true, nil }
func (everywhere) Reading(ctx context.Context, _ domain.Key) context.Context { return ctx }

// receiver is a system that checks signatures, as a receiver should.
type receiver struct {
	mu     sync.Mutex
	secret string
	status int
	seen   map[string]int
	bodies []string
}

func (r *receiver) ServeHTTP(w http.ResponseWriter, q *http.Request) {
	body, _ := io.ReadAll(q.Body)
	at, _ := strconv.ParseInt(q.Header.Get("webhook-timestamp"), 10, 64)
	r.mu.Lock()
	defer r.mu.Unlock()
	want, err := domain.Sign(r.secret, q.Header.Get("webhook-id"), time.Unix(at, 0), body)
	if err != nil || want != q.Header.Get("webhook-signature") {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	r.seen[q.Header.Get("webhook-id")]++
	r.bodies = append(r.bodies, string(body))
	w.WriteHeader(r.status)
}

// AC-007 and AC-008 on the real table and over real TLS: signed messages of two schools arrive while a third address fails, waits
// for its schedule and stops at the end.
func TestDeliveriesReachTheirAddress(t *testing.T) {
	d := pg.NewDatabase(t)
	pg.Migrate(t, d.OwnerURL, integration.Module)
	app, err := db.OpenPool(t.Context(), d.AppURL, integration.Name, 2)
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	worker, err := db.OpenPool(t.Context(), d.WorkerURL, integration.Name, 4)
	if err != nil {
		t.Fatal(err)
	}
	defer worker.Close()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := d.Owner.Exec(t.Context(), sql, args...); err != nil {
			t.Fatal(err)
		}
	}

	roots := x509.NewCertPool()
	store := postgres.Store{Pool: app, Audit: quiet{}}
	first, second := value.NewID(), value.NewID()
	scoped := func(unit value.ID) context.Context {
		return tenancy.With(t.Context(), tenancy.Scope{Subject: "test", Unit: unit, Write: true})
	}
	listen := func(unit value.ID, status int) (*receiver, value.ID) {
		t.Helper()
		r := &receiver{status: status, seen: map[string]int{}}
		s := httptest.NewTLSServer(r)
		t.Cleanup(s.Close)
		roots.AddCert(s.Certificate())
		hook, secret, err := domain.NewWebhook(domain.Webhook{ID: value.NewID(), Address: "https://contoh.id/hook", Events: []domain.EventType{domain.StudentCreated}, CreatedAt: time.Now()})
		if err != nil {
			t.Fatal(err)
		}
		r.secret, hook.Address = secret, s.URL // an address nobody may enter, only for this test
		if err := store.Within(scoped(unit), true, func(x application.Session) error {
			_, err := x.AddWebhook(scoped(unit), hook, application.Sealed{Text: []byte(secret), Version: 1}, hook.ID.String())
			return err
		}); err != nil {
			t.Fatal(err)
		}
		return r, hook.ID
	}
	alive, _ := listen(first, 200)
	dead, deadHook := listen(first, 503)
	other, _ := listen(second, 204)

	outbox := postgres.Outbox{Store: postgres.Store{Pool: worker}}
	tell := func(unit value.ID) {
		t.Helper()
		e, err := event.New("people.student_created", unit, time.Now(), struct{}{})
		if err != nil {
			t.Fatal(err)
		}
		for range 2 { // the relay may deliver an event twice
			if err := outbox.Enqueue(scoped(unit), "test", e, domain.AboutStudent(domain.StudentCreated, e.OccurredAt, value.NewID(), nil)); err != nil {
				t.Fatal(err)
			}
		}
	}
	for range 5 {
		tell(first)
	}
	tell(second)

	ctx, stop := context.WithCancel(t.Context())
	done := make(chan struct{})
	sender := application.Sender{Outbox: outbox, Carrier: messaging.New(func(netip.Addr) bool { return true }, roots), Secrets: plain{}, Switch: everywhere{}, Clock: value.SystemClock{}}
	go func() {
		defer close(done)
		sender.Run(ctx, 50*time.Millisecond, func(err error) { t.Error(err) })
	}()
	count := func(sql string, args ...any) (n int) {
		t.Helper()
		if err := d.Owner.QueryRow(t.Context(), sql, args...).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	until := func(what string, ok func() bool) {
		t.Helper()
		for range 200 {
			if ok() {
				return
			}
			time.Sleep(50 * time.Millisecond)
		}
		t.Fatalf("never happened: %s", what)
	}
	until("six messages arrive and five wait", func() bool {
		return count(`SELECT count(*) FROM integration.webhook_delivery WHERE outcome='delivered'`) == 6 &&
			count(`SELECT count(*) FROM integration.webhook_delivery WHERE outcome='pending' AND attempts=1 AND status=503 AND next_at>now()+interval '50 seconds'`) == 5
	})
	if len(alive.seen) != 5 || len(other.seen) != 1 || len(dead.seen) != 5 {
		t.Errorf("arrived %d, %d and %d times", len(alive.seen), len(other.seen), len(dead.seen))
	}
	hooks := func() (out []domain.Webhook) {
		t.Helper()
		if err := store.Within(scoped(first), false, func(x application.Session) (err error) { out, err = x.Webhooks(scoped(first)); return err }); err != nil {
			t.Fatal(err)
		}
		return out
	}
	for _, w := range hooks() {
		if w.Retrying != (w.ID == deadHook) || !w.On {
			t.Errorf("webhook %+v", w)
		}
	}

	exec(`UPDATE integration.webhook_delivery SET attempts=7,next_at=now() WHERE id=(SELECT id FROM integration.webhook_delivery WHERE outcome='pending' LIMIT 1)`)
	until("the address stops", func() bool {
		return count(`SELECT count(*) FROM integration.webhook WHERE id=$1 AND NOT is_on AND failed`, deadHook) == 1
	})
	exec(`UPDATE integration.webhook_delivery SET next_at=now() WHERE outcome='pending'`)
	time.Sleep(300 * time.Millisecond)
	stop()
	<-done
	if n := count(`SELECT count(*) FROM integration.webhook_delivery WHERE outcome='pending' AND attempts=1`); n != 4 {
		t.Errorf("%d messages wait for a stopped address, want 4", n)
	}

	exec(`UPDATE integration.webhook_delivery SET created_at=now()-interval '31 days' WHERE outcome='delivered'`)
	if err := outbox.Prune(t.Context()); err != nil {
		t.Fatal(err)
	}
	if n := count(`SELECT count(*) FROM integration.webhook_delivery`); n != 5 {
		t.Errorf("%d deliveries left, want 5", n)
	}
}
