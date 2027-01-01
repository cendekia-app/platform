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
	application.ErrPrincipal:  app.Refusal(403, "syahadah-principal", "Hanya kepala sekolah yang dapat mengelola syahadah"),
	application.ErrSigner:     app.Refusal(409, "syahadah-signer", "Lengkapi nama dan nomor pegawai kepala sekolah di profil sekolah"),
	application.ErrIneligible: app.Refusal(409, "syahadah-ineligible", "Ujian harus lulus dan belum dibatalkan"),
	application.ErrChanged:    app.Refusal(409, "syahadah-changed", "Data syahadah berubah. Periksa hasil sebelum menerbitkan lagi"),
	application.ErrActive:     app.Refusal(409, "syahadah-active", "Batalkan syahadah sebelum membatalkan ujian"),
	application.ErrNumber:     app.Refusal(409, "syahadah-number", "Nomor sudah dipakai. Periksa pengaturan nomor syahadah"),
	domain.ErrOff:             app.Refusal(403, "tahfizh-off", "Layanan tahfizh belum dibuka untuk sekolah ini"),
	domain.ErrNoStaff:         app.Refusal(409, "tahfizh-no-staff-record", "Akun Anda belum terhubung ke data pegawai"),
	domain.ErrNotFound:        app.Refusal(404, "not-found", "Data tidak ditemukan"),
	domain.ErrNoHalaqah:       app.Refusal(409, "tahfizh-no-circle", "Murid ini belum punya halaqah"),
	domain.ErrClosedDay:       app.Refusal(409, "tahfizh-closed-day", "Setoran hanya bisa dicatat sampai 30 hari ke belakang"),
	domain.ErrVoided:          app.Refusal(409, "tahfizh-voided", "Catatan ini sudah dibatalkan"),
	domain.ErrNameTaken:       app.Refusal(409, "halaqah-name-taken", "Nama halaqah ini sudah dipakai"),
	domain.ErrKeyReused:       app.Refusal(422, "idempotency-key-reused", "Permintaan ini sudah dipakai untuk isian lain"),
	domain.ErrUnavailable:     app.Refusal(503, "tahfizh-unavailable", "Data tahfizh belum bisa diperiksa"),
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
	out := Halaqahs{Halaqahs: make([]Halaqah, len(c.Halaqahs)), Classes: named(c.Classes), Books: booksBody(c.Books), Today: c.Today}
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
	out := TahfizhProgress{ID: s.ID, Name: s.Name, Pupils: make([]PupilTahfizh, len(s.Pupils)), Juz: make([]JuzSpan, domain.Juz), Books: booksBody(s.Books), CanWrite: s.Mine, Today: s.Today}
	for i := range out.Juz {
		out.Juz[i] = spanOf(int32(i) + 1) //nolint:gosec // 1 to 30
	}
	for i, p := range s.Pupils {
		out.Pupils[i] = PupilTahfizh{StudentID: p.ID, StudentName: p.Name, Verses: p.Verses, CompleteJuz: p.Complete, HeardOn: p.Visit, Last: textBody(p.Last), LastRead: textBody(p.Read), ReadOn: placeBody(p.ReadOn), Goal: goalBody(p.Learned)}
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

func goalBody(p application.Learned) *Goal {
	g := p.Goal
	if g == nil {
		return nil
	}
	out := Goal{GoalText: GoalText{By: g.By}}
	if g.Learn != nil {
		out.Learn = rangeBody(*g.Learn)
		out.Known, out.Size = p.Known(*g.Learn)
	}
	if g.Read != nil {
		out.Read = &BookPage{BookID: g.Read.Book, Page: g.Read.Page}
	}
	return &out
}

func rangeBody(r domain.Range) *VerseRange {
	return &VerseRange{First: Verse(domain.VerseAt(r.First)), Last: Verse(domain.VerseAt(r.Last))}
}

func passage(v *VerseRange) *domain.Passage {
	if v == nil {
		return nil
	}
	return &domain.Passage{First: domain.Verse(v.First), Last: domain.Verse(v.Last)}
}

func booksBody(books []domain.Book) []ReadingBook {
	out := make([]ReadingBook, len(books))
	for i, b := range books {
		out[i] = ReadingBook(b)
	}
	return out
}

func placeBody(p domain.Place) ReadingPlace {
	out := ReadingPlace{TestDue: p.TestDue}
	if p.Book != nil {
		out.Page = &BookPage{BookID: *p.Book, Page: p.Page}
	}
	if p.Verse != nil {
		out.Verse = new(Verse(*p.Verse))
	}
	return out
}

func (h Handler) setBooks(ctx context.Context, in *booksInput) (*noContent, error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	books := make([]domain.Book, len(in.Body.Books))
	for i, b := range in.Body.Books {
		books[i] = domain.Book{Name: b.Name, Pages: b.Pages}
		if b.ID != nil {
			books[i].ID = *b.ID
		}
	}
	return done(h.service.SetBooks(ctx, books))
}

func (h Handler) student(ctx context.Context, in *StudentPath) (*app.PrivateBody[StudentTahfizh], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	p, err := h.service.Pupil(ctx, in.ID)
	if err != nil {
		return nil, problem(err)
	}
	out := StudentTahfizh{StudentID: p.ID, StudentName: p.Name, CanWrite: p.Mine, Memorisation: memorisation(p.Learned, p.Staff)}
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
	return app.Private(ChildTahfizh{memorisation(p, nil)}), nil
}

func memorisation(p application.Learned, staff map[value.ID]string) Memorisation {
	out := Memorisation{Verses: p.Verses, CompleteJuz: p.Complete, Juz: make([]JuzState, len(p.Juz)), Goal: goalBody(p), Deposits: make([]Deposit, len(p.Deposits)), Exams: make([]TahfizhExam, len(p.Exams)),
		Books: booksBody(p.Books), LastRead: textBody(p.Read), ReadOn: placeBody(p.ReadOn), Today: p.Today}
	for i, j := range p.Juz {
		out.Juz[i] = JuzState{JuzSpan: spanOf(j.Juz), Memorised: j.Memorised, Size: j.Size, RevisedOn: j.Revised}
	}
	for i, d := range p.Deposits {
		out.Deposits[i] = depositBody(d, staff)
	}
	for i, e := range p.Exams {
		out.Exams[i] = examBody(e, staff)
		out.Exams[i].Certified = p.Certified[e.ID]
	}
	return out
}

func depositBody(d domain.Deposit, staff map[value.ID]string) Deposit {
	return Deposit{ID: d.ID, StaffName: nameOf(d.Staff, staff), RecordedAt: d.RecordedAt, VoidReason: reasonOf(d.Voided, d.VoidReason),
		DepositText: depositText(d)}
}

func depositText(d domain.Deposit) DepositText {
	out := DepositText{HeardOn: d.On, Kind: d.Kind, Fluency: d.Fluency, Note: d.Note}
	if d.Pages != nil {
		out.Pages = &BookPages{BookID: d.Pages.Book, First: d.Pages.First, Last: d.Pages.Last}
	} else {
		out.Verses = rangeBody(d.Range)
	}
	return out
}

func textBody(d *domain.Deposit) *DepositText {
	if d == nil {
		return nil
	}
	return new(depositText(*d))
}

func examBody(e domain.Exam, staff map[value.ID]string) TahfizhExam {
	out := TahfizhExam{ID: e.ID, StaffName: nameOf(e.Staff, staff), VoidReason: reasonOf(e.Voided, e.VoidReason),
		TahfizhExamText: TahfizhExamText{HeldOn: e.On, BookID: e.Book, Mark: e.Mark, Passed: e.Passed, Note: e.Note}}
	if e.Book == nil {
		out.Juz = &JuzRange{First: e.FirstJuz, Last: e.LastJuz}
	}
	return out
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

func (h Handler) goals(ctx context.Context, in *goalsInput) (*noContent, error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	var aim *application.Aim
	if g := in.Body.Goal; g != nil {
		aim = &application.Aim{Learn: passage(g.Learn), By: g.By}
		if g.Read != nil {
			aim.Read = &domain.Bookmark{Book: g.Read.BookID, Page: g.Read.Page}
		}
	}
	return done(h.service.SetGoals(ctx, in.Body.StudentIDs, aim))
}

func (h Handler) recordDeposit(ctx context.Context, in *depositInput) (*app.CreatedBody[Deposit], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	b := in.Body
	heard := domain.Deposit{Student: b.StudentID, On: b.HeardOn, Kind: b.Kind, Fluency: b.Fluency, Note: b.Note}
	if p := b.Pages; p != nil {
		heard.Pages = &domain.Pages{Book: p.BookID, First: p.First, Last: p.Last}
	}
	d, replay, err := h.service.Hear(ctx, heard, passage(b.Verses), in.Key)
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

func (h Handler) recordExam(ctx context.Context, in *examInput) (*app.CreatedBody[TahfizhExam], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	b := in.Body
	exam := domain.Exam{Student: b.StudentID, On: b.HeldOn, Book: b.BookID, Mark: b.Mark, Passed: b.Passed, Note: b.Note}
	if b.Juz != nil {
		exam.FirstJuz, exam.LastJuz = b.Juz.First, b.Juz.Last
	}
	e, replay, err := h.service.Examine(ctx, exam, in.Key)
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
