package http

import (
	"context"
	"errors"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/course/internal/domain"
)

var errNoDatabase = app.Refusal(501, "not-implemented", "Fitur ini belum tersedia")

// known maps what the rules refuse to what a person reads.
var known = map[error]*app.ProblemDetails{
	domain.ErrOff:           app.Refusal(403, "course-off", "Layanan kursus belum dibuka untuk sekolah ini"),
	domain.ErrNoStaff:       app.Refusal(409, "course-no-staff-record", "Akun Anda belum terhubung ke data pegawai"),
	domain.ErrNotFound:      app.Refusal(404, "not-found", "Data tidak ditemukan"),
	domain.ErrNameTaken:     app.Refusal(409, "course-name-taken", "Nama ini sudah dipakai"),
	domain.ErrFull:          app.Refusal(409, "cohort-full", "Kelompok ini sudah penuh"),
	domain.ErrClosed:        app.Refusal(409, "cohort-closed", "Kelompok ini tidak menerima peserta pada tanggal itu"),
	domain.ErrLearning:      app.Refusal(409, "already-learning", "Peserta ini sudah ada di kelompok program ini"),
	domain.ErrLeft:          app.Refusal(409, "learner-left", "Peserta ini sudah keluar"),
	domain.ErrNotBegun:      app.Refusal(409, "session-not-begun", "Sesi ini belum mulai"),
	domain.ErrCancelled:     app.Refusal(409, "session-cancelled", "Sesi ini sudah dibatalkan"),
	domain.ErrOthers:        app.Refusal(409, "learners-changed", "Daftar peserta hari itu sudah berubah. Muat ulang"),
	domain.ErrNotReady:      app.Refusal(409, "learner-not-ready", "Kehadiran atau nilai peserta belum memenuhi syarat"),
	domain.ErrNoCertificate: app.Refusal(409, "no-certificate", "Program Paket memakai uji kesetaraan, bukan sertifikat"),
	domain.ErrIssued:        app.Refusal(409, "certificate-issued", "Sertifikat peserta ini sudah terbit"),
	domain.ErrWithdrawn:     app.Refusal(409, "certificate-cancelled", "Sertifikat ini sudah dibatalkan"),
	domain.ErrUnavailable:   app.Refusal(503, "course-unavailable", "Data kursus belum bisa diperiksa"),
}

func problem(err error) error {
	var version *domain.VersionError
	var field *domain.FieldError
	var busy *domain.BusyError
	switch {
	case err == nil:
		return nil
	case errors.As(err, &version):
		return app.StaleVersion(version.Current)
	case errors.As(err, &field):
		return app.FieldProblem(field.Field, field.Message)
	case errors.As(err, &busy):
		return app.Refusal(409, "tutor-busy", "Tutor sudah punya sesi lain pada "+dayText(busy.On))
	}
	for reason, p := range known {
		if errors.Is(err, reason) {
			copied := *p
			return &copied
		}
	}
	return app.Failure(503, "Data kursus belum bisa diproses", err)
}

// answer wraps a body, or explains why there is none.
func answer[T any](out T, err error) (*app.PrivateBody[T], error) {
	if err != nil {
		return nil, problem(err)
	}
	return app.Private(out), nil
}

func done(err error) (*noContent, error) {
	if err != nil {
		return nil, problem(err)
	}
	return &noContent{}, nil
}

func (h Handler) programmes(ctx context.Context, _ *struct{}) (*app.PrivateBody[CourseProgrammes], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	found, err := h.service.Programmes(ctx)
	out := CourseProgrammes{Items: make([]CourseProgramme, len(found.Programmes))}
	for i, p := range found.Programmes {
		out.Items[i] = programmeBody(p)
	}
	if a := found.Accreditation; a.Version > 0 {
		out.Accreditation = &CourseAccreditation{CourseAccreditationForm: CourseAccreditationForm{Number: a.Number, Until: a.Until}, Version: a.Version}
	}
	return answer(out, err)
}

func (h Handler) createProgramme(ctx context.Context, in *createProgrammeInput) (*app.PrivateBody[CourseProgramme], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	p, err := h.service.SaveProgramme(ctx, in.Body.programme(value.ID{}, 0))
	return answer(programmeBody(p), err)
}

func (h Handler) updateProgramme(ctx context.Context, in *updateProgrammeInput) (*app.PrivateBody[CourseProgramme], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	p, err := h.service.SaveProgramme(ctx, in.Body.programme(in.ID, in.Version()))
	return answer(programmeBody(p), err)
}

func (h Handler) setAccreditation(ctx context.Context, in *accreditationInput) (*noContent, error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	return done(h.service.SetAccreditation(ctx, domain.Accreditation{Number: in.Body.Number, Until: in.Body.Until, Version: in.Version()}))
}

func (h Handler) cohorts(ctx context.Context, _ *struct{}) (*app.PrivateBody[CourseCohorts], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	found, err := h.service.Cohorts(ctx)
	out := CourseCohorts{Items: make([]CourseCohortRow, len(found.Items)), Today: found.Today}
	for i, c := range found.Items {
		out.Items[i] = CourseCohortRow{CourseCohort: cohortBody(c.Cohort), Learners: c.Learners, Next: c.Next}
	}
	return answer(out, err)
}

func (h Handler) createCohort(ctx context.Context, in *createCohortInput) (*app.PrivateBody[CourseCohortRef], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	id, err := h.service.SaveCohort(ctx, domain.Cohort{Programme: in.Body.ProgrammeID, Name: in.Body.Name, Starts: in.Body.Starts, Ends: in.Body.Ends, Places: in.Body.Places})
	return answer(CourseCohortRef{ID: id}, err)
}

func (h Handler) updateCohort(ctx context.Context, in *updateCohortInput) (*noContent, error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	_, err := h.service.SaveCohort(ctx, domain.Cohort{ID: in.ID, Name: in.Body.Name, Starts: in.Body.Starts, Ends: in.Body.Ends, Places: in.Body.Places, Version: in.Version()})
	return done(err)
}

func (h Handler) cohort(ctx context.Context, in *CohortPath) (*app.PrivateBody[CourseCohortPage], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	found, err := h.service.Cohort(ctx, in.ID)
	if err != nil {
		return nil, problem(err)
	}
	return app.Private(pageBody(found)), nil
}

func (h Handler) addLearner(ctx context.Context, in *addLearnerInput) (*app.PrivateBody[CourseLearnerRef], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	id, err := h.service.AddLearner(ctx, in.ID, in.Body.StudentID, in.Body.Joined)
	return answer(CourseLearnerRef{ID: id}, err)
}

func (h Handler) endLearner(ctx context.Context, in *endLearnerInput) (*noContent, error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	return done(h.service.EndLearner(ctx, in.ID, in.Body.Left, in.Body.Reason))
}

func (h Handler) setScores(ctx context.Context, in *scoresInput) (*noContent, error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	scores := make(map[value.ID]*int32, len(in.Body.Items))
	for _, x := range in.Body.Items {
		scores[x.MaterialID] = x.Score
	}
	return done(h.service.SetScores(ctx, in.ID, in.Version(), scores))
}

func (h Handler) planSessions(ctx context.Context, in *planInput) (*noContent, error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	f := in.Body
	return done(h.service.PlanSessions(ctx, in.ID, domain.Session{Day: f.Day, Begins: minutesOf(f.Begins), Minutes: f.Minutes, Mode: f.Mode, Tutor: f.TutorID, Topic: f.Topic, Place: f.Place}, int(f.Weeks)))
}

func (h Handler) cancelSession(ctx context.Context, in *cancelSessionInput) (*noContent, error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	return done(h.service.CancelSession(ctx, in.ID, in.Body.Reason))
}

func (h Handler) agenda(ctx context.Context, _ *struct{}) (*app.PrivateBody[CourseAgenda], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	found, err := h.service.Agenda(ctx)
	out := CourseAgenda{Items: make([]CourseAgendaItem, len(found.Items)), Today: found.Now.Today}
	for i, x := range found.Items {
		out.Items[i] = CourseAgendaItem{CourseSession: sessionBody(x.Session, found.Tutors[x.Tutor], x.Unmarked), CohortID: x.Session.Cohort, CohortName: x.Cohort, ProgrammeName: x.Programme, Learners: x.Learners}
	}
	return answer(out, err)
}

func (h Handler) session(ctx context.Context, in *SessionPath) (*app.PrivateBody[CourseSessionPage], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	found, err := h.service.Lesson(ctx, in.ID)
	if err != nil {
		return nil, problem(err)
	}
	return app.Private(lessonBody(found)), nil
}

func (h Handler) recordAttendance(ctx context.Context, in *attendanceInput) (*noContent, error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	marks := make(map[value.ID]string, len(in.Body.Items))
	for _, x := range in.Body.Items {
		marks[x.LearnerID] = x.Status
	}
	if len(marks) != len(in.Body.Items) {
		return nil, app.FieldProblem("body.items", "Ada peserta yang tertulis dua kali")
	}
	return done(h.service.RecordAttendance(ctx, in.ID, in.Version(), marks))
}

func (h Handler) issueCertificate(ctx context.Context, in *LearnerPath) (*app.PrivateBody[CourseCertificate], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	c, err := h.service.Certify(ctx, in.ID)
	return answer(certificateBody(c), err)
}

func (h Handler) cancelCertificate(ctx context.Context, in *cancelCertificateInput) (*noContent, error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	return done(h.service.CancelCertificate(ctx, in.ID, in.Body.Reason))
}

func (h Handler) childCourses(ctx context.Context, _ *struct{}) (*app.PrivateBody[ChildCourses], error) {
	if h.family == nil {
		return nil, errNoDatabase
	}
	found, err := h.family.Courses(ctx)
	out := ChildCourses{Items: make([]ChildCourse, len(found.Items)), Today: found.Today}
	for i, c := range found.Items {
		out.Items[i] = childBody(c)
	}
	return answer(out, err)
}
