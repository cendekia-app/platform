package tenancy_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type countingResolver struct {
	calls int
	err   error
}

func (r *countingResolver) Resolve(_ context.Context, subject string, unit value.ID) (tenancy.Scope, error) {
	r.calls++
	if r.err != nil {
		return tenancy.Scope{}, r.err
	}
	return tenancy.Scope{Subject: subject, Unit: unit, Write: true}, nil
}

type fakeClock struct{ t time.Time }

func (c *fakeClock) Now() time.Time { return c.t }

func TestCachedRemembersForTTL(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name      string
		err       error
		wantCalls int // after two lookups within the TTL and one after it
	}{
		{"allowed", nil, 2},
		{"forbidden", tenancy.ErrForbidden, 2},
		{"database down", errors.New("db down"), 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			next := &countingResolver{err: tc.err}
			clock := &fakeClock{t: time.Unix(0, 0)}
			r := tenancy.Cached(next, time.Minute, clock)
			unit := value.NewID()
			for range 2 {
				if _, err := r.Resolve(t.Context(), "u1", unit); !errors.Is(err, tc.err) {
					t.Fatalf("err = %v, want %v", err, tc.err)
				}
			}
			clock.t = clock.t.Add(time.Minute)
			_, _ = r.Resolve(t.Context(), "u1", unit)
			if next.calls != tc.wantCalls {
				t.Fatalf("calls = %d, want %d", next.calls, tc.wantCalls)
			}
		})
	}
}

// TestCachedFreshSeesRemoval: a member removed within the TTL can still read
// from the cache, but a write (WithFresh) asks again, is refused, and the
// refusal replaces the cached answer.
func TestCachedFreshSeesRemoval(t *testing.T) {
	t.Parallel()
	next := &countingResolver{}
	r := tenancy.Cached(next, time.Minute, &fakeClock{t: time.Unix(0, 0)})
	unit := value.NewID()
	if _, err := r.Resolve(t.Context(), "u1", unit); err != nil {
		t.Fatal(err)
	}
	next.err = tenancy.ErrForbidden // removed from the unit
	if _, err := r.Resolve(t.Context(), "u1", unit); err != nil {
		t.Fatalf("cached read: %v, want the remembered answer", err)
	}
	if _, err := r.Resolve(tenancy.WithFresh(t.Context()), "u1", unit); !errors.Is(err, tenancy.ErrForbidden) {
		t.Fatalf("fresh write: %v, want ErrForbidden", err)
	}
	if _, err := r.Resolve(t.Context(), "u1", unit); !errors.Is(err, tenancy.ErrForbidden) {
		t.Fatalf("read after the fresh check: %v, want ErrForbidden", err)
	}
}

func (*countingResolver) ResolveFoundation(context.Context, string, value.ID) (tenancy.Scope, error) {
	return tenancy.Scope{}, tenancy.ErrForbidden
}
