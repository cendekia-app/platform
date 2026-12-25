package http

import (
	"context"
	"errors"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/modules/quality/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/quality/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

var errNoDatabase = app.Refusal(501, "not-implemented", "Fitur ini belum tersedia")

// known maps what the rules refuse to what a person reads.
var known = map[error]*app.ProblemDetails{
	roster.ErrOff:         app.Refusal(403, "quality-off", "Mutu dan BOS belum dibuka untuk sekolah ini"),
	domain.ErrNotFound:    app.Refusal(404, "not-found", "Data tidak ditemukan"),
	domain.ErrFinished:    app.Refusal(409, "evaluation-finished", "Evaluasi tahun ini sudah selesai"),
	domain.ErrOpen:        app.Refusal(409, "evaluation-open", "Evaluasi tahun ini belum selesai"),
	domain.ErrIncomplete:  app.Refusal(409, "evaluation-incomplete", "Pilih capaian untuk semua butir dulu"),
	domain.ErrGrantExists: app.Refusal(409, "grant-exists", "Bantuan ini sudah ada untuk tahun yang sama"),
	domain.ErrApproved:    app.Refusal(409, "grant-approved", "Rencana sudah disetujui. Kepala sekolah bisa membukanya lagi"),
	domain.ErrDraft:       app.Refusal(409, "grant-draft", "Rencana belum disetujui"),
	domain.ErrOverMoney:   app.Refusal(409, "grant-over-money", "Rencana lebih besar dari dana yang ada"),
	domain.ErrBreaksLimit: app.Refusal(409, "grant-breaks-limit", "Rencana melewati batas aturan. Tulis alasannya"),
	domain.ErrShort:       app.Refusal(409, "grant-short", "Dana yang sudah diterima tidak cukup"),
	domain.ErrOverPlan:    app.Refusal(409, "item-over-plan", "Belanja lebih besar dari sisa rencananya"),
	domain.ErrItemSpent:   app.Refusal(409, "item-spent", "Kebutuhan yang sudah dibelanjakan tidak bisa dihapus atau dikurangi di bawah belanjanya"),
	domain.ErrReversed:    app.Refusal(409, "record-reversed", "Catatan ini sudah dibatalkan"),
	domain.ErrKeyReused:   app.Refusal(422, "idempotency-key-reused", "Permintaan ini sudah dipakai untuk data lain"),
	domain.ErrUnavailable: app.Refusal(503, "quality-unavailable", "Data mutu belum bisa dibuka"),
	roster.ErrUnavailable: app.Refusal(503, "quality-unavailable", "Data mutu belum bisa dibuka"),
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
	return app.Failure(503, "Data mutu belum bisa diproses", err)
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

func (h Handler) evaluations(ctx context.Context, _ *struct{}) (*app.PrivateBody[EvaluationYearList], error) {
	return private(h, func() (application.EvaluationYears, error) { return h.service.Evaluations(ctx) }, yearList)
}

func (h Handler) evaluation(ctx context.Context, in *YearPath) (*app.PrivateBody[Evaluation], error) {
	return private(h, func() (application.EvaluationView, error) { return h.service.Evaluation(ctx, in.Year) }, evaluationBody)
}

func (h Handler) judge(ctx context.Context, in *saveItemInput) (*app.PrivateBody[EvaluationItem], error) {
	return private(h, func() (domain.Judgement, error) {
		return h.service.Judge(ctx, in.Year, domain.Judgement{Number: in.Number, Level: in.Body.Level, Evidence: in.Body.Evidence, Version: in.Version()})
	}, judgementBody)
}

func (h Handler) addImprovement(ctx context.Context, in *addImprovementInput) (*app.CreatedBody[Improvement], error) {
	return created(h, func() (domain.Improvement, bool, error) {
		return h.service.AddImprovement(ctx, in.Key, in.Year, domain.ImprovementText(in.Body))
	}, improvementBody)
}

func (h Handler) saveImprovement(ctx context.Context, in *saveImprovementInput) (*app.PrivateBody[Improvement], error) {
	return private(h, func() (domain.Improvement, error) {
		return h.service.SaveImprovement(ctx, in.ID, in.Version(), domain.ImprovementText(in.Body))
	}, improvementBody)
}

func (h Handler) finish(ctx context.Context, in *moveEvaluationInput) (*app.PrivateBody[Evaluation], error) {
	return private(h, func() (application.EvaluationView, error) { return h.service.Finish(ctx, in.Year, in.Version()) }, evaluationBody)
}

func (h Handler) reopen(ctx context.Context, in *moveEvaluationInput) (*app.PrivateBody[Evaluation], error) {
	return private(h, func() (application.EvaluationView, error) { return h.service.Reopen(ctx, in.Year, in.Version()) }, evaluationBody)
}

func (h Handler) grants(ctx context.Context, _ *struct{}) (*app.PrivateBody[GrantList], error) {
	return private(h, func() (application.GrantList, error) { return h.service.Grants(ctx) }, grantList)
}

func (h Handler) grant(ctx context.Context, in *GrantPath) (*app.PrivateBody[Grant], error) {
	return private(h, func() (application.GrantView, error) { return h.service.Grant(ctx, in.ID) }, grantBody)
}

func (h Handler) addGrant(ctx context.Context, in *addGrantInput) (*app.CreatedBody[Grant], error) {
	return created(h, func() (application.GrantView, bool, error) {
		return h.service.AddGrant(ctx, in.Key, grantText(in.Body))
	}, grantBody)
}

func (h Handler) saveGrant(ctx context.Context, in *saveGrantInput) (*app.PrivateBody[Grant], error) {
	return private(h, func() (application.GrantView, error) {
		return h.service.SaveGrant(ctx, in.ID, in.Version(), grantText(GrantForm{GrantAmounts: in.Body}))
	}, grantBody)
}

func (h Handler) planGrant(ctx context.Context, in *planGrantInput) (*app.PrivateBody[Grant], error) {
	return private(h, func() (application.GrantView, error) {
		return h.service.PlanGrant(ctx, in.ID, in.Version(), grantItems(in.Body))
	}, grantBody)
}

func (h Handler) approveGrant(ctx context.Context, in *approveGrantInput) (*app.PrivateBody[Grant], error) {
	return private(h, func() (application.GrantView, error) {
		return h.service.ApproveGrant(ctx, in.ID, in.Version(), in.Body.MetOn, in.Body.Reason)
	}, grantBody)
}

func (h Handler) reopenGrant(ctx context.Context, in *reopenGrantInput) (*app.PrivateBody[Grant], error) {
	return private(h, func() (application.GrantView, error) { return h.service.ReopenGrant(ctx, in.ID, in.Version()) }, grantBody)
}

func (h Handler) reportSent(ctx context.Context, in *reportGrantInput) (*app.PrivateBody[Grant], error) {
	return private(h, func() (application.GrantView, error) {
		return h.service.ReportSent(ctx, in.ID, in.Version(), domain.Stage(in.Body.Stage), in.Body.SentOn)
	}, grantBody)
}

func (h Handler) addRecord(ctx context.Context, in *addRecordInput) (*app.CreatedBody[Grant], error) {
	return created(h, func() (application.GrantView, bool, error) {
		return h.service.AddRecord(ctx, in.ID, in.Key, recordText(in.Body))
	}, grantBody)
}

func (h Handler) reverseRecord(ctx context.Context, in *reverseRecordInput) (*app.CreatedBody[Grant], error) {
	return created(h, func() (application.GrantView, bool, error) {
		return h.service.ReverseRecord(ctx, in.ID, in.Record, in.Key, in.Body.Reason)
	}, grantBody)
}
