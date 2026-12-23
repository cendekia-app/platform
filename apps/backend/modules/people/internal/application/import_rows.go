package application

import (
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type StaffRow struct {
	ProposedID           value.ID
	Row                  int32
	FullName, Gender     string
	NIK, NIP, NUPTK      string // empty when absent
	Email, Phone         string // empty when absent
	Position             string
	StartsOn             value.Date
	AcknowledgedWarnings []string
}
type StudentRow struct {
	ProposedID                          value.ID
	Row                                 int32
	FullName, Gender                    string
	BirthDate                           value.Date
	BirthPlace, NIS, NISN, NIK, Address string // empty when absent
	OriginSchoolName, OriginSchoolNPSN  string // present for a transfer_in admission
	AcknowledgedWarnings                []string
}
type GuardianRow struct {
	ProposedID              value.ID
	StudentID               value.ID
	Row                     int32
	StudentNIS, StudentNISN string // one required
	FullName, Relationship  string
	IsPrimary, HasPrimary   bool
	NIK, Phone, Email       string // empty when absent
	AcknowledgedWarnings    []string
}
type RowIssue struct {
	Column   string
	Code     string
	Severity string // error | warning
	Message  string // Indonesian
}
type RowOutcome struct {
	ChangedFields []string
	Row           int32
	Action        string    // created | updated | unchanged | rejected
	RecordID      *value.ID // nil when rejected
	Issues        []RowIssue
}
