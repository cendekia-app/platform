package messaging_test

import (
	"crypto/x509"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"sync/atomic"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/modules/integration/internal/adapters/messaging"
	"github.com/cendekia-app/platform/apps/backend/modules/integration/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/integration/internal/domain"
)

func anywhere(netip.Addr) bool { return true }

func message() application.Message {
	return application.Message{ID: "msg_1", Signature: "v1,abc", At: time.Unix(1_800_000_000, 0), Body: json.RawMessage(`{"id":"msg_1"}`)}
}

func rootsOf(s *httptest.Server) *x509.CertPool {
	roots := x509.NewCertPool()
	roots.AddCert(s.Certificate())
	return roots
}

func TestPostSendsTheSignedMessage(t *testing.T) {
	t.Parallel()
	got := make(chan *http.Request, 1)
	s := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if string(body) != `{"id":"msg_1"}` {
			t.Errorf("body = %s", body)
		}
		got <- r
		w.WriteHeader(http.StatusAccepted)
	}))
	defer s.Close()
	if status := messaging.New(anywhere, rootsOf(s)).Post(t.Context(), s.URL, message()); status != http.StatusAccepted {
		t.Fatalf("status = %d", status)
	}
	r := <-got
	for name, want := range map[string]string{"webhook-id": "msg_1", "webhook-timestamp": "1800000000", "webhook-signature": "v1,abc", "content-type": "application/json"} {
		if r.Method != http.MethodPost || r.Header.Get(name) != want {
			t.Errorf("%s %s = %q, want %q", r.Method, name, r.Header.Get(name), want)
		}
	}
}

// AC-009: the check is on the address a name leads to. "localhost" and the server's own address both end at loopback.
func TestPostStaysOutOfOurOwnNetwork(t *testing.T) {
	t.Parallel()
	var calls atomic.Int32
	s := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { calls.Add(1) }))
	defer s.Close()
	_, port, err := net.SplitHostPort(s.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	c := messaging.New(domain.PublicAddress, rootsOf(s))
	for _, address := range []string{s.URL, "https://localhost:" + port} {
		if status := c.Post(t.Context(), address, message()); status != 0 {
			t.Errorf("%s answered %d", address, status)
		}
	}
	if calls.Load() != 0 {
		t.Errorf("%d requests came in", calls.Load())
	}
}

func TestPostFollowsNoRedirectAndNoPlainHTTP(t *testing.T) {
	t.Parallel()
	var calls atomic.Int32
	plain := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { calls.Add(1) }))
	defer plain.Close()
	s := httptest.NewTLSServer(http.RedirectHandler(plain.URL, http.StatusTemporaryRedirect))
	defer s.Close()
	c := messaging.New(anywhere, rootsOf(s))
	if status := c.Post(t.Context(), s.URL, message()); status != http.StatusTemporaryRedirect {
		t.Errorf("a redirect answered %d", status)
	}
	if status := c.Post(t.Context(), plain.URL, message()); status != 0 {
		t.Errorf("plain http answered %d", status)
	}
	if status := messaging.New(anywhere, nil).Post(t.Context(), s.URL, message()); status != 0 {
		t.Errorf("an unknown certificate answered %d", status)
	}
	if calls.Load() != 0 {
		t.Errorf("%d requests came in", calls.Load())
	}
}
