// Package http is notify's HTTP adapter. The operations are contract stubs until their stories land; each returns
// 501 behind its permission, and the provider webhook returns 501 to everyone.
package http

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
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
	Body ReadAllRequest
}

type listDeliveriesInput struct {
	Page
	Status           string `query:"status" enum:"queued,rate_limited,sent,delivered,bounced,complained,failed,suppressed,coalesced,no_address" doc:"Only deliveries in this status."`
	Template         string `query:"template" enum:"invitation,sign_in_reset,verification_pending,approval_requested,finance_status,weekly_report_ready,work_status,incident_notice" doc:"Only this template."`
	RecipientStaffID string `query:"recipientStaffId" format:"uuid" maxLength:"36" doc:"Only deliveries to this staff member."`
	QueuedFrom       string `query:"queuedFrom" format:"date-time" maxLength:"35" doc:"Only deliveries queued at or after this."`
	QueuedTo         string `query:"queuedTo" format:"date-time" maxLength:"35" doc:"Only deliveries queued before this."`
}

type retryInput struct {
	DeliveryID value.ID `path:"deliveryId" format:"uuid" maxLength:"36" doc:"Email delivery ID."`
	CreationHeaders
}

type providerEventsInput struct {
	RawBody []byte `contentType:"application/json"`
}

// providerEventsMaxBytes is the largest provider payload accepted (256 KiB).
const providerEventsMaxBytes = 256 << 10

// RegisterContracts describes the notify operations without enabling them.
func RegisterContracts(c app.Contracts) {
	app.Stub[listNotificationsInput, result[NotificationPage]](c, "unit", "notify.notification.read", huma.Operation{
		OperationID: "listNotifications", Method: "GET", Path: "/notifications",
		Summary: "Daftar notifikasi saya", Description: "The signed-in staff member's inbox, newest first, then ID.",
	})
	app.Stub[struct{}, result[UnreadCount]](c, "unit", "notify.notification.read", huma.Operation{
		OperationID: "countUnreadNotifications", Method: "GET", Path: "/notifications/unread-count",
		Summary: "Jumlah notifikasi belum dibaca", Description: "The bell's badge count.",
	})
	app.Stub[NotificationPath, result[Notification]](c, "unit", "notify.notification.update", huma.Operation{
		OperationID: "readNotification", Method: "POST", Path: "/notifications/{notificationId}/read",
		Summary: "Tandai notifikasi sudah dibaca", Description: "Marks one own item read; reading it again changes nothing.",
	})
	app.Stub[readAllInput, result[ReadAllResult]](c, "unit", "notify.notification.update", huma.Operation{
		OperationID: "readAllNotifications", Method: "POST", Path: "/notifications/read-all",
		Summary: "Tandai semua notifikasi sudah dibaca", Description: "Marks read every own item created at or before the cut-off.",
		RequestBody: &huma.RequestBody{Description: "The cut-off time."},
	})
	app.Stub[listDeliveriesInput, result[EmailDeliveryPage]](c, "unit", "notify.delivery.read", huma.Operation{
		OperationID: "listEmailDeliveries", Method: "GET", Path: "/email-deliveries",
		Summary: "Daftar pengiriman email", Description: "The unit's deliveries, newest queued first, then ID.",
	})
	app.Stub[retryInput, result[EmailDelivery]](c, "unit", "notify.delivery.retry", huma.Operation{
		OperationID: "retryEmailDelivery", Method: "POST", Path: "/email-deliveries/{deliveryId}/retry",
		Summary: "Kirim ulang email", DefaultStatus: 201, Errors: []int{409},
		Description: "Queues a new delivery for a failed one, at most 10 a minute per user. Problems: delivery-not-retryable.",
	})
	registerProviderEvents(c)
}

// registerProviderEvents documents the provider webhook. It has no user session or unit header: the adapter will
// verify the provider's signature (ST-17.3), so the stub answers 501 to every caller.
func registerProviderEvents(c app.Contracts) {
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
		Extensions:   map[string]any{"x-scope": "provider", "x-permission": "notify.provider_event.receive"},
		Metadata:     map[string]any{app.Public: true, "permission": "notify.provider_event.receive"},
		Errors:       []int{400, 401, 413, 429, 501, 503},
		// The signature covers the raw bytes, and their shape belongs to the provider adapter.
		SkipValidateBody: true,
		RequestBody: &huma.RequestBody{
			Description: "The provider's signed event batch as raw bytes, at most 256 KiB.", Required: true,
		},
	}, func(context.Context, *providerEventsInput) (*struct{}, error) {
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
