// Package http is importer's HTTP adapter. Operations without a use case yet
// are contract stubs that return 501 behind their permission.
package http

import (
	nethttp "net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

const (
	csvType  = "text/csv"
	xlsxType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
)

type result[T any] struct{ Body T }

// accepted answers a request that a job finishes later.
type accepted[T any] struct {
	Replayed string `header:"Idempotent-Replayed" enum:"true" doc:"The first response for this key."`
	Location string `header:"Location" maxLength:"100" pattern:"^/api/v1/importer/jobs/[0-9a-f-]{36}$" doc:"The job to follow."`
	Body     T
}

type PageParams struct {
	Limit  int32  `query:"limit" minimum:"1" maximum:"200" default:"50" doc:"Maximum records per page."`
	Cursor string `query:"cursor" maxLength:"200" pattern:"^[A-Za-z0-9_-]+$" doc:"Opaque token returned by the previous page."`
}

type CreationHeaders struct {
	Key string `header:"Idempotency-Key" required:"true" minLength:"1" maxLength:"64" pattern:"^[A-Za-z0-9_-]+$" doc:"One unique key per submission. Reuse it for retries."`
}

type VersionHeaders struct {
	IfMatch string `header:"If-Match" required:"true" maxLength:"12" pattern:"^\"[1-9][0-9]{0,9}\"$" doc:"Quoted record version."`
}

// Resolve distinguishes an absent version from an invalid version.
func (v *VersionHeaders) Resolve(_ huma.Context) []error {
	if v.IfMatch == "" {
		return []error{huma.Error428PreconditionRequired("Versi data diperlukan")}
	}
	return nil
}

type downloadTemplateInput struct {
	Kind   string `path:"templateKind" enum:"workbook,staff,class_groups,students,guardians" maxLength:"12" doc:"The whole workbook or one sheet."`
	Accept string `header:"Accept" maxLength:"200" pattern:"^[ -~]*$" doc:"Excel by default; text/csv for one sheet."`
}

// templateFile is a template sent as the response body.
type templateFile struct {
	ContentType        string `header:"Content-Type" enum:"text/csv,application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"`
	ContentDisposition string `header:"Content-Disposition" maxLength:"200" pattern:"^[ -~]*$"`
	Body               []byte
}

type createImportInput struct {
	CreationHeaders
	Body CreateImportRequest
}

type listImportsInput struct {
	PageParams
	Status string `query:"status" enum:"validating,ready,has_errors,committing,committed,cancelled,expired,failed" doc:"Only imports in this status."`
}

type ImportPath struct {
	ImportID value.ID `path:"importId" format:"uuid" maxLength:"36" doc:"Import ID."`
}

type listRowsInput struct {
	ImportPath
	PageParams
	Sheet   string `query:"sheet" enum:"staff,class_groups,students,guardians" doc:"Only rows of this sheet."`
	Outcome string `query:"outcome" enum:"error,warning,create,update,unchanged,excluded" doc:"Only rows with this outcome."`
}

type setExclusionsInput struct {
	ImportPath
	VersionHeaders
	Body SetExclusionsRequest
}

type commitImportInput struct {
	ImportPath
	CreationHeaders
	VersionHeaders
	Body CommitImportRequest
}

type cancelImportInput struct {
	ImportPath
	VersionHeaders
}

type errorReportInput struct {
	ImportPath
	Format string `query:"format" enum:"xlsx,csv" default:"xlsx" doc:"File format."`
}

type foundationCompletenessInput struct {
	FoundationID value.ID `header:"X-Foundation-ID" required:"true" format:"uuid" maxLength:"36" doc:"Foundation whose permitted units are reported."`
}

type createExportInput struct {
	CreationHeaders
	Body CreateExportRequest
}

type listExportsInput struct {
	PageParams
	Status string `query:"status" enum:"queued,running,succeeded,failed,expired" doc:"Only exports in this status."`
}

type ExportPath struct {
	ExportID value.ID `path:"exportId" format:"uuid" maxLength:"36" doc:"Export ID."`
}

type JobPath struct {
	JobID value.ID `path:"jobId" format:"uuid" maxLength:"36" doc:"Job ID."`
}

// RegisterContracts registers the live importer handlers and remaining contract stubs.
func (h Handler) RegisterContracts(c app.Contracts) {
	h.registerTemplates(c)
	h.registerImports(c)
	h.registerCompleteness(c)
	h.registerExports(c)
}

func (h Handler) registerTemplates(c app.Contracts) {
	app.Handle[PageParams, result[ImportTemplatePage]](c, "unit", "importer.template.read", huma.Operation{
		OperationID: "listImportTemplates", Method: nethttp.MethodGet, Path: "/templates",
		Summary: "Daftar templat impor", Description: "The workbook first, then one entry per sheet.",
	}, h.templates)
	binary := func(limit int) *huma.MediaType {
		return &huma.MediaType{Schema: &huma.Schema{Type: "string", Format: "binary", MaxLength: &limit}}
	}
	app.Handle[downloadTemplateInput, templateFile](c, "unit", "importer.template.read", huma.Operation{
		OperationID: "downloadImportTemplate", Method: nethttp.MethodGet, Path: "/templates/{templateKind}",
		Summary: "Unduh templat impor", Description: "Returns the file. A workbook has no CSV form and answers 406.",
		Errors: []int{nethttp.StatusNotAcceptable},
		Responses: map[string]*huma.Response{"200": {Description: "Template file", Content: map[string]*huma.MediaType{
			xlsxType: binary(1 << 20), csvType: binary(1 << 16),
		}}},
	}, h.download)
}

func (h Handler) registerImports(c app.Contracts) {
	app.Handle[createImportInput, accepted[Import]](c, "unit", "importer.import.create", huma.Operation{
		OperationID: "createImport", Method: nethttp.MethodPost, Path: "/imports", DefaultStatus: nethttp.StatusAccepted,
		Summary: "Unggah data untuk diperiksa", Description: "Starts validation as a job; nothing is saved to the records. Problems: upload-invalid, " +
			"file-too-large, too-many-rows, file-type-not-supported, file-unreadable, no-known-sheet, idempotency-key-reused.",
		RequestBody: &huma.RequestBody{Description: "The upload, its kind and where it came from."},
	}, h.create)
	app.Handle[listImportsInput, result[ImportPage]](c, "unit", "importer.import.read", huma.Operation{
		OperationID: "listImports", Method: nethttp.MethodGet, Path: "/imports",
		Summary: "Daftar impor", Description: "Newest first, then ID.",
	}, h.list)
	app.Handle[ImportPath, result[Import]](c, "unit", "importer.import.read", huma.Operation{
		OperationID: "getImport", Method: nethttp.MethodGet, Path: "/imports/{importId}",
		Summary: "Detail impor", Description: "One import with its counts per sheet and its current or last job.",
	}, h.get)
	app.Handle[listRowsInput, result[ImportRowPage]](c, "unit", "importer.import.read", huma.Operation{
		OperationID: "listImportRows", Method: nethttp.MethodGet, Path: "/imports/{importId}/rows",
		Summary: "Hasil pemeriksaan per baris", Description: "By sheet, rows with issues first, then row number. Identifiers are masked. Problems: import-purged.",
		Errors: []int{nethttp.StatusGone},
	}, h.rows)
	app.Handle[setExclusionsInput, accepted[Import]](c, "unit", "importer.import.create", huma.Operation{
		OperationID: "setImportRowExclusions", Method: nethttp.MethodPost, Path: "/imports/{importId}/exclusions", DefaultStatus: nethttp.StatusAccepted,
		Summary: "Keluarkan atau masukkan kembali baris", Description: "Checks the whole import again as a job. Problems: import-not-editable.",
		Errors:      []int{nethttp.StatusConflict},
		RequestBody: &huma.RequestBody{Description: "The rows and whether to exclude them."},
	}, h.exclude)
	app.Handle[commitImportInput, accepted[Import]](c, "unit", "importer.import.commit", huma.Operation{
		OperationID: "commitImport", Method: nethttp.MethodPost, Path: "/imports/{importId}/commit", DefaultStatus: nethttp.StatusAccepted,
		Summary: "Simpan hasil impor", Description: "Saves every included row in one transaction, or none. Problems: import-not-ready, " +
			"warnings-not-acknowledged, import-in-progress, import-expired.",
		Errors:      []int{nethttp.StatusConflict},
		RequestBody: &huma.RequestBody{Description: "The preview the operator approved."},
	}, h.commit)
	app.Handle[cancelImportInput, result[Import]](c, "unit", "importer.import.create", huma.Operation{
		OperationID: "cancelImport", Method: nethttp.MethodPost, Path: "/imports/{importId}/cancel",
		Summary: "Batalkan impor", Description: "Problems: import-not-editable.", Errors: []int{nethttp.StatusConflict},
	}, h.cancel)
	app.Handle[errorReportInput, result[FileLink]](c, "unit", "importer.import.read", huma.Operation{
		OperationID: "getImportErrorReport", Method: nethttp.MethodGet, Path: "/imports/{importId}/error-report",
		Summary: "Unduh laporan kesalahan", Description: "A link valid for 15 minutes; the read is audited first. Problems: import-purged, audit-unavailable.",
		Errors: []int{nethttp.StatusGone},
	}, h.report)
	app.Handle[JobPath, result[ImporterJob]](c, "unit", "importer.import.read", huma.Operation{
		OperationID: "getImporterJob", Method: nethttp.MethodGet, Path: "/jobs/{jobId}",
		Summary: "Status pekerjaan", Description: "A user sees only their own jobs.",
	}, h.job)
}

func (h Handler) registerCompleteness(c app.Contracts) {
	app.Handle[struct{}, result[CompletenessReport]](c, "unit", "importer.completeness.read", huma.Operation{
		OperationID: "getCompletenessReport", Method: nethttp.MethodGet, Path: "/completeness",
		Summary: "Kelengkapan data unit", Description: "Submitted against recorded rows per kind, and how complete the records are.",
	}, h.unitReport)
	app.Handle[foundationCompletenessInput, result[FoundationCompletenessReport]](c, "foundation", "importer.completeness.read", huma.Operation{
		OperationID: "getFoundationCompletenessReport", Method: nethttp.MethodGet, Path: "/foundation/completeness",
		Summary: "Kelengkapan data yayasan", Description: "The report of each unit the caller may read, and the total.",
	}, h.foundationReport)
}

func (h Handler) registerExports(c app.Contracts) {
	app.Handle[PageParams, result[ExportSourcePage]](c, "unit", "importer.export.read", huma.Operation{
		OperationID: "listExportSources", Method: nethttp.MethodGet, Path: "/export-sources",
		Summary: "Daftar yang bisa diekspor", Description: "Only the lists the caller may read.",
	}, h.sources)
	app.Handle[createExportInput, accepted[Export]](c, "unit", "importer.export.create", huma.Operation{
		OperationID: "createExport", Method: nethttp.MethodPost, Path: "/exports", DefaultStatus: nethttp.StatusAccepted,
		Summary: "Ekspor daftar", Description: "Also needs the permission of the list or of the school copy (importer.school_copy). Problems: step-up-required, school-copy-off, export-source-unknown, export-filter-invalid, export-limit-reached.",
		Errors:      []int{nethttp.StatusConflict},
		RequestBody: &huma.RequestBody{Description: "The list, its filters and the file format."},
	}, h.createExport)
	app.Handle[listExportsInput, result[ExportPage]](c, "unit", "importer.export.read", huma.Operation{
		OperationID: "listExports", Method: nethttp.MethodGet, Path: "/exports",
		Summary: "Riwayat ekspor", Description: "The caller's own exports, newest first, then ID.",
	}, h.exports)
	app.Handle[ExportPath, result[Export]](c, "unit", "importer.export.read", huma.Operation{
		OperationID: "getExport", Method: nethttp.MethodGet, Path: "/exports/{exportId}",
		Summary: "Detail ekspor", Description: "Carries a fresh 15-minute link once the export succeeded. The school copy needs a fresh proof of identity. Problems: step-up-required, audit-unavailable.",
	}, h.getExport)
}
