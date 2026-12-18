package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/domain"
)

type recordedEntries struct {
	calls  int
	stored domain.Settlement
}

func (e *recordedEntries) Reserve(_ context.Context, f domain.Feature, _, _ string, q int32, _ time.Time) (domain.Reservation, error) {
	e.calls++
	return domain.Reservation{Feature: f, Quantity: q}, nil
}

func (e *recordedEntries) Settle(context.Context, value.ID, domain.SettlementKind, int32, string, time.Time) (domain.Settlement, error) {
	e.calls++
	return e.stored, nil
}

func TestCreditQuantityBounds(t *testing.T) {
	for _, tc := range []struct {
		q     int32
		valid bool
	}{{-1, false}, {0, false}, {1, true}, {1_000_000, true}, {1_000_001, false}} {
		e := &recordedEntries{}
		c := NewCredits(e, value.FixedClock{})
		r, err := c.Reserve(t.Context(), domain.FeatureSMS, "notify.sms", "ref", tc.q)
		if tc.valid {
			if err != nil || r.Quantity != tc.q || e.calls != 1 {
				t.Errorf("quantity %d: %v, %d calls", tc.q, err, e.calls)
			}
		} else if !errors.Is(err, domain.ErrInvalidQuantity) || e.calls != 0 {
			t.Errorf("invalid quantity %d: %v, %d calls", tc.q, err, e.calls)
		}
	}
}

func TestCreditDisposition(t *testing.T) {
	id := value.NewID()
	e := &recordedEntries{stored: domain.Settlement{ID: value.NewID(), Reservation: id, Kind: domain.SettlementConsume, Quantity: 0, EvidenceRef: "E"}}
	c := NewCredits(e, value.FixedClock{})
	if _, err := c.Consume(t.Context(), id, -1, "E"); !errors.Is(err, domain.ErrInvalidQuantity) || e.calls != 0 {
		t.Fatalf("negative: %v", err)
	}
	if s, err := c.Consume(t.Context(), id, 0, "E"); err != nil || s != e.stored {
		t.Fatalf("zero: %v, %v", s, err)
	}
	if _, err := c.Release(t.Context(), id, "E"); !errors.Is(err, domain.ErrReservationSettled) {
		t.Fatalf("release after zero consumption: %v", err)
	}
}
