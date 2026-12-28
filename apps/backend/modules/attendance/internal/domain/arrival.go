package domain

import (
	"crypto/sha256"
	"errors"
	"strings"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

var (
	ErrGateDenied   = errors.New("attendance: device access refused")
	ErrGateConflict = errors.New("attendance: invalid gate configuration or duplicate chip")
	ErrGateOff      = errors.New("attendance: gate disabled")
	ErrGateMissing  = errors.New("attendance: device not found")
	ErrUnreadable   = errors.New("attendance: cannot match card to a pupil")
)

type Device struct {
	ID, Unit               value.ID
	Label, Kind, Cloud     string
	Version                int32
	Created                time.Time
	Expires, Last, Revoked *time.Time
}

func (d Device) State(now time.Time) string {
	switch {
	case d.Revoked != nil:
		return "revoked"
	case d.Expires == nil:
		return "active"
	case now.Before(*d.Expires):
		return "waiting"
	default:
		return "expired"
	}
}

func NewDevice(label, kind, cloud, secret string, now time.Time) (Device, error) {
	d := Device{ID: value.NewID(), Label: strings.TrimSpace(label), Kind: kind, Cloud: cloud, Created: now, Version: 1}
	if d.Label == "" {
		return Device{}, ErrGateConflict
	}
	switch {
	case kind == "kiosk" && cloud == "" && len(secret) == 16:
		until := now.Add(10 * time.Minute)
		d.Expires = &until
	case kind == "machine" && cloud != "" && len(secret) == 64:
	default:
		return Device{}, ErrGateConflict
	}
	return d, nil
}

func Credential(secret string) []byte {
	sum := sha256.Sum256([]byte(secret))
	return sum[:]
}

type GatePolicy struct {
	Late    string
	Share   bool
	Version int32
}

type Arrival struct {
	Day   value.Date
	Local string
	Late  bool
}

type Tap struct {
	Device, Card, Student, Class value.ID
	At                           time.Time
	Arrival
}

func ArrivalAt(at, now time.Time, zone *time.Location, cutoff string) (Arrival, error) {
	if at.After(now) || now.Sub(at) > 24*time.Hour {
		return Arrival{}, ErrUnreadable
	}
	local := at.In(zone)
	day, err := value.ParseDate(local.Format(time.DateOnly))
	if err != nil {
		return Arrival{}, ErrUnreadable
	}
	_, offset := local.Zone()
	label := map[int]string{7 * 3600: "WIB", 8 * 3600: "WITA", 9 * 3600: "WIT"}[offset]
	if label == "" {
		return Arrival{}, ErrUnavailable
	}
	return Arrival{Day: day, Local: local.Format("15.04") + " " + label}.WithCutoff(cutoff), nil
}

func (a Arrival) WithCutoff(cutoff string) Arrival {
	a.Late = cutoff != "" && strings.Replace(a.Local[:5], ".", ":", 1) > cutoff
	return a
}
