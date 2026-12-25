package http

import (
	"context"
	"errors"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/vocational/internal/domain"
)

var errNoDatabase = app.Refusal(501, "not-implemented", "Fitur ini belum tersedia")

// known maps what the rules refuse to what a person reads.
var known = map[error]*app.ProblemDetails{
	domain.ErrOff:             app.Refusal(403, "vocational-off", "Layanan kejuruan belum dibuka untuk sekolah ini"),
	domain.ErrNoStaff:         app.Refusal(409, "vocational-no-staff-record", "Akun Anda belum terhubung ke data pegawai"),
	domain.ErrNotFound:        app.Refusal(404, "not-found", "Data tidak ditemukan"),
	domain.ErrNameTaken:       app.Refusal(409, "vocational-name-taken", "Nama ini sudah dipakai"),
	domain.ErrNoAgreement:     app.Refusal(409, "agreement-missing", "Kerja sama dengan mitra tidak berlaku pada hari itu"),
	domain.ErrPlacementClosed: app.Refusal(409, "placement-closed", "PKL ini sudah dibatalkan atau dinilai"),
	domain.ErrRunning:         app.Refusal(409, "placement-running", "PKL ini belum selesai"),
	domain.ErrJournalClosed:   app.Refusal(409, "journal-closed", "Jurnal hari itu tidak bisa diisi lagi"),
	domain.ErrJournalChanged:  app.Refusal(409, "journal-changed", "Jurnal baru saja diubah murid. Muat ulang"),
	domain.ErrTestExists:      app.Refusal(409, "test-exists", "Uji dengan skema, hari, dan penguji ini sudah ada"),
	domain.ErrTestNotBegun:    app.Refusal(409, "test-not-begun", "Uji kompetensi ini belum berlangsung"),
	domain.ErrTestClosed:      app.Refusal(409, "test-closed", "Uji kompetensi ini sudah dibatalkan atau punya hasil"),
	domain.ErrUnavailable:     app.Refusal(503, "vocational-unavailable", "Data kejuruan belum bisa diperiksa"),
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
	return app.Failure(503, "Data kejuruan belum bisa diproses", err)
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

func (h Handler) partners(ctx context.Context, _ *struct{}) (*app.PrivateBody[VocationalPartners], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	found, err := h.service.Partners(ctx)
	return answer(VocationalPartners{Items: each(found.Partners, partnerBody), Vacancies: each(found.Vacancies, vacancyBody), Today: found.Today}, err)
}

func (h Handler) createPartner(ctx context.Context, in *createPartnerInput) (*app.PrivateBody[VocationalPartner], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	p, err := h.service.SavePartner(ctx, in.Body.partner(value.ID{}, 0))
	return answer(partnerBody(p), err)
}

func (h Handler) updatePartner(ctx context.Context, in *updatePartnerInput) (*app.PrivateBody[VocationalPartner], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	p, err := h.service.SavePartner(ctx, in.Body.partner(in.ID, in.Version()))
	return answer(partnerBody(p), err)
}

func (h Handler) createVacancy(ctx context.Context, in *createVacancyInput) (*app.PrivateBody[VocationalVacancy], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	v := in.Body.vacancy()
	v.Partner = in.Body.PartnerID
	v, err := h.service.SaveVacancy(ctx, v)
	return answer(vacancyBody(v), err)
}

func (h Handler) updateVacancy(ctx context.Context, in *updateVacancyInput) (*app.PrivateBody[VocationalVacancy], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	v := in.Body.vacancy()
	v.ID, v.Version, v.Closed = in.ID, in.Version(), in.Body.Closed
	v, err := h.service.SaveVacancy(ctx, v)
	return answer(vacancyBody(v), err)
}

func (h Handler) placements(ctx context.Context, _ *struct{}) (*app.PrivateBody[VocationalPlacements], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	found, err := h.service.Placements(ctx)
	return answer(VocationalPlacements{Items: each(found.Items, placementBody), Today: found.Today}, err)
}

func (h Handler) place(ctx context.Context, in *createPlacementsInput) (*noContent, error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	p := in.Body.placement()
	p.Partner, p.Starts = in.Body.PartnerID, in.Body.Starts
	return done(h.service.Place(ctx, p, in.Body.StudentIDs))
}

func (h Handler) placement(ctx context.Context, in *PlacementPath) (*app.PrivateBody[VocationalPlacementPage], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	p, err := h.service.Placement(ctx, in.ID)
	return answer(placementPageBody(p), err)
}

func (h Handler) changePlacement(ctx context.Context, in *updatePlacementInput) (*noContent, error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	p := in.Body.placement()
	p.ID, p.Version = in.ID, in.Version()
	return done(h.service.ChangePlacement(ctx, p))
}

func (h Handler) cancelPlacement(ctx context.Context, in *cancelPlacementInput) (*noContent, error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	return done(h.service.CancelPlacement(ctx, in.ID, in.Body.Reason))
}

func (h Handler) readEntries(ctx context.Context, in *readEntriesInput) (*noContent, error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	return done(h.service.ReadEntries(ctx, in.ID, each(in.Body.Items, func(m InternshipEntryMark) domain.Entry { return domain.Entry{Day: m.Day, Version: m.Version} })))
}

func (h Handler) recordVisit(ctx context.Context, in *visitInput) (*noContent, error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	return done(h.service.SaveVisit(ctx, in.ID, domain.Visit{Day: in.Day, Way: in.Body.Way, Note: in.Body.Note}))
}

func (h Handler) setAssessment(ctx context.Context, in *assessmentInput) (*noContent, error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	b := in.Body
	return done(h.service.SetAssessment(ctx, in.ID, domain.Assessment{Goals: each(b.Goals, func(g InternshipGoal) domain.Goal { return domain.Goal(g) }), Absent: b.Absent, Mentor: b.Mentor, On: b.On, Note: b.Note, Certificate: b.Certificate, Version: in.Version()}))
}

func (h Handler) tests(ctx context.Context, _ *struct{}) (*app.PrivateBody[CompetencyTests], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	found, err := h.service.Tests(ctx)
	return answer(CompetencyTests{Items: each(found.Items, testBody), Today: found.Today}, err)
}

func (h Handler) createTest(ctx context.Context, in *createTestInput) (*app.PrivateBody[CompetencyTestRef], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	id, err := h.service.SaveTest(ctx, in.Body.test(value.ID{}, 0), in.Body.StudentIDs)
	return answer(CompetencyTestRef{ID: id}, err)
}

func (h Handler) test(ctx context.Context, in *TestPath) (*app.PrivateBody[CompetencyTestPage], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	p, err := h.service.Test(ctx, in.ID)
	return answer(testPageBody(p), err)
}

func (h Handler) changeTest(ctx context.Context, in *updateTestInput) (*noContent, error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	_, err := h.service.SaveTest(ctx, in.Body.test(in.ID, in.Version()), in.Body.StudentIDs)
	return done(err)
}

func (h Handler) cancelTest(ctx context.Context, in *cancelTestInput) (*noContent, error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	return done(h.service.CancelTest(ctx, in.ID, in.Body.Reason))
}

func (h Handler) setResults(ctx context.Context, in *resultsInput) (*noContent, error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	return done(h.service.SetResults(ctx, in.ID, in.Version(), each(in.Body.Items, CompetencyResultForm.result)))
}

func (h Handler) overview(ctx context.Context, _ *struct{}) (*app.PrivateBody[ChildVocational], error) {
	if h.family == nil {
		return nil, errNoDatabase
	}
	found, err := h.family.Overview(ctx)
	return answer(overviewBody(found), err)
}

func (h Handler) writeEntry(ctx context.Context, in *journalInput) (*noContent, error) {
	if h.family == nil {
		return nil, errNoDatabase
	}
	return done(h.family.WriteEntry(ctx, domain.Entry{Day: in.Day, Status: in.Body.Status, Text: in.Body.Text, Version: in.Version()}))
}
