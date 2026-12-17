package roster

import (
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

// Roster outbox names. Payloads carry IDs only.
const (
	EnrolmentChanged = "roster.enrolment_changed"
	HomeroomAssigned = "roster.homeroom_assigned"
)

type EnrolmentChangedV1 struct {
	EnrolmentID      value.ID         `json:"enrolmentId"`
	StudentID        people.StudentID `json:"studentId"`
	UnitID           value.ID         `json:"unitId"`
	SemesterID       SemesterID       `json:"semesterId"`
	Change           string           `json:"change" enum:"enrolled,moved,ended,reopened"`
	FromClassGroupID *ClassGroupID    `json:"fromClassGroupId,omitempty"`
	ToClassGroupID   *ClassGroupID    `json:"toClassGroupId,omitempty"`
	EffectiveOn      value.Date       `json:"effectiveOn"`
}

type HomeroomAssignedV1 struct {
	ClassGroupID    ClassGroupID    `json:"classGroupId"`
	UnitID          value.ID        `json:"unitId"`
	StaffID         *people.StaffID `json:"staffId,omitempty"` // absent when cleared
	PreviousStaffID *people.StaffID `json:"previousStaffId,omitempty"`
	EffectiveFrom   value.Date      `json:"effectiveFrom"`
}
