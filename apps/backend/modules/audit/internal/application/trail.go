package application

import (
	"context"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type Filter struct {
	From, To, Subject, Action, TargetType string
	Target, ID                            *value.ID
	Before                                int64
	Limit                                 int32
}

type Entry struct {
	ID                 value.ID
	Seq                int64
	At                 time.Time
	Actor              Actor
	Action, TargetType string
	TargetID           value.ID
	Changes            []Kept
	Note, Hash         string
}

type Break struct {
	ID, UnitID value.ID
	Kind       string
	Seq        int64
	Day        value.Date
	DetectedAt time.Time
}

type Status struct {
	Count    int64
	Verified *time.Time
	Digest   *value.Date
	Breaks   []Break
}

type Trail interface {
	Entries(context.Context, Filter) ([]Entry, error)
	Status(context.Context) (Status, error)
}
