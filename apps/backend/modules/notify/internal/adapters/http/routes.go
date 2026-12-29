// Package http exposes scoped notification reads and delivery controls.
package http

import (
	"context"
	"errors"
	"net/http"

	a "github.com/cendekia-app/platform/apps/backend/modules/notify/internal/application"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
)

type result[T any] struct{ Body T }

type CreationHeaders struct {
	Key string `header:"Idempotency-Key" required:"true" minLength:"1" maxLength:"64" pattern:"^[A-Za-z0-9_-]+$" doc:"One unique key per submission. Reuse it for retries."`
}

type Page struct {
	Limit  int32  `query:"limit" minimum:"1" maximum:"200" default:"50" doc:"Maximum records per page."`
	Cursor string `query:"cursor" maxLength:"200" pattern:"^[A-Za-z0-9_-]+$" doc:"Opaque token returned by the previous page."`
}

type listNotificationsInput struct {
	Page
	Status string `query:"status" enum:"unread,read" doc:"Only unread or only read items."`
}

type NotificationPath struct {
	NotificationID value.ID `path:"notificationId" format:"uuid" maxLength:"36" doc:"Notification ID."`
}

type readAllInput struct {
	Body a.ReadAllRequest
}

type listDeliveriesInput struct {
	Page
	Status           string `query:"status" enum:"queued,rate_limited,sent,delivered,bounced,complained,failed,suppressed,coalesced,no_address" doc:"Only deliveries in this status."`
	Template         string `query:"template" enum:"invitation,sign_in_reset,sign_in_moved,verification_pending,approval_requested,finance_status,weekly_report_ready,work_status,incident_notice" doc:"Only this template."`
	RecipientStaffID string `query:"recipientStaffId" format:"uuid" maxLength:"36" doc:"Only deliveries to this staff member."`
	QueuedFrom       string `query:"queuedFrom" format:"date-time" maxLength:"35" doc:"Only deliveries queued at or after this."`
	QueuedTo         string `query:"queuedTo" format:"date-time" maxLength:"35" doc:"Only deliveries queued before this."`
}

type retryInput struct {
	DeliveryID value.ID `path:"deliveryId" format:"uuid" maxLength:"36" doc:"Email delivery ID."`
	CreationHeaders
}

type providerEventsInput struct {
	Signature string `header:"Webhook-Signature" hidden:"true"`
	RawBody   []byte `contentType:"application/json"`
}

// providerEventsMaxBytes is the largest provider payload accepted (256 KiB).
const providerEventsMaxBytes = 256 << 10

type Handler struct {
	TrustedProxy bool
	BalancerIP   string
	Inbox        a.Inbox
	Clock        value.Clock
}

func respond[T any](body T, err error) (*result[T], error) {
	if err != nil {
		return nil, problem(err)
	}
	return &result[T]{Body: body}, nil
}

func problem(err error) error {
	status, code, title := 503, "service-unavailable", "Layanan belum tersedia"
	switch {
	case errors.Is(err, access.ErrForbidden):
		status, code, title = 403, "forbidden", "Anda tidak punya akses"
	case errors.Is(err, a.ErrMissing):
		status, code, title = 404, "not-found", "Notifikasi tidak ditemukan"
	case errors.Is(err, a.ErrConflict):
		status, code, title = 409, "delivery-not-retryable", "Email ini tidak dapat dikirim ulang"
	case errors.Is(err, a.ErrCursor):
		status, code, title = 422, "invalid-cursor", "Halaman tidak valid"
	case errors.Is(err, a.ErrLimit):
		status, code, title = 429, "rate-limited", "Coba lagi nanti"
	case errors.Is(err, a.ErrSignature):
		status, code, title = 401, "invalid-signature", "Tanda tangan tidak valid"
	}
	return &app.ProblemDetails{Type: "https://cendekia.app/problems/" + code, Title: title, Status: status}
}

func register[I, O any](h Handler, c app.Contracts, scope, permission string, op huma.Operation, fn func(context.Context, *I) (*O, error)) {
	if h.Inbox == nil {
		app.Stub[I, O](c, scope, permission, op)
		return
	}
	app.Handle(c, scope, permission, op, fn)
}

func (h Handler) RegisterContracts(c app.Contracts) {
	register[listNotificationsInput, result[a.NotificationPage]](h, c, "unit", "notify.notification.read", huma.Operation{
		OperationID: "listNotifications", Method: "GET", Path: "/notifications",
		Summary: "Daftar notifikasi saya", Description: "The signed-in staff member's inbox, newest first, then ID.",
	}, func(ctx context.Context, in *listNotificationsInput) (*result[a.NotificationPage], error) {
		return respond(h.Inbox.List(ctx, a.Filter{Limit: in.Limit, Cursor: in.Cursor, Status: in.Status}))
	})
	register[struct{}, result[a.UnreadCount]](h, c, "unit", "notify.notification.read", huma.Operation{
		OperationID: "countUnreadNotifications", Method: "GET", Path: "/notifications/unread-count",
		Summary: "Jumlah notifikasi belum dibaca", Description: "The bell's badge count.",
	}, func(ctx context.Context, in *struct{}) (*result[a.UnreadCount], error) {
		return respond(h.Inbox.Count(ctx))
	})
	register[NotificationPath, result[a.Notification]](h, c, "unit", "notify.notification.update", huma.Operation{
		OperationID: "readNotification", Method: "POST", Path: "/notifications/{notificationId}/read",
		Summary: "Tandai notifikasi sudah dibaca", Description: "Marks one own item read; reading it again changes nothing.",
	}, func(ctx context.Context, in *NotificationPath) (*result[a.Notification], error) {
		return respond(h.Inbox.Read(ctx, in.NotificationID))
	})
	register[readAllInput, result[a.ReadAllResult]](h, c, "unit", "notify.notification.update", huma.Operation{
		OperationID: "readAllNotifications", Method: "POST", Path: "/notifications/read-all",
		Summary: "Tandai semua notifikasi sudah dibaca", Description: "Marks read every own item created at or before the cut-off.",
		RequestBody: &huma.RequestBody{Description: "The cut-off time."},
	}, func(ctx context.Context, in *readAllInput) (*result[a.ReadAllResult], error) {
		return respond(h.Inbox.ReadAll(ctx, in.Body.Before))
	})
	register[listDeliveriesInput, result[a.EmailDeliveryPage]](h, c, "unit", "notify.delivery.read", huma.Operation{
		OperationID: "listEmailDeliveries", Method: "GET", Path: "/email-deliveries",
		Summary: "Daftar pengiriman email", Description: "The unit's deliveries, newest queued first, then ID.",
	}, func(ctx context.Context, in *listDeliveriesInput) (*result[a.EmailDeliveryPage], error) {
		return respond(h.Inbox.Deliveries(ctx, a.Filter{Limit: in.Limit, Cursor: in.Cursor, Status: in.Status, Template: in.Template, Staff: in.RecipientStaffID, From: in.QueuedFrom, To: in.QueuedTo}))
	})
	register[retryInput, result[a.EmailDelivery]](h, c, "unit", "notify.delivery.retry", huma.Operation{
		OperationID: "retryEmailDelivery", Method: "POST", Path: "/email-deliveries/{deliveryId}/retry",
		Summary: "Kirim ulang email", DefaultStatus: 201, Errors: []int{409},
		Description: "Queues a new delivery for a failed one, at most 10 a minute per user. Problems: delivery-not-retryable.",
	}, func(ctx context.Context, in *retryInput) (*result[a.EmailDelivery], error) {
		return respond(h.Inbox.Retry(ctx, in.DeliveryID, in.Key))
	})
	h.registerProviderEvents(c)
}

// registerProviderEvents documents the provider webhook. It has no user session or unit header: the adapter will
// verify the signature before selecting a unit.
func (h Handler) registerProviderEvents(c app.Contracts) {
	components := c.Global.OpenAPI().Components
	if components.SecuritySchemes == nil {
		components.SecuritySchemes = map[string]*huma.SecurityScheme{}
	}
	components.SecuritySchemes["providerSignature"] = &huma.SecurityScheme{
		Type: "apiKey", In: "header", Name: "Webhook-Signature",
		Description: "Signature over the raw event batch. The provider adapter verifies it in ST-17.3.",
	}
	huma.Register(c.Global, huma.Operation{
		Security:    []map[string][]string{{"providerSignature": {}}},
		OperationID: "receiveEmailProviderEvents", Method: "POST", Path: "/provider-events",
		Summary: "Terima kabar dari penyedia email", Tags: []string{"notify"}, DefaultStatus: 204,
		Description: "Delivery, bounce and complaint events from the email provider, at most 600 requests a minute " +
			"per source IP. The body is the provider's own format. Problems: invalid-signature.",
		MaxBodyBytes: providerEventsMaxBytes,
		Middlewares:  limitProvider(c.Global, h.Clock, h.TrustedProxy, h.BalancerIP),
		Extensions:   map[string]any{"x-scope": "provider", "x-permission": "notify.provider_event.receive"},
		Metadata:     map[string]any{app.Public: true, "permission": "notify.provider_event.receive"},
		Errors:       []int{400, 401, 413, 429, 501, 503},
		// The signature covers the raw bytes, and their shape belongs to the provider adapter.
		SkipValidateBody: true,
		RequestBody: &huma.RequestBody{
			Description: "The provider's signed event batch as raw bytes, at most 256 KiB.", Required: true,
		},
	}, func(ctx context.Context, in *providerEventsInput) (*struct{}, error) {
		if h.Inbox != nil {
			if err := h.Inbox.Receive(ctx, in.RawBody, in.Signature); err != nil {
				return nil, problem(err)
			}
			return nil, nil
		}
		return nil, &app.ProblemDetails{Type: "https://cendekia.app/problems/not-implemented", Title: "Fitur ini belum tersedia", Status: http.StatusNotImplemented}
	})
	// Huma documents raw bytes without a size; publish the same bound that MaxBodyBytes enforces.
	for _, item := range c.Global.OpenAPI().Paths {
		if item.Post != nil && item.Post.OperationID == "receiveEmailProviderEvents" {
			for _, media := range item.Post.RequestBody.Content {
				media.Schema.MaxLength = new(providerEventsMaxBytes)
			}
		}
	}
}
