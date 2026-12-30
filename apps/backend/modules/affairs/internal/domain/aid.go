package domain

import (
	"strings"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// The decision of the ministry on a proposal. Each day is what somebody reported; none follows from another.
const (
	AidPending  = "pending"
	AidAwarded  = "awarded"
	AidDeclined = "declined"
)

// AidRecord follows one pupil through one period of an aid programme (spec 0042 FR-016).
type AidRecord struct {
	ID, Student                  value.ID
	Source, Period, Ground       string
	ProposedOn                   value.Date
	Decision                     string
	DecidedOn, ActiveOn, Receipt *value.Date
	Amount                       *value.Rupiah // as the decision states it; Cendekia calculates none
	RecordedBy                   value.ID
	CreatedAt                    time.Time
	Version                      int32
}

// Clean tidies the texts and refuses days and amounts that contradict the decision.
func (a AidRecord) Clean(today value.Date) (AidRecord, error) {
	a.Period, a.Ground = strings.Join(strings.Fields(a.Period), " "), strings.TrimSpace(a.Ground)
	switch {
	case a.Period == "":
		return a, &FieldError{"body.period", "Isi periode"}
	case a.Ground == "":
		return a, &FieldError{"body.ground", "Isi dasar usulan"}
	}
	for _, day := range []struct {
		field string
		on    *value.Date
	}{{"body.proposedOn", &a.ProposedOn}, {"body.decidedOn", a.DecidedOn}, {"body.activeOn", a.ActiveOn}, {"body.receivedOn", a.Receipt}} {
		if day.on != nil && day.on.After(today) {
			return a, &FieldError{day.field, "Tanggal belum terjadi"}
		}
	}
	if err := a.decided(); err != nil {
		return a, err
	}
	return a, a.received()
}

// decided checks the day and amount against the decision.
func (a AidRecord) decided() error {
	switch {
	case a.Decision == AidPending && a.DecidedOn != nil:
		return &FieldError{"body.decidedOn", "Usulan yang masih menunggu belum punya tanggal keputusan"}
	case a.Decision != AidPending && a.DecidedOn == nil:
		return &FieldError{"body.decidedOn", "Isi tanggal keputusan"}
	case a.DecidedOn != nil && a.ProposedOn.After(*a.DecidedOn):
		return &FieldError{"body.decidedOn", "Keputusan tidak bisa sebelum tanggal usulan"}
	case a.Decision == AidAwarded && (a.Amount == nil || *a.Amount <= 0):
		return &FieldError{"body.amount", "Isi nominal sesuai surat keputusan"}
	case a.Decision != AidAwarded && a.Amount != nil:
		return &FieldError{"body.amount", "Nominal hanya untuk usulan yang ditetapkan"}
	}
	return nil
}

// received allows a receipt only after an award.
func (a AidRecord) received() error {
	switch {
	case a.Receipt != nil && a.Decision != AidAwarded:
		return &FieldError{"body.receivedOn", "Dana diterima hanya untuk usulan yang ditetapkan"}
	case a.Receipt != nil && a.DecidedOn.After(*a.Receipt):
		return &FieldError{"body.receivedOn", "Dana tidak bisa diterima sebelum keputusan"}
	}
	return nil
}
