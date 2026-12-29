package application

import (
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Notification is one inbox item of the signed-in staff member.
type Notification struct {
	ID        value.ID   `json:"id" format:"uuid" maxLength:"36"`
	Template  string     `json:"template" enum:"invitation,sign_in_reset,sign_in_moved,verification_pending,approval_requested,finance_status,weekly_report_ready,work_status,incident_notice"`
	Title     string     `json:"title" maxLength:"120" pattern:"^[^\\x00-\\x1f]*$" example:"2 serah terima menunggu verifikasi"`
	Body      string     `json:"body" maxLength:"500" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$"`
	LinkPath  *string    `json:"linkPath,omitempty" nullable:"false" maxLength:"200" pattern:"^/[A-Za-z0-9/_?=&.-]*$" doc:"Path in the web app." example:"/keuangan/serah-terima"`
	Status    string     `json:"status" enum:"unread,read"`
	CreatedAt time.Time  `json:"createdAt" format:"date-time" maxLength:"35"`
	ReadAt    *time.Time `json:"readAt,omitempty" nullable:"false" format:"date-time" maxLength:"35"`
	Version   int32      `json:"version" minimum:"1" maximum:"1000000"`
}

func (Notification) SchemaDescription() string { return "One inbox item." }

type NotificationPage struct {
	Items      []Notification `json:"items" maxItems:"200"`
	NextCursor *string        `json:"nextCursor,omitempty" maxLength:"200" nullable:"false" pattern:"^[A-Za-z0-9_-]+$"`
}

func (NotificationPage) SchemaDescription() string { return "Own inbox items, newest first." }

type UnreadCount struct {
	Unread int32 `json:"unread" minimum:"0" maximum:"1000000"`
}

func (UnreadCount) SchemaDescription() string { return "How many own inbox items are unread." }

type ReadAllRequest struct {
	Before time.Time `json:"before" format:"date-time" maxLength:"35" doc:"Marks read every own item created at or before this."`
}

func (ReadAllRequest) SchemaDescription() string { return "The cut-off for marking own items read." }

type ReadAllResult struct {
	Updated int32 `json:"updated" minimum:"0" maximum:"1000000"`
}

func (ReadAllResult) SchemaDescription() string { return "How many items were marked read." }

// EmailDelivery is one email to one recipient, with its provider status.
type EmailDelivery struct {
	ID               value.ID   `json:"id" format:"uuid" maxLength:"36"`
	Template         string     `json:"template" enum:"invitation,sign_in_reset,sign_in_moved,verification_pending,approval_requested,finance_status,weekly_report_ready,work_status,incident_notice"`
	RecipientStaffID *value.ID  `json:"recipientStaffId,omitempty" nullable:"false" format:"uuid" maxLength:"36"`
	MaskedAddress    string     `json:"maskedAddress" maxLength:"254" pattern:"^[^\\x00-\\x1f]*$" doc:"First character and domain only; empty for no_address." example:"s***@contoh.sch.id"`
	Status           string     `json:"status" enum:"queued,rate_limited,sent,delivered,bounced,complained,failed,suppressed,coalesced,no_address"`
	Attempts         int32      `json:"attempts" minimum:"0" maximum:"6"`
	ErrorCode        *string    `json:"errorCode,omitempty" nullable:"false" maxLength:"64" pattern:"^[a-z0-9_]+$"`
	QueuedAt         time.Time  `json:"queuedAt" format:"date-time" maxLength:"35"`
	SentAt           *time.Time `json:"sentAt,omitempty" nullable:"false" format:"date-time" maxLength:"35"`
	FinalAt          *time.Time `json:"finalAt,omitempty" nullable:"false" format:"date-time" maxLength:"35"`
	RetryOf          *value.ID  `json:"retryOf,omitempty" nullable:"false" format:"uuid" maxLength:"36"`
	Version          int32      `json:"version" minimum:"1" maximum:"1000000"`
}

func (EmailDelivery) SchemaDescription() string { return "One email to one recipient." }

type EmailDeliveryPage struct {
	Items      []EmailDelivery `json:"items" maxItems:"200"`
	NextCursor *string         `json:"nextCursor,omitempty" maxLength:"200" nullable:"false" pattern:"^[A-Za-z0-9_-]+$"`
}

func (EmailDeliveryPage) SchemaDescription() string {
	return "The unit's email deliveries, newest first."
}
