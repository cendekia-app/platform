package application

import (
	"context"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type Notice struct {
	ID, FoundationID value.ID
	Version          int32
	EffectiveFrom    value.Date
	Title, Body      string
	PublishedAt      time.Time
}
type Purpose struct {
	ID                       value.ID
	Code, Title, Description string
	Active                   bool
}
type Search struct {
	Limit, Offset              int32
	Student, Guardian, Purpose string
	Latest                     bool
	Active                     *bool
	Status, Due                string
}
type Register interface {
	Current(context.Context) (Notice, error)
	Notices(context.Context, value.ID, Search) ([]Notice, error)
	Publish(context.Context, string, Notice) (Notice, error)
	AddPurpose(context.Context, string, value.ID, Purpose) (Purpose, error)
	FoundationPurposes(context.Context, value.ID, Search) ([]Purpose, error)
	Deactivate(context.Context, value.ID) (Purpose, error)
	Purposes(context.Context, Search) ([]Purpose, error)
	Decisions(context.Context, Search) ([]Decision, error)
}

const (
	Past           Problem = "effective-date-passed"
	Unprintable    Problem = "notice-not-printable"
	Missing        Problem = "no-notice"
	Foundation     Problem = "foundation-not-found"
	Taken          Problem = "purpose-code-taken"
	Disabled       Problem = "already-inactive"
	NotFound       Problem = "not-found"
	Replay         Problem = "idempotency-conflict"
	Invalid        Problem = "validation-failed"
	UnknownSubject Problem = "subject-not-found"
	Transition     Problem = "invalid-transition"
)
