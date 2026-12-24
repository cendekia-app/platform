//go:build e2e

package live

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	clerksdk "github.com/clerk/clerk-sdk-go/v2"

	"github.com/cendekia-app/platform/apps/backend/adapters/clerk"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/auth"
)

// clerkKey is not a Clerk key: it only switches the production session
// middleware on. The SDK is pointed at a local key set below, so the stack
// verifies real signed tokens and never calls Clerk.
const clerkKey = "sk_test_live_stack"

// identity plays Clerk for one run: a fresh signing key and its key set.
type identity struct {
	key  *rsa.PrivateKey
	keys auth.SessionKeys
	mail *mailbox
}

func newIdentity(t *testing.T) identity {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	set, err := json.Marshal(map[string]any{"keys": []map[string]string{{
		"kty": "RSA", "alg": "RS256", "use": "sig", "kid": "live",
		"n": encode(key.N.Bytes()), "e": encode(big.NewInt(int64(key.E)).Bytes()),
	}}})
	if err != nil {
		t.Fatal(err)
	}
	keys := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/jwks" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(set)
	}))
	t.Cleanup(keys.Close)
	return identity{mail: newMailbox(clerk.New(clerkKey)), key: key, keys: clerksdk.NewBackend(&clerksdk.BackendConfig{URL: clerksdk.String(keys.URL), Key: clerksdk.String(clerkKey)})}
}

// token is a session of account with the second factor verified, as treasurers,
// principals and console staff need.
func (i identity) token(t *testing.T, account value.ID) string {
	t.Helper()
	now := time.Now()
	part := func(v any) string {
		raw, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return encode(raw)
	}
	body := part(map[string]string{"alg": "RS256", "typ": "JWT", "kid": "live"}) + "." + part(map[string]any{
		"iss": "https://clerk.live-stack.invalid", "sub": account.String(), "sid": "sess_live", "fva": []int{0, 0},
		"iat": now.Unix(), "nbf": now.Add(-time.Minute).Unix(), "exp": now.Add(24 * time.Hour).Unix(),
	})
	digest := sha256.Sum256([]byte(body))
	signature, err := rsa.SignPKCS1v15(rand.Reader, i.key, crypto.SHA256, digest[:])
	if err != nil {
		t.Fatal(err)
	}
	return body + "." + encode(signature)
}

func encode(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }
