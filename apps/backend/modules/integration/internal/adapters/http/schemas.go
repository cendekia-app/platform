package http

import (
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/integration/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/integration/internal/domain"
)

// The names below are those of the published schemas.
//
//nolint:revive // ApiKey reads better in a schema than APIKey, which generators turn into aPIKey
type (
	NewApiKey struct {
		Receiver  string     `json:"receiver" minLength:"1" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" doc:"The organisation or system that reads."`
		Purpose   string     `json:"purpose" minLength:"1" maxLength:"300" pattern:"^[^\\x00-\\x1f]*$" doc:"What the data is for."`
		Data      []string   `json:"data" minItems:"1" maxItems:"3" enum:"classes,students,attendance" maxLength:"10" doc:"classes: the school, its classes and school days. students: name, school number and status per class. attendance: days away per student."`
		Test      bool       `json:"test" doc:"A test key reads a made-up school and needs no approval."`
		ExpiresOn value.Date `json:"expiresOn" format:"date" maxLength:"10" doc:"The last day it works, at most 366 days from today."`
	}
	ApiKey struct {
		ID value.ID `json:"id" format:"uuid" maxLength:"36"`
		NewApiKey
		Tail       string      `json:"tail" maxLength:"4" pattern:"^[A-Za-z0-9_-]{4}$" doc:"The last characters, to recognise the key by."`
		State      string      `json:"state" enum:"waiting,active,expired,ended" maxLength:"7"`
		Mine       bool        `json:"mine" doc:"The reader asked for it and so cannot approve it."`
		AskedBy    string      `json:"askedBy" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Empty for somebody without a staff record."`
		AskedAt    time.Time   `json:"askedAt" format:"date-time"`
		ApprovedBy string      `json:"approvedBy" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Empty while nobody approved it."`
		ApprovedAt *time.Time  `json:"approvedAt,omitempty" format:"date-time"`
		EndedAt    *time.Time  `json:"endedAt,omitempty" format:"date-time" doc:"When somebody ended the key or refused the request."`
		LastUsedOn *value.Date `json:"lastUsedOn,omitempty" format:"date" maxLength:"10"`
	}
	ApiKeyList struct {
		Items []ApiKey `json:"items" maxItems:"200"`
	}
	IssuedApiKey struct {
		Key    ApiKey `json:"key"`
		Secret string `json:"secret" maxLength:"52" pattern:"^cdk_(live|test)_[A-Za-z0-9_-]{43}$" doc:"The key itself. Nobody can read it again."`
	}
	ApiCall struct {
		At           time.Time `json:"at" format:"date-time"`
		Operation    string    `json:"operation" maxLength:"60" pattern:"^[A-Za-z]+$"`
		Status       int32     `json:"status" minimum:"100" maximum:"599"`
		Milliseconds int32     `json:"milliseconds" minimum:"0" maximum:"2147483647"`
	}
	ApiCallList struct {
		Items []ApiCall `json:"items" maxItems:"100"`
	}
)

type (
	NewWebhook struct {
		Address string   `json:"address" minLength:"1" maxLength:"500" pattern:"^[^\\x00-\\x20]*$" doc:"A public https address on the standard port."`
		Events  []string `json:"events" minItems:"1" maxItems:"3" enum:"student.created,student.status_changed,student.class_changed" maxLength:"22"`
	}
	Webhook struct {
		ID value.ID `json:"id" format:"uuid" maxLength:"36"`
		NewWebhook
		On        bool      `json:"on"`
		Failed    bool      `json:"failed" doc:"Stopped by itself after the last try of a message failed."`
		Retrying  bool      `json:"retrying" doc:"A message failed and waits for its next try."`
		CreatedAt time.Time `json:"createdAt" format:"date-time"`
	}
	WebhookList struct {
		Items []Webhook `json:"items" maxItems:"5"`
	}
	IssuedWebhook struct {
		Webhook Webhook `json:"webhook"`
		Secret  string  `json:"secret" maxLength:"50" pattern:"^whsec_[A-Za-z0-9+/=]{44}$" doc:"The secret that signs every message."`
	}
	WebhookSwitch struct {
		On bool `json:"on"`
	}
	WebhookDelivery struct {
		ID        string     `json:"id" maxLength:"36" pattern:"^msg_[0-9a-f]{32}$" doc:"The ID the receiver sees."`
		Event     string     `json:"event" enum:"student.created,student.status_changed,student.class_changed,webhook.test" maxLength:"22"`
		CreatedAt time.Time  `json:"createdAt" format:"date-time"`
		Outcome   string     `json:"outcome" enum:"pending,delivered,failed" maxLength:"9"`
		Attempts  int32      `json:"attempts" minimum:"0" maximum:"8"`
		Status    int32      `json:"status" minimum:"0" maximum:"999" doc:"The last HTTP status, 0 without an answer."`
		NextAt    *time.Time `json:"nextAt,omitempty" format:"date-time" doc:"The next try, while pending."`
	}
	WebhookDeliveryList struct {
		Items []WebhookDelivery `json:"items" maxItems:"50"`
	}
)

func (NewApiKey) SchemaDescription() string { return "A request for a key." }
func (ApiKey) SchemaDescription() string {
	return "A key as the school sees it, without the key itself."
}
func (ApiKeyList) SchemaDescription() string          { return "The keys of a school." }
func (IssuedApiKey) SchemaDescription() string        { return "A new key." }
func (ApiCall) SchemaDescription() string             { return "One request with a key." }
func (ApiCallList) SchemaDescription() string         { return "The last requests with a key." }
func (NewWebhook) SchemaDescription() string          { return "An address and the events it wants." }
func (Webhook) SchemaDescription() string             { return "An address that gets messages." }
func (WebhookList) SchemaDescription() string         { return "The addresses of a school." }
func (IssuedWebhook) SchemaDescription() string       { return "A new address with its signing secret." }
func (WebhookSwitch) SchemaDescription() string       { return "Whether messages go out." }
func (WebhookDelivery) SchemaDescription() string     { return "One message to one address." }
func (WebhookDeliveryList) SchemaDescription() string { return "The last messages to an address." }

func (f NewApiKey) key() domain.Key {
	return domain.Key{Receiver: f.Receiver, Purpose: f.Purpose, Test: f.Test, ExpiresOn: f.ExpiresOn, Data: each(f.Data, func(s string) domain.Data { return domain.Data(s) })}
}

func keyBody(k application.KeyView) ApiKey {
	out := ApiKey{ID: k.ID, NewApiKey: NewApiKey{Receiver: k.Receiver, Purpose: k.Purpose, Test: k.Test, ExpiresOn: k.ExpiresOn, Data: each(k.Data, func(d domain.Data) string { return string(d) })},
		Tail: k.Tail, State: string(k.State), Mine: k.Mine, AskedBy: k.Asker, AskedAt: k.Asked.At, ApprovedBy: k.Approver, LastUsedOn: k.LastUsedOn}
	if k.Approved != nil {
		out.ApprovedAt = &k.Approved.At
	}
	if k.Ended != nil {
		out.EndedAt = &k.Ended.At
	}
	return out
}

func issuedKey(k application.NewKey) IssuedApiKey { return IssuedApiKey{keyBody(k.KeyView), k.Secret} }

func (f NewWebhook) webhook() domain.Webhook {
	return domain.Webhook{Address: f.Address, Events: each(f.Events, func(s string) domain.EventType { return domain.EventType(s) })}
}

func webhookBody(w domain.Webhook) Webhook {
	return Webhook{ID: w.ID, NewWebhook: NewWebhook{w.Address, each(w.Events, func(e domain.EventType) string { return string(e) })}, On: w.On, Failed: w.Failed, Retrying: w.Retrying, CreatedAt: w.CreatedAt}
}

func issuedWebhook(w application.NewWebhook) IssuedWebhook {
	return IssuedWebhook{webhookBody(w.Webhook), w.Secret}
}

func deliveryBody(x domain.Delivery) WebhookDelivery {
	out := WebhookDelivery{ID: x.MessageID(), Event: string(x.Type), CreatedAt: x.CreatedAt, Outcome: string(x.Outcome), Attempts: x.Attempts, Status: x.Status}
	if x.Outcome == domain.Pending {
		out.NextAt = &x.NextAt
	}
	return out
}
