//go:build integration

package integration

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
)

// AC-010 exercises every page under the real role and tenant middleware.
func TestAuditViewerPages(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, access.Module, org.Module, audit.Module)
	u := value.NewID()
	seedOrgUnits(t, d.Owner, value.NewID(), u)
	for _, role := range []string{"operator", "principal"} {
		if _, err := d.Owner.Exec(ctx, "INSERT INTO access.membership(unit_id,subject,read_only) VALUES($1,$2,false)", u, role); err != nil {
			t.Fatal(err)
		}
		if _, err := d.Owner.Exec(ctx, "INSERT INTO access.membership_role(unit_id,subject,role) VALUES($1,$2,$2)", u, role); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := d.Owner.Exec(ctx, `INSERT INTO audit.entry(id,unit_id,seq,prev_hash,hash,occurred_at,actor_kind,actor_subject,action,target_type,target_id)
 SELECT uuidv7(),$1,n,decode(repeat('00',32),'hex'),decode(repeat('11',32),'hex'),'2027-01-11 12:00:00+07','staff',
 CASE WHEN n%2=0 THEN 'teacher' ELSE 'other' END,'finance.deposit.create','finance.deposit',uuidv7()
 FROM generate_series(1,3000) n`, u); err != nil {
		t.Fatal(err)
	}
	h := signedInHandler(t, d.AppURL, access.Module, org.Module, audit.Module, enableAudit)
	list := func(role, query string) *httptest.ResponseRecorder {
		req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/api/v1/audit/entries?"+query, nil)
		req.Header.Set(testSubject, role)
		req.Header.Set(tenancy.Header, u.String())
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		return w
	}
	if w := list("operator", ""); w.Code != 403 {
		t.Fatalf("operator: %d", w.Code)
	}
	if w := list("principal", "from=2027-01-31&to=2027-01-01"); w.Code != 422 {
		t.Fatalf("invalid range: %d", w.Code)
	}
	query := "from=2027-01-01&to=2027-01-31&actorSubject=teacher&action=finance.deposit.create"
	cursor := ""
	for seq := 3000; seq > 0; {
		w := list("principal", query+cursor)
		var page struct {
			Items      []struct{ Seq int }
			NextCursor string
		}
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &page) != nil || len(page.Items) != 50 {
			t.Fatalf("page status %d length %d", w.Code, len(page.Items))
		}
		for _, item := range page.Items {
			if item.Seq != seq {
				t.Fatalf("got seq %d, want %d", item.Seq, seq)
			}
			seq -= 2
		}
		if (seq == 0) != (page.NextCursor == "") {
			t.Fatal("incorrect end of pagination")
		}
		cursor = "&cursor=" + page.NextCursor
	}
}
