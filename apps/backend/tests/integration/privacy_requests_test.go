//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/privacy"
)

type privacyPeople struct {
	people.Service
	id value.ID
}

func (p privacyPeople) Student(_ context.Context, id value.ID) (people.StudentInfo, error) {
	if id != p.id {
		return people.StudentInfo{}, people.ErrNotFound
	}
	return people.StudentInfo{}, nil
}
func TestPrivacyRequests(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, access.Module, org.Module, audit.Module, privacy.Module)
	unit, neighbour, f, student := value.NewID(), value.NewID(), value.NewID(), value.NewID()
	seedOrgUnits(t, d.Owner, f, unit, neighbour)
	for _, stmt := range []string{
		"INSERT INTO access.membership(unit_id,subject,read_only) VALUES($1,'neighbour',false)",
		"INSERT INTO access.membership_role(unit_id,subject,role) VALUES($1,'neighbour','operator')",
	} {
		if _, e := d.Owner.Exec(ctx, stmt, neighbour); e != nil {
			t.Fatal(e)
		}
	}
	for _, role := range []string{"operator", "principal"} {
		if _, e := d.Owner.Exec(ctx, "INSERT INTO access.membership(unit_id,subject,read_only) VALUES($1,$2,false)", unit, role); e != nil {
			t.Fatal(e)
		}
		if _, e := d.Owner.Exec(ctx, "INSERT INTO access.membership_role(unit_id,subject,role) VALUES($1,$2,$2)", unit, role); e != nil {
			t.Fatal(e)
		}
	}
	clock := value.FixedClock{T: time.Date(2027, 1, 11, 2, 0, 0, 0, time.UTC)}
	h := signedInHandler(t, d.AppURL, access.Module, org.Module, audit.Module, privacy.Module,
		fx.Provide(func() people.Service { return privacyPeople{id: student} }),
		fx.Decorate(func(cfg config.Config) config.Config {
			cfg.PrivacyEnabled = true
			cfg.PrivacyRequestsEnabled = true
			cfg.PrivacyResponseHours = map[string]int{"access": 72}
			return cfg
		}),
		fx.Decorate(func(value.Clock) value.Clock { return clock }))
	at := unit
	callReq := func(role, path, key, body string, status int) string {
		t.Helper()
		method := "POST"
		if body == "" {
			method = "GET"
		}
		req := httptest.NewRequestWithContext(ctx, method, "/api/v1/privacy/data-subject-requests"+path, strings.NewReader(body))
		req.Header.Set(tenancy.Header, at.String())
		req.Header.Set(testSubject, role)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", key)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != status {
			t.Fatalf("%s got %d want %d: %s", path, w.Code, status, w.Body)
		}
		return w.Body.String()
	}
	body := `{"subjectType":"student","subjectId":"` + student.String() + `","requesterRelation":"guardian_of_student","type":"access","identityCheck":"identity_card_seen","receivedAt":"2027-01-11T09:00:00+07:00","description":"synthetic private text"}`
	callReq("operator", "", "old", strings.Replace(body, "01-11", "01-03", 1), 422)
	var r struct {
		ID    string
		DueAt time.Time
	}
	if json.Unmarshal([]byte(callReq("operator", "", "one", body, 201)), &r) != nil || !r.DueAt.Equal(clock.T.Add(72*time.Hour)) {
		t.Fatal("wrong due time")
	}
	callReq("operator", "/"+r.ID, "", "", 200)
	if got := callReq("operator", "", "stranger", strings.Replace(body, student.String(), value.NewID().String(), 1), 422); !strings.Contains(got, "subject-not-found") {
		t.Fatal(got)
	}
	// Spec 0009 AC-018: another school neither lists nor opens it, and a forged school is refused.
	if got := callReq("neighbour", "", "", "", 403); !strings.Contains(got, "no-membership") {
		t.Fatal(got)
	}
	at = neighbour
	if got := callReq("neighbour", "", "", "", 200); strings.Contains(got, r.ID) {
		t.Fatal("another school lists the request")
	}
	callReq("neighbour", "/"+r.ID, "", "", 404)
	at = unit
	callReq("operator", "/"+r.ID+"/start", "", "{}", 200)
	callReq("operator", "/"+r.ID+"/refuse", "", `{"note":"secret note"}`, 403)
	callReq("principal", "/"+r.ID+"/refuse", "", `{"note":"secret note"}`, 200)
	callReq("principal", "/"+r.ID+"/complete", "", `{"note":"done"}`, 409)
	callReq("operator", "", "two", body, 201)
	callReq("operator", "", "three", strings.Replace(body, "01-11", "01-08", 1), 201)
	p, err := db.OpenPool(ctx, d.ReconcileURL, privacy.Name, 1)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	for range 2 {
		if err := privacy.PublishDue(ctx, p, value.FixedClock{T: clock.T.Add(42 * time.Hour)}); err != nil {
			t.Fatal(err)
		}
	}
	var n, late int
	if e := d.Owner.QueryRow(ctx, `SELECT count(*),count(*) FILTER(WHERE payload->>'overdue'='true') FROM privacy.outbox`).Scan(&n, &late); e != nil || n != 2 || late != 1 {
		t.Fatal(n, late, e)
	}
	if e := d.Owner.QueryRow(ctx, "SELECT count(*) FROM audit.entry WHERE changes::text LIKE '%secret note%' OR changes::text LIKE '%private text%'").Scan(&n); e != nil || n != 0 {
		t.Fatal("sensitive text in audit")
	}
}
