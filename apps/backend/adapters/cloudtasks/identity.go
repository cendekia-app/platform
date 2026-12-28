package cloudtasks

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Identity accepts only Google ID tokens issued to the task invoker.
type Identity struct {
	Audience, Invoker string
	Clock             value.Clock
	mu                sync.Mutex
	keys              jose.JSONWebKeySet
	until             time.Time
}

func (v *Identity) Valid(r *http.Request) bool {
	raw, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok || v.Audience == "" || v.Invoker == "" {
		return false
	}
	token, err := jwt.ParseSigned(raw, []jose.SignatureAlgorithm{jose.RS256})
	if err != nil || len(token.Headers) != 1 || token.Headers[0].KeyID == "" {
		return false
	}
	keys := v.googleKeys(r.Context(), token.Headers[0].KeyID)
	if len(keys) != 1 {
		return false
	}
	var claims struct {
		jwt.Claims
		Email    string `json:"email"`
		Verified bool   `json:"email_verified"`
	}
	if token.Claims(keys[0].Key, &claims) != nil || claims.Expiry == nil || claims.IssuedAt == nil || !claims.Verified || claims.Email != v.Invoker {
		return false
	}
	return claims.ValidateWithLeeway(jwt.Expected{Issuer: "https://accounts.google.com", AnyAudience: jwt.Audience{v.Audience}, Time: v.Clock.Now()}, 0) == nil
}

func (v *Identity) googleKeys(ctx context.Context, kid string) []jose.JSONWebKey {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.Clock.Now().Before(v.until) {
		return v.keys.Key(kid)
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://www.googleapis.com/oauth2/v3/certs", nil)
	if err != nil {
		return nil
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil
	}
	defer func() { _ = res.Body.Close() }()
	var keys jose.JSONWebKeySet
	if res.StatusCode != http.StatusOK || json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&keys) != nil {
		return nil
	}
	v.keys = keys
	v.until = v.Clock.Now().Add(5 * time.Minute)
	return keys.Key(kid)
}
