package http

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/grading"
	"github.com/cendekia-app/platform/apps/backend/modules/learning/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/learning/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

var errNoDatabase = app.Refusal(501, "not-implemented", "Fitur ini belum tersedia")

// known maps what the rules refuse to what a person reads.
var known = map[error]*app.ProblemDetails{
	roster.ErrOff:            app.Refusal(403, "learning-off", "Rencana mengajar dan tugas belum dibuka untuk sekolah ini"),
	grading.ErrOff:           app.Refusal(403, "learning-off", "Rencana mengajar dan tugas belum dibuka untuk sekolah ini"),
	domain.ErrNoStaff:        app.Refusal(409, "learning-no-staff-record", "Akun Anda belum terhubung ke data pegawai"),
	domain.ErrNotFound:       app.Refusal(404, "not-found", "Data tidak ditemukan"),
	roster.ErrNotFound:       app.Refusal(404, "not-found", "Data tidak ditemukan"),
	grading.ErrNotFound:      app.Refusal(404, "not-found", "Data tidak ditemukan"),
	domain.ErrSubject:        app.Refusal(422, "learning-subject-invalid", "Pilih mata pelajaran yang Anda ajar"),
	domain.ErrClass:          app.Refusal(422, "learning-class-invalid", "Anda tidak mengajar mata pelajaran ini di rombel itu"),
	domain.ErrHasWork:        app.Refusal(409, "learning-has-work", "Pengumpulan atau nilai murid sudah dicatat"),
	domain.ErrClosed:         app.Refusal(409, "learning-closed", "Tugas ini tidak menerima jawaban di layar lagi"),
	domain.ErrUnscored:       app.Refusal(422, "learning-unscored", "Tugas ini tidak dinilai"),
	domain.ErrKeyReused:      app.Refusal(422, "idempotency-key-reused", "Permintaan ini sudah dipakai untuk isian lain"),
	grading.ErrRubricPoints:  app.Refusal(422, "rubric-points", "Skor tertinggi rubrik tidak cocok"),
	grading.ErrRubricScored:  app.Refusal(409, "rubric-scored", "Sudah ada skor, rubrik tidak bisa diganti"),
	grading.ErrRubricRetired: app.Refusal(409, "rubric-retired", "Rubrik ini sudah dipensiunkan"),
	grading.ErrLocked:        app.Refusal(409, "gradebook-locked", "Nilai mapel ini sudah dikirim ke wali kelas"),
	grading.ErrReportLocked:  app.Refusal(409, "report-locked", "Rapor sedang diperiksa atau sudah terbit"),
	grading.ErrNoScores:      app.Refusal(409, "gradebook-narrative", "Mapel ini dilaporkan dengan uraian, tanpa nilai"),
	grading.ErrBookFull:      app.Refusal(409, "gradebook-full", "Buku nilai sudah berisi 40 penilaian"),
	domain.ErrUnavailable:    app.Refusal(503, "learning-unavailable", "Data pembelajaran belum bisa diperiksa"),
	roster.ErrUnavailable:    app.Refusal(503, "learning-unavailable", "Data pembelajaran belum bisa diperiksa"),
	grading.ErrUnavailable:   app.Refusal(503, "learning-unavailable", "Data pembelajaran belum bisa diperiksa"),
}

func problem(err error) error {
	var version *domain.VersionError
	var field *domain.FieldError
	var mark *grading.FieldError
	var short *domain.IncompleteError
	switch {
	case errors.As(err, &version):
		return app.StaleVersion(version.Current)
	case errors.As(err, &field):
		return app.FieldProblem(field.Field, field.Message)
	case errors.As(err, &mark):
		return app.FieldProblem(mark.Field, mark.Message)
	case errors.As(err, &short):
		p := app.Refusal(422, "learning-incomplete", "Penilaian belum lengkap")
		p.Detail = "Belum ada murid dengan nilai"
		if short.Pupils > 0 {
			p.Detail = fmt.Sprintf("%d murid belum lengkap", short.Pupils)
		}
		return p
	}
	for reason, p := range known {
		if errors.Is(err, reason) {
			copied := *p
			return &copied
		}
	}
	return app.Failure(503, "Data pembelajaran belum bisa diproses", err)
}

func (h Handler) names(ctx context.Context, staff []value.ID) (names, error) {
	found, err := h.service.School.StaffNames(ctx, staff)
	if err != nil {
		return nil, problem(err)
	}
	return found, nil
}

func (h Handler) listPlans(ctx context.Context, in *listPlansInput) (*app.PrivateBody[LessonPlanPage], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	page, err := h.service.Plans(ctx, application.PlanFilter{Subject: in.Subject, Search: in.Search, Mine: in.Mine, Archived: in.Archived, Before: in.Cursor, Limit: in.Limit})
	if err != nil {
		return nil, problem(err)
	}
	authors := make([]value.ID, len(page.Items))
	for i, p := range page.Items {
		authors[i] = p.Author
	}
	by, err := h.names(ctx, authors)
	if err != nil {
		return nil, err
	}
	out := LessonPlanPage{Items: make([]LessonPlan, len(page.Items))}
	for i, p := range page.Items {
		out.Items[i] = planBody(p, page.Me.Staff, by)
	}
	if page.More {
		out.NextCursor = new(page.Items[len(page.Items)-1].ID.String())
	}
	return app.Private(out), nil
}

// plan answers with one plan, or with why not.
func (h Handler) plan(ctx context.Context, me application.Person, p domain.Plan, err error) (LessonPlan, error) {
	if err != nil {
		return LessonPlan{}, problem(err)
	}
	by, err := h.names(ctx, []value.ID{p.Author})
	return planBody(p, me.Staff, by), err
}

func (h Handler) addPlan(ctx context.Context, in *addPlanInput) (*app.CreatedBody[LessonPlan], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	me, p, replay, err := h.service.AddPlan(ctx, in.Key, plan(in.Body))
	out, err := h.plan(ctx, me, p, err)
	if err != nil {
		return nil, err
	}
	return app.Created(out, replay), nil
}

func (h Handler) getPlan(ctx context.Context, in *PlanPath) (*app.PrivateBody[LessonPlan], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	me, p, err := h.service.Plan(ctx, in.ID)
	out, err := h.plan(ctx, me, p, err)
	if err != nil {
		return nil, err
	}
	return app.Private(out), nil
}

func (h Handler) savePlan(ctx context.Context, in *savePlanInput) (*app.PrivateBody[LessonPlan], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	next := plan(in.Body.LessonPlanForm)
	next.ID, next.Archived = in.ID, in.Body.Archived
	me, p, err := h.service.SavePlan(ctx, in.Version(), next)
	out, err := h.plan(ctx, me, p, err)
	if err != nil {
		return nil, err
	}
	return app.Private(out), nil
}

func (h Handler) schedule(ctx context.Context, in *scheduleInput) (*app.PrivateBody[LessonSchedule], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	rows, err := h.service.Schedule(ctx, in.From, in.To)
	if err != nil {
		return nil, problem(err)
	}
	out := LessonSchedule{Items: make([]PlannedMeeting, len(rows))}
	for i, r := range rows {
		out.Items[i] = PlannedMeeting{LessonMeeting: LessonMeeting{TeachingID: r.Teaching, Day: r.On}, PlanID: r.Plan, PlanTitle: r.Title, Complete: r.Complete}
	}
	return app.Private(out), nil
}

func (h Handler) setPlan(ctx context.Context, in *setPlanInput) (*noContent, error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	meetings := make([]application.Meeting, len(in.Body.Meetings))
	for i, m := range in.Body.Meetings {
		meetings[i] = application.Meeting{Teaching: m.TeachingID, On: m.Day}
	}
	var id value.ID
	if in.Body.PlanID != nil {
		id = *in.Body.PlanID
	}
	if err := h.service.SetPlan(ctx, id, meetings); err != nil {
		return nil, problem(err)
	}
	return &noContent{}, nil
}

func (h Handler) lines(ctx context.Context, rows []application.AssignmentLine) ([]AssignmentLine, error) {
	staff := make([]value.ID, len(rows))
	for i, r := range rows {
		staff[i] = r.Staff
	}
	by, err := h.names(ctx, staff)
	if err != nil {
		return nil, err
	}
	out := make([]AssignmentLine, len(rows))
	for i, r := range rows {
		out[i] = lineBody(r, by)
	}
	return out, nil
}

func (h Handler) listAssignments(ctx context.Context, in *listAssignmentsInput) (*app.PrivateBody[AssignmentPage], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	page, err := h.service.Assignments(ctx, in.Semester, in.Cursor, in.Limit)
	if err != nil {
		return nil, problem(err)
	}
	items, err := h.lines(ctx, page.Items)
	if err != nil {
		return nil, err
	}
	out := AssignmentPage{Items: items}
	if page.More {
		out.NextCursor = new(page.Items[len(page.Items)-1].ID.String())
	}
	return app.Private(out), nil
}

func (h Handler) addAssignments(ctx context.Context, in *addAssignmentsInput) (*app.CreatedBody[AssignmentPage], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	a := assignment(in.Body.AssignmentText)
	a.Semester = in.Body.SemesterID
	rows, replay, err := h.service.AddAssignments(ctx, in.Key, a, in.Body.TeachingIDs)
	if err != nil {
		return nil, problem(err)
	}
	items, err := h.lines(ctx, rows)
	if err != nil {
		return nil, err
	}
	return app.Created(AssignmentPage{Items: items}, replay), nil
}

func (h Handler) sheet(ctx context.Context, s application.AssignmentSheet, err error) (Assignment, error) {
	if err != nil {
		return Assignment{}, problem(err)
	}
	by, err := h.names(ctx, []value.ID{s.Staff})
	return sheetBody(s, by), err
}

// one answers with an assignment, or with why not.
func (h Handler) one(ctx context.Context, run func() (application.AssignmentSheet, error)) (*app.PrivateBody[Assignment], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	s, err := run()
	out, err := h.sheet(ctx, s, err)
	if err != nil {
		return nil, err
	}
	return app.Private(out), nil
}

func (h Handler) getAssignment(ctx context.Context, in *AssignmentPath) (*app.PrivateBody[Assignment], error) {
	return h.one(ctx, func() (application.AssignmentSheet, error) { return h.service.Assignment(ctx, in.ID) })
}

func (h Handler) saveAssignment(ctx context.Context, in *saveAssignmentInput) (*app.PrivateBody[Assignment], error) {
	a := assignment(in.Body)
	a.ID = in.ID
	return h.one(ctx, func() (application.AssignmentSheet, error) { return h.service.SaveAssignment(ctx, in.Version(), a) })
}

func (h Handler) saveWork(ctx context.Context, in *saveWorkInput) (*app.PrivateBody[Assignment], error) {
	rows, levels := make([]domain.Work, len(in.Body.Items)), make([][]int32, len(in.Body.Items))
	for i, w := range in.Body.Items {
		levels[i] = w.Levels
		rows[i] = domain.Work{Student: w.StudentID, Score: w.Score, Note: strings.TrimSpace(w.Note)}
		if w.State != nil {
			rows[i].State = *w.State
		}
	}
	return h.one(ctx, func() (application.AssignmentSheet, error) {
		return h.service.SaveWork(ctx, in.ID, in.Version(), rows, levels)
	})
}

func (h Handler) setRubric(ctx context.Context, in *rubricInput) (*app.PrivateBody[Assignment], error) {
	var rubric value.ID
	if in.Body.RubricID != nil {
		rubric = *in.Body.RubricID
	}
	return h.one(ctx, func() (application.AssignmentSheet, error) {
		return h.service.SetRubric(ctx, in.ID, in.Version(), rubric)
	})
}

func (h Handler) discardAssignment(ctx context.Context, in *moveAssignmentInput) (*noContent, error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	if err := h.service.DiscardAssignment(ctx, in.ID, in.Version()); err != nil {
		return nil, problem(err)
	}
	return &noContent{}, nil
}

func (h Handler) send(ctx context.Context, in *sendInput) (*app.PrivateBody[AssignmentSent], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	s, taken, err := h.service.Send(ctx, in.ID, in.Version(), in.Body.Kind, in.Body.Weight)
	out, err := h.sheet(ctx, s, err)
	if err != nil {
		return nil, err
	}
	return app.Private(AssignmentSent{Taken: int32(taken), Assignment: out}), nil //nolint:gosec // At most the pupils of a class.
}
