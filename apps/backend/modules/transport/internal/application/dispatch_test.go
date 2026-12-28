package application

import (
	"context"
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/transport/internal/domain"
)

type deskDouble struct {
	School
	Store
	Session
	by                     Caller
	route                  d.ShuttleRoute
	saved                  *Revision
	access, consent, audit error
}

func (f *deskDouble) Caller(context.Context, string) (Caller, error)         { return f.by, f.access }
func (f *deskDouble) Within(_ context.Context, fn func(Session) error) error { return fn(f) }
func (f *deskDouble) Retry(context.Context, string, []byte) (d.ShuttleSaved, bool, error) {
	return d.ShuttleSaved{}, false, nil
}
func (f *deskDouble) Load(context.Context, value.ID) (d.ShuttleRoute, error) { return f.route, nil }
func (f *deskDouble) Travelling(context.Context) ([]d.ShuttleRoute, error)   { return nil, nil }
func (f *deskDouble) Crew(context.Context, value.Date, *d.ShuttlePlan) ([]d.ShuttlePerson, error) {
	return nil, nil
}
func (f *deskDouble) Pupils(_ context.Context, ids []value.ID, _ map[value.ID]bool) (map[value.ID]string, error) {
	return map[value.ID]string{ids[0]: "Murid"}, nil
}
func (f *deskDouble) Consent(context.Context, []value.ID) error { return f.consent }
func (f *deskDouble) Record(_ context.Context, r Revision) error {
	if f.audit != nil {
		return f.audit
	}
	f.saved = &r
	return nil
}

func TestDepartureChecks(t *testing.T) {
	failed := errors.New("audit failed")
	for _, tc := range []struct {
		name                         string
		access, consent, audit, want error
	}{
		{"allowed", nil, nil, nil, nil},
		{"missing staff", ErrAccount, nil, nil, ErrAccount},
		{"off", ErrOff, nil, nil, ErrOff},
		{"withdrawn", nil, ErrStudent, nil, ErrStudent},
		{"no audit", nil, nil, failed, failed},
	} {
		t.Run(tc.name, func(t *testing.T) {
			person := value.NewID()
			f := &deskDouble{by: Caller{Staff: person}, access: tc.access, consent: tc.consent, audit: tc.audit,
				route: d.ShuttleRoute{Plan: d.ShuttlePlan{Plate: "B 1", Label: "Utara", DriverID: value.NewID(), AttendantID: person, Seats: 1, Riders: []d.ShuttleRider{{StudentID: value.NewID(), Stop: "Pasar"}}}}}
			_, _, err := (Service{School: f, Store: f}).Write(t.Context(), Command{Action: DepartShuttle, Body: d.ShuttleDeparture{Direction: "school"}})
			if !errors.Is(err, tc.want) || (f.saved != nil) != (tc.want == nil) {
				t.Fatalf("saved = %v, error = %v", f.saved != nil, err)
			}
		})
	}
}
