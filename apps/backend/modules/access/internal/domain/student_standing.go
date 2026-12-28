package domain

import "github.com/cendekia-app/platform/apps/backend/kernel/value"

// StudentStanding says whether a student may sign in as themself (0038 FR-005), or what is in the way.
type StudentStanding string

// The standings.
const (
	StudentReady   StudentStanding = "ready"
	StudentsOff    StudentStanding = "off"
	StudentLeft    StudentStanding = "left"
	ConsentMissing StudentStanding = "consent_missing"
)

// adultAge is the age from which a student decides without a parent.
const adultAge = 18

// StandingOf decides for one student. A parent's consent counts until the student is an adult.
func StandingOf(active, consented bool, born, today value.Date) StudentStanding {
	switch {
	case !active:
		return StudentLeft
	case !consented && !adult(born, today):
		return ConsentMissing
	}
	return StudentReady
}

// adult is true from the 18th birthday on. Someone born on 29 February has it on 1 March in a common year. An unknown
// date counts as a child.
func adult(born, today value.Date) bool {
	if born.IsZero() {
		return false
	}
	b := born.MidnightUTC()
	return !today.MidnightUTC().Before(b.AddDate(adultAge, 0, 0))
}
