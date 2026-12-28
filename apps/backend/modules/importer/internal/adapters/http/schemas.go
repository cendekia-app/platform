package http

import (
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/server"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type ImportTemplate struct {
	Kind     string   `json:"kind" enum:"workbook,staff,class_groups,students,guardians"`
	FileName string   `json:"fileName" maxLength:"100" pattern:"^[a-z0-9.-]+$" example:"templat-data-sekolah.xlsx"`
	Formats  []string `json:"formats" maxItems:"2" enum:"xlsx,csv" nullable:"false"`
	Version  int32    `json:"version" minimum:"1" maximum:"100000"`
}

func (ImportTemplate) SchemaDescription() string {
	return "A template an operator can download."
}

type ImportTemplatePage struct {
	Items      []ImportTemplate `json:"items" maxItems:"200" nullable:"false"`
	NextCursor *string          `json:"nextCursor,omitempty" maxLength:"200" nullable:"false" pattern:"^[A-Za-z0-9_-]+$"`
}

func (ImportTemplatePage) SchemaDescription() string {
	return "Import templates, the workbook first."
}

type SourceUnit struct {
	Namespace  string `json:"namespace" enum:"npsn,nsm,local_unit"`
	Identifier string `json:"identifier" minLength:"1" maxLength:"40" pattern:"^[A-Za-z0-9-]+$" doc:"NPSN, NSM, or the unit ID when it has neither."`
}

func (SourceUnit) SchemaDescription() string {
	return "The unit as its registry names it."
}

type ImportProvenance struct {
	Origin           string     `json:"origin" enum:"school_workbook,dapodik,emis"`
	SourceUnit       SourceUnit `json:"sourceUnit"`
	ExtractedOn      value.Date `json:"extractedOn" format:"date" maxLength:"10" doc:"Not in the future."`
	TemplateRevision string     `json:"templateRevision" minLength:"1" maxLength:"20" pattern:"^[A-Za-z0-9._-]+$"`
}

func (ImportProvenance) SchemaDescription() string {
	return "Where the submitted data came from."
}

type CreateImportRequest struct {
	FileName   string                      `json:"fileName,omitempty" minLength:"1" maxLength:"200" pattern:"^[^\\x00-\\x1f\\x7f]+$" doc:"Original spreadsheet filename without its path."`
	UploadID   value.ID                    `json:"uploadId" format:"uuid" maxLength:"36"`
	Kind       string                      `json:"kind" enum:"workbook,staff,class_groups,students,guardians" doc:"workbook for an Excel file, or the one sheet a CSV file holds."`
	Provenance ImportProvenance            `json:"provenance"`
	Source     string                      `json:"source" enum:"client_submission,correction"`
	SemesterID server.PatchValue[value.ID] `json:"semesterId,omitzero" format:"uuid" maxLength:"36" doc:"Default: the current semester."`
}

func (CreateImportRequest) SchemaDescription() string {
	return "An uploaded file to check."
}

type SheetCounts struct {
	Sheet     string `json:"sheet" enum:"staff,class_groups,students,guardians"`
	Create    int32  `json:"create" minimum:"0" maximum:"5000"`
	Update    int32  `json:"update" minimum:"0" maximum:"5000"`
	Unchanged int32  `json:"unchanged" minimum:"0" maximum:"5000"`
	Error     int32  `json:"error" minimum:"0" maximum:"5000" doc:"Rows with at least one error."`
	Warning   int32  `json:"warning" minimum:"0" maximum:"5000"`
	Excluded  int32  `json:"excluded" minimum:"0" maximum:"5000"`
}

func (SheetCounts) SchemaDescription() string {
	return "The outcome of one sheet."
}

type ImportIssue struct {
	Code     string `json:"code" minLength:"2" maxLength:"40" pattern:"^[a-z-]{2,40}$"`
	Severity string `json:"severity" enum:"error,warning"`
	Column   string `json:"column,omitempty" maxLength:"60" pattern:"^[^\\x00-\\x1f\\x7f]*$" doc:"Header as written; absent for an issue of the whole import."`
	Message  string `json:"message" maxLength:"300" pattern:"^[^\\x00-\\x1f\\x7f]*$"`
}

func (ImportIssue) SchemaDescription() string {
	return "One problem found in a file. Messages never repeat a cell value."
}

type Import struct {
	ID            value.ID         `json:"id" format:"uuid" maxLength:"36"`
	FileName      string           `json:"fileName" maxLength:"200" pattern:"^[^\\x00-\\x1f\\x7f/\\\\]+$"`
	Kind          string           `json:"kind" enum:"workbook,staff,class_groups,students,guardians"`
	Provenance    ImportProvenance `json:"provenance"`
	Source        string           `json:"source" enum:"client_submission,correction"`
	SemesterID    *value.ID        `json:"semesterId,omitempty" format:"uuid" maxLength:"36"`
	Status        string           `json:"status" enum:"validating,ready,has_errors,committing,committed,cancelled,expired,failed"`
	JobID         *value.ID        `json:"jobId,omitempty" format:"uuid" maxLength:"36" doc:"Current or last job."`
	Counts        []SheetCounts    `json:"counts" maxItems:"4" nullable:"false"`
	Issues        []ImportIssue    `json:"issues" maxItems:"20" nullable:"false" doc:"Issues of the whole import."`
	WarningsCount int32            `json:"warningsCount" minimum:"0" maximum:"20000"`
	PreviewDigest string           `json:"previewDigest,omitempty" minLength:"64" maxLength:"64" pattern:"^[0-9a-f]{64}$" doc:"Present when ready or has_errors."`
	CommittedAt   *time.Time       `json:"committedAt,omitempty" format:"date-time"`
	CreatedAt     time.Time        `json:"createdAt" format:"date-time"`
	ExpiresAt     time.Time        `json:"expiresAt" format:"date-time"`
	Version       int32            `json:"version" minimum:"1" maximum:"2147483647"`
}

func (Import) SchemaDescription() string {
	return "One file on its way into the records."
}

type ImportPage struct {
	Items      []Import `json:"items" maxItems:"200" nullable:"false"`
	NextCursor *string  `json:"nextCursor,omitempty" maxLength:"200" nullable:"false" pattern:"^[A-Za-z0-9_-]+$"`
}

func (ImportPage) SchemaDescription() string {
	return "Imports of the unit, newest first."
}

type ImportRow struct {
	Sheet         string            `json:"sheet" enum:"staff,class_groups,students,guardians"`
	RowNumber     int32             `json:"rowNumber" minimum:"2" maximum:"5001" doc:"Row in the spreadsheet."`
	Action        string            `json:"action" enum:"create,update,unchanged,reject"`
	Excluded      bool              `json:"excluded"`
	RecordID      *value.ID         `json:"recordId,omitempty" format:"uuid" maxLength:"36" doc:"The matched or created record."`
	ChangedFields []string          `json:"changedFields,omitempty" maxItems:"20" nullable:"false" doc:"What an update changes."`
	Issues        []ImportIssue     `json:"issues" maxItems:"30" nullable:"false"`
	Display       map[string]string `json:"display" doc:"What an operator needs to recognise the row. National identifiers are masked."`
}

func (ImportRow) SchemaDescription() string {
	return "One spreadsheet row and what saving it would do."
}

type ImportRowPage struct {
	Items      []ImportRow `json:"items" maxItems:"200" nullable:"false"`
	NextCursor *string     `json:"nextCursor,omitempty" maxLength:"200" nullable:"false" pattern:"^[A-Za-z0-9_-]+$"`
}

func (ImportRowPage) SchemaDescription() string {
	return "Rows of an import, problems first in each sheet."
}

type RowRef struct {
	Sheet     string `json:"sheet" enum:"staff,class_groups,students,guardians"`
	RowNumber int32  `json:"rowNumber" minimum:"2" maximum:"5001"`
}

func (RowRef) SchemaDescription() string {
	return "One spreadsheet row."
}

type SetExclusionsRequest struct {
	Rows     []RowRef `json:"rows" minItems:"1" maxItems:"5000" nullable:"false"`
	Excluded bool     `json:"excluded"`
}

func (SetExclusionsRequest) SchemaDescription() string {
	return "Rows to leave out or take back."
}

type CommitImportRequest struct {
	PreviewDigest       string `json:"previewDigest" minLength:"64" maxLength:"64" pattern:"^[0-9a-f]{64}$"`
	AcknowledgeWarnings bool   `json:"acknowledgeWarnings" doc:"Must be true when the preview has warnings."`
}

func (CommitImportRequest) SchemaDescription() string {
	return "Approval of one preview."
}

type FileLink struct {
	URL       string    `json:"url" format:"uri" maxLength:"2048"`
	ExpiresAt time.Time `json:"expiresAt" format:"date-time"`
}

func (FileLink) SchemaDescription() string {
	return "A download link valid for 15 minutes."
}

// ImporterJob is the spec's Job; finance already names one in the shared registry.
type ImporterJob struct {
	ID         value.ID   `json:"id" format:"uuid" maxLength:"36"`
	Kind       string     `json:"kind" enum:"import_validate,import_commit,export"`
	Status     string     `json:"status" enum:"queued,running,succeeded,failed"`
	Progress   int32      `json:"progress" minimum:"0" maximum:"100"`
	ImportID   *value.ID  `json:"importId,omitempty" format:"uuid" maxLength:"36"`
	ExportID   *value.ID  `json:"exportId,omitempty" format:"uuid" maxLength:"36"`
	ErrorCode  string     `json:"errorCode,omitempty" minLength:"2" maxLength:"40" pattern:"^[a-z-]{2,40}$" doc:"Present when the job failed."`
	ResultURL  string     `json:"resultUrl,omitempty" format:"uri" maxLength:"2048" doc:"Exports only, valid for 15 minutes."`
	CreatedAt  time.Time  `json:"createdAt" format:"date-time"`
	FinishedAt *time.Time `json:"finishedAt,omitempty" format:"date-time"`
}

func (ImporterJob) SchemaDescription() string {
	return "Background work and its progress."
}

type ExcludedReason struct {
	Code  string `json:"code" minLength:"2" maxLength:"40" pattern:"^[a-z-]{2,40}$"`
	Count int32  `json:"count" minimum:"1" maximum:"1000000"`
}

func (ExcludedReason) SchemaDescription() string {
	return "Rows left out for one reason."
}

type KindCompleteness struct {
	Kind             string           `json:"kind" enum:"staff,class_groups,students,guardians"`
	Submitted        int32            `json:"submitted" minimum:"0" maximum:"1000000"`
	Recorded         int32            `json:"recorded" minimum:"0" maximum:"1000000"`
	PercentTenths    int32            `json:"percentTenths" minimum:"0" maximum:"1000" doc:"957 is 95.7%, rounded down."`
	ExcludedByReason []ExcludedReason `json:"excludedByReason" maxItems:"20" nullable:"false"`
}

func (KindCompleteness) SchemaDescription() string {
	return "Submitted against recorded rows of one kind."
}

type FieldCompleteness struct {
	ActiveStudents          int32 `json:"activeStudents" minimum:"0" maximum:"1000000"`
	WithNisn                int32 `json:"withNisn" minimum:"0" maximum:"1000000"`
	PlacedThisSemester      int32 `json:"placedThisSemester" minimum:"0" maximum:"1000000"`
	WithGuardian            int32 `json:"withGuardian" minimum:"0" maximum:"1000000"`
	WithPrimaryGuardian     int32 `json:"withPrimaryGuardian" minimum:"0" maximum:"1000000"`
	Guardians               int32 `json:"guardians" minimum:"0" maximum:"1000000"`
	GuardiansWithContact    int32 `json:"guardiansWithContact" minimum:"0" maximum:"1000000"`
	ClassGroups             int32 `json:"classGroups" minimum:"0" maximum:"1000000"`
	ClassGroupsWithHomeroom int32 `json:"classGroupsWithHomeroom" minimum:"0" maximum:"1000000"`
}

func (FieldCompleteness) SchemaDescription() string {
	return "How complete the recorded data is."
}

type CompletenessReport struct {
	UnitID                       value.ID           `json:"unitId" format:"uuid" maxLength:"36"`
	GeneratedAt                  time.Time          `json:"generatedAt" format:"date-time"`
	Kinds                        []KindCompleteness `json:"kinds" maxItems:"4" nullable:"false"`
	StudentAndClassPercentTenths int32              `json:"studentAndClassPercentTenths" minimum:"0" maximum:"1000"`
	ActivationThresholdMet       bool               `json:"activationThresholdMet" doc:"Students and class groups together reach 95.0%."`
	Fields                       FieldCompleteness  `json:"fields"`
}

func (CompletenessReport) SchemaDescription() string {
	return "How much of the data a unit submitted is recorded."
}

type FoundationCompletenessReport struct {
	FoundationID                 value.ID             `json:"foundationId" format:"uuid" maxLength:"36"`
	Units                        []CompletenessReport `json:"units" maxItems:"50" nullable:"false"`
	StudentAndClassPercentTenths int32                `json:"studentAndClassPercentTenths" minimum:"0" maximum:"1000"`
	ActivationThresholdMet       bool                 `json:"activationThresholdMet"`
}

func (FoundationCompletenessReport) SchemaDescription() string {
	return "Completeness of each unit of a foundation."
}

type ExportSource struct {
	Name    string   `json:"name" pattern:"^[a-z]+\\.[a-z_]+$" maxLength:"60" example:"people.students"`
	Title   string   `json:"title" maxLength:"100" pattern:"^[^\\x00-\\x1f\\x7f]*$" example:"Daftar siswa"`
	Filters []string `json:"filters" maxItems:"20" nullable:"false"`
	Formats []string `json:"formats" maxItems:"2" enum:"csv,xlsx" nullable:"false"`
}

func (ExportSource) SchemaDescription() string {
	return "A list that can be exported."
}

type ExportSourcePage struct {
	Items      []ExportSource `json:"items" maxItems:"200" nullable:"false"`
	NextCursor *string        `json:"nextCursor,omitempty" maxLength:"200" nullable:"false" pattern:"^[A-Za-z0-9_-]+$"`
}

func (ExportSourcePage) SchemaDescription() string {
	return "Lists the caller may export."
}

type CreateExportRequest struct {
	Source       string                    `json:"source" pattern:"^[a-z]+\\.[a-z_]+$" maxLength:"60"`
	Format       string                    `json:"format" enum:"csv,xlsx,zip" doc:"Lists: csv or xlsx. The school copy: zip."`
	CSVDelimiter server.PatchValue[string] `json:"csvDelimiter,omitzero" enum:"comma,semicolon" doc:"Default: comma."`
	Filters      map[string]string         `json:"filters,omitempty" doc:"The list's own query parameters."`
}

func (CreateExportRequest) SchemaDescription() string {
	return "A list to export."
}

type Export struct {
	ID        value.ID   `json:"id" format:"uuid" maxLength:"36"`
	Source    string     `json:"source" pattern:"^[a-z]+\\.[a-z_]+$" maxLength:"60"`
	Format    string     `json:"format" enum:"csv,xlsx,zip"`
	Status    string     `json:"status" enum:"queued,running,succeeded,failed,expired"`
	JobID     *value.ID  `json:"jobId,omitempty" format:"uuid" maxLength:"36"`
	RowCount  *int32     `json:"rowCount,omitempty" minimum:"0" maximum:"2000000"`
	ErrorCode string     `json:"errorCode,omitempty" minLength:"2" maxLength:"40" pattern:"^[a-z-]{2,40}$"`
	ResultURL string     `json:"resultUrl,omitempty" format:"uri" maxLength:"2048" doc:"Only from getExport, valid for 15 minutes and never past expiresAt."`
	CreatedAt time.Time  `json:"createdAt" format:"date-time"`
	ExpiresAt *time.Time `json:"expiresAt,omitempty" format:"date-time"`
}

func (Export) SchemaDescription() string {
	return "One exported list."
}

type ExportPage struct {
	Items      []Export `json:"items" maxItems:"200" nullable:"false"`
	NextCursor *string  `json:"nextCursor,omitempty" maxLength:"200" nullable:"false" pattern:"^[A-Za-z0-9_-]+$"`
}

func (ExportPage) SchemaDescription() string {
	return "The caller's exports, newest first."
}

func (ImportRow) TransformSchema(_ huma.Registry, s *huma.Schema) *huma.Schema {
	bounded(s.Properties["changedFields"].Items, 40, "^[a-zA-Z]{1,40}$")
	m := s.Properties["display"]
	m.MaxProperties = new(6)
	if values, ok := m.AdditionalProperties.(*huma.Schema); ok {
		bounded(values, 150, noControls)
	}
	return s
}

func (ExportSource) TransformSchema(_ huma.Registry, s *huma.Schema) *huma.Schema {
	bounded(s.Properties["filters"].Items, 40, "^[a-zA-Z]{1,40}$")
	return s
}

func (CreateExportRequest) TransformSchema(_ huma.Registry, s *huma.Schema) *huma.Schema {
	m := s.Properties["filters"]
	m.MaxProperties = new(20)
	if values, ok := m.AdditionalProperties.(*huma.Schema); ok {
		bounded(values, 100, noControls)
	}
	return s
}

const noControls = `^[^\x00-\x1f\x7f]*$`

// bounded limits the strings inside an array or a map; Huma puts field tags on the container only.
func bounded(s *huma.Schema, limit int, pattern string) {
	s.MaxLength, s.Pattern = &limit, pattern
	s.PrecomputeMessages()
}
