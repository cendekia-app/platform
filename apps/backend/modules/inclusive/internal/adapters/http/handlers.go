package http

import (
	"context"
	"errors"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/inclusive/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/inclusive/internal/domain"
)

var errNoDatabase = app.Refusal(501, "not-implemented", "Fitur ini belum tersedia")

// known maps what the rules refuse to what a person reads.
var known = map[error]*app.ProblemDetails{
	domain.ErrOff:          app.Refusal(403, "inclusive-off", "Layanan inklusif belum dibuka untuk sekolah ini"),
	domain.ErrNoStaff:      app.Refusal(409, "inclusive-no-staff-record", "Akun Anda belum terhubung ke data pegawai"),
	domain.ErrNotFound:     app.Refusal(404, "not-found", "Data tidak ditemukan"),
	domain.ErrTeachersOnly: app.Refusal(403, "support-teachers-only", "Hanya guru pembimbing khusus yang bisa membuka data ini"),
	domain.ErrIncomplete:   app.Refusal(409, "plan-incomplete", "Lengkapi dulu kemampuan, kebutuhan, tujuan, dan cara membantunya"),
	domain.ErrMovedOn:      app.Refusal(409, "plan-moved-on", "Rencana sudah berubah. Buka lagi dan baca versi terbaru."),
	domain.ErrUnverified:   app.Refusal(409, "guardian-not-verified", "Wali ini belum diverifikasi sekolah"),
	domain.ErrVoided:       app.Refusal(409, "progress-voided", "Catatan ini sudah dibatalkan"),
	domain.ErrKeyReused:    app.Refusal(422, "idempotency-key-reused", "Permintaan ini sudah dipakai untuk isian lain"),
	domain.ErrUnavailable:  app.Refusal(503, "inclusive-unavailable", "Data inklusif belum bisa diperiksa"),
}

func problem(err error) error {
	var version *domain.VersionError
	var field *domain.FieldError
	switch {
	case err == nil:
		return nil
	case errors.As(err, &version):
		stale := app.StaleVersion(version.Current)
		stale.Title = "Rencana sudah berubah. Buka lagi dan baca versi terbaru."
		return stale
	case errors.As(err, &field):
		return app.FieldProblem(field.Field, field.Message)
	}
	for reason, p := range known {
		if errors.Is(err, reason) {
			copied := *p
			return &copied
		}
	}
	return app.Failure(503, "Data inklusif belum bisa diproses", err)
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

func (h Handler) teachers(ctx context.Context, _ *struct{}) (*app.PrivateBody[SupportTeachers], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	rows, err := h.service.Teachers(ctx)
	out := SupportTeachers{Items: make([]PlanNamed, len(rows))}
	for i, r := range rows {
		out.Items[i] = PlanNamed{ID: r.ID, Name: r.Name}
	}
	return answer(out, err)
}

func (h Handler) setTeachers(ctx context.Context, in *teachersInput) (*noContent, error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	return done(h.service.SetTeachers(ctx, in.Body.StaffIDs))
}

func (h Handler) accommodations(ctx context.Context, _ *struct{}) (*app.PrivateBody[AccommodationList], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	found, err := h.service.Accommodations(ctx)
	out := AccommodationList{Items: make([]PupilAccommodations, len(found.Items)), Today: found.Today}
	for i, x := range found.Items {
		out.Items[i] = PupilAccommodations{StudentID: x.ID, StudentName: x.Name, ClassName: x.Class, Accommodations: helpsBody(x.Items), Review: x.Review}
	}
	return answer(out, err)
}

func helpsBody(items []domain.Accommodation) []PlanAccommodation {
	out := make([]PlanAccommodation, len(items))
	for i, a := range items {
		out[i] = PlanAccommodation(a)
	}
	return out
}

func (h Handler) pupils(ctx context.Context, _ *struct{}) (*app.PrivateBody[PlanPupils], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	found, err := h.service.Pupils(ctx)
	out := PlanPupils{Items: make([]PlanPupil, len(found.Items)), Today: found.Today}
	for i, x := range found.Items {
		out.Items[i] = PlanPupil{StudentID: x.ID, StudentName: x.Name, ClassName: x.Class, Making: making(x.Making)}
		if x.Used != nil {
			out.Items[i].Review, out.Items[i].ReviewDue = &x.Used.Review, x.Used.Due(found.Today)
		}
	}
	return answer(out, err)
}

func making(p *domain.Plan) *string {
	switch {
	case p == nil:
		return nil
	case p.State == domain.Draft && p.Note != "":
		return new("returned")
	}
	return &p.State
}

func (h Handler) plans(ctx context.Context, in *StudentPath) (*app.PrivateBody[StudentPlans], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	found, err := h.service.Plans(ctx, in.ID)
	out := StudentPlans{StudentID: found.Student.ID, StudentName: found.Student.Name, Plans: make([]StudentPlan, len(found.Plans)), Guardians: make([]PlanGuardian, len(found.Guardians)), Today: found.Today}
	for i, p := range found.Plans {
		out.Plans[i] = StudentPlan{PlanRecord: planBody(p, found.Today), State: p.State, AnswerNote: p.Note, GuardianID: p.Guardian, Progress: []KeptProgress{}}
		if p.Via != "" {
			out.Plans[i].Via = &p.Via
		}
		for _, g := range found.Progress {
			if g.Plan == p.ID {
				out.Plans[i].Progress = append(out.Plans[i].Progress, keptBody(g, found))
			}
		}
	}
	for i, g := range found.Guardians {
		out.Guardians[i] = PlanGuardian{PlanNamed: PlanNamed{ID: g.ID, Name: g.Name}, Verified: g.Verified}
	}
	return answer(out, err)
}

func planBody(p domain.Plan, today value.Date) PlanRecord {
	out := PlanRecord{ID: p.ID, Version: p.Version, PlanText: PlanText{AssessedOn: p.AssessedOn, Strengths: p.Strengths, Barriers: p.Barriers, Needs: p.Needs, Begins: p.Begins, Review: p.Review, Accommodations: helpsBody(p.Accommodations)},
		Goals: make([]PlanGoal, len(p.Goals)), SharedAt: p.SharedAt, AgreedAt: p.AgreedAt, EndedAt: p.EndedAt, EndReason: p.EndReason, ReviewDue: p.Due(today)}
	for i, g := range p.Goals {
		out.Goals[i] = PlanGoal{ID: g.ID, PlanGoalText: PlanGoalText{Aim: g.Aim, Steps: g.Steps, Measure: g.Measure}}
	}
	return out
}

func progressBody(p domain.Progress) GoalProgress {
	return GoalProgress{ID: p.ID, GoalID: p.Goal, Level: p.Level, Note: p.Note, RecordedAt: p.At}
}

func keptBody(p domain.Progress, found application.StudentPlans) KeptProgress {
	out := KeptProgress{GoalProgress: progressBody(p)}
	if p.Staff != nil {
		out.StaffName, out.Mine = found.Staff[*p.Staff], *p.Staff == found.Me
	}
	if p.Voided {
		out.VoidReason = &p.VoidReason
	}
	return out
}

func (f PlanDraftForm) content() domain.Content {
	out := domain.Content{AssessedOn: f.AssessedOn, Strengths: f.Strengths, Barriers: f.Barriers, Needs: f.Needs, Begins: f.Begins, Review: f.Review,
		Goals: make([]domain.Goal, len(f.Goals)), Accommodations: make([]domain.Accommodation, len(f.Accommodations))}
	for i, g := range f.Goals {
		out.Goals[i] = domain.Goal{Aim: g.Aim, Steps: g.Steps, Measure: g.Measure}
	}
	for i, a := range f.Accommodations {
		out.Accommodations[i] = domain.Accommodation(a)
	}
	return out
}

func (h Handler) saveDraft(ctx context.Context, in *draftInput) (*noContent, error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	return done(h.service.SaveDraft(ctx, in.ID, in.Body.PlanID, in.Version(), in.Body.content()))
}

func (h Handler) share(ctx context.Context, in *shareInput) (*noContent, error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	return done(h.service.Share(ctx, in.ID, in.Version()))
}

func (h Handler) answerPlan(ctx context.Context, in *answerInput) (*noContent, error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	return done(h.service.RecordAnswer(ctx, in.ID, application.Answer{Version: in.Body.Version, Guardian: in.Body.GuardianID, Agreed: in.Body.Agreed, Via: in.Body.Via, Note: in.Body.Note}))
}

func (h Handler) end(ctx context.Context, in *endInput) (*noContent, error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	return done(h.service.End(ctx, in.ID, in.Body.Reason))
}

func (h Handler) recordProgress(ctx context.Context, in *progressInput) (*app.CreatedBody[GoalProgress], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	p, replay, err := h.service.RecordProgress(ctx, domain.Progress{Plan: in.ID, Goal: in.Body.GoalID, Level: in.Body.Level, Note: in.Body.Note}, in.Key)
	if err != nil {
		return nil, problem(err)
	}
	return app.Created(progressBody(p), replay), nil
}

func (h Handler) voidProgress(ctx context.Context, in *voidInput) (*noContent, error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	return done(h.service.VoidProgress(ctx, in.ID, in.Body.Reason))
}

func (h Handler) childPlans(ctx context.Context, _ *struct{}) (*app.PrivateBody[ChildPlans], error) {
	if h.family == nil {
		return nil, errNoDatabase
	}
	found, err := h.family.Plans(ctx)
	out := ChildPlans{Items: make([]ChildPlan, len(found.Plans)), Today: found.Today}
	for i, p := range found.Plans {
		out.Items[i] = ChildPlan{PlanRecord: planBody(p, found.Today), State: p.State, Progress: []GoalProgress{}}
		for _, g := range found.Progress {
			if g.Plan == p.ID {
				out.Items[i].Progress = append(out.Items[i].Progress, progressBody(g))
			}
		}
	}
	return answer(out, err)
}

func (h Handler) answerChildPlan(ctx context.Context, in *childAnswerInput) (*noContent, error) {
	if h.family == nil {
		return nil, errNoDatabase
	}
	return done(h.family.Answer(ctx, in.ID, in.Body.Version, in.Body.Agreed, in.Body.Note))
}
