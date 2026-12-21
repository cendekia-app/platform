package http

import (
	"context"
	"errors"
	nethttp "net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/domain"
)

func (h *Console) registerTenantTopUps(c app.Contracts) {
	app.Handle(c, "unit", "billing.credit.read", huma.Operation{
		OperationID: "listTopUpRequests", Method: "GET", Path: "/credits/top-up-requests",
		Summary: "List top-up requests", Description: "Newest request first, then ID.",
	}, h.listTopUpRequests)

	app.Handle(c, "unit", "billing.topup.create", huma.Operation{
		OperationID: "createTopUpRequest", Method: "POST", Path: "/credits/top-up-requests",
		Summary: "Request a top-up", Description: "Records a pending request; no balance changes. " +
			"Problems: too-many-pending-topups, idempotency-key-reused.",
		DefaultStatus: 201, Errors: []int{409},
		RequestBody: &huma.RequestBody{Description: "The amount to transfer."},
	}, h.createTopUpRequest)

	app.Handle(c, "unit", "billing.topup.create", huma.Operation{
		OperationID: "cancelTopUpRequest", Method: "POST", Path: "/credits/top-up-requests/{topUpRequestId}/cancel",
		Summary: "Cancel a top-up request", Description: "Only a pending request. Problems: topup-already-decided.",
		Errors: []int{409},
	}, h.cancelTopUpRequest)
}

func (h *Console) registerConsoleTopUps(c app.Contracts) {
	app.Handle(c, "console", "billing.topup.verify", huma.Operation{
		OperationID: "listConsoleTopUpRequests", Method: "GET", Path: "/console/top-up-requests",
		Summary: "List top-up requests to verify", Description: "Oldest request first, then ID.",
	}, h.listConsoleTopUpRequests)

	app.Handle(c, "console", "billing.topup.verify", huma.Operation{
		OperationID: "verifyTopUpRequest", Method: "POST", Path: "/console/top-up-requests/{topUpRequestId}/verify",
		Summary: "Verify a top-up request", Description: "Records the transfer and funds the balance in one " +
			"transaction. Problems: topup-already-decided, bank-reference-used.",
		Errors:      []int{409},
		RequestBody: &huma.RequestBody{Description: "The transfer that arrived."},
	}, h.verifyTopUpRequest)

	app.Handle(c, "console", "billing.topup.verify", huma.Operation{
		OperationID: "rejectTopUpRequest", Method: "POST", Path: "/console/top-up-requests/{topUpRequestId}/reject",
		Summary: "Reject a top-up request", Description: "No balance changes. Problems: topup-already-decided.",
		Errors:      []int{409},
		RequestBody: &huma.RequestBody{Description: "Why the request is rejected."},
	}, h.rejectTopUpRequest)

	app.Handle(c, "console", "billing.topup.verify", huma.Operation{
		OperationID: "createTopUp", Method: "POST", Path: "/console/foundations/{foundationId}/top-ups",
		Summary: "Record a top-up without a request", Description: "Returns the topup entry. " +
			"Problems: bank-reference-used, foundation-not-found.",
		DefaultStatus: 201, Errors: []int{409},
		RequestBody: &huma.RequestBody{Description: "The transfer that arrived."},
	}, h.createTopUp)

	app.Handle(c, "console", "billing.credit.adjust", huma.Operation{
		OperationID: "createCreditAdjustment", Method: "POST", Path: "/console/foundations/{foundationId}/adjustments",
		Summary: "Correct a balance", Description: "Returns the adjustment entry. Problems: adjustment-exceeds-available, idempotency-key-reused.",
		DefaultStatus: 201,
		RequestBody:   &huma.RequestBody{Description: "The correction and its reason."},
	}, h.createCreditAdjustment)

	app.Handle(c, "console", "billing.credit.adjust", huma.Operation{
		OperationID: "getConsoleCreditBalance", Method: "GET", Path: "/console/foundations/{foundationId}/credits",
		Summary: "Get a foundation's credit balance", Description: "Zero before its first top-up.",
	}, h.getConsoleCreditBalance)

	app.Handle(c, "console", "billing.credit.adjust", huma.Operation{
		OperationID: "listConsoleCreditEntries", Method: "GET", Path: "/console/foundations/{foundationId}/credits/entries",
		Summary: "List a foundation's credit entries", Description: "Newest first, then ID.",
	}, h.listConsoleCreditEntries)

	app.Handle(c, "console", "billing.credit.adjust", huma.Operation{
		OperationID: "updateCreditAlert", Method: "PATCH", Path: "/console/foundations/{foundationId}/credits",
		Summary: "Set the low-balance alert", Description: "Against the balance's version.",
		Errors:      []int{412, 428},
		RequestBody: &huma.RequestBody{Description: "The new threshold."},
	}, h.updateCreditAlert)
}

func (h *Console) listTopUpRequests(ctx context.Context, in *listTopUpsInput) (*result[TopUpRequestPage], error) {
	page, err := h.topUps.ListTenantRequests(tenantActorContext(ctx), in.Status, in.Cursor, int(in.Limit))
	if err != nil {
		return nil, mapTopUpError(err)
	}
	items := make([]TopUpRequest, 0, len(page.Items))
	for _, r := range page.Items {
		items = append(items, toHTTPTopUpRequest(r))
	}
	out := TopUpRequestPage{Items: items}
	if page.NextCursor != "" {
		next := page.NextCursor
		out.NextCursor = &next
	}
	return &result[TopUpRequestPage]{Body: out}, nil
}

func (h *Console) createTopUpRequest(ctx context.Context, in *createTopUpRequestInput) (*result[TopUpRequest], error) {
	created, err := h.topUps.CreateRequest(tenantActorContext(ctx), value.Rupiah(in.Body.Amount), in.Key)
	if err != nil {
		return nil, mapTopUpError(err)
	}
	return &result[TopUpRequest]{Body: toHTTPTopUpRequest(created)}, nil
}

func (h *Console) cancelTopUpRequest(ctx context.Context, in *TopUpRequestPath) (*result[TopUpRequest], error) {
	cancelled, err := h.topUps.CancelRequest(tenantActorContext(ctx), in.TopUpRequestID)
	if err != nil {
		return nil, mapTopUpError(err)
	}
	return &result[TopUpRequest]{Body: toHTTPTopUpRequest(cancelled)}, nil
}

func (h *Console) listConsoleTopUpRequests(ctx context.Context, in *listConsoleTopUpsInput) (*result[ConsoleTopUpRequestPage], error) {
	var foundationID *value.ID
	if in.FoundationID != "" {
		id, err := value.ParseID(in.FoundationID)
		if err != nil {
			return nil, app.Problem(nethttp.StatusUnprocessableEntity, "Data belum sesuai", err)
		}
		foundationID = &id
	}
	page, err := h.topUps.ListConsoleRequests(consoleContext(ctx), in.Status, foundationID, in.Cursor, int(in.Limit))
	if err != nil {
		return nil, mapTopUpError(err)
	}
	items := make([]ConsoleTopUpRequest, 0, len(page.Items))
	for _, r := range page.Items {
		items = append(items, ConsoleTopUpRequest{
			TopUpRequest: toHTTPTopUpRequest(r),
			FoundationID: r.FoundationID,
		})
	}
	out := ConsoleTopUpRequestPage{Items: items}
	if page.NextCursor != "" {
		next := page.NextCursor
		out.NextCursor = &next
	}
	return &result[ConsoleTopUpRequestPage]{Body: out}, nil
}

func (h *Console) verifyTopUpRequest(ctx context.Context, in *verifyTopUpInput) (*result[TopUpRequest], error) {
	receivedOn, err := value.ParseDate(in.Body.ReceivedOn)
	if err != nil {
		return nil, app.Problem(nethttp.StatusUnprocessableEntity, "Data belum sesuai", err)
	}
	verified, err := h.topUps.VerifyRequest(consoleContext(ctx), in.TopUpRequestID, domain.TransferInput{
		ReceivedAmount: value.Rupiah(in.Body.ReceivedAmount),
		BankReference:  in.Body.BankReference,
		ReceivedOn:     receivedOn,
	})
	if err != nil {
		return nil, mapTopUpError(err)
	}
	return &result[TopUpRequest]{Body: toHTTPTopUpRequest(verified)}, nil
}

func (h *Console) rejectTopUpRequest(ctx context.Context, in *rejectTopUpInput) (*result[TopUpRequest], error) {
	rejected, err := h.topUps.RejectRequest(consoleContext(ctx), in.TopUpRequestID, in.Body.Reason)
	if err != nil {
		return nil, mapTopUpError(err)
	}
	return &result[TopUpRequest]{Body: toHTTPTopUpRequest(rejected)}, nil
}

func (h *Console) createTopUp(ctx context.Context, in *createTopUpInput) (*result[CreditEntry], error) {
	receivedOn, err := value.ParseDate(in.Body.ReceivedOn)
	if err != nil {
		return nil, app.Problem(nethttp.StatusUnprocessableEntity, "Data belum sesuai", err)
	}
	entry, err := h.topUps.CreateDirectTopUp(consoleContext(ctx), in.FoundationID, domain.TransferInput{
		ReceivedAmount: value.Rupiah(in.Body.ReceivedAmount),
		BankReference:  in.Body.BankReference,
		ReceivedOn:     receivedOn,
	})
	if err != nil {
		return nil, mapTopUpError(err)
	}
	return &result[CreditEntry]{Body: toHTTPCreditEntry(entry)}, nil
}

func (h *Console) createCreditAdjustment(ctx context.Context, in *createAdjustmentInput) (*result[CreditEntry], error) {
	entry, err := h.topUps.CreateAdjustment(consoleContext(ctx), in.FoundationID, domain.AdjustmentInput{
		Key:    in.Key,
		Amount: value.Rupiah(in.Body.Amount),
		Reason: in.Body.Reason,
	})
	if err != nil {
		return nil, mapTopUpError(err)
	}
	return &result[CreditEntry]{Body: toHTTPCreditEntry(entry)}, nil
}

func (h *Console) getConsoleCreditBalance(ctx context.Context, in *FoundationPath) (*result[CreditBalance], error) {
	bal, err := h.topUps.GetConsoleBalance(consoleContext(ctx), in.FoundationID)
	if err != nil {
		return nil, mapTopUpError(err)
	}
	return &result[CreditBalance]{Body: toHTTPCreditBalance(bal)}, nil
}

func (h *Console) listConsoleCreditEntries(ctx context.Context, in *listConsoleEntriesInput) (*result[CreditEntryPage], error) {
	filter := domain.CreditEntryFilter{
		Feature: domain.Feature(in.Feature),
		Kind:    in.Kind,
	}
	if in.From != "" {
		d, err := value.ParseDate(in.From)
		if err != nil {
			return nil, app.Problem(nethttp.StatusUnprocessableEntity, "Data belum sesuai", err)
		}
		filter.From = &d
	}
	if in.To != "" {
		d, err := value.ParseDate(in.To)
		if err != nil {
			return nil, app.Problem(nethttp.StatusUnprocessableEntity, "Data belum sesuai", err)
		}
		filter.To = &d
	}
	page, err := h.topUps.ListConsoleEntries(consoleContext(ctx), in.FoundationID, filter, in.Cursor, int(in.Limit))
	if err != nil {
		return nil, mapTopUpError(err)
	}
	items := make([]CreditEntry, 0, len(page.Items))
	for _, e := range page.Items {
		items = append(items, toHTTPCreditEntry(e))
	}
	out := CreditEntryPage{Items: items}
	if page.NextCursor != "" {
		next := page.NextCursor
		out.NextCursor = &next
	}
	return &result[CreditEntryPage]{Body: out}, nil
}

func (h *Console) updateCreditAlert(ctx context.Context, in *updateAlertInput) (*result[CreditBalance], error) {
	version, err := parseIfMatch(in.IfMatch)
	if err != nil {
		return nil, app.Problem(nethttp.StatusUnprocessableEntity, "Data belum sesuai", err)
	}
	bal, err := h.topUps.UpdateCreditAlert(consoleContext(ctx), in.FoundationID, version, value.Rupiah(in.Body.LowBalanceAlert))
	if err != nil {
		return nil, mapTopUpError(err)
	}
	return &result[CreditBalance]{Body: toHTTPCreditBalance(bal)}, nil
}

func tenantActorContext(ctx context.Context) context.Context {
	if _, ok := tenancy.ActorFrom(ctx); !ok {
		if sub, ok := tenancy.SubjectFrom(ctx); ok {
			ctx = tenancy.WithActor(ctx, tenancy.Actor{Kind: tenancy.ActorUser, Subject: sub})
		}
	}
	return ctx
}

func toHTTPTopUpRequest(r domain.TopUpRequest) TopUpRequest {
	out := TopUpRequest{
		ID:           r.ID,
		Reference:    r.Reference,
		Amount:       int64(r.Amount),
		Status:       r.Status,
		RequestedAt:  r.RequestedAt,
		DecidedAt:    r.DecidedAt,
		RejectReason: r.RejectReason,
		Version:      r.Version,
	}
	if r.ReceivedAmount != nil {
		v := int64(*r.ReceivedAmount)
		out.ReceivedAmount = &v
	}
	if r.ReceivedOn != nil {
		out.ReceivedOn = r.ReceivedOn.String()
	}
	return out
}

func toHTTPCreditBalance(b domain.CreditBalance) CreditBalance {
	return CreditBalance{
		Balance:         int64(b.Balance),
		Reserved:        int64(b.Reserved),
		Available:       int64(b.Available),
		LowBalanceAlert: int64(b.LowBalanceAlert),
		Low:             b.Low,
		Version:         b.Version,
	}
}

func toHTTPCreditEntry(e domain.CreditEntry) CreditEntry {
	return CreditEntry{
		ID:            e.ID,
		Kind:          e.Kind,
		Feature:       string(e.Feature),
		UnitID:        e.UnitID,
		Quantity:      e.Quantity,
		Amount:        int64(e.Amount),
		ReservationID: e.ReservationID,
		Source:        e.Source,
		SourceRef:     e.SourceRef,
		Reason:        e.Reason,
		CreatedAt:     e.CreatedAt,
	}
}

func mapTopUpError(err error) error {
	var vc domain.VersionConflictError
	switch {
	case errors.As(err, &vc):
		return &app.VersionConflict{
			ProblemDetails: app.ProblemDetails{
				Type:   problemPrefix + "version-conflict",
				Title:  "Data sudah berubah, muat ulang halaman",
				Status: nethttp.StatusPreconditionFailed,
				Detail: err.Error(),
			},
			CurrentVersion: vc.CurrentVersion,
		}
	case errors.Is(err, domain.ErrTooManyPendingTopUps):
		return namedProblem(nethttp.StatusConflict, "too-many-pending-topups", "Masih ada 3 pengajuan isi ulang yang menunggu verifikasi", err)
	case errors.Is(err, domain.ErrTopUpAlreadyDecided):
		return namedProblem(nethttp.StatusConflict, "topup-already-decided", "Pengajuan ini sudah diproses", err)
	case errors.Is(err, domain.ErrBankReferenceUsed):
		return namedProblem(nethttp.StatusConflict, "bank-reference-used", "Referensi transfer ini sudah dicatat", err)
	case errors.Is(err, domain.ErrAdjustmentExceedsAvailable):
		return namedProblem(nethttp.StatusUnprocessableEntity, "adjustment-exceeds-available", "Koreksi melebihi saldo yang tersedia", err)
	case errors.Is(err, domain.ErrKeyReused):
		return namedProblem(nethttp.StatusUnprocessableEntity, "idempotency-key-reused", "Kunci permintaan sudah digunakan", err)
	case errors.Is(err, domain.ErrFoundationNotFound):
		return namedProblem(nethttp.StatusNotFound, "foundation-not-found", "Yayasan tidak ditemukan", err)
	case errors.Is(err, domain.ErrTopUpRequestNotFound):
		return namedProblem(nethttp.StatusNotFound, "topup-request-not-found", "Pengajuan isi ulang tidak ditemukan", err)
	case errors.Is(err, domain.ErrInvalidCursor):
		return app.Problem(nethttp.StatusBadRequest, "Halaman daftar tidak dikenal, muat ulang daftarnya", err)
	case errors.Is(err, domain.ErrInvalidTopUp),
		errors.Is(err, domain.ErrInvalidAdjustment),
		errors.Is(err, domain.ErrInvalidAlert),
		errors.Is(err, domain.ErrInvalidFilter):
		return namedProblem(nethttp.StatusUnprocessableEntity, "validation-failed", "Data belum sesuai", err)
	case errors.Is(err, tenancy.ErrForbidden):
		return app.Problem(nethttp.StatusForbidden, "Anda tidak memiliki izin untuk tindakan ini", err)
	default:
		return err
	}
}
