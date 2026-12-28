// Package http binds keys and webhooks to a school's staff, and the open API to whoever holds a key.
package http

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/integration/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/integration/internal/domain"
)

// Handler serves both sides. It has no services until the module has a database.
type Handler struct {
	service *application.Service
	reader  *application.Reader
	limits  limits
}

// NewHandler returns the module's handler.
func NewHandler(s *application.Service, r *application.Reader) Handler {
	return Handler{service: s, reader: r, limits: newLimits()}
}

type ApiKeyPath struct { //nolint:revive // the name in the published schema
	ID value.ID `path:"keyId" format:"uuid" maxLength:"36" doc:"Key ID."`
}

type WebhookPath struct {
	ID value.ID `path:"webhookId" format:"uuid" maxLength:"36" doc:"Webhook ID."`
}

type (
	createKeyInput struct {
		app.OnceKey
		Body NewApiKey
	}
	createWebhookInput struct {
		app.OnceKey
		Body NewWebhook
	}
	switchWebhookInput struct {
		WebhookPath
		Body WebhookSwitch
	}
)

// Routes describes the module's operations.
func (h Handler) Routes() app.Routes {
	return app.Routes{Module: "integration", Title: "Cendekia Integration API", Description: "The keys and webhooks of a school, and the open API those keys read.", WriteConventions: true,
		Tags: []*huma.Tag{{Name: "integration", Description: "Open API and webhooks."}}, Contracts: h.contracts}
}

const (
	reads   = "Problems: integration-off, integration-unavailable"
	creates = reads + ", integration-full, idempotency-key-reused"
	oneKey  = "/keys/{keyId}"
	oneHook = "/webhooks/{webhookId}"
)

func form(what string) *huma.RequestBody { return &huma.RequestBody{Description: what} }

func (h Handler) contracts(c app.Contracts) {
	h.keyContracts(c)
	h.webhookContracts(c)
	h.openContracts(c)
}

func (h Handler) keyContracts(c app.Contracts) {
	app.Handle(c, "unit", "integration.key.read", huma.Operation{
		OperationID: "listApiKeys", Method: "GET", Path: "/keys", Summary: "List the keys of the school", Description: "Newest first, without the keys themselves. " + reads + ".", Errors: []int{409},
	}, func(ctx context.Context, _ *struct{}) (*app.PrivateBody[ApiKeyList], error) {
		return private(h, func() ([]application.KeyView, error) { return h.service.Keys(ctx) }, func(all []application.KeyView) ApiKeyList { return ApiKeyList{each(all, keyBody)} })
	})
	app.Handle(c, "unit", "integration.key.create", huma.Operation{
		OperationID: "createApiKey", Method: "POST", Path: "/keys", Summary: "Ask for a key", DefaultStatus: 201, RequestBody: form("Who reads what, why and until when."),
		Description: "Shows the key once. A live key works after somebody else approved it. A retry returns a new key for the same request. " + creates + ".", Errors: []int{409},
	}, func(ctx context.Context, in *createKeyInput) (*app.CreatedBody[IssuedApiKey], error) {
		return created(h, func() (application.NewKey, bool, error) { return h.service.AddKey(ctx, in.Key, in.Body.key()) }, issuedKey)
	})
	app.Handle(c, "unit", "integration.key.approve", huma.Operation{
		OperationID: "approveApiKey", Method: "POST", Path: oneKey + "/approve", Summary: "Let a key work", Description: "Not for the person who asked for it. " + reads + ", key-state, same-person, not-found.", Errors: []int{409},
	}, func(ctx context.Context, in *ApiKeyPath) (*app.PrivateBody[ApiKey], error) {
		return private(h, func() (application.KeyView, error) { return h.service.ApproveKey(ctx, in.ID) }, keyBody)
	})
	app.Handle(c, "unit", "integration.key.revoke", huma.Operation{
		OperationID: "revokeApiKey", Method: "POST", Path: oneKey + "/revoke", Summary: "End a key or refuse a request", Description: "The next request with it is refused, for good. " + reads + ", key-state, not-found.", Errors: []int{409},
	}, func(ctx context.Context, in *ApiKeyPath) (*app.PrivateBody[ApiKey], error) {
		return private(h, func() (application.KeyView, error) { return h.service.EndKey(ctx, in.ID) }, keyBody)
	})
	app.Handle(c, "unit", "integration.key.read", huma.Operation{
		OperationID: "listApiCalls", Method: "GET", Path: oneKey + "/calls", Summary: "Read what a key did", Description: "The last 100 requests of 30 days, newest first, without what was read. " + reads + ", not-found.", Errors: []int{409},
	}, func(ctx context.Context, in *ApiKeyPath) (*app.PrivateBody[ApiCallList], error) {
		return private(h, func() ([]domain.Call, error) { return h.service.Calls(ctx, in.ID) }, func(all []domain.Call) ApiCallList {
			return ApiCallList{each(all, func(c domain.Call) ApiCall { return ApiCall{c.At, c.Operation, c.Status, c.Milliseconds} })}
		})
	})
}

func (h Handler) webhookContracts(c app.Contracts) {
	app.Handle(c, "unit", "integration.webhook.read", huma.Operation{
		OperationID: "listWebhooks", Method: "GET", Path: "/webhooks", Summary: "List the addresses that get messages", Description: "Newest first. " + reads + ".", Errors: []int{409},
	}, func(ctx context.Context, _ *struct{}) (*app.PrivateBody[WebhookList], error) {
		return private(h, func() ([]domain.Webhook, error) { return h.service.Webhooks(ctx) }, func(all []domain.Webhook) WebhookList { return WebhookList{each(all, webhookBody)} })
	})
	app.Handle(c, "unit", "integration.webhook.create", huma.Operation{
		OperationID: "createWebhook", Method: "POST", Path: "/webhooks", Summary: "Add an address", DefaultStatus: 201, RequestBody: form("The address and the events it wants."),
		Description: "Shows the signing secret once. " + creates + ", address-forbidden.", Errors: []int{409},
	}, func(ctx context.Context, in *createWebhookInput) (*app.CreatedBody[IssuedWebhook], error) {
		return created(h, func() (application.NewWebhook, bool, error) {
			return h.service.AddWebhook(ctx, in.Key, in.Body.webhook())
		}, issuedWebhook)
	})
	app.Handle(c, "unit", "integration.webhook.update", huma.Operation{
		OperationID: "switchWebhook", Method: "POST", Path: oneHook + "/switch", Summary: "Start or stop an address", RequestBody: form("Whether messages go out."),
		Description: "Messages that waited go when it starts again. " + reads + ", not-found.", Errors: []int{409},
	}, func(ctx context.Context, in *switchWebhookInput) (*app.PrivateBody[Webhook], error) {
		return private(h, func() (domain.Webhook, error) { return h.service.SwitchWebhook(ctx, in.ID, in.Body.On) }, webhookBody)
	})
	app.Handle(c, "unit", "integration.webhook.update", huma.Operation{
		OperationID: "testWebhook", Method: "POST", Path: oneHook + "/test", Summary: "Send a message without data", Description: "It is tried once. " + reads + ", webhook-stopped, not-found.", Errors: []int{409},
	}, func(ctx context.Context, in *WebhookPath) (*app.PrivateBody[WebhookDelivery], error) {
		return private(h, func() (domain.Delivery, error) { return h.service.TestWebhook(ctx, in.ID) }, deliveryBody)
	})
	app.Handle(c, "unit", "integration.webhook.read", huma.Operation{
		OperationID: "listWebhookDeliveries", Method: "GET", Path: oneHook + "/deliveries", Summary: "Read the last messages", Description: "The last 50 of 30 days, newest first. " + reads + ", not-found.", Errors: []int{409},
	}, func(ctx context.Context, in *WebhookPath) (*app.PrivateBody[WebhookDeliveryList], error) {
		return private(h, func() ([]domain.Delivery, error) { return h.service.Deliveries(ctx, in.ID) }, func(all []domain.Delivery) WebhookDeliveryList { return WebhookDeliveryList{each(all, deliveryBody)} })
	})
}
