package application

import (
	"context"
	"errors"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

var (
	ErrNotReady   = errors.New("import-not-ready")
	ErrInProgress = errors.New("import-in-progress")
	ErrExpired    = errors.New("import-expired")
	ErrWarnings   = errors.New("warnings-not-acknowledged")
	ErrAudit      = errors.New("audit-unavailable")
)

type Approval struct {
	ID                value.ID
	Version           int32
	Key, Hash, Digest string
	Acknowledge       bool
	At                time.Time
}

func (r Approval) Check(i Import) error {
	switch {
	case !i.Expires.After(r.At) || i.Status == "expired":
		return ErrExpired
	case i.Status != "ready" || r.Digest != i.Digest:
		return ErrNotReady
	case i.Version != r.Version:
		return ErrVersion
	case i.Warnings > 0 && !r.Acknowledge:
		return ErrWarnings
	}
	return nil
}

func (v Validation) Commit(ctx context.Context, r Approval) (Import, error) {
	r.At = v.Clock.Now()
	i, err := v.Approve(ctx, r)
	if err != nil || i.Replayed {
		return i, err
	}
	return v.enqueue(ctx, i)
}
