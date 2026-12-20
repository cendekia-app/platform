package domain

import (
	"errors"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

var (
	ErrAlreadyEnrolled = errors.New("student already enrolled")
	ErrInactiveStudent = errors.New("student not active")
	ErrOutsideSemester = errors.New("date outside semester")
	ErrPlacementDate   = errors.New("invalid placement date")
	ErrWrongYear       = errors.New("class group belongs to another year")
	ErrEnded           = errors.New("enrolment ended")
	ErrOutsideDates    = errors.New("placements outside new semester dates")
)

type Enrolment struct {
	ID, Student, Semester, Group value.ID
	From                         Day
	Version                      int32
	Ended                        *Day
	Reason                       string
}

type Placement struct {
	ID, Enrolment, Group        value.ID
	YearName, GroupName, Reason string
	Number                      int32
	From, Through               Day
}

func CheckPlacement(period Period, year value.ID, group ClassGroup, on, latest Day) error {
	switch {
	case group.Archived:
		return ErrClassGroupArchived
	case year != group.SchoolYearID:
		return ErrWrongYear
	case !period.Contains(on):
		return ErrOutsideSemester
	case !latest.IsZero() && !on.After(latest):
		return ErrPlacementDate
	}
	return nil
}
