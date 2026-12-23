package http

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	nethttp "net/http"
	"strconv"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/flag"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement/internal/domain"
)

const problemPrefix = "https://cendekia.app/problems/"

type createdResult[T any] struct {
	IdempotentReplayed string `header:"Idempotent-Replayed" enum:"true" doc:"True when returning the original record."`
	Body               T
}

type handlers struct {
	console *application.Console
}

func consoleContext(ctx context.Context) (context.Context, value.ID, string, error) {
	sub, ok := tenancy.SubjectFrom(ctx)
	if !ok || !tenancy.IsConsoleIdentity(ctx) {
		return nil, value.ID{}, "", namedProblem(nethttp.StatusForbidden, "forbidden", "Anda tidak punya akses")
	}
	id, err := value.ParseID(sub)
	if err != nil {
		return nil, value.ID{}, "", namedProblem(nethttp.StatusForbidden, "forbidden", "Anda tidak punya akses")
	}
	cctx := tenancy.WithConsole(ctx)
	if _, hasActor := tenancy.ActorFrom(cctx); !hasActor {
		cctx = tenancy.WithActor(cctx, tenancy.Actor{Kind: tenancy.ActorUser, Subject: sub})
	}
	return cctx, id, sub, nil
}

func parseIfMatch(raw string) (int32, error) {
	trimmed := strings.TrimPrefix(strings.TrimSuffix(raw, `"`), `"`)
	v, err := strconv.ParseInt(trimmed, 10, 32)
	if err != nil || v < 1 {
		return 0, fmt.Errorf("%w: invalid If-Match", domain.ErrInvalidInput)
	}
	return int32(v), nil
}

func parseOptionalUUID(raw string) (*value.ID, error) {
	if raw == "" {
		return nil, nil
	}
	id, err := value.ParseID(raw)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid uuid", domain.ErrInvalidInput)
	}
	return &id, nil
}

func parseOptionalDate(raw string) (*value.Date, error) {
	if raw == "" {
		return nil, nil
	}
	d, err := value.ParseDate(raw)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid date", domain.ErrInvalidInput)
	}
	return &d, nil
}

// namedProblem carries no error text: wrapped errors name internals.
func namedProblem(status int, slug, title string) huma.StatusError {
	return &app.ProblemDetails{Type: problemPrefix + slug, Title: title, Status: status}
}

var errorMappings = []struct {
	err         error
	status      int
	slug, title string
}{
	{domain.ErrNoAgreement, nethttp.StatusNotFound, "no-agreement", "Belum ada perjanjian layanan yang berlaku"},
	{domain.ErrNotFound, nethttp.StatusNotFound, "not-found", "Data tidak ditemukan"},
	{domain.ErrUnknownPlan, nethttp.StatusUnprocessableEntity, "unknown-plan", "Paket tidak dikenal"},
	{domain.ErrInvalidDateRange, nethttp.StatusUnprocessableEntity, "invalid-date-range", "Tanggal selesai tidak boleh sebelum tanggal mulai"},
	{domain.ErrEndDateInPast, nethttp.StatusUnprocessableEntity, "end-date-in-past", "Tanggal selesai tidak boleh sebelum kemarin"},
	{domain.ErrStartDatePassed, nethttp.StatusUnprocessableEntity, "start-date-passed", "Tanggal mulai yang sudah berjalan tidak dapat diubah"},
	{domain.ErrAgreementOverlap, nethttp.StatusUnprocessableEntity, "agreement-overlap", "Masa berlaku perjanjian bertumpuk dengan perjanjian lain"},
	{domain.ErrActivationOutsideAgreement, nethttp.StatusUnprocessableEntity, "activation-outside-agreement", "Ada aktivasi modul di luar rentang tanggal perjanjian"},
	{domain.ErrFoundationNotFound, nethttp.StatusUnprocessableEntity, "foundation-not-found", "Yayasan tidak ditemukan"},
	{domain.ErrUnitNotInFoundation, nethttp.StatusUnprocessableEntity, "unit-not-in-foundation", "Unit tidak berada dalam yayasan perjanjian ini"},
	{domain.ErrUnitNotFound, nethttp.StatusUnprocessableEntity, "unit-not-found", "Unit tidak ditemukan"},
	{domain.ErrUnknownModule, nethttp.StatusUnprocessableEntity, "unknown-module", "Modul tidak dikenal"},
	{domain.ErrDatesOutsideAgreement, nethttp.StatusUnprocessableEntity, "dates-outside-agreement", "Tanggal aktivasi harus berada di dalam masa berlaku perjanjian"},
	{domain.ErrActivationOverlap, nethttp.StatusUnprocessableEntity, "activation-overlap", "Aktivasi bertumpuk dengan aktivasi modul yang sama"},
	{domain.ErrCoreRequired, nethttp.StatusUnprocessableEntity, "core-required", "Modul inti (core) harus aktif di seluruh hari aktivasi ini"},
	{domain.ErrUnknownFlag, nethttp.StatusUnprocessableEntity, "unknown-flag", "Fitur tidak dikenal"},
	{domain.ErrFlagValueExists, nethttp.StatusConflict, "flag-value-exists", "Nilai fitur untuk cakupan ini sudah ada"},
	{domain.ErrAlreadyRemoved, nethttp.StatusConflict, "already-removed", "Nilai fitur sudah dihapus sebelumnya"},
	{domain.ErrIdempotencyKeyReused, nethttp.StatusUnprocessableEntity, "idempotency-key-reused", "Kunci idempotensi sudah dipakai untuk permintaan berbeda"},
	{domain.ErrInvalidCursor, nethttp.StatusBadRequest, "invalid-cursor", "Penanda halaman tidak dikenali, muat ulang daftar"},
	{domain.ErrInvalidInput, nethttp.StatusUnprocessableEntity, "validation-failed", "Data belum sesuai"},
	{domain.ErrUnavailable, nethttp.StatusServiceUnavailable, "service-unavailable", "Layanan sedang sibuk, coba lagi sebentar"},
	{tenancy.ErrForbidden, nethttp.StatusForbidden, "forbidden", "Anda tidak punya akses"},
}

func mapError(err error) error {
	var vc domain.VersionConflictError
	if errors.As(err, &vc) {
		return &app.VersionConflict{
			ProblemDetails: app.ProblemDetails{
				Type:   problemPrefix + "version-conflict",
				Title:  "Data ini baru saja diubah orang lain. Muat ulang untuk melihat versi terbaru.",
				Status: nethttp.StatusPreconditionFailed,
			},
			CurrentVersion: vc.CurrentVersion,
		}
	}
	var pre domain.PreconditionError
	if errors.As(err, &pre) {
		return &app.ProblemDetails{
			Type:   problemPrefix + "activation-precondition-failed",
			Title:  "Syarat aktivasi modul belum terpenuhi",
			Status: nethttp.StatusConflict,
			Errors: []app.ProblemDetail{{Message: pre.Code}},
		}
	}
	for _, m := range errorMappings {
		if errors.Is(err, m.err) {
			return namedProblem(m.status, m.slug, m.title)
		}
	}
	slog.Error("entitlement request failed", "error", err)
	return app.Problem(nethttp.StatusServiceUnavailable, "Layanan sedang sibuk, coba lagi sebentar", nil)
}

func toAgreement(a domain.Agreement) Agreement {
	return Agreement{
		ID:           a.ID,
		FoundationID: a.FoundationID,
		Reference:    a.Reference,
		PlanCode:     a.PlanCode,
		StudentQuota: a.StudentQuota,
		StartsOn:     a.StartsOn,
		EndsOn:       a.EndsOn,
		Note:         a.Note,
		Version:      a.Version,
		CreatedAt:    a.CreatedAt,
		UpdatedAt:    a.UpdatedAt,
	}
}

func toActivation(a domain.Activation, today value.Date) Activation {
	return Activation{
		ID:          a.ID,
		AgreementID: a.AgreementID,
		UnitID:      a.UnitID,
		Module:      a.Module,
		StartsOn:    a.StartsOn,
		EndsOn:      a.EndsOn,
		State:       domain.ActivationState(a.StartsOn, a.EndsOn, today),
		Version:     a.Version,
		CreatedAt:   a.CreatedAt,
	}
}

func toFlagValue(v flag.ValueRow) FeatureFlagValue {
	return FeatureFlagValue{
		ID:        v.ID,
		Key:       v.Key,
		UnitID:    v.UnitID,
		Enabled:   v.Enabled,
		Version:   v.Version,
		UpdatedAt: v.UpdatedAt,
		UpdatedBy: v.UpdatedBy,
	}
}

func toFlagChange(c flag.ChangeRow) FeatureFlagChange {
	return FeatureFlagChange{
		ID:         c.ID,
		Key:        c.Key,
		UnitID:     c.UnitID,
		OldEnabled: c.OldEnabled,
		NewEnabled: c.NewEnabled,
		Actor:      c.Actor,
		Reason:     c.Reason,
		ChangedAt:  c.ChangedAt,
	}
}

func (h *handlers) getStudentQuota(ctx context.Context, _ *struct{}) (*result[StudentQuota], error) {
	if h.console == nil {
		return nil, mapError(domain.ErrUnavailable)
	}
	v, err := h.console.CurrentAgreement(ctx)
	if err != nil {
		return nil, mapError(err)
	}
	out := StudentQuota{
		AgreementID:     v.AgreementID,
		Limit:           v.StudentQuota,
		AgreementEndsOn: v.EndsOn,
	}
	if v.HasCheck {
		count := v.ActiveCount
		at := v.CountedAt
		out.ActiveCount = &count
		out.CountedAt = &at
	}
	return &result[StudentQuota]{Body: out}, nil
}

func (h *handlers) getCurrentAgreement(ctx context.Context, _ *struct{}) (*result[CurrentAgreement], error) {
	if h.console == nil {
		return nil, mapError(domain.ErrUnavailable)
	}
	v, err := h.console.CurrentAgreement(ctx)
	if err != nil {
		return nil, mapError(err)
	}
	out := CurrentAgreement{
		Reference:    v.Reference,
		PlanCode:     v.PlanCode,
		StartsOn:     v.StartsOn,
		EndsOn:       v.EndsOn,
		StudentQuota: v.StudentQuota,
		ActiveCount:  v.ActiveCount,
	}
	if v.HasCheck {
		at := v.CountedAt
		out.CountedAt = &at
	}
	return &result[CurrentAgreement]{Body: out}, nil
}

func (h *handlers) listUnitFlags(ctx context.Context, in *Page100) (*result[UnitFlagList], error) {
	if h.console == nil {
		return nil, mapError(domain.ErrUnavailable)
	}
	items, next, err := h.console.ListUnitFlags(ctx, in.Cursor, int(in.Limit))
	if err != nil {
		return nil, mapError(err)
	}
	out := UnitFlagList{Items: make([]UnitFlag, len(items))}
	for i, item := range items {
		out.Items[i] = UnitFlag{Key: item.Key, Enabled: item.Enabled}
	}
	if next != "" {
		out.NextCursor = &next
	}
	return &result[UnitFlagList]{Body: out}, nil
}

func (h *handlers) listModuleCatalogue(ctx context.Context, in *Page100) (*result[ModuleCatalogueList], error) {
	if _, _, _, err := consoleContext(ctx); err != nil {
		return nil, err
	}
	if h.console == nil {
		return nil, mapError(domain.ErrUnavailable)
	}
	items, next := h.console.ListModules(in.Cursor, int(in.Limit))
	out := ModuleCatalogueList{Items: make([]ModuleCatalogueItem, len(items))}
	for i, item := range items {
		title := titles[item.Key]
		if title == "" {
			title = item.Key
		}
		out.Items[i] = ModuleCatalogueItem{Key: item.Key, Kind: item.Kind, Title: title}
	}
	if next != "" {
		out.NextCursor = &next
	}
	return &result[ModuleCatalogueList]{Body: out}, nil
}

func (h *handlers) listAgreements(ctx context.Context, in *listAgreementsInput) (*result[AgreementList], error) {
	cctx, _, _, err := consoleContext(ctx)
	if err != nil {
		return nil, err
	}
	if h.console == nil {
		return nil, mapError(domain.ErrUnavailable)
	}
	fID, err := parseOptionalUUID(in.FoundationID)
	if err != nil {
		return nil, mapError(err)
	}
	activeOn, err := parseOptionalDate(in.ActiveOn)
	if err != nil {
		return nil, mapError(err)
	}
	items, next, err := h.console.ListAgreements(cctx, application.AgreementFilter{
		FoundationID: fID,
		ActiveOn:     activeOn,
		Cursor:       in.Cursor,
		Limit:        int(in.Limit),
	})
	if err != nil {
		return nil, mapError(err)
	}
	out := AgreementList{Items: make([]Agreement, len(items))}
	for i, a := range items {
		out.Items[i] = toAgreement(a)
	}
	if next != "" {
		out.NextCursor = &next
	}
	return &result[AgreementList]{Body: out}, nil
}

func (h *handlers) createAgreement(ctx context.Context, in *createAgreementInput) (*createdResult[Agreement], error) {
	cctx, subID, sub, err := consoleContext(ctx)
	if err != nil {
		return nil, err
	}
	if h.console == nil {
		return nil, mapError(domain.ErrUnavailable)
	}
	a, replayed, err := h.console.CreateAgreement(cctx, application.CreateAgreementInput{
		Subject:      subID,
		ActorSubject: sub,
		Key:          in.Key,
		FoundationID: in.Body.FoundationID,
		Reference:    in.Body.Reference,
		PlanCode:     in.Body.PlanCode,
		StudentQuota: in.Body.StudentQuota,
		StartsOn:     in.Body.StartsOn,
		EndsOn:       in.Body.EndsOn,
		Note:         in.Body.Note.Value,
	})
	if err != nil {
		return nil, mapError(err)
	}
	out := &createdResult[Agreement]{Body: toAgreement(a)}
	if replayed {
		out.IdempotentReplayed = "true"
	}
	return out, nil
}

func (h *handlers) getAgreement(ctx context.Context, in *AgreementPath) (*result[Agreement], error) {
	cctx, _, _, err := consoleContext(ctx)
	if err != nil {
		return nil, err
	}
	if h.console == nil {
		return nil, mapError(domain.ErrUnavailable)
	}
	a, err := h.console.GetAgreement(cctx, in.AgreementID)
	if err != nil {
		return nil, mapError(err)
	}
	return &result[Agreement]{Body: toAgreement(a)}, nil
}

func (h *handlers) updateAgreement(ctx context.Context, in *updateAgreementInput) (*result[Agreement], error) {
	cctx, _, _, err := consoleContext(ctx)
	if err != nil {
		return nil, err
	}
	if h.console == nil {
		return nil, mapError(domain.ErrUnavailable)
	}
	version, err := parseIfMatch(in.IfMatch)
	if err != nil {
		return nil, mapError(err)
	}
	a, err := h.console.UpdateAgreement(cctx, application.UpdateAgreementInput{
		ID:              in.AgreementID,
		ExpectedVersion: version,
		Reference:       in.Body.Reference.Value,
		PlanCode:        in.Body.PlanCode.Value,
		StudentQuota:    in.Body.StudentQuota.Value,
		StartsOn:        in.Body.StartsOn.Value,
		EndsOn:          in.Body.EndsOn.Value,
		Note:            in.Body.Note.Value,
	})
	if err != nil {
		return nil, mapError(err)
	}
	return &result[Agreement]{Body: toAgreement(a)}, nil
}

func (h *handlers) listActivations(ctx context.Context, in *listActivationsInput) (*result[ActivationList], error) {
	cctx, _, _, err := consoleContext(ctx)
	if err != nil {
		return nil, err
	}
	if h.console == nil {
		return nil, mapError(domain.ErrUnavailable)
	}
	unitID, err := parseOptionalUUID(in.UnitID)
	if err != nil {
		return nil, mapError(err)
	}
	items, next, err := h.console.ListActivations(cctx, application.ActivationFilter{
		AgreementID: in.AgreementID,
		UnitID:      unitID,
		Module:      in.Module,
		Cursor:      in.Cursor,
		Limit:       int(in.Limit),
	})
	if err != nil {
		return nil, mapError(err)
	}
	today := h.console.Today()
	out := ActivationList{Items: make([]Activation, len(items))}
	for i, a := range items {
		out.Items[i] = toActivation(a, today)
	}
	if next != "" {
		out.NextCursor = &next
	}
	return &result[ActivationList]{Body: out}, nil
}

func (h *handlers) createActivation(ctx context.Context, in *createActivationInput) (*createdResult[Activation], error) {
	cctx, subID, sub, err := consoleContext(ctx)
	if err != nil {
		return nil, err
	}
	if h.console == nil {
		return nil, mapError(domain.ErrUnavailable)
	}
	a, replayed, err := h.console.CreateActivation(cctx, application.CreateActivationInput{
		Subject:      subID,
		ActorSubject: sub,
		Key:          in.Key,
		AgreementID:  in.AgreementID,
		UnitID:       in.Body.UnitID,
		Module:       in.Body.Module,
		StartsOn:     in.Body.StartsOn,
		EndsOn:       in.Body.EndsOn,
	})
	if err != nil {
		return nil, mapError(err)
	}
	out := &createdResult[Activation]{Body: toActivation(a, h.console.Today())}
	if replayed {
		out.IdempotentReplayed = "true"
	}
	return out, nil
}

func (h *handlers) updateActivation(ctx context.Context, in *updateActivationInput) (*result[Activation], error) {
	cctx, _, _, err := consoleContext(ctx)
	if err != nil {
		return nil, err
	}
	if h.console == nil {
		return nil, mapError(domain.ErrUnavailable)
	}
	version, err := parseIfMatch(in.IfMatch)
	if err != nil {
		return nil, mapError(err)
	}
	a, err := h.console.UpdateActivation(cctx, application.UpdateActivationInput{
		ID:              in.ActivationID,
		ExpectedVersion: version,
		StartsOn:        in.Body.StartsOn.Value,
		EndsOn:          in.Body.EndsOn.Value,
	})
	if err != nil {
		return nil, mapError(err)
	}
	return &result[Activation]{Body: toActivation(a, h.console.Today())}, nil
}

func (h *handlers) listQuotaChecks(ctx context.Context, in *listQuotaChecksInput) (*result[QuotaCheckList], error) {
	cctx, _, _, err := consoleContext(ctx)
	if err != nil {
		return nil, err
	}
	if h.console == nil {
		return nil, mapError(domain.ErrUnavailable)
	}
	var allowed *bool
	if in.Allowed.IsSet {
		v := in.Allowed.Value
		allowed = &v
	}
	items, next, err := h.console.ListQuotaChecks(cctx, application.QuotaCheckFilter{
		AgreementID: in.AgreementID,
		Allowed:     allowed,
		Cursor:      in.Cursor,
		Limit:       int(in.Limit),
	})
	if err != nil {
		return nil, mapError(err)
	}
	out := QuotaCheckList{Items: make([]QuotaCheck, len(items))}
	for i, item := range items {
		out.Items[i] = QuotaCheck{
			ID:          item.ID,
			UnitID:      item.UnitID,
			ActiveCount: item.ActiveCount,
			Adding:      item.Adding,
			Allowed:     item.Allowed,
			CheckedAt:   item.CheckedAt,
		}
	}
	if next != "" {
		out.NextCursor = &next
	}
	return &result[QuotaCheckList]{Body: out}, nil
}

func (h *handlers) listFeatureFlags(ctx context.Context, in *Page100) (*result[FeatureFlagList], error) {
	cctx, _, _, err := consoleContext(ctx)
	if err != nil {
		return nil, err
	}
	if h.console == nil {
		return nil, mapError(domain.ErrUnavailable)
	}
	items, next, err := h.console.ListFeatureFlags(cctx, in.Cursor, int(in.Limit))
	if err != nil {
		return nil, mapError(err)
	}
	out := FeatureFlagList{Items: make([]FeatureFlag, len(items))}
	for i, item := range items {
		out.Items[i] = FeatureFlag{
			Key:            item.Def.Key,
			Module:         item.Def.Module,
			Description:    item.Def.Description,
			DefaultEnabled: item.Def.Default,
			Client:         item.Def.Client,
			RemoveBy:       item.Def.RemoveBy,
			GlobalEnabled:  item.GlobalEnabled,
		}
	}
	if next != "" {
		out.NextCursor = &next
	}
	return &result[FeatureFlagList]{Body: out}, nil
}

func (h *handlers) listFeatureFlagValues(ctx context.Context, in *listFlagValuesInput) (*result[FeatureFlagValueList], error) {
	cctx, _, _, err := consoleContext(ctx)
	if err != nil {
		return nil, err
	}
	if h.console == nil {
		return nil, mapError(domain.ErrUnavailable)
	}
	unitID, err := parseOptionalUUID(in.UnitID)
	if err != nil {
		return nil, mapError(err)
	}
	items, next, err := h.console.ListFlagValues(cctx, flag.ValueFilter{
		Key:    in.Key,
		UnitID: unitID,
		Scope:  in.Scope,
	}, in.Cursor, int(in.Limit))
	if err != nil {
		return nil, mapError(err)
	}
	out := FeatureFlagValueList{Items: make([]FeatureFlagValue, len(items))}
	for i, item := range items {
		out.Items[i] = toFlagValue(item)
	}
	if next != "" {
		out.NextCursor = &next
	}
	return &result[FeatureFlagValueList]{Body: out}, nil
}

func (h *handlers) createFeatureFlagValue(ctx context.Context, in *createFlagValueInput) (*createdResult[FeatureFlagValue], error) {
	cctx, subID, sub, err := consoleContext(ctx)
	if err != nil {
		return nil, err
	}
	if h.console == nil {
		return nil, mapError(domain.ErrUnavailable)
	}
	row, replayed, err := h.console.CreateFlagValue(cctx, application.CreateFlagValueInput{
		Subject:      subID,
		ActorSubject: sub,
		Key:          in.Key,
		FlagKey:      in.Body.Key,
		UnitID:       in.Body.UnitID.Value,
		Enabled:      in.Body.Enabled,
		Reason:       in.Body.Reason,
	})
	if err != nil {
		return nil, mapError(err)
	}
	out := &createdResult[FeatureFlagValue]{Body: toFlagValue(row)}
	if replayed {
		out.IdempotentReplayed = "true"
	}
	return out, nil
}

func (h *handlers) updateFeatureFlagValue(ctx context.Context, in *updateFlagValueInput) (*result[FeatureFlagValue], error) {
	cctx, _, sub, err := consoleContext(ctx)
	if err != nil {
		return nil, err
	}
	if h.console == nil {
		return nil, mapError(domain.ErrUnavailable)
	}
	version, err := parseIfMatch(in.IfMatch)
	if err != nil {
		return nil, mapError(err)
	}
	row, err := h.console.UpdateFlagValue(cctx, application.UpdateFlagValueInput{
		ID:              in.FlagValueID,
		ExpectedVersion: version,
		ActorSubject:    sub,
		Enabled:         in.Body.Enabled,
		Reason:          in.Body.Reason,
	})
	if err != nil {
		return nil, mapError(err)
	}
	return &result[FeatureFlagValue]{Body: toFlagValue(row)}, nil
}

func (h *handlers) removeFeatureFlagValue(ctx context.Context, in *removeFlagValueInput) (*result[FeatureFlagChange], error) {
	cctx, _, sub, err := consoleContext(ctx)
	if err != nil {
		return nil, err
	}
	if h.console == nil {
		return nil, mapError(domain.ErrUnavailable)
	}
	row, err := h.console.RemoveFlagValue(cctx, application.RemoveFlagValueInput{
		ID:           in.FlagValueID,
		ActorSubject: sub,
		Reason:       in.Body.Reason,
	})
	if err != nil {
		return nil, mapError(err)
	}
	return &result[FeatureFlagChange]{Body: toFlagChange(row)}, nil
}

func (h *handlers) listFeatureFlagChanges(ctx context.Context, in *listFlagChangesInput) (*result[FeatureFlagChangeList], error) {
	cctx, _, _, err := consoleContext(ctx)
	if err != nil {
		return nil, err
	}
	if h.console == nil {
		return nil, mapError(domain.ErrUnavailable)
	}
	unitID, err := parseOptionalUUID(in.UnitID)
	if err != nil {
		return nil, mapError(err)
	}
	items, next, err := h.console.ListFlagChanges(cctx, flag.ChangeFilter{
		Key:    in.Key,
		UnitID: unitID,
	}, in.Cursor, int(in.Limit))
	if err != nil {
		return nil, mapError(err)
	}
	out := FeatureFlagChangeList{Items: make([]FeatureFlagChange, len(items))}
	for i, item := range items {
		out.Items[i] = toFlagChange(item)
	}
	if next != "" {
		out.NextCursor = &next
	}
	return &result[FeatureFlagChangeList]{Body: out}, nil
}
