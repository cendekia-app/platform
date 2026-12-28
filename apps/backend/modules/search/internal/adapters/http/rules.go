package http

import (
	"context"
	"errors"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
	a "github.com/cendekia-app/platform/apps/backend/modules/search/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/search/internal/domain"
)

var noDatabase = app.Problem(501, "Fitur ini belum tersedia", nil)

func problem(err error) error {
	for _, p := range []struct {
		cause       error
		status      int
		kind, title string
	}{
		{d.ErrDenied, 403, "history-denied", "Anda tidak dapat membuka catatan ini"},
		{roster.ErrOff, 403, "history-denied", "Anda tidak dapat membuka catatan ini"},
		{entitlement.ErrModuleNotActive, 403, "history-denied", "Anda tidak dapat membuka catatan ini"},
		{entitlement.ErrModuleReadOnly, 403, "history-denied", "Anda tidak dapat membuka catatan ini"},
		{a.ErrStaff, 409, "history-staff", "Akun Anda belum terhubung ke data guru"},
		{d.ErrMissing, 404, "history-missing", "Catatan tidak ditemukan"},
		{d.ErrChanged, 409, "rule-changed", "Aturan sudah berubah"},
		{d.ErrInvalid, 422, "rule-invalid", "Periksa jumlah hari"},
	} {
		if errors.Is(err, p.cause) {
			return &app.ProblemDetails{Type: "https://cendekia.app/problems/" + p.kind, Status: p.status, Title: p.title}
		}
	}
	return err
}

func respond[T any](body T, err error) (*result[T], error) {
	if err != nil {
		return nil, problem(err)
	}
	return &result[T]{Cache: "private, no-store", Body: body}, nil
}

func rule(r d.Rule) AttendanceRule {
	return AttendanceRule{Kind: r.Kind, Days: r.Days, Version: r.Version, Enabled: r.Enabled}
}

func tasks(rows []d.Task) []FollowUpTask {
	out := make([]FollowUpTask, len(rows))
	for i, t := range rows {
		out[i] = FollowUpTask{ID: t.ID, StudentID: t.Student, ClassID: t.Class, ClassName: t.ClassName, Name: t.Name, Week: t.Week, Day: t.Day, Kind: t.Kind, Days: t.Days, Observed: t.Observed, Done: t.Done}
	}
	return out
}

func (h handler) getAttendanceRules(ctx context.Context, _ *struct{}) (*result[AttendanceRules], error) {
	if h.service == nil {
		return nil, noDatabase
	}
	rules, log, err := h.service.Rules(ctx)
	out := AttendanceRules{Log: tasks(log)}
	for _, r := range rules {
		out.Rules = append(out.Rules, rule(r))
	}
	return respond(out, err)
}

func (h handler) previewAttendanceRule(ctx context.Context, in *previewInput) (*result[RulePreview], error) {
	if h.service == nil {
		return nil, noDatabase
	}
	count, err := h.service.Preview(ctx, d.Rule{Kind: in.Kind, Days: in.Days})
	return respond(RulePreview{Count: count}, err)
}

func (h handler) updateAttendanceRule(ctx context.Context, in *ruleInput) (*result[AttendanceRule], error) {
	if h.service == nil {
		return nil, noDatabase
	}
	r, err := h.service.Save(ctx, d.Rule{Kind: in.Kind, Days: in.Body.Days, Enabled: in.Body.Enabled, Version: in.Body.Version})
	return respond(rule(r), err)
}

func (h handler) listFollowUps(ctx context.Context, _ *struct{}) (*result[FollowUps], error) {
	if h.service == nil {
		return nil, noDatabase
	}
	rows, err := h.service.Tasks(ctx)
	return respond(FollowUps{Items: tasks(rows)}, err)
}

func (h handler) finishFollowUp(ctx context.Context, in *taskPath) (*result[FollowUpResult], error) {
	if h.service == nil {
		return nil, noDatabase
	}
	return respond(FollowUpResult{Done: true}, h.service.Finish(ctx, in.ID))
}
