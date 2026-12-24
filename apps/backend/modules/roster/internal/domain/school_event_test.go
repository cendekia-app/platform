package domain_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/domain"
)

func eventDay(t *testing.T, s string) value.Date {
	t.Helper()
	d, err := value.ParseDate(s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestSchoolEventDetails(t *testing.T) {
	t.Parallel()
	valid := func() domain.EventDetails {
		return domain.EventDetails{Title: " Ujian akhir semester ", Kind: domain.Exam, Note: " Pukul 07.30 ",
			Period: domain.Period{Start: eventDay(t, "2026-12-01"), End: eventDay(t, "2026-12-05")}}
	}
	event, err := domain.NewSchoolEvent(valid())
	if err != nil || event.Title != "Ujian akhir semester" || event.Note != "Pukul 07.30" || event.Version != 1 {
		t.Fatalf("event %+v, %v", event, err)
	}
	for name, c := range map[string]struct {
		change   func(*domain.EventDetails)
		location string // empty means accepted
	}{
		"one day":          {func(d *domain.EventDetails) { d.Period.End = d.Period.Start }, ""},
		"whole year":       {func(d *domain.EventDetails) { d.Period.End = d.Period.Start.AddDays(365) }, ""},
		"no note":          {func(d *domain.EventDetails) { d.Note = "" }, ""},
		"blank title":      {func(d *domain.EventDetails) { d.Title = "  " }, "body.title"},
		"long title":       {func(d *domain.EventDetails) { d.Title = strings.Repeat("a", 121) }, "body.title"},
		"unknown kind":     {func(d *domain.EventDetails) { d.Kind = "holiday" }, "body.kind"},
		"long note":        {func(d *domain.EventDetails) { d.Note = strings.Repeat("a", 301) }, "body.note"},
		"ends too early":   {func(d *domain.EventDetails) { d.Period.End = d.Period.Start.AddDays(-1) }, "body.endsOn"},
		"more than a year": {func(d *domain.EventDetails) { d.Period.End = d.Period.Start.AddDays(366) }, "body.endsOn"},
	} {
		details := valid()
		c.change(&details)
		_, err := domain.NewSchoolEvent(details)
		var field *domain.FieldError
		if errors.As(err, &field) != (c.location != "") || (field != nil && field.Location != c.location) {
			t.Errorf("%s: %v, want location %q", name, err, c.location)
		}
	}
}

func TestSchoolEventRemovedCannotChange(t *testing.T) {
	t.Parallel()
	details := domain.EventDetails{Title: "Rapat wali murid", Kind: domain.Meeting,
		Period: domain.Period{Start: eventDay(t, "2026-08-01"), End: eventDay(t, "2026-08-01")}}
	event, err := domain.NewSchoolEvent(details)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := event.Change(2, details); !errors.Is(err, domain.ErrVersionMismatch) {
		t.Fatalf("stale change: %v", err)
	}
	removed, err := event.Remove(1)
	if err != nil || !removed.Removed || removed.Version != 2 {
		t.Fatalf("removed %+v, %v", removed, err)
	}
	if _, err := removed.Change(2, details); !errors.Is(err, domain.ErrSchoolEventNotFound) {
		t.Fatalf("change after removal: %v", err)
	}
	if _, err := removed.Remove(2); !errors.Is(err, domain.ErrSchoolEventNotFound) {
		t.Fatalf("second removal: %v", err)
	}
}
