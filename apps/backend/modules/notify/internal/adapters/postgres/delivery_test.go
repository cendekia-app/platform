//go:build integration

package postgres_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/auth"
	"github.com/cendekia-app/platform/apps/backend/modules/notify"
	"github.com/cendekia-app/platform/apps/backend/modules/notify/internal/adapters/postgres"
	a "github.com/cendekia-app/platform/apps/backend/modules/notify/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/tests/testpg"
)

var pg *testpg.Server

func TestMain(m *testing.M) { os.Exit(testpg.Main(m, &pg)) }

type permissions struct {
	access.Service
	id value.ID
}

func (p permissions) CurrentStaff(context.Context) (value.ID, error) { return p.id, nil }
func (p permissions) HoldersOf(context.Context, string, access.Target) ([]value.ID, error) {
	return []value.ID{p.id}, nil
}

type directory struct {
	people.Service
	email string
}

func (d directory) Staff(context.Context, value.ID, value.Date) (people.StaffInfo, error) {
	return people.StaffInfo{Email: d.email}, nil
}

// TestMovedNoticeHasNoLink: the old address may no longer belong to the account's owner (0003 FR-021).
func TestMovedNoticeHasNoLink(t *testing.T) {
	t.Parallel()
	f := setup(t)
	f.queueMessage(t, a.Message{Template: a.SignInMoved, To: []a.Recipient{{Address: "old@example.invalid"}}, Params: map[string]string{"unitName": "Sekolah"}, SourceKey: "moved"}, false)
	if err := f.Sweep(f.ctx); err != nil {
		t.Fatal(err)
	}
	if f.provider.attempts != 1 || strings.Contains(f.provider.text, "http") {
		t.Fatalf("sent %d: %s", f.provider.attempts, f.provider.text)
	}
}

type units struct{ org.Service }

func (units) Unit(context.Context, value.ID) (org.UnitInfo, error) {
	return org.UnitInfo{Name: "Sekolah"}, nil
}

type auditLog struct {
	audit.Service
	calls int
}

func (l *auditLog) Record(context.Context, pgx.Tx, audit.Entry) error { l.calls++; return nil }

type sender struct {
	a.FakeSender
	attempts      int
	fail          int
	subject, text string
}

func (s *sender) Send(ctx context.Context, m a.Email) (string, error) {
	s.attempts++
	s.text = m.Text
	s.subject = m.Subject
	if s.attempts <= s.fail {
		return "", a.ErrTemporary
	}
	return s.FakeSender.Send(ctx, m)
}

type fixture struct {
	*postgres.Store
	ctx         context.Context
	unit, staff value.ID
	clock       *value.FixedClock
	provider    *sender
	db          *testpg.Database
}

func setup(t *testing.T) fixture {
	t.Helper()
	d := pg.NewDatabase(t)
	ctx := t.Context()
	pg.Migrate(t, d.OwnerURL, notify.Module)
	pool, err := db.OpenPool(ctx, d.WorkerURL, notify.Name, 5)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	unit, staff := value.NewID(), value.NewID()
	ctx = tenancy.With(ctx, tenancy.Scope{Subject: event.RelaySubject, Unit: unit, Write: true})
	clock := &value.FixedClock{T: time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)}
	fake := &sender{FakeSender: a.FakeSender{SigningKey: []byte("synthetic-provider-key")}}
	s := &postgres.Store{Pool: pool, Clock: clock, Sender: fake, BaseURL: "https://school.example.invalid", DigestKey: []byte("synthetic-test"), Access: permissions{id: staff}, People: directory{email: "staff@example.invalid"}, Audit: &auditLog{}}
	return fixture{s, ctx, unit, staff, clock, fake, d}
}

func (f fixture) enqueue(t *testing.T, source string) {
	t.Helper()
	m := a.Message{Template: a.VerificationPending, Params: map[string]string{"unitName": "Sekolah", "count": "1"}, SourceKey: source, To: []a.Recipient{{StaffID: f.staff}}}
	if err := pgx.BeginFunc(f.ctx, f.Pool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(f.ctx, tx); err != nil {
			return err
		}
		return f.Enqueue(f.ctx, tx, m)
	}); err != nil {
		t.Fatal(err)
	}
}
func (f fixture) deliveries(t *testing.T, status string) []a.EmailDelivery {
	t.Helper()
	page, err := f.Deliveries(f.ctx, a.Filter{Limit: 50, Status: status})
	if err != nil {
		t.Fatal(err)
	}
	return page.Items
}

func TestNoticeScopeAndReplay(t *testing.T) {
	t.Parallel()
	f := setup(t)
	consumer := postgres.Consumers{Store: f.Store, Org: units{}, Log: slog.New(slog.DiscardHandler)}
	for _, name := range []string{"finance.handover_submitted", "finance.deduction_requested"} {
		e, err := event.New(name, f.unit, f.clock.T, struct{}{})
		if err != nil {
			t.Fatal(err)
		}
		for range 2 {
			if err = consumer.Handle(f.ctx, e); err != nil {
				t.Fatal(err)
			}
		}
		f.clock.T = f.clock.T.Add(time.Second)
	}
	if len(f.deliveries(t, "")) != 1 {
		t.Fatal("desk deduction queued email or event duplicated")
	}
	count, err := f.Count(f.ctx)
	if err != nil || count.Unread != 2 {
		t.Fatalf("count=%v err=%v", count, err)
	}
	first, err := f.List(f.ctx, a.Filter{Limit: 1})
	if err != nil || first.NextCursor == nil {
		t.Fatalf("page: %v", err)
	}
	second, err := f.List(f.ctx, a.Filter{Limit: 1, Cursor: *first.NextCursor})
	if err != nil || len(second.Items) != 1 {
		t.Fatalf("cursor: %v", err)
	}
	id := first.Items[0].ID
	for _, other := range []bool{false, true} {
		ctx := f.ctx
		if other {
			ctx = tenancy.With(ctx, tenancy.Scope{Unit: value.NewID(), Write: true})
			f.Access = permissions{id: f.staff}
		} else {
			f.Access = permissions{id: value.NewID()}
		}
		if _, e := f.Read(ctx, id); !errors.Is(e, a.ErrMissing) {
			t.Fatalf("foreign read: %v", e)
		}
	}
	all, err := f.ReadAll(f.ctx, second.Items[0].CreatedAt)
	if err != nil || all.Updated != 1 {
		t.Fatalf("cutoff: %v %v", all, err)
	}
	one, err := f.Read(f.ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	f.clock.T = f.clock.T.Add(time.Hour)
	two, err := f.Read(f.ctx, id)
	if err != nil || two.Version != one.Version || !two.ReadAt.Equal(*one.ReadAt) {
		t.Fatalf("read replay: %v", err)
	}
	if err = notify.Retain(f.ctx, f.db.ReconcileURL, value.FixedClock{T: f.clock.T.Add(181 * 24 * time.Hour)}); err != nil {
		t.Fatal(err)
	}
	left, err := f.List(f.ctx, a.Filter{Limit: 20})
	if err != nil || len(left.Items)+len(f.deliveries(t, "")) != 0 {
		t.Fatalf("retention: %v", err)
	}
}

func TestApprovalEmail(t *testing.T) {
	t.Parallel()
	f := setup(t)
	for _, kind := range []string{"Penarikan", "Keperluan"} {
		f.queueMessage(t, a.Message{Template: a.ApprovalRequested, To: []a.Recipient{{StaffID: f.staff}}, Params: map[string]string{"unitName": "Sekolah", "requestKind": kind, "count": "1"}, SourceKey: kind}, false)
	}
	f.clock.T = f.clock.T.Add(16 * time.Minute)
	if err := f.Sweep(f.ctx); err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{"Keperluan", "Penarikan", "https://school.example.invalid/approvals", f.unit.String()} {
		if f.provider.attempts != 1 || !strings.Contains(f.provider.text, part) {
			t.Errorf("missing %s from combined email", part)
		}
	}
}

func TestDeliveryRetryAndCoalescing(t *testing.T) {
	t.Parallel()
	f := setup(t)
	for i := range 12 {
		f.enqueue(t, fmt.Sprint(i))
	}
	f.provider.fail = 6
	f.clock.T = f.clock.T.Add(15 * time.Minute)
	for i := 1; i <= 6; i++ {
		if err := f.Sweep(f.ctx); err != nil {
			t.Fatal(err)
		}
		if f.provider.attempts != i || !strings.HasPrefix(f.provider.subject, "12 ") {
			t.Fatalf("batch attempt %d", i)
		}
		f.clock.T = f.clock.T.Add(a.RetryDelay(i))
	}
	failed := f.deliveries(t, "failed")
	if len(failed) != 1 || failed[0].ErrorCode == nil || *failed[0].ErrorCode != "temporary" || len(f.deliveries(t, "coalesced")) != 11 {
		t.Fatal("unexpected coalescing")
	}
	var original value.ID
	type result struct {
		item a.EmailDelivery
		err  error
	}
	results := make(chan result, 4)
	for range cap(results) {
		go func() {
			item, err := f.Retry(f.ctx, failed[0].ID, "retry")
			results <- result{item, err}
		}()
	}
	for range cap(results) {
		r := <-results
		retried, err := r.item, r.err
		if err != nil || retried.RetryOf == nil || *retried.RetryOf != failed[0].ID {
			t.Fatalf("retry: %v", err)
		}
		if original != (value.ID{}) && original != retried.ID {
			t.Fatal("duplicate retry")
		}
		original = retried.ID
	}
	if _, err := f.Retry(f.ctx, original, "invalid"); !errors.Is(err, a.ErrConflict) {
		t.Fatal("queued retry accepted")
	}
	if err := f.Sweep(f.ctx); err != nil {
		t.Fatal(err)
	}
	if len(f.deliveries(t, "sent")) != 1 || !strings.HasPrefix(f.provider.subject, "12 ") {
		t.Fatal("not sent")
	}
}

func (f fixture) callback(t *testing.T, id, unit value.ID, kind string) {
	t.Helper()
	raw, err := json.Marshal([]a.ProviderEvent{{UnitID: unit, DeliveryID: id, Kind: kind, MessageID: "local-" + id.String()}})
	if err != nil {
		t.Fatal(err)
	}
	if !errors.Is(f.Receive(f.ctx, raw, "bad"), a.ErrSignature) {
		t.Fatal("accepted unsigned callback")
	}
	mac := hmac.New(sha256.New, f.provider.SigningKey)
	_, _ = mac.Write(raw)
	for range 2 {
		if err = f.Receive(f.ctx, raw, hex.EncodeToString(mac.Sum(nil))); err != nil {
			t.Fatal(err)
		}
	}
}

func TestDeliverySuppression(t *testing.T) {
	t.Parallel()
	f := setup(t)
	for i := range 3 {
		f.enqueue(t, fmt.Sprint(i))
		f.clock.T = f.clock.T.Add(16 * time.Minute)
		if err := f.Sweep(f.ctx); err != nil {
			t.Fatal(err)
		}
		sent := f.deliveries(t, "sent")
		if len(sent) != 1 {
			t.Fatal("expected sent")
		}
		f.callback(t, sent[0].ID, value.NewID(), "hard_bounce")
		if len(f.deliveries(t, "sent")) != 1 {
			t.Fatal("cross-unit update")
		}
		f.callback(t, sent[0].ID, f.unit, "soft_bounce")
	}
	f.enqueue(t, "held")
	if len(f.deliveries(t, "suppressed")) != 1 {
		t.Fatal("missing suppression")
	}
	f.clock.T = f.clock.T.Add(73 * time.Hour)
	if err := notify.Retain(f.ctx, f.db.ReconcileURL, f.clock); err != nil {
		t.Fatal(err)
	}
	f.enqueue(t, "released")
	if len(f.deliveries(t, "queued")) != 1 {
		t.Fatal("suppression did not expire")
	}
	f.People = directory{}
	f.enqueue(t, "missing")
	var inbox int
	const query = "SELECT count(*) FROM notify.notification WHERE source_key = $1"
	if err := f.db.Owner.QueryRow(f.ctx, query, "missing").Scan(&inbox); err != nil || inbox != 1 {
		t.Fatal(inbox, err)
	}
	if len(f.deliveries(t, "no_address")) != 1 {
		t.Fatal("missing address")
	}
}

func (f fixture) queueMessage(t *testing.T, m a.Message, rollback bool) {
	t.Helper()
	aborted := errors.New("caller aborted")
	err := pgx.BeginFunc(f.ctx, f.Pool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(f.ctx, tx); err != nil {
			return err
		}
		if err := f.Enqueue(f.ctx, tx, m); err != nil {
			return err
		}
		if rollback {
			return aborted
		}
		return nil
	})
	if rollback && !errors.Is(err, aborted) || !rollback && err != nil {
		t.Fatalf("caller transaction: %v", err)
	}
}

func TestInvitationTransactionAndErasure(t *testing.T) {
	t.Parallel()
	f := setup(t)
	m := a.Message{Template: a.Invitation, To: []a.Recipient{{Address: "staff@example.invalid"}}, Params: map[string]string{"unitName": "Sekolah", "roleLabel": "Operator", "expiresOn": "2026-12-08"}, SecretParams: map[string]string{"link": "https://example.invalid/accept"}, SourceKey: "invite"}
	f.queueMessage(t, m, true)
	if len(f.deliveries(t, "")) != 0 {
		t.Fatal("delivery escaped rollback")
	}
	for range 2 {
		f.queueMessage(t, m, false)
	}
	var envelope string
	if err := f.db.Owner.QueryRow(f.ctx, "SELECT secret_params::text FROM notify.email_delivery").Scan(&envelope); err != nil || strings.Contains(envelope, "accept") {
		t.Errorf("queued link unprotected: %v", err)
	}
	if err := f.Sweep(f.ctx); err != nil {
		t.Fatal(err)
	}
	sent := f.deliveries(t, "sent")
	if len(sent) != 1 || f.provider.attempts != 1 || sent[0].SentAt == nil || sent[0].SentAt.Sub(sent[0].QueuedAt) > 2*time.Minute {
		t.Fatal("invitation handoff")
	}
	if !strings.Contains(f.provider.subject, m.Params["unitName"]) {
		t.Fatal("missing unit name")
	}
	if !strings.Contains(f.provider.text, m.SecretParams["link"]) {
		t.Fatal("missing invitation link")
	}
	f.callback(t, sent[0].ID, f.unit, "delivered")
	if len(f.deliveries(t, "delivered")) != 1 {
		t.Fatal("missing confirmation")
	}
	err := pgx.BeginFunc(f.ctx, f.Pool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(f.ctx, tx); err != nil {
			return err
		}
		var cleared bool
		if err := tx.QueryRow(f.ctx, "SELECT secret_params IS NULL FROM email_delivery WHERE id=$1", sent[0].ID).Scan(&cleared); err != nil {
			return fmt.Errorf("check secret erasure: %w", err)
		}
		if !cleared {
			return errors.New("retained link")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestHourlyBudgetAndHardBounce(t *testing.T) {
	t.Parallel()
	f := setup(t)
	for i := range 11 {
		f.queueMessage(t, a.Message{Template: a.WeeklyReportReady, To: []a.Recipient{{StaffID: f.staff}}, Params: map[string]string{"unitName": "Sekolah", "link": "/tasks"}, SourceKey: fmt.Sprint(i)}, false)
	}
	if err := f.Sweep(f.ctx); err != nil {
		t.Fatal(err)
	}
	if f.provider.attempts != 10 || len(f.deliveries(t, "rate_limited")) != 1 {
		t.Fatal("hourly budget")
	}
	f.clock.T = f.clock.T.Add(time.Hour)
	if err := f.Sweep(f.ctx); err != nil {
		t.Fatal(err)
	}
	if f.provider.attempts != 11 {
		t.Fatal("held delivery not released")
	}
	f.callback(t, f.deliveries(t, "sent")[0].ID, f.unit, "hard_bounce")
	f.enqueue(t, "held")
	if len(f.deliveries(t, "suppressed")) != 1 {
		t.Fatal("hard bounce not suppressed")
	}
	var inbox int
	const query = "SELECT count(*) FROM notify.notification WHERE source_key = $1"
	if err := f.db.Owner.QueryRow(f.ctx, query, "held").Scan(&inbox); err != nil || inbox != 1 {
		t.Fatal(inbox, err)
	}
	f.People = directory{email: "replacement@example.invalid"}
	f.enqueue(t, "replacement")
	if len(f.deliveries(t, "queued")) != 1 {
		t.Fatal("new address suppressed")
	}
	f.clock.T = f.clock.T.Add(16 * time.Minute)
	if err := f.Sweep(f.ctx); err != nil {
		t.Fatal(err)
	}
	if f.provider.attempts != 12 {
		t.Fatal("replacement address not sent")
	}
	err := pgx.BeginFunc(f.ctx, f.Pool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(f.ctx, tx); err != nil {
			return err
		}
		var events int
		if err := tx.QueryRow(f.ctx, `SELECT count(*) FROM outbox WHERE name='notify.email_bounced' AND payload->>'staff_id'=$1 AND payload::text NOT LIKE '%@%'`, f.staff.String()).Scan(&events); err != nil {
			return fmt.Errorf("check bounce metadata: %w", err)
		}
		if events != 1 {
			return errors.New("expected one address-free bounce event")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := f.EraseSuppression(f.ctx, " STAFF@example.invalid "); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := f.db.Owner.QueryRow(f.ctx, "SELECT count(*) FROM notify.email_suppression").Scan(&count); err != nil || count != 0 {
		t.Fatalf("suppression remaining %d: %v", count, err)
	}
	if got := len(f.deliveries(t, "")); got != 1 {
		t.Fatalf("expected only replacement delivery, got %d", got)
	}
}

func TestInboxLatency(t *testing.T) {
	f := setup(t)
	err := pgx.BeginFunc(f.ctx, f.Pool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(f.ctx, tx); err != nil {
			return err
		}
		_, err := tx.Exec(f.ctx, `INSERT INTO notification(id,recipient_staff_id,template,title,body,source_key,created_at)
 SELECT uuidv7(),$1,'work_status','Tugas','Buka tugas',i::text,$2 FROM generate_series(1,1000) AS i`, f.staff, f.clock.T)
		if err != nil {
			return fmt.Errorf("seed inbox: %w", err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	var times [100]time.Duration
	for i := range times {
		start := time.Now()
		page, e := f.List(f.ctx, a.Filter{Limit: 30})
		if e != nil || len(page.Items) != 30 {
			t.Fatalf("page: %v", e)
		}
		count, e := f.Count(f.ctx)
		if e != nil || count.Unread != 1000 {
			t.Fatalf("count: %v", e)
		}
		times[i] = time.Since(start)
	}
	slices.Sort(times[:])
	if times[94] > 500*time.Millisecond {
		t.Fatalf("inbox list and count p95: %s", times[94])
	}
}

func TestRetentionWindows(t *testing.T) {
	t.Parallel()
	f := setup(t)
	f.queueMessage(t, a.Message{Template: a.Invitation, To: []a.Recipient{{Address: "staff@example.invalid"}}, Params: map[string]string{"unitName": "Sekolah", "roleLabel": "Operator", "expiresOn": "2026-12-08"}, SecretParams: map[string]string{"link": "https://example.invalid/accept"}, SourceKey: "aging"}, false)
	for _, days := range []int{7, 31, 91} {
		clock := value.FixedClock{T: f.clock.T.Add(time.Duration(days) * 24 * time.Hour)}
		if err := notify.Retain(f.ctx, f.db.ReconcileURL, clock); err != nil {
			t.Fatal(err)
		}
		err := pgx.BeginFunc(f.ctx, f.Pool, func(tx pgx.Tx) error {
			if err := db.ScopeTx(f.ctx, tx); err != nil {
				return err
			}
			var total, links, addresses, digests int
			if err := tx.QueryRow(f.ctx, "SELECT count(*),count(secret_params),count(address),count(address_hash) FROM email_delivery").Scan(&total, &links, &addresses, &digests); err != nil {
				return fmt.Errorf("check retention: %w", err)
			}
			if links != 0 || total != digests || (total == 1) != (days <= 90) || (addresses == 1) != (days <= 30) {
				return fmt.Errorf("incorrect delivery retention at day %d", days)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

func (f fixture) otherUnit() fixture {
	f.unit = value.NewID()
	f.ctx = tenancy.With(f.ctx, tenancy.Scope{Subject: event.RelaySubject, Unit: f.unit, Write: true})
	return f
}

func TestRetryIsolation(t *testing.T) {
	t.Parallel()
	f := setup(t)
	f.enqueue(t, "original")
	if _, err := f.db.Owner.Exec(f.ctx, "UPDATE notify.email_delivery SET status='failed'"); err != nil {
		t.Fatal(err)
	}
	id := f.deliveries(t, "failed")[0].ID
	read := tenancy.With(f.ctx, tenancy.Scope{Subject: event.RelaySubject, Units: []value.ID{f.unit}})
	for _, ctx := range []context.Context{f.otherUnit().ctx, read} {
		if _, err := f.Retry(ctx, id, "foreign"); !errors.Is(err, a.ErrMissing) {
			t.Errorf("foreign retry: %v", err)
		}
	}
	if _, err := f.Retry(f.ctx, value.NewID(), "missing"); !errors.Is(err, a.ErrMissing) {
		t.Errorf("missing retry: %v", err)
	}
	if _, err := f.Retry(f.ctx, id, "first"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Retry(f.ctx, id, "second"); !errors.Is(err, a.ErrConflict) {
		t.Errorf("second live retry: %v", err)
	}
	if len(f.deliveries(t, "queued")) != 1 {
		t.Fatal("expected one live retry")
	}
}

func TestScheduleContinues(t *testing.T) {
	t.Parallel()
	f := setup(t)
	other := f.otherUnit()
	if f.unit.String() > other.unit.String() {
		f, other = other, f
	}
	f.enqueue(t, "broken")
	other.enqueue(t, "healthy")
	f.clock.T = f.clock.T.Add(time.Minute)
	f.People = directory{email: "another@example.invalid"}
	f.enqueue(t, "next")
	_, err := f.db.Owner.Exec(f.ctx, `ALTER TABLE notify.email_delivery ADD CONSTRAINT simulate_failure CHECK(source_key <> 'broken' OR (status='queued' AND address IS NOT NULL))`)
	if err != nil {
		t.Fatal(err)
	}
	f.clock.T = f.clock.T.Add(16 * time.Minute)
	var joined interface{ Unwrap() []error }
	if err = f.Sweep(f.ctx); !errors.As(err, &joined) || len(joined.Unwrap()) != 1 {
		t.Errorf("sweep errors: %v", err)
	}
	if len(other.deliveries(t, "sent")) != 1 {
		t.Error("healthy unit skipped")
	}
	if len(f.deliveries(t, "sent")) != 1 {
		t.Error("next delivery in failing unit skipped")
	}
	err = notify.Retain(f.ctx, f.db.ReconcileURL, value.FixedClock{T: f.clock.T.Add(31 * 24 * time.Hour)})
	if !errors.As(err, &joined) || len(joined.Unwrap()) != 1 {
		t.Errorf("retention errors: %v", err)
	}
	var remaining int
	if err = f.db.Owner.QueryRow(f.ctx, "SELECT count(*) FROM notify.email_delivery WHERE unit_id=$1 AND address IS NOT NULL", other.unit).Scan(&remaining); err != nil || remaining != 0 {
		t.Fatalf("addresses remaining: %d, %v", remaining, err)
	}
}

type missingAccount struct{ auth.Service }

func (missingAccount) Account(context.Context, auth.AccountID) (auth.AccountInfo, error) {
	return auth.AccountInfo{}, auth.ErrNotFound
}

func TestUnknownMaker(t *testing.T) {
	t.Parallel()
	f := setup(t)
	c := postgres.Consumers{Store: f.Store, Org: units{}, Accounts: missingAccount{}, Log: slog.New(slog.DiscardHandler)}
	e, err := event.New("finance.withdrawal_requested", f.unit, f.clock.T, map[string]value.ID{"requested_by": value.NewID()})
	if err != nil {
		t.Fatal(err)
	}
	if err = c.Handle(f.ctx, e); err != nil {
		t.Fatal(err)
	}
	var outcome string
	if err = f.db.Owner.QueryRow(f.ctx, "SELECT outcome FROM notify.inbox WHERE event_id=$1", e.ID).Scan(&outcome); err != nil || outcome != "no_recipient" {
		t.Fatalf("unknown maker outcome: %q %v", outcome, err)
	}
}

func TestEventRetention(t *testing.T) {
	t.Parallel()
	f := setup(t)
	if err := f.db.Owner.QueryRow(f.ctx, "SELECT now()").Scan(&f.clock.T); err != nil {
		t.Fatal(err)
	}
	old := f.clock.T.Add(-181 * 24 * time.Hour)
	if _, err := f.db.Owner.Exec(f.ctx, "INSERT INTO notify.inbox(unit_id,event_id,handler,processed_at) VALUES ($1,$2,'handler',$3)", f.unit, value.NewID(), old); err != nil {
		t.Fatal(err)
	}
	if _, err := f.db.Owner.Exec(f.ctx, "INSERT INTO notify.outbox(unit_id,id,name,payload,occurred_at,published_at) VALUES ($1,$2,'published','{}',$3,$3),($1,$4,'pending','{}',$3,NULL)", f.unit, value.NewID(), old, value.NewID()); err != nil {
		t.Fatal(err)
	}
	if err := notify.Retain(f.ctx, f.db.ReconcileURL, f.clock); err != nil {
		t.Fatal(err)
	}
	var ok bool
	if err := f.db.Owner.QueryRow(f.ctx, "SELECT NOT EXISTS(SELECT FROM notify.inbox) AND (SELECT count(*) FROM notify.outbox)=1 AND EXISTS(SELECT FROM notify.outbox WHERE published_at IS NULL)").Scan(&ok); err != nil || !ok {
		t.Fatalf("event retention: %v", err)
	}
}

func TestEventRetentionIsolation(t *testing.T) {
	t.Parallel()
	f := setup(t)
	other := value.NewID()
	for _, u := range []value.ID{f.unit, other} {
		old := time.Now().Add(-181 * 24 * time.Hour)
		if _, err := f.db.Owner.Exec(f.ctx, "INSERT INTO notify.inbox(unit_id,event_id,handler,processed_at) VALUES ($1,$2,'handler',$3)", u, value.NewID(), old); err != nil {
			t.Fatal(err)
		}
		if _, err := f.db.Owner.Exec(f.ctx, "INSERT INTO notify.outbox(unit_id,id,name,payload,occurred_at,published_at) VALUES ($1,$2,'published','{}',$3,$3)", u, value.NewID(), old); err != nil {
			t.Fatal(err)
		}
	}
	pool, err := db.OpenPool(f.ctx, f.db.ReconcileURL, notify.Name, 1)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err := pgx.BeginFunc(f.ctx, pool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(f.ctx, tx); err != nil {
			return err
		}
		_, err := tx.Exec(f.ctx, "SELECT notify.purge_events(now())")
		return err
	}); err != nil {
		t.Fatal(err)
	}
	var ok bool
	if err := f.db.Owner.QueryRow(f.ctx, "SELECT (SELECT unit_id FROM notify.inbox)=$1 AND (SELECT unit_id FROM notify.outbox)=$1", other).Scan(&ok); err != nil || !ok {
		t.Fatalf("purge isolation: %v", err)
	}
}

type refusalDirectory struct {
	peer, operator value.ID
	permissions
}

func (d refusalDirectory) FoundationPeers(context.Context) ([]value.ID, error) {
	return []value.ID{d.peer}, nil
}
func (d refusalDirectory) MembersWithRole(ctx context.Context, role string) ([]value.ID, error) {
	scope, _ := tenancy.From(ctx)
	if role != "operator" || scope.Unit != d.peer {
		return nil, errors.New("unexpected role or scope")
	}
	return []value.ID{d.id, d.operator}, nil
}

func TestOperatorExpiryRefused(t *testing.T) {
	t.Parallel()
	f := setup(t)
	d := refusalDirectory{value.NewID(), value.NewID(), permissions{id: f.staff}}
	f.Access = d
	c := postgres.Consumers{Store: f.Store, Org: refusalOrg{}, Peers: d}
	p := access.OperatorExpiryRefusedV1{UnitID: f.unit, AccountID: value.NewID(), EndsOn: value.Today(f.clock)}
	e, err := event.New(access.OperatorExpiryRefused, f.unit, f.clock.T, p)
	if err != nil {
		t.Fatal(err)
	}
	bus := event.NewLocalBus()
	if err := c.Subscribe(bus); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := bus.Dispatch(f.ctx, e); err != nil {
			t.Fatal(err)
		}
	}
	var ok bool
	if err := f.db.Owner.QueryRow(f.ctx, `SELECT count(*)=2 AND count(*) FILTER(WHERE unit_id=$1 AND recipient_staff_id=$2)=1
 AND count(*) FILTER(WHERE unit_id=$3 AND recipient_staff_id=$4)=1 AND bool_and(body LIKE $5)
 AND NOT EXISTS(SELECT FROM notify.email_delivery) FROM notify.notification`, f.unit, f.staff, d.peer, d.operator, "%"+f.unit.String()+"%"+p.AccountID.String()+"%"+p.EndsOn.String()+"%").Scan(&ok); err != nil || !ok {
		t.Fatalf("refusal notices: %v", err)
	}
}

type refusalOrg struct{ org.Service }

func (refusalOrg) Unit(context.Context, value.ID) (org.UnitInfo, error) {
	return org.UnitInfo{FoundationID: value.NewID()}, nil
}

type noticePermissions struct {
	permissions
	holders   []value.ID
	principal value.ID
}

func (p *noticePermissions) HoldersOf(context.Context, string, access.Target) ([]value.ID, error) {
	return p.holders, nil
}
func (p *noticePermissions) MembersWithRole(_ context.Context, role string) ([]value.ID, error) {
	if role == "principal" {
		return []value.ID{p.principal}, nil
	}
	return nil, nil
}

type noticeAccounts struct {
	auth.Service
	account, staff value.ID
}

func (d noticeAccounts) Account(_ context.Context, id auth.AccountID) (auth.AccountInfo, error) {
	if id != d.account {
		return auth.AccountInfo{}, auth.ErrNotFound
	}
	return auth.AccountInfo{ID: d.account, StaffID: &d.staff}, nil
}
func (d noticeAccounts) AccountOfStaff(_ context.Context, id value.ID) (auth.AccountInfo, error) {
	if id != d.staff {
		return auth.AccountInfo{}, auth.ErrNotFound
	}
	return auth.AccountInfo{ID: d.account, StaffID: &d.staff}, nil
}
func (missingAccount) AccountOfStaff(context.Context, value.ID) (auth.AccountInfo, error) {
	return auth.AccountInfo{}, auth.ErrNotFound
}

type noticeDirectory struct{ people.Service }

func (noticeDirectory) Staff(_ context.Context, id value.ID, _ value.Date) (people.StaffInfo, error) {
	return people.StaffInfo{Email: id.String() + "@example.invalid"}, nil
}

func TestRoutedNotices(t *testing.T) {
	t.Parallel()
	f := setup(t)
	other, account := value.NewID(), value.NewID()
	p := &noticePermissions{permissions: permissions{id: f.staff}, holders: []value.ID{f.staff, other}, principal: other}
	f.Access = p
	f.People = noticeDirectory{}
	var log strings.Builder
	c := postgres.Consumers{Store: f.Store, Org: units{}, Accounts: noticeAccounts{account: account, staff: f.staff}, Log: slog.New(slog.NewTextHandler(&log, nil))}
	check := func(name, field string, id value.ID, want ...value.ID) {
		t.Helper()
		e, err := event.New(name, f.unit, f.clock.T, map[string]value.ID{field: id})
		if err != nil {
			t.Fatal(err)
		}
		for range 2 {
			if err = c.Handle(f.ctx, e); err != nil {
				t.Fatal(err)
			}
		}
		rows, err := f.db.Owner.Query(f.ctx, "SELECT recipient_staff_id FROM notify.notification WHERE source_key=$1 AND read_at IS NULL", e.ID.String())
		if err != nil {
			t.Fatal(err)
		}
		got, err := pgx.CollectRows(rows, pgx.RowTo[value.ID])
		if err != nil || len(got) != len(want) {
			t.Fatalf("%s got %v want %v: %v", name, got, want, err)
		}
		for _, v := range want {
			if !slices.Contains(got, v) {
				t.Fatal(name, "missing recipient")
			}
		}
	}
	check("finance.handover_submitted", "holder_staff_id", value.NewID(), f.staff, other)
	if len(f.deliveries(t, "queued")) != 2 {
		t.Fatal("handover email count")
	}
	check("finance.deposit_correction_requested", "requested_by", f.staff, other)
	check("finance.withdrawal_paid", "requested_by", f.staff, f.staff)
	check("finance.deduction_declined", "requested_by", f.staff, f.staff)
	check("finance.weekly_report_ready", "unit_id", f.unit, other)
	if len(f.deliveries(t, "queued")) != 4 {
		t.Fatal("weekly or approval email count")
	}
	// The treasurer a reminder names, and nobody once they may no longer read the report.
	check("finance.fees_overdue", "holder_staff_id", f.staff, f.staff)
	check("finance.fees_overdue", "holder_staff_id", value.NewID())
	check("importer.export_completed", "requestedBy", account, f.staff)
	check("setting.policy_change_proposed", "proposed_by", account, other)
	check("auth.account_deactivated", "accountId", account)
	if len(f.deliveries(t, "suppressed")) != 1 {
		t.Fatal("pending email not cancelled")
	}
	p.holders = nil
	check("finance.withdrawal_paid", "requested_by", f.staff)
	check("finance.handover_submitted", "holder_staff_id", value.NewID())
	var outcomes int
	if err := f.db.Owner.QueryRow(f.ctx, "SELECT count(*) FROM notify.inbox WHERE outcome='no_recipient'").Scan(&outcomes); err != nil || outcomes != 3 {
		t.Fatal(outcomes, err)
	}
	if !strings.Contains(log.String(), "notify-no-recipient") || !strings.Contains(log.String(), f.unit.String()) || !strings.Contains(log.String(), "verification_pending") || strings.Contains(log.String(), "@") {
		t.Fatal("missing or unsafe alert")
	}
}

func TestRejectUndeclaredNotice(t *testing.T) {
	t.Parallel()
	f := setup(t)
	err := pgx.BeginFunc(f.ctx, f.Pool, func(tx pgx.Tx) error {
		if e := db.ScopeTx(f.ctx, tx); e != nil {
			return e
		}
		return f.Enqueue(f.ctx, tx, a.Message{Template: a.VerificationPending, SourceKey: "invalid", To: []a.Recipient{{StaffID: f.staff}}, Params: map[string]string{"unitName": "Sekolah", "count": "1", "studentName": "Murid Contoh"}})
	})
	if !errors.Is(err, a.ErrInvalidMessage) {
		t.Fatal(err)
	}
	var count int
	if err = f.db.Owner.QueryRow(f.ctx, "SELECT (SELECT count(*) FROM notify.notification)+(SELECT count(*) FROM notify.email_delivery)").Scan(&count); err != nil || count != 0 {
		t.Fatal(count, err)
	}
}

func TestFourthAttemptSent(t *testing.T) {
	t.Parallel()
	f := setup(t)
	f.enqueue(t, "retry")
	f.provider.fail = 3
	f.clock.T = f.clock.T.Add(15 * time.Minute)
	for attempt := 1; attempt <= 4; attempt++ {
		if err := f.Sweep(f.ctx); err != nil {
			t.Fatal(err)
		}
		if f.provider.attempts != attempt {
			t.Fatal("unexpected attempt", f.provider.attempts)
		}
		f.clock.T = f.clock.T.Add(a.RetryDelay(attempt))
	}
	if len(f.deliveries(t, "sent")) != 1 {
		t.Fatal("retry did not deliver")
	}
}

// noStaff is a caller without a staff record in the unit, such as a member of the foundation board.
type noStaff struct{ access.Service }

func (noStaff) CurrentStaff(context.Context) (value.ID, error) {
	return value.ID{}, access.ErrForbidden
}

func TestInboxIsEmptyWithoutAStaffRecord(t *testing.T) {
	t.Parallel()
	f := setup(t)
	f.enqueue(t, "one")
	f.Access = noStaff{}
	page, err := f.List(f.ctx, a.Filter{Limit: 10})
	if err != nil || page.Items == nil || len(page.Items) != 0 {
		t.Fatalf("list: %+v %v", page, err)
	}
	if n, err := f.Count(f.ctx); err != nil || n.Unread != 0 {
		t.Fatalf("count: %+v %v", n, err)
	}
	if done, err := f.ReadAll(f.ctx, f.clock.T); err != nil || done.Updated != 0 {
		t.Fatalf("read all: %+v %v", done, err)
	}
	if _, err := f.Read(f.ctx, value.NewID()); !errors.Is(err, a.ErrMissing) {
		t.Fatalf("read one: %v", err)
	}
}
