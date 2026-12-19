package domain

import "github.com/cendekia-app/platform/apps/backend/kernel/value"

// Day is a calendar date without a time of day.
type Day = value.Date

// ParseDay reads a wire date; the zero date is missing. location names the
// field in an error.
func ParseDay(d value.Date, location string) (Day, *FieldError) {
	if d.IsZero() {
		return Day{}, &FieldError{Location: location, Message: "Tanggal harus berformat TTTT-BB-HH"}
	}
	return d, nil
}
