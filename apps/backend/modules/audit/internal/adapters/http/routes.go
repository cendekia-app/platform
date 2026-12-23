// Package http is audit's HTTP adapter. Unit reads require a principal.
package http

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/server"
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
	UnitID   string              `query:"unitId" format:"uuid" maxLength:"36" doc:"Only this unit's chain."`
	Resolved server.OptionalBool `query:"resolved" doc:"Only resolved or only unresolved breaks; absent means both."`
}

// RegisterContracts registers the audit operations behind their permissions.
func (v Viewer) RegisterContracts(c app.Contracts) {
	viewHandle[listEntriesInput, result[AuditEntryList]](v.Enabled, c, "unit", "audit.entry.read", huma.Operation{
		OperationID: "listAuditEntries", Method: "GET", Path: "/entries",
		Summary: "Daftar catatan audit", Description: "Newest sequence first. Problems: invalid-date-range.",
	}, v.listEntries)
	viewHandle[getEntryInput, result[AuditEntry]](v.Enabled, c, "unit", "audit.entry.read", huma.Operation{
		OperationID: "getAuditEntry", Method: "GET", Path: "/entries/{entryId}",
		Summary: "Detail catatan audit", Description: "One entry of the unit's chain with its changes.",
	}, v.getEntry)
	viewHandle[listReadsInput, result[SensitiveReadList]](v.Enabled, c, "unit", "audit.sensitive_read.read", huma.Operation{
		OperationID: "listSensitiveReads", Method: "GET", Path: "/reads",
		Summary: "Daftar akses data sensitif", Description: "Newest first, then ID. Problems: invalid-date-range.",
	}, v.listReads)
	viewHandle[createExportInput, result[AuditExport]](v.Enabled, c, "unit", "audit.entry.export", huma.Operation{
		OperationID: "createAuditExport", Method: "POST", Path: "/exports",
		Summary: "Buat ekspor audit", Description: "Queue an export of a period. Problems: period-too-long.",
		DefaultStatus: 202,
		RequestBody:   &huma.RequestBody{Description: "The period and filters to export."},
	}, v.createExport)
	viewHandle[getExportInput, result[AuditExport]](v.Enabled, c, "unit", "audit.entry.export", huma.Operation{
		OperationID: "getAuditExport", Method: "GET", Path: "/exports/{exportId}",
		Summary: "Status ekspor audit", Description: "Progress and, when done, a download link that expires after 15 minutes.",
	}, v.getExport)
	viewHandle[struct{}, result[ChainStatus]](v.Enabled, c, "unit", "audit.entry.read", huma.Operation{
		OperationID: "getAuditChainStatus", Method: "GET", Path: "/chain-status",
		Summary: "Status rantai audit", Description: "Entry count, last verification and unresolved breaks.",
	}, v.status)
	app.Stub[listPlatformEntriesInput, result[AuditEntryList]](c, "console", "audit.platform_entry.read", huma.Operation{
		OperationID: "listPlatformAuditEntries", Method: "GET", Path: "/console/entries",
		Summary: "Daftar catatan audit platform", Description: "Newest sequence first. Problems: invalid-date-range.",
	})
	app.Stub[listChainBreaksInput, result[ChainBreakList]](c, "console", "audit.platform_entry.read", huma.Operation{
		OperationID: "listChainBreaks", Method: "GET", Path: "/console/chain-breaks",
		Summary: "Daftar kerusakan rantai audit", Description: "Newest first, then ID.",
	})
}

func viewHandle[I, O any](enabled bool, c app.Contracts, scope, permission string, op huma.Operation, handler func(context.Context, *I) (*O, error)) {
	if !enabled {
		app.Stub[I, O](c, scope, permission, op)
		return
	}
	app.Handle(c, scope, permission, op, handler)
}
