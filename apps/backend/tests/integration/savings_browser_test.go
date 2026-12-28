//go:build integration && web

package integration

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// TestSavingsRoles uses the same handlers and synthetic sign-in as the role
// matrix. Serve the browser build on the test origin, without changing API CORS.
func TestSavingsRoles(t *testing.T) {
	t.Parallel()
	w := newSavingsWorld(t)
	w.enableTeller()
	w.exec("INSERT INTO flag.feature_flags (key,unit_id,enabled) VALUES ('finance.teller_deposit',$1,true),('finance.cash_custody',$1,true),('finance.day_close',$1,true)", w.unit)
	// Give the teller a known empty
	// account so the deposit and handover refer to the same ledger row.
	cash := value.NewID()
	w.exec(`INSERT INTO finance.ledger_account (id,unit_id,kind,holder_kind,holder_id,normal_side)
   VALUES ($1,$2,'custody_cash','staff',$3,'debit')`, cash, w.unit, w.staff["teller"])
	const web = "../../../frontend/web"
	mux := http.NewServeMux()
	mux.Handle("/api/", w.router)
	// The synthetic sign-in has no verified session, so the handlers answer getMyAccount with 501. The deposit
	// form reads the caller's account ID from it.
	mux.HandleFunc("GET /api/v1/auth/me", func(rw http.ResponseWriter, r *http.Request) {
		rw.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(rw).Encode(map[string]any{
			"linked": true, "account": map[string]any{"id": r.Header.Get(testSubject), "kind": "staff", "status": "active"},
			"mfa": map[string]any{"required": false, "verified": true},
		})
	})
	mux.HandleFunc("/finance/savings", func(rw http.ResponseWriter, r *http.Request) { http.ServeFile(rw, r, web+"/dist/live/index.html") })
	mux.Handle("/", http.FileServer(http.Dir(web+"/dist/live")))
	server := httptest.NewServer(mux)
	defer server.Close()
	cmd := exec.CommandContext(t.Context(), "pnpm", "exec", "playwright", "test", "--config=playwright.live.config.ts")
	cmd.Dir = web
	cmd.Env = append(os.Environ(), "LIVE_API="+server.URL, "LIVE_CASH="+cash.String(), "LIVE_UNIT="+w.unit.String(),
		"LIVE_ACCOUNT="+w.accounts["desk"].String(), "LIVE_TEACHER="+w.subjects["homeroom_a"], "LIVE_TELLER="+w.subjects["teller"], "LIVE_TREASURER="+w.subjects["treasurer"], "LIVE_CLASS="+w.classes["homeroom_a"].String())
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
}
