// Package http is audit's HTTP adapter. The operations are contract stubs
// until their stories land; each returns 501 behind its permission.
package http

import (
	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type result[T any] struct{ Body T }

type PageParams struct {
	Limit  int32  `query:"limit" minimum:"1" maximum:"200" default:"50" doc:"Maximum records per page."`
	Cursor string `query:"cursor" maxLength:"200" pattern:"^[A-Za-z0-9_-]+$" doc:"Opaque token returned by the previous page."`
}

// Period is an inclusive date range. invalid-date-range is answered when to is before from.
type Period struct {
	From string `query:"from" format:"date" maxLength:"10" doc:"First school date, inclusive."`
	To   string `query:"to" format:"date" maxLength:"10" doc:"Last school date, inclusive."`
}

type listEntriesInput struct {
	PageParams
	Period
	ActorSubject string `query:"actorSubject" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" doc:"Only entries by this subject."`
	Action       string `query:"action" maxLength:"100" pattern:"^[a-z][a-z0-9_.]*$" doc:"Only entries for this permission."`
	TargetType   string `query:"targetType" maxLength:"60" pattern:"^[a-z][a-z0-9_]*\\.[a-z][a-z0-9_]*$" doc:"Only entries about this kind of record."`
	TargetID     string `query:"targetId" format:"uuid" maxLength:"36" doc:"Only entries about this record."`
}

type getEntryInput struct {
	EntryID value.ID `path:"entryId" format:"uuid" maxLength:"36" doc:"Audit entry ID."`
}

type listReadsInput struct {
	PageParams
	Period
	ActorSubject string `query:"actorSubject" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" doc:"Only reads by this subject."`
	TargetID     string `query:"targetId" format:"uuid" maxLength:"36" doc:"Only reads of this record."`
}

type createExportInput struct {
	Key  string `header:"Idempotency-Key" required:"true" minLength:"1" maxLength:"64" pattern:"^[A-Za-z0-9_-]+$" doc:"One unique key per submission. Reuse it for retries."`
	Body AuditExportCreate
}

type getExportInput struct {
	ExportID value.ID `path:"exportId" format:"uuid" maxLength:"36" doc:"Export ID."`
}

type listPlatformEntriesInput struct {
	PageParams
	Period
	ActorSubject string `query:"actorSubject" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" doc:"Only entries by this subject."`
	Action       string `query:"action" maxLength:"100" pattern:"^[a-z][a-z0-9_.]*$" doc:"Only entries for this permission."`
	UnitID       string `query:"unitId" format:"uuid" maxLength:"36" doc:"Only this unit's chain; the nil UUID is the platform chain."`
}

type listChainBreaksInput struct {
	PageParams
	UnitID   string       `query:"unitId" format:"uuid" maxLength:"36" doc:"Only this unit's chain."`
	Resolved OptionalBool `query:"resolved" doc:"Only resolved or only unresolved breaks; absent means both."`
}

// RegisterContracts describes the audit operations without enabling them.
func RegisterContracts(c app.Contracts) {
	app.Stub[listEntriesInput, result[AuditEntryList]](c, "unit", "audit.entry.read", huma.Operation{
		OperationID: "listAuditEntries", Method: "GET", Path: "/entries",
		Summary: "List audit entries", Description: "Newest sequence first. Problems: invalid-date-range.",
	})
	app.Stub[getEntryInput, result[AuditEntry]](c, "unit", "audit.entry.read", huma.Operation{
		OperationID: "getAuditEntry", Method: "GET", Path: "/entries/{entryId}",
		Summary: "Get audit entry", Description: "One entry of the unit's chain with its changes.",
	})
	app.Stub[listReadsInput, result[SensitiveReadList]](c, "unit", "audit.sensitive_read.read", huma.Operation{
		OperationID: "listSensitiveReads", Method: "GET", Path: "/reads",
		Summary: "List sensitive reads", Description: "Newest first, then ID. Problems: invalid-date-range.",
	})
	app.Stub[createExportInput, result[AuditExport]](c, "unit", "audit.entry.export", huma.Operation{
		OperationID: "createAuditExport", Method: "POST", Path: "/exports",
		Summary: "Create audit export", Description: "Queue an export of a period. Problems: period-too-long.",
		DefaultStatus: 202,
		RequestBody:   &huma.RequestBody{Description: "The period and filters to export."},
	})
	app.Stub[getExportInput, result[AuditExport]](c, "unit", "audit.entry.export", huma.Operation{
		OperationID: "getAuditExport", Method: "GET", Path: "/exports/{exportId}",
		Summary: "Get audit export", Description: "Progress and, when done, a download link that expires after 15 minutes.",
	})
	app.Stub[struct{}, result[ChainStatus]](c, "unit", "audit.entry.read", huma.Operation{
		OperationID: "getAuditChainStatus", Method: "GET", Path: "/chain-status",
		Summary: "Get audit chain status", Description: "Entry count, last verification and unresolved breaks.",
	})
	app.Stub[listPlatformEntriesInput, result[AuditEntryList]](c, "console", "audit.platform_entry.read", huma.Operation{
		OperationID: "listPlatformAuditEntries", Method: "GET", Path: "/console/entries",
		Summary: "List platform audit entries", Description: "Newest sequence first. Problems: invalid-date-range.",
	})
	app.Stub[listChainBreaksInput, result[ChainBreakList]](c, "console", "audit.platform_entry.read", huma.Operation{
		OperationID: "listChainBreaks", Method: "GET", Path: "/console/chain-breaks",
		Summary: "List chain breaks", Description: "Newest first, then ID.",
	})
}
