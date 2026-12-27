package http

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/exam/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/exam/internal/domain"
)

func fault(status int, kind, title string) *app.ProblemDetails {
	return &app.ProblemDetails{Type: "https://cendekia.app/problems/" + kind, Status: status, Title: title}
}

var errNoDatabase = fault(501, "not-implemented", "Fitur ini belum tersedia")

// known maps what the rules refuse to what a person reads.
var known = map[error]*app.ProblemDetails{
	domain.ErrOff:         fault(403, "exam-off", "Bank soal dan ujian belum dibuka untuk sekolah ini"),
	domain.ErrNoStaff:     fault(409, "exam-no-staff-record", "Akun Anda belum terhubung ke data pegawai"),
	domain.ErrNotFound:    fault(404, "not-found", "Data tidak ditemukan"),
	domain.ErrSubject:     fault(422, "exam-subject-invalid", "Pilih mata pelajaran yang Anda ajar"),
	domain.ErrClass:       fault(422, "exam-class-invalid", "Anda tidak mengajar mata pelajaran ini di rombel itu"),
	domain.ErrQuestion:    fault(422, "exam-question-invalid", "Ada soal yang tidak bisa dipakai di ujian ini"),
	domain.ErrState:       fault(409, "exam-state", "Status ujian sudah berubah"),
	domain.ErrEmpty:       fault(422, "exam-empty", "Tambahkan soal lebih dulu"),
	domain.ErrHasAnswers:  fault(409, "exam-has-answers", "Jawaban murid sudah dicatat"),
	domain.ErrKeyReused:   fault(422, "idempotency-key-reused", "Permintaan ini sudah dipakai untuk isian lain"),
	domain.ErrBookLocked:  fault(409, "gradebook-locked", "Nilai mapel ini sudah dikirim ke wali kelas"),
	domain.ErrReportDone:  fault(409, "report-locked", "Rapor sedang diperiksa atau sudah terbit"),
	domain.ErrBookNoScore: fault(409, "gradebook-narrative", "Mapel ini dilaporkan dengan uraian, tanpa nilai"),
	domain.ErrBookFull:    fault(409, "gradebook-full", "Buku nilai sudah berisi 40 penilaian"),
	domain.ErrUnavailable: fault(503, "exam-unavailable", "Data ujian belum bisa diperiksa"),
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
		p := fault(422, "exam-incomplete", "Jawaban belum lengkap")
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

func version(match string) int32 {
	var v int32
	if _, err := fmt.Sscanf(strings.Trim(match, `"`), "%d", &v); err != nil {
		return -1
	}
	return v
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

func (h Handler) listQuestions(ctx context.Context, in *listQuestionsInput) (*result[ExamQuestionPage], error) {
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
	return private(out), nil
}

func (h Handler) addQuestions(ctx context.Context, in *addQuestionsInput) (*created[ExamQuestionPage], error) {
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
	return fresh(out, replay), nil
}

func (h Handler) saveQuestion(ctx context.Context, in *saveQuestionInput) (*result[ExamQuestion], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	q := question(in.Body.ExamQuestionForm)
	q.ID, q.Archived = in.ID, in.Body.Archived
	me, q, err := h.service.SaveQuestion(ctx, version(in.Match), q)
	if err != nil {
		return nil, problem(err)
	}
	by, err := h.names(ctx, q.Author)
	if err != nil {
		return nil, err
	}
	return private(questionBody(q, me.Staff, by)), nil
}

func (h Handler) listPapers(ctx context.Context, in *listPapersInput) (*result[ExamPaperPage], error) {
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
	return private(out), nil
}

func (h Handler) paper(ctx context.Context, p application.PaperSheet, err error) (ExamPaper, error) {
	if err != nil {
		return ExamPaper{}, problem(err)
	}
	by, err := h.names(ctx, p.Author)
	return paperBody(p, by), err
}

func (h Handler) addPaper(ctx context.Context, in *addPaperInput) (*created[ExamPaper], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	p, replay, err := h.service.AddPaper(ctx, in.Key, paper(in.Body))
	out, err := h.paper(ctx, p, err)
	if err != nil {
		return nil, err
	}
	return fresh(out, replay), nil
}

// one answers with an exam, or with why not.
func (h Handler) one(ctx context.Context, run func() (application.PaperSheet, error)) (*result[ExamPaper], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	p, err := run()
	out, err := h.paper(ctx, p, err)
	if err != nil {
		return nil, err
	}
	return private(out), nil
}

func (h Handler) getPaper(ctx context.Context, in *PaperPath) (*result[ExamPaper], error) {
	return h.one(ctx, func() (application.PaperSheet, error) { return h.service.Paper(ctx, in.ID) })
}

func (h Handler) savePaper(ctx context.Context, in *savePaperInput) (*result[ExamPaper], error) {
	p := paper(in.Body.ExamPaperForm)
	p.ID = in.ID
	picks := make([]application.Pick, len(in.Body.Items))
	for i, x := range in.Body.Items {
		picks[i] = application.Pick{Question: x.QuestionID, Points: x.Points}
	}
	return h.one(ctx, func() (application.PaperSheet, error) { return h.service.SavePaper(ctx, version(in.Match), p, picks) })
}

func (h Handler) finalize(ctx context.Context, in *movePaperInput) (*result[ExamPaper], error) {
	return h.one(ctx, func() (application.PaperSheet, error) { return h.service.Finalize(ctx, in.ID, version(in.Match)) })
}

func (h Handler) reopen(ctx context.Context, in *movePaperInput) (*result[ExamPaper], error) {
	return h.one(ctx, func() (application.PaperSheet, error) { return h.service.Reopen(ctx, in.ID, version(in.Match)) })
}

func (h Handler) discardPaper(ctx context.Context, in *movePaperInput) (*noContent, error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	if err := h.service.DiscardPaper(ctx, in.ID, version(in.Match)); err != nil {
		return nil, problem(err)
	}
	return &noContent{}, nil
}

func (h Handler) addSitting(ctx context.Context, in *addSittingInput) (*created[ExamSitting], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	s, replay, err := h.service.AddSitting(ctx, in.ID, in.Body.TeachingID, in.Body.SemesterID, in.Body.HeldOn)
	if err != nil {
		return nil, problem(err)
	}
	return fresh(sittingBody(s), replay), nil
}

func (h Handler) getSitting(ctx context.Context, in *SittingPath) (*result[ExamSitting], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	s, err := h.service.Sitting(ctx, in.ID)
	if err != nil {
		return nil, problem(err)
	}
	return private(sittingBody(s)), nil
}

func (h Handler) discardSitting(ctx context.Context, in *moveSittingInput) (*noContent, error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	if err := h.service.DiscardSitting(ctx, in.ID, version(in.Match)); err != nil {
		return nil, problem(err)
	}
	return &noContent{}, nil
}

func (h Handler) saveAnswers(ctx context.Context, in *answersInput) (*result[ExamSitting], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	changes := make([]application.PupilChange, len(in.Body.Items))
	for i, p := range in.Body.Items {
		changes[i] = application.PupilChange{Student: p.StudentID, Absent: p.Absent, Answers: make([]application.AnswerChange, len(p.Answers))}
		for n, a := range p.Answers {
			changes[i].Answers[n] = application.AnswerChange{Item: int(a.Number), Answer: a.Answer, Points: a.Points}
		}
	}
	s, err := h.service.SaveAnswers(ctx, in.ID, version(in.Match), changes)
	if err != nil {
		return nil, problem(err)
	}
	return private(sittingBody(s)), nil
}

func (h Handler) send(ctx context.Context, in *sendInput) (*result[ExamResultsSent], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	s, taken, err := h.service.Send(ctx, in.ID, version(in.Match), application.Marks{Title: in.Body.Title, Topic: in.Body.Topic, Kind: in.Body.Kind, Weight: in.Body.Weight})
	if err != nil {
		return nil, problem(err)
	}
	return private(ExamResultsSent{Taken: int32(taken), Sitting: sittingBody(s)}), nil //nolint:gosec // At most the pupils of a class.
}

func (h Handler) analysis(ctx context.Context, in *analysisInput) (*result[ExamAnalysis], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	f, err := h.service.Analyse(ctx, in.ID, in.Sitting)
	if err != nil {
		return nil, problem(err)
	}
	return private(analysisBody(f)), nil
}
