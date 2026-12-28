package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/security/internal/domain"
)

type bookDouble struct {
	School
	Store
	Session
	by       Caller
	auth     value.ID
	consent  error
	recorded bool
}

func (f *bookDouble) Caller(context.Context, string) (Caller, error)         { return f.by, nil }
func (f *bookDouble) Within(_ context.Context, fn func(Session) error) error { return fn(f) }
func (f *bookDouble) Retry(context.Context, string, []byte) (d.GateSaved, bool, error) {
	return d.GateSaved{}, false, nil
}
func (f *bookDouble) Current(context.Context, d.Moment, value.ID) ([]d.Line, error) { return nil, nil }
func (f *bookDouble) Authority(context.Context, value.Date, value.ID, value.ID) (value.ID, error) {
	return f.auth, nil
}
func (f *bookDouble) Consent(context.Context, value.ID) error { return f.consent }
func (f *bookDouble) Record(context.Context, Revision) error  { f.recorded = true; return nil }

func TestGatePermission(t *testing.T) {
	for _, tc := range []struct {
		test                                  string
		office, preschool, authority, consent bool
		want                                  error
	}{
		{"ok", true, false, true, true, nil}, {"duty only", false, false, true, true, d.ErrDuty}, {"preschool", true, true, true, true, d.ErrLeave}, {"missing authority", true, false, false, true, ErrStudent}, {"processing withdrawn", true, false, true, false, ErrStudent},
	} {
		t.Run(tc.test, func(t *testing.T) {
			f := &bookDouble{by: Caller{All: tc.office, Preschool: tc.preschool, Moment: d.Moment{Now: time.Unix(1, 0), Staff: value.NewID()}}}
			if tc.authority {
				f.auth = value.NewID()
			}
			if !tc.consent {
				f.consent = ErrStudent
			}
			service := Service{School: f, Store: f}
			_, _, err := service.Write(t.Context(), Command{Action: PermitEarlyLeave, Key: "key", Body: d.GateLeave{StudentID: value.NewID(), GuardianID: value.NewID(), Authorised: true, Name: "Dewi"}})
			if !errors.Is(err, tc.want) || f.recorded != (tc.want == nil) {
				t.Fatalf("permit recorded %v err %v", f.recorded, err)
			}
		})
	}
}
