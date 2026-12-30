package http

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/grading/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/grading/internal/domain"
)

func fault(status int, kind, title string) *app.ProblemDetails {
	return &app.ProblemDetails{Type: "https://cendekia.app/problems/" + kind, Status: status, Title: title}
}

var errNoDatabase = fault(501, "not-implemented", "Fitur ini belum tersedia")

// known maps what the rules refuse to what a person reads.
var known = map[error]*app.ProblemDetails{
	domain.ErrOff:           fault(403, "grading-off", "Nilai dan rapor belum dibuka untuk sekolah ini"),
	domain.ErrNoStaff:       fault(409, "grading-no-staff-record", "Akun Anda belum terhubung ke data pegawai"),
	domain.ErrNotFound:      fault(404, "not-found", "Data tidak ditemukan"),
	domain.ErrLocked:        fault(409, "gradebook-locked", "Nilai sudah dikirim dan tidak bisa diubah"),
	domain.ErrNotHandedIn:   fault(409, "gradebook-not-handed-in", "Nilai ini belum dikirim"),
	domain.ErrReportLocked:  fault(409, "report-locked", "Rapor sedang diperiksa atau sudah terbit"),
	domain.ErrReportState:   fault(409, "report-state", "Status rapor sudah berubah"),
	domain.ErrRubricPoints:  fault(422, "rubric-points", "Skor tertinggi rubrik tidak cocok"),
	domain.ErrRubricScored:  fault(409, "rubric-scored", "Sudah ada skor, rubrik tidak bisa diganti"),
	domain.ErrRubricRetired: fault(409, "rubric-retired", "Rubrik ini sudah dipensiunkan"),
	domain.ErrKeyReused:     fault(422, "idempotency-key-reused", "Permintaan ini sudah dipakai untuk isian lain"),
	domain.ErrRubricSourced: fault(409, "rubric-sourced", "Kolom ini diisi dari tugas atau ujian"),
	domain.ErrUnavailable:   fault(503, "grading-unavailable", "Data nilai belum bisa diperiksa"),
}

func problem(err error) error {
	var version *domain.VersionError
	var field *domain.FieldError
	var short *domain.IncompleteError
	switch {
	case errors.As(err, &version):
		return &app.VersionConflict{ProblemDetails: *fault(412, "version-conflict", "Data ini baru saja diubah orang lain"), CurrentVersion: version.Current}
	case errors.As(err, &field):
		p := fault(422, "validation-failed", field.Message)
		p.Errors = []app.ProblemDetail{{Location: field.Field, Message: field.Message}}
		return p
	case errors.As(err, &short):
		return incomplete(short)
	}
	for reason, p := range known {
		if errors.Is(err, reason) {
			copied := *p
			return &copied
		}
	}
	return app.Failure(503, "Data nilai belum bisa diproses", err)
}

func incomplete(e *domain.IncompleteError) error {
	p := fault(422, "report-incomplete", "Rapor belum lengkap")
	var parts []string
	if e.Subjects > 0 {
		parts = append(parts, fmt.Sprintf("%d mata pelajaran belum dikirim", e.Subjects))
	}
	if e.Pupils > 0 {
		parts = append(parts, fmt.Sprintf("%d murid belum lengkap", e.Pupils))
	}
	if e.Book {
		p = fault(422, "gradebook-incomplete", "Nilai belum lengkap")
	}
	if len(parts) == 0 {
		parts = []string{"Rombel ini belum punya murid atau mata pelajaran"}
	}
	p.Detail = strings.Join(parts, ", ")
	return p
}

func version(match string) int32 {
	var v int32
	if _, err := fmt.Sscanf(strings.Trim(match, `"`), "%d", &v); err != nil {
		return -1
	}
	return v
}

// book answers with a subject, or with why not.
func (h Handler) book(ctx context.Context, run func() (application.Sheet, error)) (*result[Gradebook], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	sheet, err := run()
	if err != nil {
		return nil, problem(err)
	}
	names, err := h.service.School.StaffNames(ctx, []value.ID{sheet.Teaching.Staff})
	if err != nil {
		return nil, problem(err)
	}
	return private(bookBody(sheet, names)), nil
}

func (h Handler) report(ctx context.Context, run func() (application.ReportSheet, error)) (*result[ClassReport], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	sheet, err := run()
	if err != nil {
		return nil, problem(err)
	}
	var staff []value.ID
	if h := sheet.Class.Homeroom; h != nil {
		staff = append(staff, *h)
	}
	for _, b := range sheet.Books {
		staff = append(staff, b.Teaching.Staff)
	}
	names, err := h.service.School.StaffNames(ctx, staff)
	if err != nil {
		return nil, problem(err)
	}
	return private(reportBody(sheet, names)), nil
}

func (h Handler) listBooks(ctx context.Context, in *listBooksInput) (*result[GradebookList], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	_, rows, err := h.service.Books(ctx, in.Semester, in.Class)
	if err != nil {
		return nil, problem(err)
	}
	staff := make([]value.ID, len(rows))
	for i, r := range rows {
		staff[i] = r.Teaching.Staff
	}
	names, err := h.service.School.StaffNames(ctx, staff)
	if err != nil {
		return nil, problem(err)
	}
	out := GradebookList{Items: make([]GradebookLine, len(rows))}
	for i, r := range rows {
		out.Items[i] = line(r, in.Semester, names)
	}
	return private(out), nil
}

func (h Handler) getBook(ctx context.Context, in *BookPath) (*result[Gradebook], error) {
	return h.book(ctx, func() (application.Sheet, error) { return h.service.Book(ctx, in.Teaching, in.Semester) })
}

func (h Handler) savePlan(ctx context.Context, in *planInput) (*result[Gradebook], error) {
	plan := domain.Plan{Method: in.Body.Method, Passing: in.Body.Passing, Assessments: make([]domain.Assessment, len(in.Body.Assessments))}
	for i, a := range in.Body.Assessments {
		plan.Assessments[i] = domain.Assessment{Title: a.Title, Topic: a.Topic, Kind: a.Kind, Weight: a.Weight}
		if a.ID != nil {
			plan.Assessments[i].ID = *a.ID
		}
	}
	return h.book(ctx, func() (application.Sheet, error) {
		return h.service.SavePlan(ctx, in.Teaching, in.Semester, version(in.Match), plan)
	})
}

func (h Handler) saveScores(ctx context.Context, in *scoresInput) (*result[Gradebook], error) {
	marks, levels := make([]domain.Mark, len(in.Body.Scores)), make([][]int32, len(in.Body.Scores))
	for i, s := range in.Body.Scores {
		levels[i] = s.Levels
		marks[i] = domain.Mark{Student: s.StudentID, Assessment: s.AssessmentID, Score: s.Score, Remedial: s.Remedial, Excused: s.Excused}
	}
	texts := make(map[value.ID]string, len(in.Body.Descriptions))
	for _, d := range in.Body.Descriptions {
		texts[d.StudentID] = d.Description
	}
	return h.book(ctx, func() (application.Sheet, error) {
		return h.service.SaveScores(ctx, in.Teaching, in.Semester, version(in.Match), marks, levels, texts)
	})
}

func (h Handler) submitBook(ctx context.Context, in *moveBookInput) (*result[Gradebook], error) {
	return h.book(ctx, func() (application.Sheet, error) {
		return h.service.SubmitBook(ctx, in.Teaching, in.Semester, version(in.Match))
	})
}

func (h Handler) returnBook(ctx context.Context, in *returnBookInput) (*result[Gradebook], error) {
	return h.book(ctx, func() (application.Sheet, error) {
		return h.service.ReturnBook(ctx, in.Teaching, in.Semester, version(in.Match), in.Body.Reason)
	})
}

func (h Handler) listReports(ctx context.Context, in *listReportsInput) (*result[ClassReportList], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	_, rows, err := h.service.Reports(ctx, in.Semester)
	if err != nil {
		return nil, problem(err)
	}
	var staff []value.ID
	for _, r := range rows {
		if r.Class.Homeroom != nil {
			staff = append(staff, *r.Class.Homeroom)
		}
	}
	names, err := h.service.School.StaffNames(ctx, staff)
	if err != nil {
		return nil, problem(err)
	}
	out := ClassReportList{Items: make([]ClassReportLine, len(rows))}
	for i, r := range rows {
		out.Items[i] = reportLine(r, in.Semester, names)
	}
	return private(out), nil
}

func (h Handler) getReport(ctx context.Context, in *ClassPath) (*result[ClassReport], error) {
	return h.report(ctx, func() (application.ReportSheet, error) { return h.service.Report(ctx, in.Class, in.Semester) })
}

func tenths(v *float64) *int32 {
	if v == nil {
		return nil
	}
	n := int32(math.Round(*v * 10))
	return &n
}

func (h Handler) saveReport(ctx context.Context, in *entriesInput) (*result[ClassReport], error) {
	entries := make([]domain.Entry, len(in.Body.Items))
	for i, e := range in.Body.Items {
		entries[i] = domain.Entry{Student: e.StudentID, Sick: e.Sick, Excused: e.Excused, Unexcused: e.Unexcused, Note: e.Note, Cocurricular: e.Cocurricular,
			Activities: e.Activities, Height: tenths(e.Height), Weight: tenths(e.Weight), Manners: e.Manners}
	}
	return h.report(ctx, func() (application.ReportSheet, error) {
		return h.service.SaveReport(ctx, in.Class, in.Semester, version(in.Match), entries)
	})
}

func (h Handler) submitReport(ctx context.Context, in *moveReportInput) (*result[ClassReport], error) {
	return h.report(ctx, func() (application.ReportSheet, error) {
		return h.service.SubmitReport(ctx, in.Class, in.Semester, version(in.Match))
	})
}

func (h Handler) publishReport(ctx context.Context, in *moveReportInput) (*result[ClassReport], error) {
	return h.report(ctx, func() (application.ReportSheet, error) {
		return h.service.PublishReport(ctx, in.Class, in.Semester, version(in.Match))
	})
}

func (h Handler) returnReport(ctx context.Context, in *returnReportInput) (*result[ClassReport], error) {
	return h.report(ctx, func() (application.ReportSheet, error) {
		return h.service.ReturnReport(ctx, in.Class, in.Semester, version(in.Match), in.Body.Reason)
	})
}

func (h Handler) cards(run func() ([]domain.Card, error)) (*result[ReportCards], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	rows, err := run()
	if err != nil {
		return nil, problem(err)
	}
	out := ReportCards{Items: make([]ReportCard, len(rows))}
	for i, c := range rows {
		out.Items[i] = ReportCard{StudentID: c.Student, SemesterID: c.Semester, ClassGroupID: c.Class, Revision: c.Revision, Content: c.Content}
		if c.Revision > 0 {
			out.Items[i].IssuedOn = &c.IssuedOn
		}
	}
	return private(out), nil
}

func (h Handler) classCards(ctx context.Context, in *ClassPath) (*result[ReportCards], error) {
	return h.cards(func() ([]domain.Card, error) { return h.service.Cards(ctx, in.Class, in.Semester) })
}

func (h Handler) pupilCards(ctx context.Context, in *pupilCardsInput) (*result[ReportCards], error) {
	return h.cards(func() ([]domain.Card, error) { return h.service.PupilCards(ctx, in.Student, in.Semester) })
}
