package application_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/attendance/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/attendance/internal/domain"
)

type gateSchool struct {
	application.GateSchool
	on      bool
	seen    []value.ID
	missing bool
}

func (s *gateSchool) Enabled(context.Context) (bool, error) { return s.on, nil }
func (s *gateSchool) DeviceZone(context.Context) (*time.Location, error) {
	return time.FixedZone("WIT", 9*3600), nil
}
func (s *gateSchool) Identify(_ context.Context, _ string, _ value.Date) (application.Visitor, error) {
	if s.missing {
		return application.Visitor{}, d.ErrUnreadable
	}
	return application.Visitor{Student: value.NewID()}, nil
}
func (s *gateSchool) ArrivalRead(_ context.Context, children []value.ID) error {
	s.seen = children
	return nil
}

type gateStore struct {
	application.GateStore
	device  d.Device
	written tenancy.Scope
	taps    []d.Tap
}

func (s *gateStore) FindDevice(context.Context, []byte) (d.Device, error) { return s.device, nil }
func (s *gateStore) RecordTap(ctx context.Context, tap d.Tap, _ []byte, _ string, _ time.Time) (d.Arrival, bool, error) {
	s.written, _ = tenancy.From(ctx)
	return tap.Arrival, false, nil
}
func (s *gateStore) Arrivals(context.Context, value.Date, []value.ID) ([]d.Tap, error) {
	return s.taps, nil
}

func TestKioskScope(t *testing.T) {
	now := time.Date(2027, 1, 1, 15, 0, 0, 0, time.UTC)
	unit := value.NewID()
	ctx := tenancy.With(t.Context(), tenancy.Scope{Unit: value.NewID()})
	for _, tc := range []struct {
		name, kind   string
		off, missing bool
		age          int32
		want         error
	}{
		{"unit and midnight", "kiosk", false, false, 1, nil},
		{"disabled", "kiosk", true, false, 0, d.ErrGateDenied},
		{"machine", "machine", false, false, 0, d.ErrGateDenied},
		{"no active pupil", "kiosk", false, true, 0, d.ErrUnreadable},
		{"future", "kiosk", false, false, -1, d.ErrUnreadable},
		{"expired", "kiosk", false, false, 86401, d.ErrUnreadable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &gateStore{device: d.Device{ID: value.NewID(), Unit: unit, Kind: tc.kind}}
			gate := application.Gate{School: &gateSchool{on: !tc.off, missing: tc.missing}, Store: store, Clock: value.FixedClock{T: now}}
			feedback, err := gate.Tap(ctx, "test", "card", "key", tc.age)
			if !errors.Is(err, tc.want) {
				t.Fatalf("tap error %v, want %v", err, tc.want)
			}
			if tc.want != nil {
				if store.written.Write || feedback.Arrival != nil {
					t.Fatal("rejected tap was saved")
				}
				return
			}
			if store.written.Unit != unit || !store.written.Write || feedback.Arrival == nil || feedback.Arrival.Local != "23.59 WIT" || feedback.Arrival.Day.String() != "2027-01-01" {
				t.Fatal("wrong device scope or local day")
			}
		})
	}
}

func TestGateAuditOnlyVisibleDetail(t *testing.T) {
	group, student := value.NewID(), value.NewID()
	store := &gateStore{taps: []d.Tap{{Class: group, Student: student}, {Class: value.NewID(), Student: value.NewID()}}}
	school := &gateSchool{on: true}
	gate := application.Gate{Store: store, School: school}
	for _, detail := range []bool{false, true} {
		got, err := gate.Arrivals(t.Context(), value.Today(value.FixedClock{T: time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)}), []value.ID{group}, detail)
		if err != nil || len(got) != 1 || len(got[group]) != 1 {
			t.Fatalf("class scope lost: %v", err)
		}
		if detail && (len(school.seen) != 1 || school.seen[0] != student) || !detail && len(school.seen) != 0 {
			t.Fatal("incorrect audit scope")
		}
	}
}
