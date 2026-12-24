package domain

import (
	"strings"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// How a visit to the health post ended.
const (
	Recovered = "well"     // back to activities
	Rests     = "rest"     // until a day
	Referred  = "referred" // to a health facility
)

const visitDaysBack = 7

type (
	// Visit is what a keeper of the health post wrote down. It is never changed, only voided.
	Visit struct {
		ID, Student               value.ID
		Staff                     *value.ID
		At                        time.Time
		Complaint, Care, Medicine string
		Outcome                   string
		RestUntil                 *value.Date // of a rest; optional for a referral
		Facility                  string
		Voided                    bool
		VoidReason                string
	}
	// HealthNote is what a keeper must know before giving anything to the pupil.
	HealthNote struct {
		Text    string
		Version int32
	}
	// Condition is all that staff outside the health post learn: a pupil rests or was referred.
	Condition struct {
		Student value.ID
		Outcome string
		Until   value.Date
	}
)

// Clean trims the texts and keeps only what belongs to the outcome.
func (v Visit) Clean(now time.Time) (Visit, error) {
	v.Complaint, v.Care, v.Medicine, v.Facility = strings.TrimSpace(v.Complaint), strings.TrimSpace(v.Care), strings.TrimSpace(v.Medicine), strings.TrimSpace(v.Facility)
	day := value.DayOf(v.At)
	switch {
	case v.Complaint == "":
		return v, &FieldError{"body.complaint", "Isi keluhannya"}
	case v.Care == "":
		return v, &FieldError{"body.care", "Isi penanganannya"}
	case v.At.After(now):
		return v, &FieldError{"body.visitedAt", "Waktu berobat belum lewat"}
	case day.Before(value.DayOf(now).AddDays(-visitDaysBack)):
		return v, &FieldError{"body.visitedAt", "Catatan hanya bisa diisi sampai 7 hari ke belakang"}
	case v.Outcome == Rests && v.RestUntil == nil:
		return v, &FieldError{"body.restUntil", "Pilih sampai kapan istirahat"}
	case v.Outcome == Referred && v.Facility == "":
		return v, &FieldError{"body.facility", "Isi tempat rujukannya"}
	case v.RestUntil != nil && (v.RestUntil.Before(day) || v.RestUntil.After(day.AddDays(leaveDaysLong))):
		return v, &FieldError{"body.restUntil", "Pilih tanggal dalam 30 hari ke depan"}
	}
	if v.Outcome == Recovered {
		v.RestUntil = nil
	}
	if v.Outcome != Referred {
		v.Facility = ""
	}
	return v, nil
}
