package http

import (
	"context"
	"errors"
	"fmt"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/exam/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/exam/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/grading"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

var errNoDatabase = app.Refusal(501, "not-implemented", "Fitur ini belum tersedia")

// known maps what the rules refuse to what a person reads.
var known = map[error]*app.ProblemDetails{
	roster.ErrOff:            app.Refusal(403, "exam-off", "Bank soal dan ujian belum dibuka untuk sekolah ini"),
	grading.ErrOff:           app.Refusal(403, "exam-off", "Bank soal dan ujian belum dibuka untuk sekolah ini"),
	domain.ErrNoStaff:        app.Refusal(409, "exam-no-staff-record", "Akun Anda belum terhubung ke data pegawai"),
	domain.ErrNotFound:       app.Refusal(404, "not-found", "Data tidak ditemukan"),
	roster.ErrNotFound:       app.Refusal(404, "not-found", "Data tidak ditemukan"),
	grading.ErrNotFound:      app.Refusal(404, "not-found", "Data tidak ditemukan"),
	domain.ErrSubject:        app.Refusal(422, "exam-subject-invalid", "Pilih mata pelajaran yang Anda ajar"),
	domain.ErrClass:          app.Refusal(422, "exam-class-invalid", "Anda tidak mengajar mata pelajaran ini di rombel itu"),
	domain.ErrQuestion:       app.Refusal(422, "exam-question-invalid", "Ada soal yang tidak bisa dipakai di ujian ini"),
	domain.ErrState:          app.Refusal(409, "exam-state", "Status ujian sudah berubah"),
	domain.ErrEmpty:          app.Refusal(422, "exam-empty", "Tambahkan soal lebih dulu"),
	domain.ErrHasAnswers:     app.Refusal(409, "exam-has-answers", "Jawaban murid sudah dicatat"),
	domain.ErrCode:           app.Refusal(422, "exam-code", "Kode ujian tidak cocok"),
	domain.ErrClosed:         app.Refusal(409, "exam-closed", "Ujian ini sedang tidak dibuka"),
	domain.ErrBrowser:        app.Refusal(409, "exam-browser", "Ujian ini hanya bisa dikerjakan di Safe Exam Browser"),
	domain.ErrHeld:           app.Refusal(409, "exam-held", "Ujian dikunci. Panggil guru untuk melanjutkan"),
	domain.ErrMoved:          app.Refusal(409, "exam-moved", "Ujian ini dilanjutkan di perangkat lain"),
	domain.ErrDevice:         app.Refusal(422, "exam-device", "Perangkat ini tidak bisa dikenali. Muat ulang halaman"),
	domain.ErrKeyReused:      app.Refusal(422, "idempotency-key-reused", "Permintaan ini sudah dipakai untuk isian lain"),
	grading.ErrRubricPoints:  app.Refusal(422, "rubric-points", "Skor tertinggi rubrik tidak cocok"),
	grading.ErrRubricScored:  app.Refusal(409, "rubric-scored", "Sudah ada skor, rubrik tidak bisa diganti"),
	grading.ErrRubricRetired: app.Refusal(409, "rubric-retired", "Rubrik ini sudah dipensiunkan"),
	grading.ErrLocked:        app.Refusal(409, "gradebook-locked", "Nilai mapel ini sudah dikirim ke wali kelas"),
	grading.ErrReportLocked:  app.Refusal(409, "report-locked", "Rapor sedang diperiksa atau sudah terbit"),
	grading.ErrNoScores:      app.Refusal(409, "gradebook-narrative", "Mapel ini dilaporkan dengan uraian, tanpa nilai"),
	grading.ErrBookFull:      app.Refusal(409, "gradebook-full", "Buku nilai sudah berisi 40 penilaian"),
	domain.ErrUnavailable:    app.Refusal(503, "exam-unavailable", "Data ujian belum bisa diperiksa"),
	roster.ErrUnavailable:    app.Refusal(503, "exam-unavailable", "Data ujian belum bisa diperiksa"),
	grading.ErrUnavailable:   app.Refusal(503, "exam-unavailable", "Data ujian belum bisa diperiksa"),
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
		p := app.Refusal(422, "exam-incomplete", "Jawaban belum lengkap")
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
	return app.Failure(503, "Data ujian belum bisa diproses", err)
}

func (h Handler) names(ctx context.Context, staff ...value.ID) (names, error) {
	found, err := h.service.School.StaffNames(ctx, staff)
	if err != nil {
		return nil, problem(err)
	}
	return found, nil
}

func (h Handler) questions(ctx context.Context, page application.QuestionPage) (ExamQuestionPage, error) {
	authors := make([]value.ID, len(page.Items))
	for i, q := range page.Items {
		authors[i] = q.Author
	}
	by, err := h.names(ctx, authors...)
	if err != nil {
		return ExamQuestionPage{}, err
	}
	out := ExamQuestionPage{Items: make([]ExamQuestion, len(page.Items))}
	for i, q := range page.Items {
		out.Items[i] = questionBody(q, page.Me.Staff, by)
	}
	if page.More {
		out.NextCursor = new(page.Items[len(page.Items)-1].ID.String())
	}
	return out, nil
}

func (h Handler) listQuestions(ctx context.Context, in *listQuestionsInput) (*app.PrivateBody[ExamQuestionPage], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	page, err := h.service.Questions(ctx, application.QuestionFilter{Subject: in.Subject, Grade: in.Grade, Kind: in.Kind, Search: in.Search, Mine: in.Mine, Archived: in.Archived, Before: in.Cursor, Limit: in.Limit})
	if err != nil {
		return nil, problem(err)
	}
	out, err := h.questions(ctx, page)
	if err != nil {
		return nil, err
	}
	return app.Private(out), nil
}

func (h Handler) addQuestions(ctx context.Context, in *addQuestionsInput) (*app.CreatedBody[ExamQuestionPage], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	rows := make([]domain.Question, len(in.Body.Items))
	for i, f := range in.Body.Items {
		rows[i] = question(f)
	}
	submission, err := value.NewSubmission(in.Key, in.Body)
	if err != nil {
		return nil, err
	}
	page, replay, err := h.service.AddQuestions(ctx, submission, rows)
	if err != nil {
		return nil, problem(err)
	}
	out, err := h.questions(ctx, page)
	if err != nil {
		return nil, err
	}
	return app.Created(out, replay), nil
}

func (h Handler) addFile(ctx context.Context, in *addFileInput) (*app.CreatedBody[ExamFileLine], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	file, err := h.service.AddFile(ctx, in.Body.Data)
	if err != nil {
		return nil, problem(err)
	}
	return app.Created(ExamFileLine{ID: file.ID, MediaType: file.Type}, false), nil
}

func (h Handler) getFile(ctx context.Context, in *filePath) (*app.PrivateBody[ExamFile], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	file, err := h.service.File(ctx, in.File)
	if err != nil {
		return nil, problem(err)
	}
	return app.Private(ExamFile{ExamFileLine: ExamFileLine{ID: file.ID, MediaType: file.Type}, Data: file.Bytes}), nil
}

func (h Handler) saveQuestion(ctx context.Context, in *saveQuestionInput) (*app.PrivateBody[ExamQuestion], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	q := question(in.Body.ExamQuestionForm)
	q.ID, q.Archived = in.ID, in.Body.Archived
	me, q, err := h.service.SaveQuestion(ctx, in.Version(), q)
	if err != nil {
		return nil, problem(err)
	}
	by, err := h.names(ctx, q.Author)
	if err != nil {
		return nil, err
	}
	return app.Private(questionBody(q, me.Staff, by)), nil
}

func (h Handler) listPapers(ctx context.Context, in *listPapersInput) (*app.PrivateBody[ExamPaperPage], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	page, err := h.service.Papers(ctx, in.Cursor, in.Limit)
	if err != nil {
		return nil, problem(err)
	}
	authors := make([]value.ID, len(page.Items))
	for i, p := range page.Items {
		authors[i] = p.Author
	}
	by, err := h.names(ctx, authors...)
	if err != nil {
		return nil, err
	}
	out := ExamPaperPage{Items: make([]ExamPaperLine, len(page.Items))}
	for i, p := range page.Items {
		out.Items[i] = paperLine(p, by)
	}
	if page.More {
		out.NextCursor = new(page.Items[len(page.Items)-1].ID.String())
	}
	return app.Private(out), nil
}

func (h Handler) paper(ctx context.Context, p application.PaperSheet, err error) (ExamPaper, error) {
	if err != nil {
		return ExamPaper{}, problem(err)
	}
	by, err := h.names(ctx, p.Author)
	return paperBody(p, by), err
}

func (h Handler) addPaper(ctx context.Context, in *addPaperInput) (*app.CreatedBody[ExamPaper], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	p, replay, err := h.service.AddPaper(ctx, in.Key, paper(in.Body))
	out, err := h.paper(ctx, p, err)
	if err != nil {
		return nil, err
	}
	return app.Created(out, replay), nil
}

// one answers with an exam, or with why not.
func (h Handler) one(ctx context.Context, run func() (application.PaperSheet, error)) (*app.PrivateBody[ExamPaper], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	p, err := run()
	out, err := h.paper(ctx, p, err)
	if err != nil {
		return nil, err
	}
	return app.Private(out), nil
}

func (h Handler) getPaper(ctx context.Context, in *PaperPath) (*app.PrivateBody[ExamPaper], error) {
	return h.one(ctx, func() (application.PaperSheet, error) { return h.service.Paper(ctx, in.ID) })
}

func (h Handler) savePaper(ctx context.Context, in *savePaperInput) (*app.PrivateBody[ExamPaper], error) {
	p := paper(in.Body.ExamPaperForm)
	p.ID = in.ID
	picks := make([]application.Pick, len(in.Body.Items))
	for i, x := range in.Body.Items {
		picks[i] = application.Pick{Question: x.QuestionID, Points: x.Points}
	}
	return h.one(ctx, func() (application.PaperSheet, error) { return h.service.SavePaper(ctx, in.Version(), p, picks) })
}

func (h Handler) finalize(ctx context.Context, in *movePaperInput) (*app.PrivateBody[ExamPaper], error) {
	return h.one(ctx, func() (application.PaperSheet, error) { return h.service.Finalize(ctx, in.ID, in.Version()) })
}

func (h Handler) reopen(ctx context.Context, in *movePaperInput) (*app.PrivateBody[ExamPaper], error) {
	return h.one(ctx, func() (application.PaperSheet, error) { return h.service.Reopen(ctx, in.ID, in.Version()) })
}

func (h Handler) discardPaper(ctx context.Context, in *movePaperInput) (*noContent, error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	if err := h.service.DiscardPaper(ctx, in.ID, in.Version()); err != nil {
		return nil, problem(err)
	}
	return &noContent{}, nil
}

func (h Handler) addSitting(ctx context.Context, in *addSittingInput) (*app.CreatedBody[ExamSitting], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	s, replay, err := h.service.AddSitting(ctx, domain.Sitting{Paper: in.ID, Teaching: in.Body.TeachingID, Semester: in.Body.SemesterID, HeldOn: in.Body.HeldOn, Screen: in.Body.onScreen()})
	if err != nil {
		return nil, problem(err)
	}
	return app.Created(sittingBody(s), replay), nil
}

func (h Handler) getSitting(ctx context.Context, in *SittingPath) (*app.PrivateBody[ExamSitting], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	s, err := h.service.Sitting(ctx, in.ID)
	if err != nil {
		return nil, problem(err)
	}
	return app.Private(sittingBody(s)), nil
}

func (h Handler) arrange(ctx context.Context, in *arrangeInput) (*app.PrivateBody[ExamSitting], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	s, err := h.service.Arrange(ctx, in.ID, in.Version(), in.Body.HeldOn, in.Body.onScreen())
	if err != nil {
		return nil, problem(err)
	}
	return app.Private(sittingBody(s)), nil
}

func (h Handler) progress(ctx context.Context, in *SittingPath) (*app.PrivateBody[ExamProgress], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	s, err := h.service.Progress(ctx, in.ID)
	if err != nil {
		return nil, problem(err)
	}
	return app.Private(progressBody(s)), nil
}

func (h Handler) extend(ctx context.Context, in *extendInput) (*app.PrivateBody[ExamProgress], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	s, err := h.service.Extend(ctx, in.ID, in.Version(), in.Body.StudentID, in.Body.Minutes)
	if err != nil {
		return nil, problem(err)
	}
	return app.Private(progressBody(s)), nil
}

func (h Handler) release(ctx context.Context, in *releaseInput) (*app.PrivateBody[ExamProgress], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	s, err := h.service.Release(ctx, in.ID, in.Body.StudentID)
	if err != nil {
		return nil, problem(err)
	}
	return app.Private(progressBody(s)), nil
}

func (h Handler) events(ctx context.Context, in *seatInput) (*app.PrivateBody[ExamSeatEvents], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	found, err := h.service.Events(ctx, in.ID, in.Student)
	if err != nil {
		return nil, problem(err)
	}
	out := ExamSeatEvents{Items: make([]ExamSeatEvent, len(found))}
	for i, e := range found {
		out.Items[i] = ExamSeatEvent{ID: e.ID, Kind: e.Kind, Seconds: e.Seconds, HappenedAt: e.HappenedAt}
	}
	return app.Private(out), nil
}

func (h Handler) discardSitting(ctx context.Context, in *moveSittingInput) (*noContent, error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	if err := h.service.DiscardSitting(ctx, in.ID, in.Version()); err != nil {
		return nil, problem(err)
	}
	return &noContent{}, nil
}

func (h Handler) saveAnswers(ctx context.Context, in *answersInput) (*app.PrivateBody[ExamSitting], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	changes := make([]application.PupilChange, len(in.Body.Items))
	for i, p := range in.Body.Items {
		changes[i] = application.PupilChange{Student: p.StudentID, Absent: p.Absent, Answers: make([]application.AnswerChange, len(p.Answers))}
		for n, a := range p.Answers {
			changes[i].Answers[n] = application.AnswerChange{Item: int(a.Number), Answer: a.Answer, Points: a.Points, Levels: a.Levels}
		}
	}
	s, err := h.service.SaveAnswers(ctx, in.ID, in.Version(), changes)
	if err != nil {
		return nil, problem(err)
	}
	return app.Private(sittingBody(s)), nil
}

func (h Handler) setRubric(ctx context.Context, in *rubricInput) (*app.PrivateBody[ExamSitting], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	var rubric value.ID
	if in.Body.RubricID != nil {
		rubric = *in.Body.RubricID
	}
	s, err := h.service.SetRubric(ctx, in.ID, in.Version(), in.Number, rubric)
	if err != nil {
		return nil, problem(err)
	}
	return app.Private(sittingBody(s)), nil
}

func (h Handler) send(ctx context.Context, in *sendInput) (*app.PrivateBody[ExamResultsSent], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	s, taken, err := h.service.Send(ctx, in.ID, in.Version(), application.Marks{Title: in.Body.Title, Topic: in.Body.Topic, Kind: in.Body.Kind, Weight: in.Body.Weight})
	if err != nil {
		return nil, problem(err)
	}
	return app.Private(ExamResultsSent{Taken: int32(taken), Sitting: sittingBody(s)}), nil //nolint:gosec // At most the pupils of a class.
}

func (h Handler) analysis(ctx context.Context, in *analysisInput) (*app.PrivateBody[ExamAnalysis], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	f, err := h.service.Analyse(ctx, in.ID, in.Sitting)
	if err != nil {
		return nil, problem(err)
	}
	return app.Private(analysisBody(f)), nil
}

func (h Handler) browserFile(ctx context.Context, _ *struct{}) (*app.PrivateBody[ExamBrowserFile], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	file, err := h.service.BrowserFile(ctx)
	if err != nil {
		return nil, problem(err)
	}
	return app.Private(ExamBrowserFile{File: file}), nil
}
