//go:build integration

package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
)

var enableAudit = fx.Decorate(func(c config.Config) config.Config { c.AuditViewerEnabled = true; return c })

type trailFiles struct{ bytes.Buffer }

func (b *trailFiles) PutTrail(_ context.Context, _ string, r io.Reader, _ int64) error {
	_, err := io.Copy(&b.Buffer, r)
	return err
}
func (*trailFiles) DownloadURL(context.Context, string) (string, error) {
	return "https://files.invalid/signed", nil
}
func TestAuditExport(t *testing.T) {
	ctx := t.Context()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, access.Module, org.Module, audit.Module)
	u := value.NewID()
	seedOrgUnits(t, d.Owner, value.NewID(), u)
	for _, sql := range []string{
		"INSERT INTO access.membership(unit_id,subject,read_only) VALUES($1,'principal',false)",
		"INSERT INTO access.membership_role(unit_id,subject,role) VALUES($1,'principal','principal')",
		`INSERT INTO audit.entry(id,unit_id,seq,prev_hash,hash,occurred_at,actor_kind,actor_subject,action,target_type,target_id,note)
 SELECT uuidv7(),$1,1,decode(repeat('00',32),'hex'),decode(repeat('11',32),'hex'),'2027-01-01 00:00+07','staff','test','finance.deposit.create','finance.deposit',uuidv7(),'=1+1'`,
		"INSERT INTO audit.chain_head SELECT unit_id,seq,hash FROM audit.entry WHERE unit_id=$1",
	} {
		if _, err := d.Owner.Exec(ctx, sql, u); err != nil {
			t.Fatal(err)
		}
	}
	files := &trailFiles{}
	var bus event.Bus
	h := signedInHandler(t, d.AppURL, access.Module, org.Module, audit.Module, enableAudit, fx.Provide(func() audit.TrailFiles { return files }), fx.Populate(&bus))
	callExport := func(path, body string, want int) string {
		t.Helper()
		method := "POST"
		if body == "" {
			method = "GET"
		}
		req := httptest.NewRequestWithContext(ctx, method, "/api/v1/audit/exports"+path, strings.NewReader(body))
		req.Header.Set(testSubject, "principal")
		req.Header.Set(tenancy.Header, u.String())
		req.Header.Set("Idempotency-Key", "synthetic")
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != want {
			t.Fatalf("want %d got %d %s", want, w.Code, w.Body)
		}
		return w.Body.String()
	}
	callExport("", `{"from":"2027-01-01","to":"2028-01-02"}`, 422)
	body := `{"from":"2027-01-01","to":"2027-12-31","actorSubject":"test"}`
	var job struct{ ID string }
	if json.Unmarshal([]byte(callExport("", body, 202)), &job) != nil || job.ID == "" {
		t.Fatal("no id")
	}
	if !strings.Contains(callExport("", body, 202), job.ID) {
		t.Fatal("replay")
	}
	var e event.Event
	if err := d.Owner.QueryRow(ctx, "SELECT id,name,unit_id,occurred_at,payload FROM audit.outbox").Scan(&e.ID, &e.Name, &e.UnitID, &e.OccurredAt, &e.Payload); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := bus.Dispatch(tenancy.With(ctx, tenancy.Scope{Unit: u, Write: true, Subject: event.RelaySubject}), e); err != nil {
			t.Fatal(err)
		}
	}
	if strings.Count(files.String(), "'=1+1") != 1 || !strings.Contains(callExport("/"+job.ID, "", 200), "files.invalid") {
		t.Fatal("missing CSV or URL")
	}
	var count int
	if err := d.Owner.QueryRow(ctx, "SELECT count(*) FROM audit.read_entry WHERE purpose='export' AND target_count=1 AND actor_subject='principal'").Scan(&count); err != nil || count != 1 {
		t.Fatal(count, err)
	}
}
