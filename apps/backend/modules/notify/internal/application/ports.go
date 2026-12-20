package application

import (
	"context"
	"errors"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

var (
	ErrMissing   = errors.New("notification unavailable")
	ErrConflict  = errors.New("delivery-not-retryable")
	ErrLimit     = errors.New("retry budget exceeded")
	ErrCursor    = errors.New("invalid cursor")
	ErrSignature = errors.New("invalid signature")
)

type Filter struct {
	Limit                                     int32
	Cursor, Status, Template, Staff, From, To string
}

type Inbox interface {
	List(context.Context, Filter) (NotificationPage, error)
	Count(context.Context) (UnreadCount, error)
	Read(context.Context, value.ID) (Notification, error)
	ReadAll(context.Context, time.Time) (ReadAllResult, error)
	Deliveries(context.Context, Filter) (EmailDeliveryPage, error)
	Retry(context.Context, value.ID, string) (EmailDelivery, error)
	Receive(context.Context, []byte, string) error
}

type Email struct {
	UnitID, DeliveryID     value.ID
	Address, Subject, Text string
}

type ProviderEvent struct {
	UnitID, DeliveryID value.ID
	MessageID, Kind    string
}

type EmailSender interface {
	Send(context.Context, Email) (string, error)
	ParseEvents([]byte, string) ([]ProviderEvent, error)
}
