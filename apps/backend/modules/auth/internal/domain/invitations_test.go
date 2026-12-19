package domain

import (
	"errors"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func TestInvitationLifecycle(t *testing.T) {
	t.Parallel()
	now := time.Unix(123456789, 0)
	i, token := NewInvitation(now, value.NewID(), value.NewID(), value.NewID(), "Guru@example.test", []string{"treasurer"})
	digest, err := TokenHash(token)
	if err != nil || digest != i.TokenHash || i.MaskedEmail() != "g***@example.test" || i.ExpiresAt.Sub(now) != 168*time.Hour {
		t.Fatal("invalid issuance")
	}
	if _, err := TokenHash(token + "="); !errors.Is(err, ErrInvitationNotFound) {
		t.Fatal("accepted padded token")
	}
	same, other := value.NewID(), value.NewID()
	for _, tc := range []struct {
		status  string
		at      time.Time
		account *value.ID
		email   string
		replay  bool
		want    error
	}{
		{"pending", i.ExpiresAt.Add(-time.Second), nil, i.Email, false, nil},
		{"pending", i.ExpiresAt, nil, i.Email, false, ErrInvitationExpired},
		{"pending", now, nil, "wrong@example.test", false, ErrEmailMismatch},
		{"revoked", now, nil, i.Email, false, ErrInvitationRevoked},
		{"expired", now, nil, i.Email, false, ErrInvitationExpired},
		{"accepted", now, &same, i.Email, true, nil},
		{"accepted", now, &other, i.Email, false, ErrInvitationUsed},
		{"accepted", now, nil, i.Email, false, ErrInvitationUsed},
	} {
		i.Status = tc.status
		if i.Status == "accepted" {
			i.AccountID = &same
		}
		replay, err := i.CheckAcceptance(tc.at, tc.account, tc.email)
		if replay != tc.replay || !errors.Is(err, tc.want) {
			t.Errorf("%s: replay=%v err=%v", tc.status, replay, err)
		}
	}
}

func TestInvitationRoleOrder(t *testing.T) {
	t.Parallel()
	a := Invitation{Roles: []string{"principal", "treasurer"}}
	b := Invitation{Roles: []string{"treasurer", "principal"}}
	if !a.SameRequest(b) || b.Roles[0] != "treasurer" {
		t.Fatal("role comparison depends on order or mutated the request")
	}
}
