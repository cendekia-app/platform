package application

import (
	"context"
	"strings"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type Request struct {
	ID                                                  value.ID
	SubjectType                                         string
	SubjectID                                           value.ID
	RequesterRelation, Type, IdentityCheck, Description string
	ReceivedAt, DueAt                                   time.Time
	Status, Outcome                                     string
	ClosedAt                                            *time.Time
	Version                                             int32
}
type Requests interface {
	Receive(context.Context, string, Request) (Request, error)
	Move(context.Context, value.ID, string, string) (Request, error)
	ReadRequests(context.Context, Search, *value.ID) ([]Request, error)
}

func (r *Request) Receive(now time.Time, hours int) error {
	if r.ReceivedAt.After(now) || r.ReceivedAt.Before(now.Add(-7*24*time.Hour)) {
		return Invalid
	}
	if hours <= 0 || hours > int((time.Duration(1<<63-1))/time.Hour) {
		return Unavailable
	}
	r.DueAt = r.ReceivedAt.Add(time.Duration(hours) * time.Hour)
	r.Status = "received"
	return nil
}

func (r Request) CanMove(to, note string) bool {
	switch to {
	case "in_progress":
		return r.Status == "received"
	case "completed":
		return r.Status == "in_progress" && strings.TrimSpace(note) != ""
	case "refused":
		return (r.Status == "received" || r.Status == "in_progress") && strings.TrimSpace(note) != ""
	}
	return false
}
