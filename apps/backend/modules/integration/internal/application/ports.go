// Package application runs the use cases of spec 0058: a school decides who may read it, a key reads, and messages leave.
package application

import (
	"context"
	"encoding/json"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/integration/internal/domain"
)

// Person is a signed-in staff member of a school that uses integrations.
type Person struct {
	d.Step
	Today value.Date
}

// Desk knows the school of the request. Caller returns ErrOff while the school has no integrations.
type Desk interface {
	Caller(ctx context.Context) (Person, error)
	Names(ctx context.Context, staff []value.ID) (map[value.ID]string, error)
}

// Secrets keeps the signing secret of a webhook unreadable in the database.
type Secrets interface {
	Seal(ctx context.Context, webhook value.ID, secret string) (Sealed, error)
	Open(ctx context.Context, webhook value.ID, sealed Sealed) (string, error)
}

// Sealed is an encrypted secret with the version of the key that opens it.
type Sealed struct {
	Text    []byte
	Version int16
}

// Change is a write as the audit log names it. Its fields hold no secret.
type Change struct {
	Action, Target string
	ID             value.ID
	Fields         map[string]any
}

// Session is one transaction in the school of the request.
type Session interface {
	Keys(ctx context.Context) ([]d.Key, error)
	// Key holds a key until the transaction ends. It returns ErrNotFound for an unknown one.
	Key(ctx context.Context, id value.ID) (d.Key, error)
	// AddKey returns the key this submission made before, if any.
	AddKey(ctx context.Context, k d.Key, submission string) (*d.Key, error)
	SaveKey(ctx context.Context, k d.Key) error
	Calls(ctx context.Context, key value.ID) ([]d.Call, error)

	Webhooks(ctx context.Context) ([]d.Webhook, error)
	Webhook(ctx context.Context, id value.ID) (d.Webhook, Sealed, error)
	// AddWebhook returns the webhook this submission made before, if any.
	AddWebhook(ctx context.Context, w d.Webhook, s Sealed, submission string) (*d.Webhook, error)
	SaveWebhook(ctx context.Context, w d.Webhook) error
	Deliveries(ctx context.Context, webhook value.ID) ([]d.Delivery, error)
	AddDelivery(ctx context.Context, x d.Delivery) error
	Record(ctx context.Context, c Change) error
}

type Store interface {
	Within(ctx context.Context, write bool, fn func(Session) error) error
}

// Keyring finds keys for requests without a session. Find sees the one key with the digest, whatever its school.
type Keyring interface {
	Find(ctx context.Context, digest d.Digest) (d.Key, error)
	// Used logs a call and the day of last use.
	Used(ctx context.Context, k d.Key, c d.Call, on value.Date) error
}

// Records are what the open API reads. A live key gets the school's own, a test key the sample.
type Records interface {
	School(ctx context.Context) (d.School, error)
	ClassGroups(ctx context.Context) ([]d.ClassGroup, error)
	SchoolDays(ctx context.Context, p d.Period) (d.SchoolDays, error)
	Students(ctx context.Context, class value.ID) ([]d.Student, error)
	Absences(ctx context.Context, class value.ID, p d.Period) ([]d.Absence, error)
}

// Switch tells whether a school uses integrations, and puts a read of that school in the context.
type Switch interface {
	On(ctx context.Context, unit value.ID) (bool, error)
	Reading(ctx context.Context, k d.Key) context.Context
}

// Due is a delivery whose time has come, with its school.
type Due struct{ Unit, Webhook, ID value.ID }

// Parcel is a claimed delivery with everything needed to send it.
type Parcel struct {
	Delivery d.Delivery
	Address  string
	Secret   Sealed
}

// Outbox keeps the messages that wait.
type Outbox interface {
	// Due returns at most one delivery per webhook, the oldest, and none of the busy webhooks.
	Due(ctx context.Context, now time.Time, busy []value.ID, limit int) ([]Due, error)
	// Claim hides a delivery from other workers until the time given. It returns ErrNotFound when another one was first.
	Claim(ctx context.Context, due Due, now, until time.Time) (Parcel, error)
	// Settle stores the answer. A delivery that failed for good stops its webhook.
	Settle(ctx context.Context, unit value.ID, x d.Delivery) error
	Prune(ctx context.Context) error
}

// Carrier brings a signed message to an address and returns the HTTP status, or 0 without an answer.
type Carrier interface {
	Post(ctx context.Context, address string, m Message) int32
}

// Message is what goes over the wire.
type Message struct {
	ID, Signature string
	At            time.Time
	Body          json.RawMessage
}
