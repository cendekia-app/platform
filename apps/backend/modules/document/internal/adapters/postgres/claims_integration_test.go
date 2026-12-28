//go:build integration

package postgres_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"io"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/document/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/document/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/tests/testpg"
)

var pg *testpg.Server

func TestMain(m *testing.M) { os.Exit(testpg.Main(m, &pg)) }

type fakeObjects struct {
	mu           sync.Mutex
	files        map[string][]byte
	openStarted  chan struct{}
	openRelease  chan struct{}
	onceStarted  sync.Once
	stageCalls   atomic.Int32
	deleteCalls  map[string]int
	failFirstDel map[string]bool
}

func newFakeObjects() *fakeObjects {
	return &fakeObjects{
		files:        map[string][]byte{},
		deleteCalls:  map[string]int{},
		failFirstDel: map[string]bool{},
	}
}

func (f *fakeObjects) Open(_ context.Context, key string) (io.ReadCloser, error) {
	if f.openStarted != nil {
		f.onceStarted.Do(func() { close(f.openStarted) })
	}
	if f.openRelease != nil {
		<-f.openRelease
	}
	f.mu.Lock()
	data, ok := f.files[key]
	f.mu.Unlock()
	if !ok {
		return nil, errors.New("missing")
	}
	return io.NopCloser(bytes.NewReader(bytes.Clone(data))), nil
}

func (f *fakeObjects) Stage(_ context.Context, _ pgx.Tx, key string, data []byte) error {
	f.stageCalls.Add(1)
	f.mu.Lock()
	f.files[key] = bytes.Clone(data)
	f.mu.Unlock()
	return nil
}

func (f *fakeObjects) Delete(_ context.Context, key string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.deleteCalls[key]++
	if f.failFirstDel[key] && f.deleteCalls[key] == 1 {
		return errors.New("temporary storage outage")
	}
	delete(f.files, key)
	return nil
}

func (f *fakeObjects) get(key string) ([]byte, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	b, ok := f.files[key]
	return bytes.Clone(b), ok
}

func (f *fakeObjects) delCount(key string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.deleteCalls[key]
}

type claimFixture struct {
	d             *testpg.Database
	appPool       *pgxpool.Pool
	consolePool   db.ConsolePool
	reconcilePool *pgxpool.Pool
	objects       *fakeObjects
	claims        postgres.Claims
	unit, actor   value.ID
}

func newClaimFixture(t *testing.T) *claimFixture {
	t.Helper()
	d := pg.NewDatabase(t)
	ctx := t.Context()
	if err := db.Migrate(ctx, d.OwnerURL, tenancy.Schema, tenancy.Migrations()); err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(ctx, d.OwnerURL, "document", os.DirFS("../../../migrations")); err != nil {
		t.Fatal(err)
	}
	appPool, err := db.OpenPool(ctx, d.AppURL, "document", 4)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(appPool.Close)
	consolePool, err := db.OpenConsolePool(ctx, d.ConsoleURL, 4)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(consolePool.Pool.Close)
	reconcilePool, err := db.OpenPool(ctx, d.ReconcileURL, "document", 2)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(reconcilePool.Close)
	stagingApp, err := db.OpenPool(ctx, d.AppURL, "document", 2)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stagingApp.Close)
	stagingConsole, err := db.OpenConsolePool(ctx, d.ConsoleURL, 2)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stagingConsole.Pool.Close)

	objects := newFakeObjects()
	return &claimFixture{
		d:             d,
		appPool:       appPool,
		consolePool:   consolePool,
		reconcilePool: reconcilePool,
		objects:       objects,
		claims:        postgres.Claims{Objects: objects, Pool: stagingApp, Console: stagingConsole},
		unit:          value.NewID(),
		actor:         value.NewID(),
	}
}

func (f *claimFixture) seedUpload(t *testing.T, purpose, kind string, data []byte, expiresIn time.Duration) (value.ID, string, string) {
	t.Helper()
	id := value.NewID()
	pending := "uploads/" + f.unit.String() + "/" + id.String()
	permanent := "units/" + f.unit.String() + "/" + purpose + "/" + id.String()
	_, err := f.d.Owner.Exec(t.Context(), `INSERT INTO document.upload(id,unit_id,purpose,declared_type,declared_size,object_key,created_by,expires_at)
 VALUES($1,$2,$3,$4,$5,$6,$7,clock_timestamp()+$8::interval)`,
		id, f.unit, purpose, kind, len(data), pending, f.actor, expiresIn)
	if err != nil {
		t.Fatal(err)
	}
	f.objects.mu.Lock()
	f.objects.files[pending] = bytes.Clone(data)
	f.objects.mu.Unlock()
	return id, pending, permanent
}

func (f *claimFixture) consoleCtx() context.Context {
	return tenancy.WithConsole(tenancy.WithSubject(context.Background(), f.actor.String()))
}

func TestClaimUploadDoesNotHoldRowLockDuringRead(t *testing.T) {
	t.Parallel()
	pdf := []byte("%PDF-1.7\nsynthetic-evidence\n%%EOF")

	t.Run("concurrent_lock_succeeds", func(t *testing.T) {
		f := newClaimFixture(t)
		id, _, permanent := f.seedUpload(t, "billing.activation_evidence", "application/pdf", pdf, time.Hour)
		f.objects.openStarted = make(chan struct{})
		f.objects.openRelease = make(chan struct{})

		done := make(chan error, 1)
		go func() {
			ctx := f.consoleCtx()
			done <- db.InConsoleTx(ctx, f.consolePool.Pool, func(tx pgx.Tx) error {
				_, err := f.claims.ClaimUpload(ctx, tx, &f.unit, id, "billing.activation_evidence")
				return err
			})
		}()

		<-f.objects.openStarted
		// Upload row must remain unlocked while the bounded storage read is blocked.
		if err := pgx.BeginFunc(t.Context(), f.d.Owner, func(tx pgx.Tx) error {
			var got value.ID
			return tx.QueryRow(t.Context(), `SELECT id FROM document.upload WHERE id=$1 FOR UPDATE NOWAIT`, id).Scan(&got)
		}); err != nil {
			close(f.objects.openRelease)
			t.Fatalf("upload row was locked during storage read: %v", err)
		}
		close(f.objects.openRelease)

		if err := <-done; err != nil {
			t.Fatalf("claim failed: %v", err)
		}
		got, ok := f.objects.get(permanent)
		if !ok || !bytes.Equal(got, pdf) {
			t.Fatalf("committed bytes mismatch: ok=%v len=%d", ok, len(got))
		}
	})

	t.Run("expired_during_read", func(t *testing.T) {
		f := newClaimFixture(t)
		id, _, _ := f.seedUpload(t, "billing.activation_evidence", "application/pdf", pdf, time.Hour)
		f.objects.openStarted = make(chan struct{})
		f.objects.openRelease = make(chan struct{})

		done := make(chan error, 1)
		go func() {
			ctx := f.consoleCtx()
			done <- db.InConsoleTx(ctx, f.consolePool.Pool, func(tx pgx.Tx) error {
				_, err := f.claims.ClaimUpload(ctx, tx, &f.unit, id, "billing.activation_evidence")
				return err
			})
		}()

		<-f.objects.openStarted
		if _, err := f.d.Owner.Exec(t.Context(), `UPDATE document.upload SET status='expired' WHERE id=$1`, id); err != nil {
			close(f.objects.openRelease)
			t.Fatal(err)
		}
		close(f.objects.openRelease)

		if err := <-done; !errors.Is(err, domain.ErrUploadNotFound) {
			t.Fatalf("expected ErrUploadNotFound after concurrent expiry, got %v", err)
		}
		if f.objects.stageCalls.Load() != 0 {
			t.Fatalf("Stage called %d times for expired upload", f.objects.stageCalls.Load())
		}
	})
}

func TestClaimUploadValidation(t *testing.T) {
	t.Parallel()
	f := newClaimFixture(t)
	wrongTypeID, _, _ := f.seedUpload(t, "billing.activation_evidence", "application/pdf", []byte("not-a-pdf"), time.Hour)
	expiredID, _, _ := f.seedUpload(t, "billing.activation_evidence", "application/pdf", []byte("%PDF-1.7\nok"), -time.Minute)

	ctx := f.consoleCtx()
	for name, tc := range map[string]struct {
		id     value.ID
		reason string
	}{
		"wrong_type": {wrongTypeID, "wrong_type"},
		"expired":    {expiredID, "expired"},
	} {
		t.Run(name, func(t *testing.T) {
			err := db.InConsoleTx(ctx, f.consolePool.Pool, func(tx pgx.Tx) error {
				_, err := f.claims.ClaimUpload(ctx, tx, &f.unit, tc.id, "billing.activation_evidence")
				return err
			})
			var inv domain.Invalid
			if !errors.As(err, &inv) || inv.Reason != tc.reason {
				t.Fatalf("got %v, want Invalid{%s}", err, tc.reason)
			}
		})
	}
	if f.objects.stageCalls.Load() != 0 {
		t.Fatalf("Stage called %d times on invalid uploads", f.objects.stageCalls.Load())
	}
	var tracked int
	if err := f.d.Owner.QueryRow(t.Context(), `SELECT count(*) FROM document.staged_object`).Scan(&tracked); err != nil || tracked != 0 {
		t.Fatalf("unexpected staged_object count %d: %v", tracked, err)
	}
}

func TestClaimUploadRollbackAndCleanupRetry(t *testing.T) {
	t.Parallel()
	f := newClaimFixture(t)
	pdf := []byte("%PDF-1.7\nsecret-activation-evidence\n%%EOF")
	id, _, permanent := f.seedUpload(t, "billing.activation_evidence", "application/pdf", pdf, time.Hour)

	forcedRollback := errors.New("forced rollback after staging")
	ctx := f.consoleCtx()
	err := db.InConsoleTx(ctx, f.consolePool.Pool, func(tx pgx.Tx) error {
		if _, err := f.claims.ClaimUpload(ctx, tx, &f.unit, id, "billing.activation_evidence"); err != nil {
			return err
		}
		return forcedRollback
	})
	if !errors.Is(err, forcedRollback) {
		t.Fatalf("expected forced rollback, got %v", err)
	}

	var status, state string
	var digest []byte
	err = f.d.Owner.QueryRow(t.Context(), `SELECT u.status,s.state,s.content_sha256
 FROM document.upload u JOIN document.staged_object s ON s.upload_id=u.id WHERE u.id=$1`, id).Scan(&status, &state, &digest)
	if err != nil {
		t.Fatal(err)
	}
	wantSum := sha256.Sum256(pdf)
	if status != "pending" || state != "staging" || !bytes.Equal(digest, wantSum[:]) {
		t.Fatalf("post-rollback state mismatch: status=%s state=%s", status, state)
	}

	f.objects.failFirstDel[permanent] = true
	purgeErr := postgres.PurgeUploads(t.Context(), f.reconcilePool, f.objects)
	if purgeErr == nil {
		t.Fatal("expected first purge to report failed deletion")
	}
	if strings.Contains(purgeErr.Error(), permanent) || strings.Contains(purgeErr.Error(), string(pdf)) {
		t.Fatalf("purge error leaked object key or contents: %v", purgeErr)
	}
	if _, exists := f.objects.get(permanent); !exists {
		t.Fatal("object deleted despite failed delete response")
	}

	if err := postgres.PurgeUploads(t.Context(), f.reconcilePool, f.objects); err != nil {
		t.Fatalf("retry purge failed: %v", err)
	}
	if _, exists := f.objects.get(permanent); exists {
		t.Fatal("abandoned object still present after retry purge")
	}
	if err := f.d.Owner.QueryRow(t.Context(), `SELECT state FROM document.staged_object WHERE upload_id=$1`, id).Scan(&state); err != nil || state != "deleted" {
		t.Fatalf("expected staged_object deleted, got %s (%v)", state, err)
	}
	if f.objects.delCount(permanent) != 2 {
		t.Fatalf("expected 2 delete attempts, got %d", f.objects.delCount(permanent))
	}
}

func TestClaimUploadRetryProtectsCommittedEvidence(t *testing.T) {
	t.Parallel()
	f := newClaimFixture(t)
	pdf := []byte("%PDF-1.7\ncommitted-evidence\n%%EOF")
	id, _, permanent := f.seedUpload(t, "billing.activation_evidence", "application/pdf", pdf, time.Hour)
	ctx := f.consoleCtx()

	// Attempt 1 stages and rolls back.
	_ = db.InConsoleTx(ctx, f.consolePool.Pool, func(tx pgx.Tx) error {
		if _, err := f.claims.ClaimUpload(ctx, tx, &f.unit, id, "billing.activation_evidence"); err != nil {
			t.Fatal(err)
		}
		return errors.New("abort attempt 1")
	})
	// Attempt 2 retries and commits.
	if err := db.InConsoleTx(ctx, f.consolePool.Pool, func(tx pgx.Tx) error {
		_, err := f.claims.ClaimUpload(ctx, tx, &f.unit, id, "billing.activation_evidence")
		return err
	}); err != nil {
		t.Fatalf("attempt 2 failed: %v", err)
	}

	if err := postgres.PurgeUploads(t.Context(), f.reconcilePool, f.objects); err != nil {
		t.Fatalf("purge failed: %v", err)
	}
	if f.objects.delCount(permanent) != 0 {
		t.Fatalf("cleanup attempted to delete committed object %d times", f.objects.delCount(permanent))
	}
	got, ok := f.objects.get(permanent)
	if !ok || !bytes.Equal(got, pdf) {
		t.Fatalf("committed object missing or altered after cleanup: ok=%v", ok)
	}
	var superseded, committed int
	if err := f.d.Owner.QueryRow(t.Context(), `SELECT count(*) FILTER(WHERE state='superseded'),count(*) FILTER(WHERE state='committed')
 FROM document.staged_object WHERE upload_id=$1`, id).Scan(&superseded, &committed); err != nil || superseded != 1 || committed != 1 {
		t.Fatalf("unexpected staged states superseded=%d committed=%d err=%v", superseded, committed, err)
	}
}

func TestClaimUploadRacingClaimsCommitOnce(t *testing.T) {
	t.Parallel()
	f := newClaimFixture(t)
	pdf := []byte("%PDF-1.7\nracing-evidence\n%%EOF")
	id, _, permanent := f.seedUpload(t, "billing.activation_evidence", "application/pdf", pdf, time.Hour)

	const racers = 4
	start := make(chan struct{})
	errs := make(chan error, racers)
	var wg sync.WaitGroup
	for range racers {
		wg.Go(func() {
			<-start
			ctx := f.consoleCtx()
			errs <- db.InConsoleTx(ctx, f.consolePool.Pool, func(tx pgx.Tx) error {
				_, err := f.claims.ClaimUpload(ctx, tx, &f.unit, id, "billing.activation_evidence")
				return err
			})
		})
	}
	close(start)
	wg.Wait()
	close(errs)

	var won, notFound int
	for err := range errs {
		switch {
		case err == nil:
			won++
		case errors.Is(err, domain.ErrUploadNotFound):
			notFound++
		default:
			t.Fatalf("unexpected racing error: %v", err)
		}
	}
	if won != 1 || notFound != racers-1 {
		t.Fatalf("won=%d notFound=%d, want 1 and %d", won, notFound, racers-1)
	}
	if f.objects.stageCalls.Load() != 1 {
		t.Fatalf("Stage called %d times, want 1", f.objects.stageCalls.Load())
	}
	if err := postgres.PurgeUploads(t.Context(), f.reconcilePool, f.objects); err != nil {
		t.Fatal(err)
	}
	got, ok := f.objects.get(permanent)
	if !ok || !bytes.Equal(got, pdf) {
		t.Fatalf("committed object unavailable after cleanup: ok=%v", ok)
	}
}

func TestStagedObjectIsolation(t *testing.T) {
	t.Parallel()
	f := newClaimFixture(t)
	logo := []byte("\x89PNG\r\n\x1a\n")
	logoID, _, logoKey := f.seedUpload(t, "unit_logo", "image/png", logo, time.Hour)
	pdf := []byte("%PDF-1.7\nprivate\n%%EOF")
	pdfID, _, _ := f.seedUpload(t, "billing.activation_evidence", "application/pdf", pdf, time.Hour)

	unitCtx := tenancy.With(tenancy.WithSubject(t.Context(), f.actor.String()), tenancy.Scope{Unit: f.unit, Subject: f.actor.String(), Write: true})
	if err := pgx.BeginFunc(unitCtx, f.appPool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(unitCtx, tx); err != nil {
			return err
		}
		_, err := f.claims.ClaimUpload(unitCtx, tx, nil, logoID, "unit_logo")
		return err
	}); err != nil {
		t.Fatalf("tenant logo claim: %v", err)
	}
	if got, ok := f.objects.get(logoKey); !ok || !bytes.Equal(got, logo) {
		t.Fatal("tenant logo bytes missing")
	}

	_ = db.InConsoleTx(f.consoleCtx(), f.consolePool.Pool, func(tx pgx.Tx) error {
		_, err := f.claims.ClaimUpload(f.consoleCtx(), tx, &f.unit, pdfID, "billing.activation_evidence")
		return err
	})

	// Other unit cannot see Unit A's staged_object rows or console evidence rows.
	otherCtx := tenancy.With(t.Context(), tenancy.Scope{Unit: value.NewID(), Subject: value.NewID().String(), Write: true})
	if err := pgx.BeginFunc(otherCtx, f.appPool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(otherCtx, tx); err != nil {
			return err
		}
		var n int
		if err := tx.QueryRow(otherCtx, `SELECT count(*) FROM document.staged_object`).Scan(&n); err != nil || n != 0 {
			t.Fatalf("other unit saw %d staged_object rows: %v", n, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	// Same unit under cendekia_app cannot see console purpose staged_object rows.
	if err := pgx.BeginFunc(unitCtx, f.appPool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(unitCtx, tx); err != nil {
			return err
		}
		var n int
		if err := tx.QueryRow(unitCtx, `SELECT count(*) FROM document.staged_object WHERE upload_id=$1`, pdfID).Scan(&n); err != nil || n != 0 {
			t.Fatalf("tenant role saw %d console staged_object rows: %v", n, err)
		}
		// Cannot revert a committed row or mark deleted.
		tag, err := tx.Exec(unitCtx, `UPDATE document.staged_object SET state='staging',committed_at=NULL WHERE upload_id=$1`, logoID)
		if err != nil {
			t.Fatal(err)
		}
		if tag.RowsAffected() != 0 {
			t.Fatal("tenant role mutated committed staged_object row")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	// Reconcile cannot update non-expired document.upload rows, mutate committed rows, or delete staged_object.
	if err := pgx.BeginFunc(t.Context(), f.reconcilePool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(t.Context(), `UPDATE document.upload SET status='expired' WHERE id=$1`, pdfID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 0 {
			t.Fatal("reconcile updated non-expired upload")
		}
		tag, err = tx.Exec(t.Context(), `UPDATE document.staged_object SET state='deleted',resolved_at=clock_timestamp() WHERE upload_id=$1`, pdfID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 0 {
			t.Fatal("reconcile updated committed staged_object")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	var pgErr *pgconn.PgError
	if err := pgx.BeginFunc(t.Context(), f.reconcilePool, func(tx pgx.Tx) error {
		_, err := tx.Exec(t.Context(), `DELETE FROM document.staged_object`)
		return err
	}); !errors.As(err, &pgErr) || pgErr.Code != "42501" {
		t.Fatalf("reconcile DELETE expected 42501, got %v", err)
	}
}
