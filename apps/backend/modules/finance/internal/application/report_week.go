package application

import (
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type WeeklySignal struct {
	Staff                                                                                   value.ID
	Name                                                                                    string `json:"-"`
	Reversals, Corrections, Holder, Counter, Late, Shortages, Surpluses, Failures, Declined int32
	Reversed, Up, Down, Short, Over                                                         value.Rupiah
}

type Week struct {
	ID      value.ID
	Start   value.Date
	Created time.Time
	Staff   []WeeklySignal
	Count   int32
}

// LatestWeek also catches up after a missed Monday tick. Jakarta is UTC+7.
func LatestWeek(now time.Time) value.Date {
	day := value.DayOf(now.Add(-5 * time.Hour))
	return day.AddDays(-7 - (int(day.Weekday())+6)%7)
}
