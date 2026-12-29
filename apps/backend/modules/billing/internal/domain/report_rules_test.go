package domain

import (
	"errors"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func TestReportMonth(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		when string
		days int32
		want error
	}{
		{"2027-01-31T16:59:59Z", 31, ErrMonthOpen}, {"2027-01-31T17:00:00Z", 31, nil}, {"2027-02-15T00:00:00Z", 0, nil},
	} {
		at, err := time.Parse(time.RFC3339, tc.when)
		if err != nil {
			t.Fatal(err)
		}
		in := CreateClientReportRequest{FoundationID: value.NewID(), Month: "2027-01", BackupDaysSucceeded: tc.days}
		from, to, err := in.Period(value.DayOf(at))
		if !errors.Is(err, tc.want) || from.String() != "2027-01-01" || to.String() != "2027-02-01" {
			t.Errorf("%s: %v %v %v", tc.when, from, to, err)
		}
	}
}

func TestReportNotes(t *testing.T) {
	t.Parallel()
	for note, want := range map[string]error{
		"": nil, "Pencadangan 12 Januari diulang.\nUji pemulihan berikutnya 2027-02-10.": nil,
		"NISN 0098765432": ErrPersonalData, "Hubungi 0812-3456-7890": ErrPersonalData, "Tanya nama@example.invalid": ErrPersonalData,
	} {
		in := CreateClientReportRequest{FoundationID: value.NewID(), Month: "2027-01", Notes: note}
		if _, _, err := in.Period(value.DayOf(time.Date(2027, 2, 1, 0, 0, 0, 0, time.UTC))); !errors.Is(err, want) {
			t.Errorf("%q: %v", note, err)
		}
	}
}

func TestReportDelivery(t *testing.T) {
	t.Parallel()
	now := time.Date(2027, 2, 15, 0, 0, 0, 0, time.UTC)
	r := ReportHeader{CreatedAt: now.Add(-time.Hour), Version: 1}
	for _, tc := range []struct {
		at   time.Time
		want error
	}{
		{r.CreatedAt.Add(-time.Second), ErrInvalidReport}, {r.CreatedAt, nil}, {now, nil}, {now.Add(time.Second), ErrInvalidReport},
	} {
		if err := r.CheckDelivery(1, RecordClientReportSentRequest{SentAt: tc.at}, now); !errors.Is(err, tc.want) {
			t.Errorf("%s: %v", tc.at, err)
		}
	}
}
