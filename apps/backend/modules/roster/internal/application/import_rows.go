package application

import (
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

type PlacementRow struct {
	SemesterID           value.ID
	Row                  int32
	StudentID            people.StudentID
	ClassGroupName       string
	EffectiveFrom        value.Date // "Tanggal Masuk Rombel"; empty means the semester start
	AcknowledgedWarnings []string
}
type ClassGroupRow struct {
	ProposedID                 value.ID
	Teacher                    value.ID
	Row                        int32
	SchoolYearName, GradeLevel string // grade level name or code
	Name                       string
	HomeroomIdentifier         string // NIK, NIP, NUPTK or email; empty when absent
	Capacity                   *int32
	AcknowledgedWarnings       []string
}
