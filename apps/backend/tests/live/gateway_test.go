//go:build e2e

package live

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// apiPlaceholder is the API URL the school app is built with; each origin
// serves the build with its own address in its place.
const apiPlaceholder = "http://api.live-stack.invalid"

// familyAddress is the header with which a journey says where on the internet its family sits. Without it every family would share
// this machine's address and the limit on online forms.
const familyAddress = "X-Live-Address"

var roleNames = []string{"operator", "treasurer", "teller", "homeroom_teacher", "principal", "smp_principal", "foundation_board", "console", "closing_operator", "closing_principal", "teacher", "homeroom_4b", "guardian", "second_guardian", "pay_guardian", "pay_second_guardian", "student", "second_student", "applicant", "second_applicant", "visitor", "counselor", "tk_operator", "tk_teacher", "tk_guardian", "tk_second_guardian", "mi_operator", "mi_teacher", "mi_guardian", "mi_second_guardian", "mi_principal", "mi_student", "mi_second_student", "mdt_operator", "mdt_teacher", "mdt_principal", "mdt_guardian", "mdt_second_guardian", "psn_operator", "psn_caretaker", "psn_keeper", "psn_principal", "psn_guardian", "psn_second_guardian", "ink_operator", "ink_teacher", "ink_support", "ink_principal", "ink_guardian", "ink_second_guardian", "lkp_operator", "lkp_tutor", "lkp_principal", "lkp_guardian", "lkp_second_guardian", "lkp_student", "lkp_second_student", "ktn_operator", "ktn_keeper", "ktn_cashier", "ktn_treasurer", "ktn_principal", "ktn_guardian", "ktn_second_guardian", "ride_ktn_guardian", "ride_ktn_second_guardian", "kop_operator", "kop_officer", "kop_supervisor", "kop_member", "kop_principal", "kop_guardian", "kop_second_guardian", "smk_operator", "smk_teacher", "smk_colleague", "smk_principal", "smk_guardian", "smk_second_guardian", "smk_student", "smk_second_student", "spk_operator", "spk_teacher", "spk_principal", "spk_guardian", "spk_second_guardian", "office_treasurer", "csr_treasurer", "office_principal", "csr_principal", "csr_board", "next_principal", "tk_board", "librarian", "gate_guardian", "gate_second_guardian",
	"mts_360_operator", "mts_360_teacher", "mts_360_teller", "mts_360_treasurer", "mts_360_principal", "mts_1280_operator", "mts_1280_teacher", "mts_1280_teller", "mts_1280_treasurer", "mts_1280_principal",
}

// serveRoles opens one 127.0.0.1 origin per role. It serves the web build (the
// console's for "console") and hands /api/ to the api with that role's session,
// so any browser acts as a role by opening its URL.
func serveRoles(t *testing.T, api http.Handler, idp identity, accounts map[string]value.ID, dist string) map[string]string {
	t.Helper()
	first := 0
	if raw := os.Getenv(portEnv); raw != "" {
		var err error
		if first, err = strconv.Atoi(raw); err != nil {
			t.Fatalf("%s: %v", portEnv, err)
		}
	}
	out := map[string]string{}
	for i, role := range roleNames {
		port := 0
		if first != 0 {
			port = first + i
		}
		l, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", fmt.Sprintf("127.0.0.1:%d", port))
		if err != nil {
			t.Fatal(err)
		}
		host := l.Addr().String()
		app := "web"
		if role == "console" {
			app = "admin"
		}
		session := "" // a visitor has no account
		if role != "visitor" {
			session = "Bearer " + idp.token(t, accounts[role])
		}
		server := &http.Server{
			Handler:           origin(api, idp.mail, session, host, os.DirFS(filepath.Join(dist, app))),
			ReadHeaderTimeout: 5 * time.Second,
		}
		go func() {
			if err := server.Serve(l); !errors.Is(err, http.ErrServerClosed) {
				t.Error(err)
			}
		}()
		t.Cleanup(func() { _ = server.Shutdown(context.WithoutCancel(t.Context())) })
		out[role] = "http://" + host
	}
	return out
}

func origin(api http.Handler, mail *mailbox, session, host string, build fs.FS) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Another site resolving its own name to 127.0.0.1 gets nothing.
		if r.Host != host {
			http.Error(w, "unknown host", http.StatusForbidden)
			return
		}
		if r.URL.Path == mailboxPath {
			mail.open(w, r)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/") {
			r.Header.Del("Authorization")
			if session != "" {
				r.Header.Set("Authorization", session)
			}
			if from := r.Header.Get(familyAddress); from != "" {
				r.RemoteAddr = net.JoinHostPort(from, "443")
			}
			api.ServeHTTP(w, r)
			return
		}
		name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if info, err := fs.Stat(build, name); err != nil || info.IsDir() {
			name = "index.html" // the router owns every other path
		}
		body, err := fs.ReadFile(build, name)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		if strings.HasSuffix(name, ".js") {
			body = bytes.ReplaceAll(body, []byte(apiPlaceholder), []byte("http://"+host))
		}
		w.Header().Set("Cache-Control", "no-store")
		http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(body))
	})
}
