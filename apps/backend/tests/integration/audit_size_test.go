//go:build integration

package integration

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
)

const trailSize = 1_000_000

// checkedTrail reads an export as it arrives and keeps only what the test needs, not a gigabyte of rows.
type checkedTrail struct {
	rows, next int
	bad        string
}

func (c *checkedTrail) PutTrail(_ context.Context, _ string, r io.Reader, _ int64) error {
	c.next = trailSize
	rows := csv.NewReader(r)
	rows.ReuseRecord = true
	head, err := rows.Read()
	if err != nil {
		return err
	}
	seq := slices.Index(head, "seq")
	for {
		row, err := rows.Read()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		if row[seq] != strconv.Itoa(c.next) && c.bad == "" {
			c.bad = row[seq]
		}
		c.rows, c.next = c.rows+1, c.next-1
	}
}

func (*checkedTrail) DownloadURL(context.Context, string) (string, error) {
	return "https://files.invalid/signed", nil
}

func p95(took []time.Duration) time.Duration {
	slices.Sort(took)
	return took[len(took)*95/100]
}

// TestAuditTrailAtSize measures spec 0009 AC-012 and AC-014 (NFR-001, NFR-004, NFR-005) on a million entries of one unit.
func TestAuditTrailAtSize(t *testing.T) {
	if os.Getenv("CDK_SIZE") == "" {
		t.Skip("set CDK_SIZE to measure a unit with a million audit entries")
	}
	ctx := t.Context()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, access.Module, org.Module, audit.Module)
	u := value.NewID()
	seedOrgUnits(t, d.Owner, value.NewID(), u)
	for _, sql := range []string{
		"INSERT INTO access.membership(unit_id,subject,read_only) VALUES($1,'principal',false)",
		"INSERT INTO access.membership_role(unit_id,subject,role) VALUES($1,'principal','principal')",
		`INSERT INTO audit.entry(id,unit_id,seq,prev_hash,hash,occurred_at,actor_kind,actor_subject,role,action,target_type,target_id,changes)
 SELECT uuidv7(),$1,n,decode(repeat('00',32),'hex'),decode(repeat('11',32),'hex'),'2027-01-01 00:00+07'::timestamptz+n*interval '31 seconds','staff',
 'teacher-'||n%40,'homeroom_teacher',CASE WHEN n%50000=0 THEN 'finance.day.lock' ELSE 'finance.deposit.create' END,'finance.deposit',uuidv7(),
 '[{"field":"amount","new":25000}]'
 FROM generate_series(1,1000000) n`,
		"INSERT INTO audit.chain_head SELECT unit_id,seq,hash FROM audit.entry WHERE unit_id=$1 AND seq=1000000",
	} {
		if _, err := d.Owner.Exec(ctx, sql, u); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := d.Owner.Exec(ctx, "ANALYZE audit.entry"); err != nil {
		t.Fatal(err)
	}
	files := &checkedTrail{}
	var bus event.Bus
	h := signedInHandler(t, d.AppURL, access.Module, org.Module, audit.Module, fx.Provide(func() audit.TrailFiles { return files }), fx.Populate(&bus))
	svc, pool := auditService(t, d.AppURL)
	call := func(method, path, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequestWithContext(ctx, method, "/api/v1/audit"+path, strings.NewReader(body))
		req.Header.Set(testSubject, "principal")
		req.Header.Set(tenancy.Header, u.String())
		req.Header.Set("Idempotency-Key", "size")
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		return w
	}

	for name, query := range map[string]string{
		"first page":    "",
		"one year":      "from=2027-01-01&to=2027-12-31",
		"one teacher":   "from=2027-01-01&to=2027-12-31&actorSubject=teacher-7",
		"a rare action": "from=2027-01-01&to=2027-12-31&action=finance.day.lock",
		"no match":      "from=2027-01-01&to=2027-12-31&actorSubject=nobody",
	} {
		took := make([]time.Duration, 20)
		for i := range took {
			start := time.Now()
			if w := call(http.MethodGet, "/entries?"+query, ""); w.Code != http.StatusOK {
				t.Fatalf("%s: %d %s", name, w.Code, w.Body)
			}
			took[i] = time.Since(start)
		}
		if got := p95(took); got > 2*time.Second {
			t.Errorf("%s: p95 %s, more than 2 s", name, got)
		} else {
			t.Logf("%s: p95 %s", name, got)
		}
	}

	// Twenty writes a second in one unit for ten seconds.
	scoped := tenancy.With(ctx, tenancy.Scope{Unit: u, Write: true, Subject: "teacher-1"})
	scoped = tenancy.WithActor(scoped, tenancy.Actor{Kind: tenancy.ActorUser, Subject: "teacher-1", Role: "homeroom_teacher"})
	took := make([]time.Duration, 0, 200)
	tick := time.NewTicker(50 * time.Millisecond)
	defer tick.Stop()
	for range cap(took) {
		<-tick.C
		if err := pgx.BeginFunc(scoped, pool, func(tx pgx.Tx) error {
			if err := db.ScopeTx(scoped, tx); err != nil {
				return err
			}
			start := time.Now()
			err := svc.Record(scoped, tx, audit.Entry{Action: "finance.deposit.create", TargetType: "finance.deposit", TargetID: value.NewID()})
			took = append(took, time.Since(start))
			return err
		}); err != nil {
			t.Fatal(err)
		}
	}
	if got := p95(took); got > 10*time.Millisecond {
		t.Errorf("Record: p95 %s, more than 10 ms", got)
	} else {
		t.Logf("Record: p95 %s", got)
	}

	var job struct{ ID string }
	if w := call(http.MethodPost, "/exports", `{"from":"2027-01-01","to":"2027-12-31"}`); w.Code != http.StatusAccepted || json.Unmarshal(w.Body.Bytes(), &job) != nil {
		t.Fatalf("export: %d %s", w.Code, w.Body)
	}
	var e event.Event
	if err := d.Owner.QueryRow(ctx, "SELECT id,name,unit_id,occurred_at,payload FROM audit.outbox WHERE name='audit.export_requested'").Scan(&e.ID, &e.Name, &e.UnitID, &e.OccurredAt, &e.Payload); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	if err := bus.Dispatch(tenancy.With(ctx, tenancy.Scope{Unit: u, Write: true, Subject: event.RelaySubject}), e); err != nil {
		t.Fatal(err)
	}
	t.Logf("export: %d rows in %s", files.rows, time.Since(start).Round(time.Millisecond))
	if files.rows != trailSize || files.next != 0 || files.bad != "" {
		t.Errorf("export: %d rows, ends before %d, first wrong %q", files.rows, files.next, files.bad)
	}
	if took := time.Since(start); took > 5*time.Minute {
		t.Errorf("export took %s, more than 5 minutes", took)
	}
	if w := call(http.MethodGet, "/exports/"+job.ID, ""); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "files.invalid") {
		t.Errorf("link: %d %s", w.Code, w.Body)
	}
}
