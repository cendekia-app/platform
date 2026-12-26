package importer

import "github.com/cendekia-app/platform/apps/backend/kernel/value"

// Importer outbox names. Payloads carry IDs and counts only.
const (
	ImportCommitted = "importer.import_committed"
	ExportCompleted = "importer.export_completed"
)

// ImportCommittedV1 is the payload of ImportCommitted (FR-022).
type ImportCommittedV1 struct {
	ImportID  value.ID `json:"importId"`
	UnitID    value.ID `json:"unitId"`
	Kind      string   `json:"kind" enum:"workbook,staff,class_groups,students,guardians"`
	Source    string   `json:"source" enum:"client_submission,correction"`
	Created   int32    `json:"created"`
	Updated   int32    `json:"updated"`
	Unchanged int32    `json:"unchanged"`
	Excluded  int32    `json:"excluded"`
}

// ExportCompletedV1 is the payload of ExportCompleted (FR-032). Consumers: notify.
type ExportCompletedV1 struct {
	ExportID value.ID `json:"exportId"`
	UnitID   value.ID `json:"unitId"`
	Subject  string   `json:"subject"`
	Source   string   `json:"source"`
	RowCount int32    `json:"rowCount"`
}
