package domain

import (
	"errors"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

var (
	ErrReportExists      = errors.New("report already exists")
	ErrReportSent        = errors.New("report already sent")
	ErrReportMissing     = errors.New("report missing")
	ErrInvalidReport     = errors.New("invalid report")
	ErrReportLimit       = errors.New("report exceeds aggregate limits")
	ErrReportUnavailable = errors.New("report unavailable")
)

func (in CreateClientReportRequest) Period(today value.Date) (value.Date, value.Date, error) {
	start, err := value.ParseDate(in.Month + "-01")
	// Only aggregate statements can be copied to a client PDF. Free text can identify a person.
	switch in.Notes {
	case "", "Tidak ada catatan.", "Penggunaan tabungan perlu ditinjau.", "Selisih masih dalam pemeriksaan.", "Uji pemulihan dijadwalkan ulang.":
	default:
		return start, start, ErrPersonalData
	}
	if err != nil || in.FoundationID == (value.ID{}) {
		return start, start, ErrInvalidReport
	}
	end := MonthEnd(start).AddDays(1)
	if today.Before(end) {
		return start, end, ErrMonthOpen
	}
	if int(in.BackupDaysSucceeded) > MonthEnd(start).MidnightUTC().Day() {
		return start, end, ErrInvalidReport
	}
	return start, end, nil
}

type StaleReport struct{ Current int32 }

func (StaleReport) Error() string { return "stale report version" }

func (r ReportHeader) CheckDelivery(expected int32, in RecordClientReportSentRequest, now time.Time) error {
	if expected != r.Version {
		return StaleReport{r.Version}
	}
	if r.SentAt != nil {
		return ErrReportSent
	}
	if in.SentAt.Before(r.CreatedAt) || in.SentAt.After(now) {
		return ErrInvalidReport
	}
	return nil
}
