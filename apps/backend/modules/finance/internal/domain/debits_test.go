package domain_test

import (
	"errors"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

func TestDebitPending(t *testing.T) {
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		state   string
		version int32
		delta   time.Duration
		want    error
	}{
		{"pending_approval", 1, time.Second, nil}, {"pending_approval", 2, time.Second, domain.ErrStaleVersion}, {"cancelled", 1, time.Second, domain.Refusal("request-not-pending")}, {"pending_approval", 1, 0, domain.Refusal("request-expired")}, {"pending_approval", 1, -time.Second, domain.Refusal("request-expired")},
	} {
		d := domain.DebitRequest{Status: tc.state, ExpiresAt: now.Add(tc.delta), Version: 1}
		if got := d.Pending(tc.version, now); !errors.Is(got, tc.want) {
			t.Errorf("%+v: %v", tc, got)
		}
	}
}
