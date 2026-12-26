package cloudtasks

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"

	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestRelayTask(t *testing.T) {
	cfg := config.Config{RelayURL: "https://worker.invalid", RelayQueue: "projects/example/locations/test/queues/relay", RelayInvoker: "synthetic"}
	q, err := New(cfg, value.FixedClock{T: time.Unix(101, 0)}, nil)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	q.client.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
		w := httptest.NewRecorder()
		if r.URL.Host == "metadata.google.internal" {
			w.Header().Set("Metadata-Flavor", "Google")
			_, _ = io.WriteString(w, `{"access_token":"fake"}`)
		} else {
			if r.Header.Get("Authorization") != "Bearer fake" || r.Method != http.MethodPost {
				t.Error("missing token")
			}
			var body struct {
				Task struct {
					Name         string
					ScheduleTime time.Time
					HTTPRequest  struct {
						URL       string
						OIDCToken struct{ Audience, ServiceAccountEmail string }
					}
				}
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			task := body.Task
			if task.HTTPRequest.URL != cfg.RelayURL+"/internal/relay" || task.HTTPRequest.OIDCToken.Audience != cfg.RelayURL || task.HTTPRequest.OIDCToken.ServiceAccountEmail != cfg.RelayInvoker || !strings.HasSuffix(task.Name, "relay-105") || task.ScheduleTime.Unix() != 105 {
				t.Error("incorrect task")
			}
			names = append(names, task.Name)
			if len(names) > 1 {
				w.WriteHeader(http.StatusConflict)
			}
		}
		return w.Result(), nil
	})
	for _, second := range []int64{101, 104} {
		// A second instance has an independent cache and receives HTTP 409.
		peer, err := New(cfg, value.FixedClock{T: time.Unix(second, 0)}, nil)
		if err != nil {
			t.Fatal(err)
		}
		peer.client.Transport = q.client.Transport
		if err := event.RequestRelay(t.Context(), peer); err != nil {
			t.Fatal(err)
		}
	}
	if len(names) != 2 || names[0] != names[1] {
		t.Fatal("task window changed")
	}
}

func TestInvoker(t *testing.T) {
	private, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	v := Identity{Clock: value.FixedClock{T: now}, Audience: "worker", Invoker: "synthetic", until: now.Add(time.Minute), keys: jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{Key: &private.PublicKey, KeyID: "test"}}}}
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: private}, (&jose.SignerOptions{}).WithHeader("kid", "test"))
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequestWithContext(t.Context(), "POST", "/internal/relay", nil)
	if v.Valid(r) {
		t.Fatal("accepted missing token")
	}
	for _, claim := range []string{"valid", "email", "aud", "iss", "exp", "email_verified", "signature"} {
		c := map[string]any{"aud": "worker", "iss": "https://accounts.google.com", "iat": now.Unix(), "exp": now.Add(time.Hour).Unix(), "email": "synthetic", "email_verified": true}
		switch claim {
		case "email", "aud", "iss":
			c[claim] = "other"
		case "exp":
			c[claim] = now.Add(-time.Second).Unix()
		case "email_verified":
			c[claim] = false
		}
		raw, err := jwt.Signed(signer).Claims(c).Serialize()
		if err != nil {
			t.Fatal(err)
		}
		if claim == "signature" {
			raw += "bad"
		}
		r.Header.Set("Authorization", "Bearer "+raw)
		if v.Valid(r) != (claim == "valid") {
			t.Fatal(claim)
		}
	}
}

func TestRelayCache(t *testing.T) {
	q, err := New(config.Config{RelayURL: "https://worker.invalid", RelayQueue: "projects/example/locations/test/queues/relay", RelayInvoker: "synthetic"}, value.FixedClock{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	var tokens, tasks int
	q.client.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
		w := httptest.NewRecorder()
		if r.URL.Host == "metadata.google.internal" {
			tokens++
			w.Header().Set("Metadata-Flavor", "Google")
			_, _ = io.WriteString(w, `{"access_token":"fake","expires_in":120}`)
		} else {
			tasks++
			if tasks == 1 {
				w.WriteHeader(http.StatusServiceUnavailable)
			}
		}
		return w.Result(), nil
	})
	for i, sec := range []int64{100, 101, 102, 106, 172} {
		q.clock = value.FixedClock{T: time.Unix(sec, 0)}
		if err := event.RequestRelay(t.Context(), q); (i == 0) != (err != nil) {
			t.Fatal(i, err)
		}
	}
	if tokens != 2 || tasks != 4 {
		t.Fatalf("tokens=%d tasks=%d", tokens, tasks)
	}
}

// A slow provider may not queue up the responses of every write behind it.
func TestRelayWaitIsBounded(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		q, err := New(config.Config{RelayURL: "https://worker.invalid", RelayQueue: "projects/example/locations/test/queues/relay", RelayInvoker: "synthetic"}, value.FixedClock{T: time.Unix(101, 0)}, nil)
		if err != nil {
			t.Fatal(err)
		}
		q.client.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
			<-r.Context().Done()
			return nil, r.Context().Err()
		})
		start := time.Now()
		var all sync.WaitGroup
		for range 20 {
			all.Go(func() {
				if event.RequestRelay(t.Context(), q) == nil {
					t.Error("the failure was hidden")
				}
			})
		}
		all.Wait()
		if waited := time.Since(start); waited > 4*time.Second {
			t.Fatalf("the last write waited %s", waited)
		}
	})
}
