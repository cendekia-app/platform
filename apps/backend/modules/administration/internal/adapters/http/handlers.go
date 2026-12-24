package http

import (
	"context"
	"errors"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/administration/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/administration/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

var errNoDatabase = app.Refusal(501, "not-implemented", "Fitur ini belum tersedia")

// known maps what the rules refuse to what a person reads.
var known = map[error]*app.ProblemDetails{
	roster.ErrOff:         app.Refusal(403, "administration-off", "Persuratan dan kelulusan belum dibuka untuk sekolah ini"),
	domain.ErrNotFound:    app.Refusal(404, "not-found", "Data tidak ditemukan"),
	domain.ErrState:       app.Refusal(409, "administration-state", "Status dokumen ini sudah berubah. Muat ulang halaman"),
	domain.ErrIncomplete:  app.Refusal(409, "administration-incomplete", "Data kelulusan belum lengkap"),
	domain.ErrYearTaken:   app.Refusal(409, "administration-year-taken", "Kelulusan tahun ajaran ini sudah ada"),
	domain.ErrNoPrincipal: app.Refusal(409, "administration-no-principal", "Kepala sekolah belum tercatat di profil sekolah"),
	domain.ErrKeyReused:   app.Refusal(422, "idempotency-key-reused", "Permintaan ini sudah dipakai untuk isian lain"),
	domain.ErrUnavailable: app.Refusal(503, "administration-unavailable", "Data tata usaha belum bisa diperiksa"),
	roster.ErrUnavailable: app.Refusal(503, "administration-unavailable", "Data tata usaha belum bisa diperiksa"),
}

func problem(err error) error {
	var version *domain.VersionError
	var field *domain.FieldError
	switch {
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
	return app.Failure(503, "Data tata usaha belum bisa diproses", err)
}

func private[D, T any](h Handler, run func() (D, error), show func(D) T) (*app.PrivateBody[T], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	out, err := run()
	if err != nil {
		return nil, problem(err)
	}
	return app.Private(show(out)), nil
}

func created[D, T any](h Handler, run func() (D, bool, error), show func(D) T) (*app.CreatedBody[T], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	out, replay, err := run()
	if err != nil {
		return nil, problem(err)
	}
	return app.Created(show(out), replay), nil
}

func (h Handler) listLetters(ctx context.Context, in *listLettersInput) (*app.PrivateBody[LetterList], error) {
	return private(h, func() (application.LetterPage, error) {
		return h.service.Letters(ctx, application.LetterFilter{State: in.State, Search: in.Search, Page: in.at()})
	}, letterList)
}

func (h Handler) addLetter(ctx context.Context, in *addLetterInput) (*app.CreatedBody[Letter], error) {
	return created(h, func() (domain.Letter, bool, error) { return h.service.AddLetter(ctx, in.Key, letterText(in.Body)) }, letterBody)
}

func (h Handler) getLetter(ctx context.Context, in *LetterPath) (*app.PrivateBody[Letter], error) {
	return private(h, func() (domain.Letter, error) { return h.service.Letter(ctx, in.ID) }, letterBody)
}

func (h Handler) saveLetter(ctx context.Context, in *saveLetterInput) (*app.PrivateBody[Letter], error) {
	return private(h, func() (domain.Letter, error) {
		return h.service.SaveLetter(ctx, in.ID, in.Version(), letterText(in.Body))
	}, letterBody)
}

func (h Handler) submitLetter(ctx context.Context, in *moveLetterInput) (*app.PrivateBody[Letter], error) {
	return private(h, func() (domain.Letter, error) { return h.service.SubmitLetter(ctx, in.ID, in.Version()) }, letterBody)
}

func (h Handler) returnLetter(ctx context.Context, in *explainLetterInput) (*app.PrivateBody[Letter], error) {
	return private(h, func() (domain.Letter, error) {
		return h.service.ReturnLetter(ctx, in.ID, in.Version(), in.Body.Reason)
	}, letterBody)
}

func (h Handler) issueLetter(ctx context.Context, in *moveLetterInput) (*app.PrivateBody[Letter], error) {
	return private(h, func() (domain.Letter, error) { return h.service.IssueLetter(ctx, in.ID, in.Version()) }, letterBody)
}

func (h Handler) voidLetter(ctx context.Context, in *explainLetterInput) (*app.PrivateBody[Letter], error) {
	return private(h, func() (domain.Letter, error) {
		return h.service.VoidLetter(ctx, in.ID, in.Version(), in.Body.Reason)
	}, letterBody)
}

func (h Handler) discardLetter(ctx context.Context, in *moveLetterInput) (*noContent, error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	if err := h.service.DiscardLetter(ctx, in.ID, in.Version()); err != nil {
		return nil, problem(err)
	}
	return &noContent{}, nil
}

func (h Handler) listIncoming(ctx context.Context, in *listIncomingInput) (*app.PrivateBody[IncomingLetterList], error) {
	return private(h, func() (application.IncomingPage, error) { return h.service.Incoming(ctx, in.Search, in.at()) }, incomingList)
}

func (h Handler) addIncoming(ctx context.Context, in *addIncomingInput) (*app.CreatedBody[IncomingLetter], error) {
	return created(h, func() (domain.Incoming, bool, error) { return h.service.AddIncoming(ctx, in.Key, incoming(in.Body)) }, incomingBody)
}

func (h Handler) saveIncoming(ctx context.Context, in *saveIncomingInput) (*app.PrivateBody[IncomingLetter], error) {
	next := incoming(in.Body)
	next.ID = in.ID
	return private(h, func() (domain.Incoming, error) { return h.service.SaveIncoming(ctx, in.Version(), next) }, incomingBody)
}

func (h Handler) listGraduations(ctx context.Context, _ *struct{}) (*app.PrivateBody[GraduationList], error) {
	return private(h, func() ([]application.GraduationLine, error) { return h.service.Graduations(ctx) }, graduationList)
}

func (h Handler) addGraduation(ctx context.Context, in *addGraduationInput) (*app.CreatedBody[Graduation], error) {
	return created(h, func() (domain.Graduation, bool, error) {
		return h.service.AddGraduation(ctx, in.Key, graduationForm(in.Body))
	}, graduationBody)
}

func (h Handler) getGraduation(ctx context.Context, in *GraduationPath) (*app.PrivateBody[Graduation], error) {
	return private(h, func() (domain.Graduation, error) { return h.service.Graduation(ctx, in.ID) }, graduationBody)
}

func (h Handler) pupilGraduation(ctx context.Context, in *PupilPath) (*app.PrivateBody[PupilGraduation], error) {
	return private(h, func() (domain.Graduation, error) { return h.service.GraduationOf(ctx, in.ID) }, pupilGraduation)
}

func (h Handler) saveGraduation(ctx context.Context, in *saveGraduationInput) (*app.PrivateBody[Graduation], error) {
	return private(h, func() (domain.Graduation, error) {
		return h.service.SaveGraduation(ctx, in.ID, in.Version(), graduationForm(in.Body))
	}, graduationBody)
}

func (h Handler) averages(ctx context.Context, in *GraduationPath) (*app.PrivateBody[ReportAverages], error) {
	return private(h, func() (application.Averages, error) { return h.service.AverageCards(ctx, in.ID) }, averagesBody)
}

func (h Handler) submitGraduation(ctx context.Context, in *moveGraduationInput) (*app.PrivateBody[Graduation], error) {
	return private(h, func() (domain.Graduation, error) { return h.service.SubmitGraduation(ctx, in.ID, in.Version()) }, graduationBody)
}

func (h Handler) returnGraduation(ctx context.Context, in *explainGraduationInput) (*app.PrivateBody[Graduation], error) {
	return private(h, func() (domain.Graduation, error) {
		return h.service.ReturnGraduation(ctx, in.ID, in.Version(), in.Body.Reason)
	}, graduationBody)
}

func (h Handler) issueGraduation(ctx context.Context, in *moveGraduationInput) (*app.PrivateBody[Graduation], error) {
	return private(h, func() (domain.Graduation, error) { return h.service.IssueGraduation(ctx, in.ID, in.Version()) }, graduationBody)
}

func (h Handler) saveDiplomas(ctx context.Context, in *saveDiplomasInput) (*app.PrivateBody[Graduation], error) {
	numbers := make(map[value.ID]string, len(in.Body.Numbers))
	for _, n := range in.Body.Numbers {
		numbers[n.StudentID] = n.Number
	}
	return private(h, func() (domain.Graduation, error) { return h.service.SaveDiplomas(ctx, in.ID, in.Version(), numbers) }, graduationBody)
}
