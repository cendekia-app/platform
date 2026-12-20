package http

import (
	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/domain"
	"github.com/danielgtaylor/huma/v2"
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
	app.Stub[activationQuery, result[domain.ActivationRecordPage]](c, "console", "billing.activation_record.read", huma.Operation{
		OperationID: "listActivationRecords", Method: "GET", Path: "/console/activation-records", Summary: "List activation history", Description: "Newest creation time first, then descending ID.",
	})
	app.Stub[activationInput, result[domain.ActivationRecord]](c, "console", "billing.activation_record.create", huma.Operation{
		OperationID: "createActivationRecord", Method: "POST", Path: "/console/activation-records", Summary: "Record or correct an activation", Description: "Problems: completeness-below-threshold, savings-not-cleared, deployment-not-cleared, activation-exists, first-unit-not-proven, upload-not-found, idempotency-key-reused.",
		DefaultStatus: 201, Errors: []int{409}, RequestBody: &huma.RequestBody{Description: "Evidence for the activation or correction."},
	})
}
