package people

import (
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// People outbox names. Payloads carry IDs only.
const (
	StudentCreated       = "people.student_created"
	StudentTransferred   = "people.student_transferred"
	StudentStatusChanged = "people.student_status_changed"
	GuardianLinked       = "people.guardian_linked"
	GuardianUnlinked     = "people.guardian_unlinked"
	GuardianPINLocked    = "people.guardian_pin_locked"
	GuardianPINReset     = "people.guardian_pin_reset"
	StaffAssignmentEnded = "people.staff_assignment_ended"
)

type StudentCreatedV1 struct {
	StudentID       StudentID  `json:"studentId"`
	UnitID          value.ID   `json:"unitId"`
	FoundationID    value.ID   `json:"foundationId"`
	Admission       string     `json:"admission" enum:"new,transfer_in,transfer_within_foundation,import"`
	SourceStudentID *StudentID `json:"sourceStudentId,omitempty"` // transfer within the foundation
	OccurredOn      value.Date `json:"occurredOn"`
}

type StudentTransferredV1 struct {
	StudentID            StudentID  `json:"studentId"`
	UnitID               value.ID   `json:"unitId"`
	FoundationID         value.ID   `json:"foundationId"`
	Direction            string     `json:"direction" enum:"out,in"`
	EffectiveOn          value.Date `json:"effectiveOn"`
	StatusEntryID        value.ID   `json:"statusEntryId"`
	CounterpartUnitID    *value.ID  `json:"counterpartUnitId,omitempty"` // within the foundation
	CounterpartStudentID *StudentID `json:"counterpartStudentId,omitempty"`
}

type StudentStatusChangedV1 struct {
	StudentID       StudentID  `json:"studentId"`
	UnitID          value.ID   `json:"unitId"`
	Event           string     `json:"event" enum:"graduated,withdrawn,reinstated"`
	FromStatus      string     `json:"fromStatus" enum:"active,transferred_out,graduated,withdrawn"`
	ToStatus        string     `json:"toStatus" enum:"active,transferred_out,graduated,withdrawn"`
	EffectiveOn     value.Date `json:"effectiveOn"`
	StatusEntryID   value.ID   `json:"statusEntryId"`
	ReversesEntryID *value.ID  `json:"reversesEntryId,omitempty"`
}

// GuardianLinkChangedV1 is the payload of GuardianLinked and GuardianUnlinked.
type GuardianLinkChangedV1 struct {
	LinkID     value.ID   `json:"linkId"`
	GuardianID GuardianID `json:"guardianId"`
	StudentID  StudentID  `json:"studentId"`
	UnitID     value.ID   `json:"unitId"`
	IsPrimary  bool       `json:"isPrimary"`
	Active     bool       `json:"active"`
}

type GuardianPINLockedV1 struct {
	GuardianID  GuardianID `json:"guardianId"`
	UnitID      value.ID   `json:"unitId"`
	LockedUntil time.Time  `json:"lockedUntil"`
}

type GuardianPINResetV1 struct {
	GuardianID    GuardianID `json:"guardianId"`
	UnitID        value.ID   `json:"unitId"`
	IdentityCheck string     `json:"identityCheck" enum:"ktp,kk,known_in_person"`
}

type StaffAssignmentEndedV1 struct {
	AssignmentID          value.ID   `json:"assignmentId"`
	StaffID               StaffID    `json:"staffId"`
	UnitID                value.ID   `json:"unitId"`
	Position              string     `json:"position" maxLength:"30"`
	EndsOn                value.Date `json:"endsOn"`
	ActiveAssignmentsLeft int32      `json:"activeAssignmentsLeft" minimum:"0"`
}
