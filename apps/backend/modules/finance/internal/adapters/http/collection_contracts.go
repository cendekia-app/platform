package http

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

type childBillsInput struct {
	Cursor string `query:"cursor" maxLength:"36" pattern:"^[A-Fa-f0-9-]+$"`
}
type instructionInput struct {
	SubmissionKey
	Body a.CollectionRequest
}
type getInstructionInput struct {
	ID value.ID `path:"collectionInstructionId" format:"uuid" maxLength:"36"`
}
type gatewayEventInput struct {
	Binding   value.ID `path:"collectionBindingId" format:"uuid" maxLength:"36"`
	Signature string   `header:"Webhook-Signature" hidden:"true"`
	RawBody   []byte   `contentType:"application/json"`
}

func (h *Savings) registerCollections(c app.Contracts) {
	familyOperation(h, c, "finance.guardian_fee_invoice.read", huma.Operation{
		OperationID: "getChildBills", Method: "GET", Path: "/family/bills", Summary: "Tagihan anak saya", Description: "The selected child's bills and most recent payment instructions. Each read is audited."}, func(ctx context.Context, in *childBillsInput) (a.ChildBills, error) {
		return h.Collections.Bills(ctx, in.Cursor)
	})
	familyOperation(h, c, "finance.collection_instruction.create", huma.Operation{
		OperationID: "createCollectionInstruction", Method: "POST", Path: "/collection-instructions", DefaultStatus: 201, Summary: "Minta petunjuk pembayaran", Description: "Issue an invoice-specific VA or QR for the selected child. Reuse the key after a lost response. Problems: fee-not-authorised, idempotency-conflict.", Errors: []int{409, 412}}, func(ctx context.Context, in *instructionInput) (a.CollectionInstruction, error) {
		return h.Collections.Create(ctx, in.Body, in.IdempotencyKey)
	})
	familyOperation(h, c, "finance.collection_instruction.read", huma.Operation{
		OperationID: "getCollectionInstruction", Method: "GET", Path: "/collection-instructions/{collectionInstructionId}", Summary: "Periksa pembayaran", Description: "Read current status, an unexpired instrument or the child's numbered receipt."}, func(ctx context.Context, in *getInstructionInput) (a.CollectionInstruction, error) {
		return h.Collections.Get(ctx, in.ID)
	})
	feeOperation[a.GatewayQuery, a.GatewayPage](h, c, "finance.gateway_payment.read", huma.Operation{
		OperationID: "listGatewayPayments", Method: "GET", Path: "/gateway-payments", Summary: "Lihat pembayaran daring", Description: "List verified receipts and unapplied amounts in this school, without payment credentials.", DefaultStatus: 200})
	h.registerSettlements(c)
	if c.Global != nil {
		h.registerGatewayEvents(c.Global)
	}
}

func (h *Savings) registerGatewayEvents(api huma.API) {
	components := api.OpenAPI().Components
	if components.SecuritySchemes == nil {
		components.SecuritySchemes = map[string]*huma.SecurityScheme{}
	}
	components.SecuritySchemes["collectionSignature"] = &huma.SecurityScheme{Type: "apiKey", In: "header", Name: "Webhook-Signature", Description: "Provider signature over the unchanged event bytes."}
	const perm = "finance.gateway_event.receive"
	event := &huma.RequestBody{Description: "The signed event, at most 8 KiB.", Required: true}
	huma.Register(api, huma.Operation{
		OperationID: "receiveCollectionWebhook", Method: "POST", Path: "/gateway-webhooks/{collectionBindingId}", Summary: "Terima laporan pembayaran", Tags: []string{"finance"},
		Security: []map[string][]string{{"collectionSignature": {}}}, DefaultStatus: 204, MaxBodyBytes: 8192,
		Description: "Verify a signed event before entering the merchant's unit. Respond only after commit. Problems: invalid-signature.",
		Extensions:  map[string]any{"x-scope": "provider", "x-permission": perm}, Metadata: map[string]any{app.Public: true, "permission": perm},
		SkipValidateBody: true, RequestBody: event, Errors: []int{400, 401, 413, 422, 429, 501, 503},
	}, h.receiveCollectionWebhook)
	event.Content["application/json"].Schema = &huma.Schema{Type: "object", AdditionalProperties: false, Description: "The event of the provider, read only after its signature is checked."} // Huma documents a raw body as a file.
}

func (h *Savings) receiveCollectionWebhook(ctx context.Context, in *gatewayEventInput) (*struct{}, error) {
	if h.Collections != nil {
		if err := h.Collections.Receive(ctx, in.Binding, in.RawBody, in.Signature); err != nil {
			return nil, feeProblem(err)
		}
		return nil, nil
	}
	return nil, &app.ProblemDetails{Type: "https://cendekia.app/problems/not-implemented", Title: "Fitur ini belum tersedia", Status: 501}
}

func familyOperation[I, O any](h *Savings, c app.Contracts, permission string, op huma.Operation, fn func(context.Context, *I) (O, error)) {
	if h.Collections == nil {
		app.Stub[I, app.PrivateBody[O]](c, app.ChildScope, permission, op)
		return
	}
	app.Handle(c, app.ChildScope, permission, op, func(ctx context.Context, in *I) (*app.PrivateBody[O], error) {
		out, err := fn(ctx, in)
		if err != nil {
			return nil, feeProblem(err)
		}
		return app.Private(out), nil
	})
}
