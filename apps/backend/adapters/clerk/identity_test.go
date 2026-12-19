package clerk

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	sdk "github.com/clerk/clerk-sdk-go/v2"

	"github.com/cendekia-app/platform/apps/backend/modules/auth"
)

func TestInvitationProvider(t *testing.T) {
	t.Parallel()
	const redirect = "https://school.example.test/undangan?token=private"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/invitations":
			var in struct {
				Notify   *bool  `json:"notify"`
				Redirect string `json:"redirect_url"`
				Days     int    `json:"expires_in_days"`
			}
			if r.Method != http.MethodPost || json.NewDecoder(r.Body).Decode(&in) != nil || in.Notify == nil || *in.Notify || in.Redirect != redirect || in.Days != 7 {
				t.Error("incorrect invitation parameters")
			}
			_, _ = io.WriteString(w, `{"id":"inv_1","url":"https://example.test/ticket"}`)
		case "/users/user_verified":
			_, _ = io.WriteString(w, `{"id":"user_verified","primary_email_address_id":"primary","email_addresses":[{"id":"secondary","email_address":"other@example.test","verification":{"status":"verified"}},{"id":"primary","email_address":"Primary@example.test","verification":{"status":"verified"}}]}`)
		case "/users/user_unverified":
			_, _ = io.WriteString(w, `{"id":"user_unverified","primary_email_address_id":"primary","email_addresses":[{"id":"secondary","email_address":"other@example.test","verification":{"status":"verified"}},{"id":"primary","email_address":"primary@example.test","verification":{"status":"unverified"}}]}`)
		default:
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = io.WriteString(w, `{"errors":[{"message":"sensitive provider response"}]}`)
		}
	}))
	defer server.Close()
	key := "fake"
	p := newProvider(&sdk.ClientConfig{BackendConfig: sdk.BackendConfig{Key: &key, URL: &server.URL, HTTPClient: server.Client()}})
	inv, err := p.CreateInvitation(t.Context(), "primary@example.test", redirect, 7)
	if err != nil || inv.ID != "inv_1" || inv.URL != "https://example.test/ticket" {
		t.Fatal("create failed")
	}
	if got, err := p.PrimaryVerifiedEmail(t.Context(), "user_verified"); err != nil || got != "primary@example.test" {
		t.Fatal("verified primary missing")
	}
	if got, err := p.PrimaryVerifiedEmail(t.Context(), "user_unverified"); !errors.Is(err, auth.ErrEmailUnverified) || got != "" {
		t.Fatal("accepted secondary address")
	}
	if _, err := p.PrimaryVerifiedEmail(t.Context(), "user_offline"); !errors.Is(err, auth.ErrIdentityUnavailable) {
		t.Fatal("provider failure was not sanitized")
	}
}
