package domain_test

import (
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/domain"
)

func TestPlacementRules(t *testing.T) {
	start, _ := value.ParseDate("2027-01-04")
	year, group := value.NewID(), value.NewID()
	period := domain.Period{Start: start, End: start.AddDays(176)}
	for _, tc := range []struct {
		name       string
		on, latest value.Date
		year       value.ID
		archived   bool
		want       error
	}{
		{"first", start, value.Date{}, year, false, nil},
		{"before", start.AddDays(-1), value.Date{}, year, false, domain.ErrOutsideSemester},
		{"after", period.End.AddDays(1), start, year, false, domain.ErrOutsideSemester},
		{"same date", start, start, year, false, domain.ErrPlacementDate},
		{"earlier", start, start.AddDays(1), year, false, domain.ErrPlacementDate},
		{"move", period.End, start, year, false, nil},
		{"wrong year", start, value.Date{}, value.NewID(), false, domain.ErrWrongYear},
		{"archived", start, value.Date{}, year, true, domain.ErrClassGroupArchived},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := domain.ClassGroup{ID: group, SchoolYearID: tc.year, Archived: tc.archived}
			if err := domain.CheckPlacement(period, year, g, tc.on, tc.latest); !errors.Is(err, tc.want) {
				t.Fatalf("got %v want %v", err, tc.want)
			}
		})
	}
}
