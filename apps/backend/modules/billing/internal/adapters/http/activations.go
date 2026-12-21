package http

import (
	"context"
	"errors"
	"fmt"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/domain"
)

type activationQuery struct {
	PageParams
	FoundationID value.ID `query:"foundationId" format:"uuid" maxLength:"36" doc:"Only records of this foundation."`
}
type activationInput struct {
	CreationHeaders
	Body domain.CreateActivationRecordRequest
}

func (h *Console) registerActivations(c app.Contracts) {
	app.Handle(c, "console", "billing.activation_record.read", huma.Operation{
		OperationID: "listActivationRecords", Method: "GET", Path: "/console/activation-records", Summary: "List activation history", Description: "Newest creation time first, then descending ID.",
	}, h.listActivations)
	app.Handle(c, "console", "billing.activation_record.create", huma.Operation{
		OperationID: "createActivationRecord", Method: "POST", Path: "/console/activation-records", Summary: "Record or correct an activation", Description: "Problems: completeness-below-threshold, savings-not-cleared, deployment-not-cleared, activation-exists, first-unit-not-proven, upload-not-found, idempotency-key-reused.",
		DefaultStatus: 201, Errors: []int{409}, RequestBody: &huma.RequestBody{Description: "Evidence for the activation or correction."},
	}, h.createActivation)
}

func (h *Console) WithActivations(s *application.Activations) { h.activations = s }

func (h *Console) listActivations(ctx context.Context, in *activationQuery) (*result[domain.ActivationRecordPage], error) {
	if h.activations == nil {
		return nil, namedProblem(501, "not-implemented", "Fitur ini belum tersedia", nil)
	}
	page, err := h.activations.Store.List(consoleContext(ctx), in.FoundationID, in.Cursor, int(in.Limit))
	if err != nil {
		return nil, activationProblem(err)
	}
	return &result[domain.ActivationRecordPage]{Body: page}, nil
}

type activationResponse struct {
	IdempotentReplayed string `header:"Idempotent-Replayed" enum:"true" doc:"True when returning a stored response."`
	Body               domain.ActivationRecord
}

func (h *Console) createActivation(ctx context.Context, in *activationInput) (*activationResponse, error) {
	if h.activations == nil {
		return nil, namedProblem(501, "not-implemented", "Fitur ini belum tersedia", nil)
	}
	sub, _ := tenancy.SubjectFrom(ctx)
	actor, err := value.ParseID(sub)
	if err != nil {
		return nil, namedProblem(403, "forbidden", "Anda tidak punya akses", nil)
	}
	r, replayed, err := h.activations.Create(consoleContext(ctx), actor, in.Key, in.Body)
	if err != nil {
		return nil, activationProblem(err)
	}
	out := &activationResponse{Body: r}
	if replayed {
		out.IdempotentReplayed = "true"
	}
	return out, nil
}

func activationProblem(err error) error {
	var counts *domain.Incomplete
	switch {
	case errors.As(err, &counts):
		return namedProblem(422, "completeness-below-threshold", "Kelengkapan data belum mencapai 95%", fmt.Errorf("siswa %d, rombel %d (basis poin)", counts.Students, counts.Groups))
	case errors.Is(err, domain.ErrRegional):
		return namedProblem(409, "savings-not-cleared", "Pemeriksaan aturan daerah belum memenuhi syarat", nil)
	case errors.Is(err, domain.ErrDeployment):
		return namedProblem(409, "deployment-not-cleared", "Bukti persetujuan layanan belum lengkap", nil)
	case errors.Is(err, domain.ErrActivationExists):
		return namedProblem(409, "activation-exists", "Satuan pendidikan ini sudah memiliki berita acara aktivasi", nil)
	case errors.Is(err, domain.ErrFirstUnit):
		return namedProblem(422, "first-unit-not-proven", "Satuan pertama belum melewati satu minggu bersih", nil)
	case errors.Is(err, domain.ErrEvidence):
		return namedProblem(422, "upload-not-found", "Dokumen belum terunggah", nil)
	case errors.Is(err, domain.ErrActivationKey):
		return namedProblem(422, "idempotency-key-reused", "Kunci permintaan sudah digunakan", nil)
	case errors.Is(err, domain.ErrBackdatedCorrection):
		return namedProblem(422, "validation-error", "Tanggal aktivasi tidak boleh mendahului tanggal sebelumnya", nil)
	case errors.Is(err, domain.ErrInvalidCursor), errors.Is(err, domain.ErrInvalidActivation):
		return namedProblem(422, "validation-error", "Periksa satuan pendidikan, tanggal aktivasi, dan alasan", nil)
	default:
		return namedProblem(503, "service-unavailable", "Pemeriksaan aktivasi belum tersedia", nil)
	}
}
