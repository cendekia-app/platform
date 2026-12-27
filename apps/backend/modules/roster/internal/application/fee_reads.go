package application

import "github.com/cendekia-app/platform/apps/backend/kernel/value"

// FeeYear is a school year as billing reads it.
type FeeYear struct {
	ID               value.ID
	Name, Status     string // status: planned, active or closed
	StartsOn, EndsOn value.Date
	Semesters        []FeeSemester
	Revision         int32
}

type FeeSemester struct{ StartsOn, EndsOn value.Date }

// FeePlacement is where a student stands in a school year on one day.
type FeePlacement struct {
	Active                        bool
	GradeLevelID, AdmissionYearID value.ID // zero when unknown
	ClassGroupName                string
	EnrolledOn                    value.Date // first day in a class that year, zero if none
	Admission                     string     // first_admission, returning or unknown
	Revision                      int64
}
