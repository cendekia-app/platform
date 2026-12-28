package domain

import (
	"strings"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// The states of a leave, in the order a pupil goes through them.
const (
	Asked     = "asked"
	Approved  = "approved"
	Refused   = "refused"
	Cancelled = "cancelled"
	Outside   = "outside"
	Returned  = "returned"
	// Expired is never stored: a leave that was asked or approved and not used in time.
	Expired = "expired"
)

// Who goes along with the pupil.
const (
	WithGuardian = "guardian" // the guardian who agreed
	WithNamed    = "named"    // a person that guardian named
	WithStaff    = "staff"    // to a health facility only
	Alone        = "alone"
)

// Medical is the kind of leave for a health facility. The illness itself belongs to the health post.
const Medical = "medical"

// ViaPortal is the word of a guardian who asked by themself.
const ViaPortal = "portal"

const (
	leaveDaysAhead = 60
	leaveDaysLong  = 30
)

type (
	// Companion is a person a guardian named.
	Companion struct{ Name, Relationship string }

	// Leave lets one resident out from Begins until Due. Guardian agreed to it, by way of Via; both are empty when staff
	// take the pupil to a health facility.
	Leave struct {
		ID, Student    value.ID
		Holiday        *value.ID // that the leave belongs to, if any
		Kind, Reason   string
		Begins         value.Date
		Due            time.Time
		Company        string
		Companion      Companion
		Guardian       *value.ID
		Via            string
		Checked        bool // the companion's identity card, on leaving
		State          string
		Note           string // of who decided
		AskedAt        time.Time
		WentAt, BackAt *time.Time
	}
)

// Clean trims the texts and checks what is asked for against the day (BR-003).
func (l Leave) Clean(now time.Time, today value.Date) (Leave, error) {
	l.Reason = strings.TrimSpace(l.Reason)
	last := value.DayOf(l.Due)
	switch {
	case l.Reason == "":
		return l, &FieldError{"body.reason", "Isi alasannya"}
	case l.Begins.Before(today):
		return l, &FieldError{"body.begins", "Tanggal pergi tidak boleh sebelum hari ini"}
	case l.Begins.After(today.AddDays(leaveDaysAhead)):
		return l, &FieldError{"body.begins", "Izin paling lama diajukan 60 hari sebelumnya"}
	case last.Before(l.Begins) || !l.Due.After(now):
		return l, &FieldError{"body.due", "Waktu kembali harus setelah waktu pergi"}
	case last.After(l.Begins.AddDays(leaveDaysLong)):
		return l, &FieldError{"body.due", "Izin paling lama 30 hari"}
	}
	return l.Accompanied()
}

// Accompanied checks who goes along, and forgets a companion nobody asked for.
func (l Leave) Accompanied() (Leave, error) {
	l.Companion.Name = strings.Join(strings.Fields(l.Companion.Name), " ")
	switch {
	case l.Company == WithStaff && l.Kind != Medical:
		return l, &FieldError{"body.company", "Diantar pegawai hanya untuk berobat"}
	case l.Company != WithNamed:
		l.Companion = Companion{}
	case l.Companion.Name == "":
		return l, &FieldError{"body.companionName", "Isi nama yang menjemput"}
	case l.Companion.Relationship == "":
		return l, &FieldError{"body.companionRelationship", "Pilih hubungannya dengan murid"}
	}
	return l, nil
}

// SameAs reports whether a repeated request asks for the same leave. The companion counts: the gate hands the pupil to
// whoever is written down.
func (l Leave) SameAs(o Leave) bool {
	return l.Kind == o.Kind && l.Reason == o.Reason && l.Begins == o.Begins && l.Due.Equal(o.Due) && l.Company == o.Company &&
		l.Companion == o.Companion && same(l.Guardian, o.Guardian) && l.Via == o.Via && same(l.Holiday, o.Holiday)
}

func same[T comparable](a, b *T) bool {
	return a == nil && b == nil || a != nil && b != nil && *a == *b
}

// MayGo decides whether the pupil may leave now (FR-008, FR-009). A holiday needs no approval (FR-020). verified says
// whether the guardian who agreed has verified authority today; checked, whether staff compared the companion with an
// identity card.
func (l Leave) MayGo(now time.Time, verified, checked bool) error {
	ready := l.Standing(now)
	switch {
	case ready != Approved && (l.Holiday == nil || ready != Asked), value.DayOf(now).Before(l.Begins):
		return ErrMayNotGo
	case l.Company != WithStaff && (l.Guardian == nil || !verified):
		return ErrUnverified
	case l.Company == WithNamed && !checked:
		return ErrUnchecked
	}
	return nil
}

// Standing is the state at a moment. A leave nobody used in time is over without anybody saying so.
func (l Leave) Standing(now time.Time) string {
	if (l.State == Asked || l.State == Approved) && !now.Before(l.Due) {
		return Expired
	}
	return l.State
}

// Open reports whether the pupil still waits for, holds or uses this leave (BR-002).
func (l Leave) Open(now time.Time) bool {
	s := l.Standing(now)
	return s == Asked || s == Approved || s == Outside
}

// Late reports whether the pupil came back, or is still outside, after the moment agreed.
func (l Leave) Late(now time.Time) bool {
	switch {
	case l.State == Outside:
		return now.After(l.Due)
	case l.State == Returned && l.BackAt != nil:
		return l.BackAt.After(l.Due)
	}
	return false
}
