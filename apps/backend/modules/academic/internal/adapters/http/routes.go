// Package http binds subjects and teaching to unit-scoped requests.
package http

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/academic/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/academic/internal/domain"
)

// Handler serves subjects and teaching. It has no service until the module has a database.
type Handler struct {
	service *application.Service
	family  *application.Family
}

// NewHandler returns the module's handler.
func NewHandler(s *application.Service, f *application.Family) Handler {
	return Handler{service: s, family: f}
}

// StartMatch accepts "0" for a record nobody has written yet.
type StartMatch struct {
	Match string `header:"If-Match" pattern:"^\"(0|[1-9][0-9]{0,9})\"$" minLength:"3" maxLength:"12" doc:"Quoted record version, \"0\" for the first write. Missing values return 428."`
}

// Resolve distinguishes an absent version from an invalid one.
func (in *StartMatch) Resolve(_ huma.Context) []error {
	if in.Match == "" {
		return []error{huma.Error428PreconditionRequired("Versi data diperlukan")}
	}
	return nil
}

type SubjectForm struct {
	Name        string  `json:"name" minLength:"2" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	NameArabic  string  `json:"nameArabic,omitempty" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" doc:"The name in Arabic script, printed under the name on a report card."`
	NameEnglish string  `json:"nameEnglish,omitempty" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" doc:"With an English name the report card prints in Indonesian and English."`
	Scale       string  `json:"scale,omitempty" enum:"igcse,igcse_9_1,as_level,a_level,ib_myp,ib_dp" maxLength:"9" doc:"The Cambridge or IB scale a report shows beside the score."`
	GradeLimits []int32 `json:"gradeLimits,omitempty" minimum:"1" maximum:"100" maxItems:"9" doc:"The lowest score of each grade of the scale, from the best down. The last grade has none."`
	Category    string  `json:"category" enum:"general,religion,elective,local" maxLength:"8"`
	Reporting   string  `json:"reporting" enum:"score,narrative" maxLength:"9" doc:"Whether a report shows a score or only a description."`
	Position    int32   `json:"position" minimum:"1" maximum:"200" doc:"Place in reports."`
}

type NewSubject struct {
	Code string `json:"code" minLength:"2" maxLength:"12" pattern:"^[A-Za-z0-9-]+$"`
	SubjectForm
}

type SubjectChange struct {
	SubjectForm
	Archived bool `json:"archived"`
}

type Subject struct {
	ID   value.ID `json:"id" format:"uuid" maxLength:"36"`
	Code string   `json:"code" maxLength:"12" pattern:"^[A-Z0-9-]+$"`
	SubjectForm
	Archived bool  `json:"archived"`
	Version  int32 `json:"version" minimum:"1" maximum:"2147483647"`
}

type Subjects struct {
	Items []Subject `json:"items" maxItems:"300" doc:"In report order, archived ones last."`
}

type TeachingRow struct {
	ID          value.ID `json:"id" format:"uuid" maxLength:"36" doc:"Teaching ID, which scores hang on."`
	SubjectID   value.ID `json:"subjectId" format:"uuid" maxLength:"36"`
	SubjectName string   `json:"subjectName" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	StaffID     value.ID `json:"staffId" format:"uuid" maxLength:"36"`
	StaffName   *string  `json:"staffName,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Absent when the staff record is gone."`
}

type ClassTeaching struct {
	ClassGroupID   value.ID      `json:"classGroupId" format:"uuid" maxLength:"36"`
	ClassGroupName string        `json:"classGroupName" maxLength:"50" pattern:"^[^\\x00-\\x1f]*$"`
	GradeLevelName string        `json:"gradeLevelName" maxLength:"50" pattern:"^[^\\x00-\\x1f]*$"`
	Items          []TeachingRow `json:"items" maxItems:"100"`
	Version        int32         `json:"version" minimum:"0" maximum:"2147483647"`
}

type TeachingList struct {
	Items []ClassTeaching `json:"items" maxItems:"500"`
}

type TeachingPost struct {
	SubjectID value.ID `json:"subjectId" format:"uuid" maxLength:"36"`
	StaffID   value.ID `json:"staffId" format:"uuid" maxLength:"36"`
}

type TeachingPlan struct {
	SchoolYearID value.ID       `json:"schoolYearId" format:"uuid" maxLength:"36"`
	Items        []TeachingPost `json:"items" maxItems:"100" doc:"Every subject of the class with its teacher."`
}

type (
	noInput            struct{}
	createSubjectInput struct{ Body NewSubject }
	updateSubjectInput struct {
		ID value.ID `path:"subjectId" format:"uuid" maxLength:"36" doc:"Subject ID."`
		StartMatch
		Body SubjectChange
	}
	listTeachingInput struct {
		SchoolYearID value.ID `query:"schoolYearId" required:"true" format:"uuid" maxLength:"36" doc:"School year ID."`
	}
	saveTeachingInput struct {
		ID value.ID `path:"classGroupId" format:"uuid" maxLength:"36" doc:"Class ID."`
		StartMatch
		Body TeachingPlan
	}
)

type result[T any] struct {
	Cache string `header:"Cache-Control" enum:"private, no-store" doc:"Staff names cannot be cached."`
	Body  T
}

func private[T any](body T) *result[T] { return &result[T]{Cache: "private, no-store", Body: body} }

// Routes describes the module's operations.
func (h Handler) Routes() app.Routes {
	return app.Routes{Module: "academic", Title: "Cendekia Academic API", Description: "What a unit teaches, who teaches it, when, and what was taught.", WriteConventions: true,
		Tags: []*huma.Tag{{Name: "academic", Description: "Subjects, teaching, timetables and journals."}}, Contracts: h.contracts}
}

const always = " Problems: grading-off, academic-unavailable"

func body(what string) *huma.RequestBody { return &huma.RequestBody{Description: what} }

func (h Handler) contracts(c app.Contracts) {
	app.Handle[noInput, result[Subjects]](c, "unit", "academic.subject.read", huma.Operation{
		OperationID: "listSubjects", Method: "GET", Path: "/subjects", Summary: "List the unit's subjects", Description: "In report order." + always + ".",
	}, h.listSubjects)
	app.Handle[createSubjectInput, result[Subject]](c, "unit", "academic.subject.create", huma.Operation{
		OperationID: "createSubject", Method: "POST", Path: "/subjects", Summary: "Add a subject", DefaultStatus: 201, RequestBody: body("The subject."),
		Description: "The code is unique in the unit, so a retry never adds it twice." + always + ", subject-taken.", Errors: []int{409},
	}, h.createSubject)
	app.Handle[noInput, result[Subjects]](c, "unit", "academic.subject.create", huma.Operation{
		OperationID: "addSubjectPreset", Method: "POST", Path: "/subjects/preset", Summary: "Add the subjects of the unit's level",
		Description: "Adds what the national structure of the level has and the unit lacks. Repeating it adds nothing." + always + ", subject-preset-missing.",
	}, h.addPreset)
	app.Handle[updateSubjectInput, result[Subject]](c, "unit", "academic.subject.update", huma.Operation{
		OperationID: "updateSubject", Method: "PATCH", Path: "/subjects/{subjectId}", Summary: "Change or archive a subject", RequestBody: body("The whole subject."),
		Description: "The code stays." + always + ", version-conflict.", Errors: []int{412, 428},
	}, h.updateSubject)
	app.Handle[listTeachingInput, result[TeachingList]](c, "unit", "academic.teaching.read", huma.Operation{
		OperationID: "listTeaching", Method: "GET", Path: "/teaching", Summary: "List who teaches what in a school year", Description: "Every class of the year, also one without subjects." + always + ".",
	}, h.listTeaching)
	app.Handle[saveTeachingInput, result[ClassTeaching]](c, "unit", "academic.teaching.update", huma.Operation{
		OperationID: "saveClassTeaching", Method: "PUT", Path: "/classes/{classGroupId}/teaching", Summary: "Save the subjects and teachers of a class", RequestBody: body("The whole list."),
		Description: "A subject left out leaves the class; its scores come back with it." + always + ", teaching-invalid, teacher-clash, version-conflict.", Errors: []int{409, 412, 428},
	}, h.saveTeaching)
	h.timetables(c)
}

const problemType = "https://cendekia.app/problems/"

func fault(status int, kind, title string) *app.ProblemDetails {
	return &app.ProblemDetails{Type: problemType + kind, Status: status, Title: title}
}

var errNoDatabase = fault(501, "not-implemented", "Fitur ini belum tersedia")

// faults are the refusals that carry nothing but their name.
var faults = []struct {
	err    error
	status int
	kind   string
	title  string
}{
	{domain.ErrTimetableOff, 403, "timetable-off", "Jadwal pelajaran belum dibuka untuk sekolah ini"},
	{domain.ErrHoursInUse, 409, "lesson-hours-in-use", "Jam yang dihapus masih dipakai di jadwal kelas"},
	{domain.ErrNoHour, 422, "lesson-hour-missing", "Jam pelajaran ini tidak ada di jam sekolah"},
	{domain.ErrMixedHour, 422, "lesson-group-mixed", "Satu jam berisi satu kelas penuh atau kelompok dari satu pembagian"},
	{domain.ErrGroup, 422, "pupil-group-invalid", "Kelompok atau siswa ini bukan bagian dari kelas"},
	{domain.ErrJournalShut, 422, "journal-closed", "Jurnal ditulis paling lambat 14 hari setelah mengajar"},
	{domain.ErrOff, 403, "grading-off", "Nilai dan rapor belum dibuka untuk sekolah ini"},
	{domain.ErrNotFound, 404, "not-found", "Data tidak ditemukan"},
	{domain.ErrTaken, 409, "subject-taken", "Mata pelajaran ini sudah ada"},
	{domain.ErrTeaching, 422, "teaching-invalid", "Pilih mata pelajaran dan pengajar dari daftar"},
	{domain.ErrNoPreset, 422, "subject-preset-missing", "Jenjang ini belum punya daftar mapel nasional"},
	{domain.ErrUnavailable, 503, "academic-unavailable", "Data mata pelajaran belum bisa diperiksa"},
}

func problem(err error) error {
	var version *domain.VersionError
	var field *domain.FieldError
	var clash *domain.ClashError
	switch {
	case errors.As(err, &clash):
		return clashProblem(clash.Clashes)
	case errors.As(err, &version):
		return &app.VersionConflict{ProblemDetails: *fault(412, "version-conflict", "Data ini baru saja diubah orang lain"), CurrentVersion: version.Current}
	case errors.As(err, &field):
		p := fault(422, "validation-failed", field.Message)
		p.Errors = []app.ProblemDetail{{Location: field.Field, Message: field.Message}}
		return p
	}
	for _, known := range faults {
		if errors.Is(err, known.err) {
			return fault(known.status, known.kind, known.title)
		}
	}
	return app.Failure(503, "Data mata pelajaran belum bisa diproses", err)
}

func version(match string) int32 {
	var v int32
	if _, err := fmt.Sscanf(strings.Trim(match, `"`), "%d", &v); err != nil {
		return -1
	}
	return v
}

func subjectBody(s domain.Subject) Subject {
	return Subject{ID: s.ID, Code: s.Code, SubjectForm: SubjectForm{Name: s.Name, NameArabic: s.NameArabic, NameEnglish: s.NameEnglish, Scale: s.Scale, GradeLimits: s.GradeLimits, Category: s.Category, Reporting: s.Reporting, Position: s.Position}, Archived: s.Archived, Version: s.Version}
}

func subjectOf(f SubjectForm) domain.Subject {
	return domain.Subject{Name: f.Name, NameArabic: f.NameArabic, NameEnglish: f.NameEnglish, Scale: f.Scale, GradeLimits: f.GradeLimits, Category: f.Category, Reporting: f.Reporting, Position: f.Position}
}

func subjects(rows []domain.Subject, err error) (*result[Subjects], error) {
	if err != nil {
		return nil, problem(err)
	}
	out := Subjects{Items: make([]Subject, len(rows))}
	for i, s := range rows {
		out.Items[i] = subjectBody(s)
	}
	return private(out), nil
}

func (h Handler) listSubjects(ctx context.Context, _ *noInput) (*result[Subjects], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	return subjects(h.service.Subjects(ctx))
}

func (h Handler) addPreset(ctx context.Context, _ *noInput) (*result[Subjects], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	return subjects(h.service.AddPreset(ctx))
}

func (h Handler) createSubject(ctx context.Context, in *createSubjectInput) (*result[Subject], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	s := subjectOf(in.Body.SubjectForm)
	s.Code = in.Body.Code
	s, err := h.service.CreateSubject(ctx, s)
	if err != nil {
		return nil, problem(err)
	}
	return private(subjectBody(s)), nil
}

func (h Handler) updateSubject(ctx context.Context, in *updateSubjectInput) (*result[Subject], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	s := subjectOf(in.Body.SubjectForm)
	s.ID, s.Archived = in.ID, in.Body.Archived
	s, err := h.service.UpdateSubject(ctx, version(in.Match), s)
	if err != nil {
		return nil, problem(err)
	}
	return private(subjectBody(s)), nil
}

func (h Handler) teaching(ctx context.Context, classes ...application.ClassTeaching) ([]ClassTeaching, error) {
	var staff []value.ID
	for _, c := range classes {
		for _, r := range c.Rows {
			staff = append(staff, r.Staff)
		}
	}
	names, err := h.service.School.StaffNames(ctx, staff)
	if err != nil {
		return nil, problem(err)
	}
	out := make([]ClassTeaching, len(classes))
	for i, c := range classes {
		out[i] = ClassTeaching{ClassGroupID: c.Class.ID, ClassGroupName: c.Class.Name, GradeLevelName: c.Class.Grade, Version: c.Version, Items: make([]TeachingRow, len(c.Rows))}
		for n, r := range c.Rows {
			out[i].Items[n] = TeachingRow{ID: r.ID, SubjectID: r.Subject.ID, SubjectName: r.Subject.Name, StaffID: r.Staff}
			if name, ok := names[r.Staff]; ok {
				out[i].Items[n].StaffName = &name
			}
		}
	}
	return out, nil
}

func (h Handler) listTeaching(ctx context.Context, in *listTeachingInput) (*result[TeachingList], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	rows, err := h.service.Teaching(ctx, in.SchoolYearID)
	if err != nil {
		return nil, problem(err)
	}
	items, err := h.teaching(ctx, rows...)
	if err != nil {
		return nil, err
	}
	return private(TeachingList{Items: items}), nil
}

func (h Handler) saveTeaching(ctx context.Context, in *saveTeachingInput) (*result[ClassTeaching], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	posts := make([]domain.Post, len(in.Body.Items))
	for i, p := range in.Body.Items {
		posts[i] = domain.Post{Subject: p.SubjectID, Staff: p.StaffID}
	}
	row, err := h.service.SaveTeaching(ctx, in.Body.SchoolYearID, in.ID, version(in.Match), posts)
	if err != nil {
		return nil, problem(err)
	}
	items, err := h.teaching(ctx, row)
	if err != nil {
		return nil, err
	}
	return private(items[0]), nil
}
