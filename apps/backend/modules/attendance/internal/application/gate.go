package application

import (
	"context"
	"encoding/hex"
	"errors"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/attendance/internal/domain"
)

type CardReader interface {
	CardEntry(raw []byte, cloud string, zone *time.Location) (string, time.Time, bool)
}

type GateSchool interface {
	Enabled(context.Context) (bool, error)
	DeviceZone(context.Context) (*time.Location, error)
	Identify(context.Context, string, value.Date) (Visitor, error)
	Link(context.Context, value.ID, string, string) (bool, error)
	ArrivalRead(context.Context, []value.ID) error
}

type GateStore interface {
	Desk(context.Context) ([]d.Device, d.GatePolicy, error)
	AddDevice(context.Context, d.Device, []byte, string) (d.Device, bool, error)
	Revoke(context.Context, value.ID, int32, time.Time) (d.Device, error)
	SetPolicy(context.Context, d.GatePolicy) (d.GatePolicy, error)
	FindDevice(context.Context, []byte) (d.Device, error)
	Pair(context.Context, d.Device, []byte, time.Time) error
	RecordTap(context.Context, d.Tap, []byte, string, time.Time) (d.Arrival, bool, error)
	Arrivals(context.Context, value.Date, []value.ID) ([]d.Tap, error)
	ChildArrival(context.Context) (*d.Arrival, error)
}

type Gate struct {
	School GateSchool
	Store  GateStore
	Reader CardReader
	Clock  value.Clock
}

type Visitor struct {
	Card, Student, Class value.ID
	FirstName, ClassName string
}

type Feedback struct {
	Visitor
	Arrival *d.Arrival
	Replay  bool
}

func (g *Gate) Open(ctx context.Context) error {
	if g == nil {
		return d.ErrUnavailable
	}
	on, err := g.School.Enabled(ctx)
	if err != nil {
		return err
	}
	if !on {
		return d.ErrGateOff
	}
	return nil
}

func (g *Gate) Add(ctx context.Context, label, kind, cloud, secret, key string) (d.Device, bool, error) {
	device, err := d.NewDevice(label, kind, cloud, secret, g.Clock.Now())
	if err != nil {
		return d.Device{}, false, err
	}
	return g.Store.AddDevice(ctx, device, d.Credential(secret), key)
}

func (g *Gate) Authorize(ctx context.Context, secret, kind, state string) (context.Context, d.Device, *time.Location, error) {
	device, err := g.Store.FindDevice(ctx, d.Credential(secret))
	if err != nil {
		return ctx, device, nil, err
	}
	if device.Kind != kind || device.State(g.Clock.Now()) != state {
		return ctx, device, nil, d.ErrGateDenied
	}
	who := tenancy.Actor{Kind: tenancy.ActorSystem, Subject: "gate:" + device.ID.String()}
	ctx = tenancy.WithActor(tenancy.With(ctx, tenancy.Scope{Subject: who.Subject, Unit: device.Unit, Write: true}), who)
	if err := g.Open(ctx); err != nil {
		if errors.Is(err, d.ErrGateOff) {
			err = d.ErrGateDenied
		}
		return ctx, device, nil, err
	}
	zone, err := g.School.DeviceZone(ctx)
	return ctx, device, zone, err
}

func (g *Gate) Pair(ctx context.Context, code, token string) error {
	ctx, device, _, err := g.Authorize(ctx, code, "kiosk", "waiting")
	if err != nil {
		return err
	}
	return g.Store.Pair(ctx, device, d.Credential(token), g.Clock.Now())
}

func (g *Gate) Tap(ctx context.Context, token, code, key string, age int32) (Feedback, error) {
	ctx, device, zone, err := g.Authorize(ctx, token, "kiosk", "active")
	if err != nil {
		return Feedback{}, err
	}
	now := g.Clock.Now()
	return g.capture(ctx, device, token, code, key, now.Add(-time.Duration(age)*time.Second), now, zone)
}

func (g *Gate) Machine(ctx context.Context, secret string, raw []byte) error {
	if g.Reader == nil || len(secret) != 64 {
		return d.ErrGateDenied
	}
	ctx, device, zone, err := g.Authorize(ctx, secret, "machine", "active")
	if err != nil {
		return err
	}
	code, at, ok := g.Reader.CardEntry(raw, device.Cloud, zone)
	if !ok {
		return d.ErrUnreadable
	}
	key := hex.EncodeToString(d.Credential(code + at.UTC().Format(time.RFC3339)))
	_, err = g.capture(ctx, device, secret, code, key, at, g.Clock.Now(), zone)
	return err
}

func (g *Gate) capture(ctx context.Context, device d.Device, token, code, key string, at, now time.Time, zone *time.Location) (Feedback, error) {
	arrival, err := d.ArrivalAt(at, now, zone, "")
	if err != nil {
		return Feedback{}, err
	}
	pupil, err := g.School.Identify(ctx, code, arrival.Day)
	if err != nil {
		return Feedback{}, err
	}
	tap := d.Tap{Device: device.ID, Card: pupil.Card, Student: pupil.Student, Class: pupil.Class, At: at, Arrival: arrival}
	saved, replay, err := g.Store.RecordTap(ctx, tap, d.Credential(token), key, now)
	if err != nil {
		return Feedback{}, err
	}
	return Feedback{Visitor: pupil, Arrival: &saved, Replay: replay}, nil
}

// Arrivals is only called with classes the daily register has authorised.
func (g *Gate) Arrivals(ctx context.Context, day value.Date, classes []value.ID, detail bool) (map[value.ID]map[value.ID]d.Arrival, error) {
	if g == nil || len(classes) == 0 {
		return nil, nil
	}
	on, err := g.School.Enabled(ctx)
	if err != nil || !on {
		return nil, err
	}
	taps, err := g.Store.Arrivals(ctx, day, classes)
	if err != nil {
		return nil, err
	}
	byClass := make(map[value.ID]map[value.ID]d.Arrival)
	for _, class := range classes {
		byClass[class] = make(map[value.ID]d.Arrival)
	}
	var seen []value.ID
	for _, tap := range taps {
		if group := byClass[tap.Class]; group != nil {
			group[tap.Student] = tap.Arrival
			seen = append(seen, tap.Student)
		}
	}
	if detail && len(seen) > 0 {
		err = g.School.ArrivalRead(ctx, seen)
	}
	return byClass, err
}

func (g *Gate) Family(ctx context.Context) (*d.Arrival, error) {
	scope, ok := tenancy.From(ctx)
	if g == nil || !ok || !scope.Family() || scope.Self {
		return nil, nil
	}
	on, err := g.School.Enabled(ctx)
	if err != nil || !on {
		return nil, err
	}
	return g.Store.ChildArrival(ctx)
}
