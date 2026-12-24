package http

import (
	"context"
	"errors"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/tahfizh/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/tahfizh/internal/domain"
)

var errNoDatabase = app.Refusal(501, "not-implemented", "Fitur ini belum tersedia")

// known maps what the rules refuse to what a person reads.
var known = map[error]*app.ProblemDetails{
	domain.ErrOff:         app.Refusal(403, "tahfizh-off", "Layanan tahfizh belum dibuka untuk sekolah ini"),
	domain.ErrNoStaff:     app.Refusal(409, "tahfizh-no-staff-record", "Akun Anda belum terhubung ke data pegawai"),
	domain.ErrNotFound:    app.Refusal(404, "not-found", "Data tidak ditemukan"),
	domain.ErrNoHalaqah:   app.Refusal(409, "tahfizh-no-circle", "Murid ini belum punya halaqah"),
	domain.ErrClosedDay:   app.Refusal(409, "tahfizh-closed-day", "Setoran hanya bisa dicatat sampai 30 hari ke belakang"),
	domain.ErrVoided:      app.Refusal(409, "tahfizh-voided", "Catatan ini sudah dibatalkan"),
	domain.ErrNameTaken:   app.Refusal(409, "halaqah-name-taken", "Nama halaqah ini sudah dipakai"),
	domain.ErrKeyReused:   app.Refusal(422, "idempotency-key-reused", "Permintaan ini sudah dipakai untuk isian lain"),
	domain.ErrUnavailable: app.Refusal(503, "tahfizh-unavailable", "Data tahfizh belum bisa diperiksa"),
}

func problem(err error) error {
	var version *domain.VersionError
	var field *domain.FieldError
	switch {
	case err == nil:
		return nil
	case errors.As(err, &version):
		return app.StaleVersion(version.Current)
	case errors.As(err, &field):
		return app.FieldProblem(field.Field, field.Message)
	}
	for reason, p := range known {
		if errors.Is(err, reason) {
			copied := *p
			return &copied
		}
	}
	return app.Failure(503, "Data tahfizh belum bisa diproses", err)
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

func named(rows []application.Named) []TahfizhNamed {
	out := make([]TahfizhNamed, len(rows))
	for i, r := range rows {
		out[i] = TahfizhNamed(r)
	}
	return out
}

func halaqahBody(c application.Circle) Halaqah {
	return Halaqah{ID: c.ID, Name: c.Name, StaffID: c.Staff, StaffName: c.Teacher, Pupils: named(c.Members), Archived: c.Archived, Version: c.Version}
}

func (h Handler) halaqahs(ctx context.Context, _ *struct{}) (*app.PrivateBody[Halaqahs], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	c, err := h.service.Circles(ctx)
	out := Halaqahs{Halaqahs: make([]Halaqah, len(c.Halaqahs)), Classes: named(c.Classes), Today: c.Today}
	for i, x := range c.Halaqahs {
		out.Halaqahs[i] = halaqahBody(x)
	}
	return answer(out, err)
}

func (h Handler) createHalaqah(ctx context.Context, in *createHalaqahInput) (*app.PrivateBody[Halaqah], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	c, err := h.service.SaveCircle(ctx, domain.Halaqah{Name: in.Body.Name, Staff: in.Body.StaffID, Pupils: in.Body.StudentIDs})
	return answer(halaqahBody(c), err)
}

func (h Handler) updateHalaqah(ctx context.Context, in *updateHalaqahInput) (*app.PrivateBody[Halaqah], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	c, err := h.service.SaveCircle(ctx, domain.Halaqah{ID: in.ID, Name: in.Body.Name, Staff: in.Body.StaffID, Pupils: in.Body.StudentIDs, Archived: in.Body.Archived, Version: in.Version()})
	return answer(halaqahBody(c), err)
}

func (h Handler) progress(ctx context.Context, in *progressInput) (*app.PrivateBody[TahfizhProgress], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	open, id := h.service.Class, in.Class
	if in.Halaqah != (value.ID{}) {
		open, id = h.service.Halaqah, in.Halaqah
	}
	s, err := open(ctx, id)
	out := TahfizhProgress{ID: s.ID, Name: s.Name, Pupils: make([]PupilTahfizh, len(s.Pupils)), Juz: make([]JuzSpan, domain.Juz), CanWrite: s.Mine, Today: s.Today}
	for i := range out.Juz {
		out.Juz[i] = spanOf(int32(i) + 1) //nolint:gosec // 1 to 30
	}
	for i, p := range s.Pupils {
		out.Pupils[i] = PupilTahfizh{StudentID: p.ID, StudentName: p.Name, Verses: p.Verses, CompleteJuz: p.Complete, Goal: goalBody(p.Goal)}
		if p.Last != nil {
			out.Pupils[i].Last = new(depositText(*p.Last))
		}
		if p.Next != nil {
			out.Pupils[i].Next = new(Verse(*p.Next))
		}
	}
	return answer(out, err)
}

func spanOf(juz int32) JuzSpan {
	r := domain.JuzRange(juz)
	return JuzSpan{Juz: juz, First: Verse(domain.VerseAt(r.First)), Last: Verse(domain.VerseAt(r.Last))}
}

func goalBody(g *application.Goal) *Goal {
	if g == nil {
		return nil
	}
	return &Goal{Juz: g.Juz, By: g.By}
}

func (h Handler) student(ctx context.Context, in *StudentPath) (*app.PrivateBody[StudentTahfizh], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	p, err := h.service.Pupil(ctx, in.ID)
	if err != nil {
		return nil, problem(err)
	}
	out := StudentTahfizh{StudentID: p.ID, StudentName: p.Name, CanWrite: p.Mine, Memorisation: memorisation(p.Progress, p.Goal, p.Deposits, p.Exams, p.Staff, p.Today)}
	if p.Circle != nil {
		out.Halaqah, out.TeacherName = new(TahfizhNamed(*p.Circle)), nameOf(p.Teacher, p.Staff)
	}
	if p.Next != nil {
		out.Next = new(Verse(*p.Next))
	}
	return app.Private(out), nil
}

func (h Handler) childProgress(ctx context.Context, _ *struct{}) (*app.PrivateBody[ChildTahfizh], error) {
	if h.family == nil {
		return nil, errNoDatabase
	}
	p, err := h.family.Progress(ctx)
	if err != nil {
		return nil, problem(err)
	}
	return app.Private(ChildTahfizh{memorisation(p.Progress, p.Goal, p.Deposits, p.Exams, nil, p.Today)}), nil
}

func memorisation(p domain.Progress, goal *application.Goal, deposits []domain.Deposit, exams []domain.Exam, staff map[value.ID]string, today value.Date) Memorisation {
	out := Memorisation{Verses: p.Verses, CompleteJuz: p.Complete, Juz: make([]JuzState, len(p.Juz)), Goal: goalBody(goal), Deposits: make([]Deposit, len(deposits)), Exams: make([]JuzExam, len(exams)), Today: today}
	for i, j := range p.Juz {
		out.Juz[i] = JuzState{JuzSpan: spanOf(j.Juz), Memorised: j.Memorised, Size: j.Size, RevisedOn: j.Revised}
	}
	for i, d := range deposits {
		out.Deposits[i] = depositBody(d, staff)
	}
	for i, e := range exams {
		out.Exams[i] = examBody(e, staff)
	}
	return out
}

func depositBody(d domain.Deposit, staff map[value.ID]string) Deposit {
	return Deposit{ID: d.ID, StaffName: nameOf(d.Staff, staff), RecordedAt: d.RecordedAt, VoidReason: reasonOf(d.Voided, d.VoidReason),
		DepositText: depositText(d)}
}

func depositText(d domain.Deposit) DepositText {
	return DepositText{HeardOn: d.On, Kind: d.Kind, Fluency: d.Fluency, First: Verse(domain.VerseAt(d.First)), Last: Verse(domain.VerseAt(d.Range.Last)), Note: d.Note}
}

func examBody(e domain.Exam, staff map[value.ID]string) JuzExam {
	return JuzExam{ID: e.ID, StaffName: nameOf(e.Staff, staff), VoidReason: reasonOf(e.Voided, e.VoidReason),
		JuzExamText: JuzExamText{HeldOn: e.On, FirstJuz: e.FirstJuz, LastJuz: e.LastJuz, Mark: e.Mark, Passed: e.Passed, Note: e.Note}}
}

func nameOf(id *value.ID, staff map[value.ID]string) *string {
	if id == nil {
		return nil
	}
	if name, ok := staff[*id]; ok {
		return &name
	}
	return nil
}

func reasonOf(voided bool, reason string) *string {
	if !voided {
		return nil
	}
	return &reason
}

func (h Handler) goal(ctx context.Context, in *goalInput) (*noContent, error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	var goal *application.Goal
	if g := in.Body.Goal; g != nil {
		goal = &application.Goal{Juz: g.Juz, By: g.By}
	}
	return done(h.service.SetGoal(ctx, in.ID, goal))
}

func (h Handler) recordDeposit(ctx context.Context, in *depositInput) (*app.CreatedBody[Deposit], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	b := in.Body
	d, replay, err := h.service.Hear(ctx, domain.Deposit{Student: b.StudentID, On: b.HeardOn, Kind: b.Kind, Fluency: b.Fluency, Note: b.Note}, domain.Verse(b.First), domain.Verse(b.Last), in.Key)
	if err != nil {
		return nil, problem(err)
	}
	return app.Created(depositBody(d, nil), replay), nil
}

func (h Handler) voidDeposit(ctx context.Context, in *voidDepositInput) (*noContent, error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	return done(h.service.VoidDeposit(ctx, in.ID, in.Body.Reason))
}

func (h Handler) recordExam(ctx context.Context, in *examInput) (*app.CreatedBody[JuzExam], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	b := in.Body
	e, replay, err := h.service.Examine(ctx, domain.Exam{Student: b.StudentID, On: b.HeldOn, FirstJuz: b.FirstJuz, LastJuz: b.LastJuz, Mark: b.Mark, Passed: b.Passed, Note: b.Note}, in.Key)
	if err != nil {
		return nil, problem(err)
	}
	return app.Created(examBody(e, nil), replay), nil
}

func (h Handler) voidExam(ctx context.Context, in *voidExamInput) (*noContent, error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	return done(h.service.VoidExam(ctx, in.ID, in.Body.Reason))
}
