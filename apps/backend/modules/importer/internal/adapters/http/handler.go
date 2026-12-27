package http

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/authz"
	"github.com/cendekia-app/platform/apps/backend/modules/org"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/importer/internal/application"

	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

type Handler struct {
	Reports *a.Reports
	Org     org.Service
	*a.Validation
	Exports *a.Exports
	Grades  roster.ImportGrades
	Roster  roster.Service
}

var unavailable = &app.ProblemDetails{Type: "https://cendekia.app/problems/not-implemented", Title: "Fitur ini belum tersedia", Status: 501}
var kinds = []string{"workbook", "staff", "class_groups", "students", "guardians"}
var names = map[string]string{"workbook": "data-sekolah", "staff": "pegawai", "class_groups": "rombel", "students": "siswa", "guardians": "wali"}

func filename(kind string, csv bool) string {
	ext := ".xlsx"
	if csv {
		ext = ".csv"
	}
	return "templat-" + names[kind] + ext
}

func offset(c string) (int32, error) {
	if c == "" {
		return 0, nil
	}
	n, e := strconv.ParseInt(c, 10, 32)
	if e != nil || n < 0 || n > 20000 {
		return 0, app.Problem(422, "Penanda halaman tidak valid", nil)
	}
	return int32(n), nil
}

func (h Handler) templates(_ context.Context, in *PageParams) (*result[ImportTemplatePage], error) {
	if h.Grades == nil {
		return nil, unavailable
	}
	start, e := offset(in.Cursor)
	if e != nil {
		return nil, e
	}
	page := ImportTemplatePage{Items: []ImportTemplate{}}
	for i := start; i < 5; i++ {
		if i == start+in.Limit {
			page.NextCursor = new(strconv.Itoa(int(i)))
			break
		}
		k := kinds[i]
		formats := []string{"xlsx"}
		if i > 0 {
			formats = append(formats, "csv")
		}
		page.Items = append(page.Items, ImportTemplate{Kind: k, Version: 1, FileName: filename(k, false), Formats: formats})
	}
	return &result[ImportTemplatePage]{page}, nil
}

func (h Handler) download(ctx context.Context, in *downloadTemplateInput) (*templateFile, error) {
	if h.Grades == nil {
		return nil, unavailable
	}
	csv := strings.HasPrefix(in.Accept, csvType)
	if csv && in.Kind == "workbook" {
		return nil, app.Problem(406, "Pilih satu lembar untuk mengunduh CSV", nil)
	}
	grades, e := h.Grades.ImportGradeLevels(ctx)
	if e != nil {
		return nil, problem(e)
	}
	b, e := a.Template(in.Kind, csv, grades)
	if e != nil {
		return nil, problem(e)
	}
	typ := xlsxType
	if csv {
		typ = csvType
	}
	return &templateFile{ContentType: typ, ContentDisposition: `attachment; filename="` + filename(in.Kind, csv) + `"`, Body: b}, nil
}

func problem(err error) error {
	for _, v := range []struct {
		e      error
		status int
		title  string
	}{
		{a.ErrRunning, 409, "Tunggu ekspor sebelumnya selesai"},
		{a.ErrFilter, 422, "Filter ekspor tidak valid"},
		{a.ErrSource, 422, "Daftar ini tidak bisa diekspor"},
		{a.ErrStepUp, 403, "Pastikan dulu bahwa ini Anda"},
		{a.ErrCopyOff, 403, "Salinan data belum dibuka untuk sekolah ini"},
		{a.ErrForbidden, 403, "Anda tidak memiliki akses"},
		{a.ErrUpload, 422, "File unggahan tidak ditemukan atau sudah kedaluwarsa"},
		{a.ErrSize, 422, "File terlalu besar (maksimal 5 MB)"},
		{a.ErrLimit, 422, "File berisi lebih dari 5.000 baris data atau 40 kolom"},
		{a.ErrRead, 422, "File tidak bisa dibaca"},
		{a.ErrType, 422, "Gunakan file .xlsx atau .csv"},
		{a.ErrSheet, 422, "Lembar atau judul kolom templat tidak ditemukan"},
		{a.ErrProvenance, 422, "Periksa sumber, tanggal, dan versi templat"},
		{a.ErrVersion, 412, "Versi data berubah"},
		{a.ErrMissing, 404, "Data tidak ditemukan"},
		{a.ErrPurged, 410, "Rincian impor ini sudah dihapus"},
		{a.ErrWarnings, 422, "Periksa semua peringatan sebelum menyimpan"}, {a.ErrExpired, 409, "Impor sudah kedaluwarsa"}, {a.ErrNotReady, 409, "Impor belum siap disimpan"}, {a.ErrInProgress, 409, "Impor lain sedang disimpan"}, {a.ErrAudit, 503, "Riwayat akses belum bisa dicatat"},
		{a.ErrKeyReused, 422, "Kunci permintaan sudah dipakai untuk data lain"},
		{a.ErrConflict, 409, "Impor ini tidak bisa diubah lagi"},
	} {
		if errors.Is(err, v.e) {
			return &app.ProblemDetails{Type: "https://cendekia.app/problems/" + v.e.Error(), Title: v.title, Status: v.status}
		}
	}
	return app.Failure(503, "Impor belum tersedia", err)
}

func view(i a.Import) Import {
	p := i.Provenance
	out := Import{
		ID: i.ID, JobID: &i.JobID, Kind: i.Kind, FileName: i.Name, Source: i.Source, SemesterID: i.SemesterID,
		Provenance: ImportProvenance{Origin: p.Origin, SourceUnit: SourceUnit{Namespace: p.Namespace, Identifier: p.Identifier}, ExtractedOn: p.Extracted, TemplateRevision: p.Revision},
		Status:     i.Status, CreatedAt: i.Created, ExpiresAt: i.Expires, Version: i.Version,
		WarningsCount: i.Warnings, PreviewDigest: i.Digest, Counts: []SheetCounts{}, Issues: []ImportIssue{},
	}
	for _, issue := range i.Issues {
		out.Issues = append(out.Issues, ImportIssue{Code: issue.Code, Message: issue.Message, Severity: issue.Severity})
	}
	for _, k := range kinds[1:] {
		if c, ok := i.Counts[k]; ok {
			out.Counts = append(out.Counts, SheetCounts{Sheet: k, Create: c["create"], Update: c["update"], Unchanged: c["unchanged"], Error: c["error"], Warning: c["warning"], Excluded: c["excluded"]})
		}
	}
	return out
}

func started(i a.Import, err error) (*accepted[Import], error) {
	if err != nil {
		return nil, problem(err)
	}
	var replay string
	if i.Replayed {
		replay = "true"
	}
	return &accepted[Import]{Replayed: replay, Location: "/api/v1/importer/jobs/" + i.JobID.String(), Body: view(i)}, nil
}

func (h Handler) create(ctx context.Context, in *createImportInput) (*accepted[Import], error) {
	if h.Validation == nil {
		return nil, unavailable
	}
	b := in.Body
	p := b.Provenance
	raw, _ := json.Marshal(b)
	semester := b.SemesterID.Value
	if semester == nil {
		current, err := h.Roster.CurrentSemester(ctx, value.DayOf(h.Clock.Now()))
		if err == nil {
			semester = &current.ID
		} else if !errors.Is(err, roster.ErrNoCurrentSemester) {
			return nil, problem(err)
		}
	}
	return started(h.Start(ctx, a.Submission{
		UploadID: b.UploadID, Key: in.Key, Hash: fmt.Sprintf("%x", sha256.Sum256(raw)),
		LabelSupplied: b.FileName != "", Name: originalName(b.FileName, b.Kind), Kind: b.Kind, Source: b.Source, SemesterID: semester,
		Provenance: a.Provenance{Origin: p.Origin, Namespace: p.SourceUnit.Namespace, Identifier: p.SourceUnit.Identifier, Extracted: p.ExtractedOn, Revision: p.TemplateRevision},
	}))
}

func (h Handler) get(ctx context.Context, in *ImportPath) (*result[Import], error) {
	if h.Validation == nil {
		return nil, unavailable
	}
	i, e := h.Get(ctx, in.ImportID)
	if e != nil {
		return nil, problem(e)
	}
	return &result[Import]{view(i)}, nil
}

func (h Handler) exclude(ctx context.Context, in *setExclusionsInput) (*accepted[Import], error) {
	if h.Validation == nil {
		return nil, unavailable
	}
	v, e := strconv.ParseInt(strings.Trim(in.IfMatch, "\""), 10, 32)
	if e != nil {
		return nil, problem(a.ErrVersion)
	}
	refs := make([]a.Ref, len(in.Body.Rows))
	for j, r := range in.Body.Rows {
		refs[j] = a.Ref{Sheet: r.Sheet, Number: r.RowNumber}
	}
	return started(h.Recheck(ctx, in.ImportID, int32(v), refs, in.Body.Excluded))
}

// mayRead tells a refusal from an answer nobody could give, which becomes a 503.
func (h Handler) mayRead(ctx context.Context, permission string) error {
	err := h.Exports.Auth.Authorize(ctx, permission)
	if errors.Is(err, authz.ErrForbidden) {
		return a.ErrForbidden
	}
	return err
}

func (h Handler) job(ctx context.Context, in *JobPath) (*result[ImporterJob], error) {
	if h.Validation == nil {
		return nil, unavailable
	}
	j, e := h.Job(ctx, in.JobID)
	if e != nil {
		return nil, problem(e)
	}
	out := ImporterJob{ID: j.ID, Kind: j.Kind, Status: j.Status, Progress: j.Progress, CreatedAt: j.Created, FinishedAt: j.Finished, ErrorCode: j.Code}
	if j.Kind == "export" {
		if h.Exports == nil {
			return nil, problem(a.ErrForbidden)
		}
		if err := h.mayRead(ctx, "importer.export.read"); err != nil {
			return nil, problem(err)
		}
		out.ExportID = &j.ExportID
		if j.Status == "succeeded" {
			x, err := h.Exports.GetExport(ctx, j.ExportID)
			if err != nil {
				return nil, problem(err)
			}
			out.ResultURL = x.URL
		}
	} else {
		if h.Exports != nil {
			if err := h.mayRead(ctx, "importer.import.read"); err != nil {
				return nil, problem(err)
			}
		}
		out.ImportID = &j.ImportID
	}
	return &result[ImporterJob]{out}, nil
}

func (h Handler) rows(ctx context.Context, in *listRowsInput) (*result[ImportRowPage], error) {
	if h.Validation == nil {
		return nil, unavailable
	}
	start, e := offset(in.Cursor)
	if e != nil {
		return nil, e
	}
	rows, e := h.Rows(ctx, in.ImportID, a.Filter{Sheet: in.Sheet, Outcome: in.Outcome, Offset: start, Limit: in.Limit + 1})
	if e != nil {
		return nil, problem(e)
	}
	page := ImportRowPage{Items: []ImportRow{}}
	for j, o := range rows {
		if j == int(in.Limit) {
			page.NextCursor = new(strconv.Itoa(int(start) + j))
			break
		}
		r := ImportRow{ChangedFields: o.ChangedFields, Sheet: o.Sheet, RowNumber: o.Number, Display: o.Cells, RecordID: o.RecordID, Excluded: o.Excluded, Action: o.Action, Issues: rowIssues(o)}
		page.Items = append(page.Items, r)
	}
	return &result[ImportRowPage]{page}, nil
}

func (h Handler) list(ctx context.Context, in *listImportsInput) (*result[ImportPage], error) {
	if h.Validation == nil {
		return nil, unavailable
	}
	start, e := offset(in.Cursor)
	if e != nil {
		return nil, e
	}
	imports, e := h.List(ctx, in.Status, start, in.Limit+1)
	if e != nil {
		return nil, problem(e)
	}
	page := ImportPage{Items: []Import{}}
	for j, i := range imports {
		if j == int(in.Limit) {
			page.NextCursor = new(strconv.Itoa(int(start) + j))
			break
		}
		page.Items = append(page.Items, view(i))
	}
	return &result[ImportPage]{page}, nil
}

func (h Handler) cancel(ctx context.Context, in *cancelImportInput) (*result[Import], error) {
	if h.Validation == nil {
		return nil, unavailable
	}
	v, e := strconv.ParseInt(strings.Trim(in.IfMatch, "\""), 10, 32)
	if e != nil {
		return nil, problem(a.ErrVersion)
	}
	i, e := h.Cancel(ctx, in.ImportID, int32(v))
	if e != nil {
		return nil, problem(e)
	}
	return &result[Import]{view(i)}, nil
}

func originalName(raw, kind string) string {
	if raw == "" {
		return filename(kind, kind != "workbook")
	}
	name := path.Base(strings.ReplaceAll(raw, "\\", "/"))
	name = strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.In(r, unicode.Cf) {
			return -1
		}
		return r
	}, name))
	if name == "" || name == "." || name == ".." || name == "/" || len([]rune(name)) > 200 {
		return "invalid"
	}
	return name
}

// The contract allows 30 issues for up to 40 input columns. On wide sheets,
// combine repeated diagnostics on unnamed columns, retaining every position.
// Detailed per-cell issues remain available to the error report.
func rowIssues(o a.Outcome) []ImportIssue {
	out := make([]ImportIssue, 0, len(o.Issues))
	groups := map[string]int{}
	for _, issue := range o.Issues {
		if len(o.Issues) > 30 && strings.HasPrefix(issue.Column, "Kolom ") {
			if i, ok := groups[issue.Code]; ok && len(out[i].Column)+2+len(issue.Column) <= 60 {
				out[i].Column += ", " + issue.Column
				continue
			}
			groups[issue.Code] = len(out)
		}
		out = append(out, ImportIssue{Code: issue.Code, Message: issue.Message, Column: issue.Column, Severity: issue.Severity})
	}
	return out
}

func (h Handler) commit(ctx context.Context, in *commitImportInput) (*accepted[Import], error) {
	if h.Validation == nil {
		return nil, unavailable
	}
	v, e := strconv.ParseInt(strings.Trim(in.IfMatch, "\""), 10, 32)
	if e != nil {
		return nil, problem(a.ErrVersion)
	}
	hash := sha256.Sum256(fmt.Appendf(nil, "%s/%d/%s/%t", in.ImportID, v, in.Body.PreviewDigest, in.Body.AcknowledgeWarnings))
	return started(h.Commit(ctx, a.Approval{ID: in.ImportID, Key: in.Key, Version: int32(v), Hash: fmt.Sprintf("%x", hash), Digest: in.Body.PreviewDigest, Acknowledge: in.Body.AcknowledgeWarnings}))
}

func (h Handler) report(ctx context.Context, in *errorReportInput) (*result[FileLink], error) {
	if h.Validation == nil {
		return nil, unavailable
	}
	until := h.Clock.Now().Add(15 * time.Minute)
	url, e := h.ErrorReport(ctx, in.ImportID, in.Format, until)
	if e != nil {
		return nil, problem(e)
	}
	return &result[FileLink]{FileLink{URL: url, ExpiresAt: until}}, nil
}
