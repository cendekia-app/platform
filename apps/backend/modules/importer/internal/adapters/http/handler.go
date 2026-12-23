package http

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/importer/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

type Handler struct {
	*a.Validation
	Units  org.Service
	Roster roster.Service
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
	if h.Units == nil {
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
	if h.Units == nil {
		return nil, unavailable
	}
	csv := strings.HasPrefix(in.Accept, csvType)
	if csv && in.Kind == "workbook" {
		return nil, app.Problem(406, "Pilih satu lembar untuk mengunduh CSV", nil)
	}
	scope, _ := tenancy.From(ctx)
	u, e := h.Units.Unit(ctx, scope.Unit)
	if e != nil {
		return nil, app.Problem(503, "Data unit belum tersedia", nil)
	}
	grades := map[string][]string{"tk": {"A", "B"}, "ra": {"A", "B"}, "sd": {"1", "2", "3", "4", "5", "6"}, "mi": {"1", "2", "3", "4", "5", "6"}, "smp": {"7", "8", "9"}, "mts": {"7", "8", "9"}, "sma": {"10", "11", "12"}, "ma": {"10", "11", "12"}, "smk": {"10", "11", "12", "13"}}
	b, e := a.Template(in.Kind, csv, grades[u.Level])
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
		{a.ErrKeyReused, 422, "Kunci permintaan sudah dipakai untuk data lain"},
		{a.ErrConflict, 409, "Impor ini tidak bisa diubah lagi"},
	} {
		if errors.Is(err, v.e) {
			return &app.ProblemDetails{Type: "https://cendekia.app/problems/" + v.e.Error(), Title: v.title, Status: v.status}
		}
	}
	return app.Problem(503, "Impor belum tersedia", nil)
}

func view(i a.Import) Import {
	p := i.Provenance
	out := Import{
		ID: i.ID, JobID: &i.JobID, Kind: i.Kind, FileName: i.Name, Source: i.Source, SemesterID: i.SemesterID,
		Provenance: ImportProvenance{Origin: p.Origin, SourceUnit: SourceUnit{Namespace: p.Namespace, Identifier: p.Identifier}, ExtractedOn: p.Extracted, TemplateRevision: p.Revision},
		Status:     i.Status, CreatedAt: i.Created, ExpiresAt: i.Expires, Version: i.Version,
		WarningsCount: i.Warnings, PreviewDigest: i.Digest, Counts: []SheetCounts{}, Issues: []ImportIssue{},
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
		Name: filename(b.Kind, b.Kind != "workbook"), Kind: b.Kind, Source: b.Source, SemesterID: semester,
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

func (h Handler) job(ctx context.Context, in *JobPath) (*result[ImporterJob], error) {
	if h.Validation == nil {
		return nil, unavailable
	}
	j, e := h.Job(ctx, in.JobID)
	if e != nil {
		return nil, problem(e)
	}
	return &result[ImporterJob]{ImporterJob{ID: j.ID, Kind: "import_validate", ImportID: &j.ImportID, Status: j.Status, Progress: j.Progress, CreatedAt: j.Created, FinishedAt: j.Finished, ErrorCode: j.Code}}, nil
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
		r := ImportRow{Sheet: o.Sheet, RowNumber: o.Number, Display: o.Cells, RecordID: o.RecordID, Excluded: o.Excluded, Action: o.Action, Issues: []ImportIssue{}}
		for _, issue := range o.Issues {
			r.Issues = append(r.Issues, ImportIssue{Code: issue.Code, Message: issue.Message, Column: issue.Column, Severity: issue.Severity})
		}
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
