package org

import "github.com/cendekia-app/platform/apps/backend/kernel/value"

// Organisation outbox names. Payloads contain no signatory identifiers.
const (
	UnitCreated         = "org.unit_created"
	UnitMoved           = "org.unit_moved"
	UnitIdentityChanged = "org.unit_identity_changed"
	OfficialAppointed   = "org.official_appointed"
)

type UnitCreatedV1 struct {
	UnitID        UnitID        `json:"unitId"`
	InstitutionID InstitutionID `json:"institutionId"`
	FoundationID  FoundationID  `json:"foundationId"`
	Level         string        `json:"level"`
}
type UnitMovedV1 struct {
	UnitID            UnitID        `json:"unitId"`
	FromInstitutionID InstitutionID `json:"fromInstitutionId"`
	ToInstitutionID   InstitutionID `json:"toInstitutionId"`
	FoundationID      FoundationID  `json:"foundationId"`
}
type UnitIdentityChangedV1 struct {
	UnitID        UnitID   `json:"unitId"`
	ChangedFields []string `json:"changedFields" enum:"name,npsn,nsm"`
}
type OfficialAppointedV1 struct {
	UnitID        UnitID     `json:"unitId"`
	AppointmentID value.ID   `json:"appointmentId"`
	Position      string     `json:"position"`
	EffectiveFrom value.Date `json:"effectiveFrom"`
}
