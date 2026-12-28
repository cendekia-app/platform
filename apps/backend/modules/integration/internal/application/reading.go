package application

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/integration/internal/domain"
)

// Reader answers the open API.
type Reader struct {
	Keys         Keyring
	Switch       Switch
	Live, Sample Records
	Clock        value.Clock
}

// Admit returns the key of a request. Whatever is wrong with it, the answer is ErrInvalidKey (NFR-003).
func (r *Reader) Admit(ctx context.Context, token string) (d.Key, error) {
	digest, ok := d.DigestOf(token)
	if !ok {
		return d.Key{}, d.ErrInvalidKey
	}
	key, err := r.Keys.Find(ctx, digest)
	if errors.Is(err, d.ErrNotFound) {
		return key, d.ErrInvalidKey
	}
	if err != nil {
		return key, err
	}
	if key.StateOn(value.Today(r.Clock)) != d.Active {
		return key, d.ErrInvalidKey
	}
	on, err := r.Switch.On(ctx, key.Unit)
	if err != nil {
		return key, fmt.Errorf("read integration flag: %w", err)
	}
	if !on {
		return key, d.ErrInvalidKey
	}
	return key, nil
}

// Read runs one operation with the records that belong to an admitted key, if the key covers the data.
func Read[T any](ctx context.Context, r *Reader, key d.Key, data d.Data, fn func(context.Context, Records) (T, error)) (T, error) {
	if err := key.Opens(data); err != nil {
		var none T
		return none, err
	}
	if key.Test {
		return fn(ctx, r.Sample)
	}
	return fn(r.Switch.Reading(ctx, key), r.Live)
}

// Log keeps what a live key asked and how it went, without who or what was read (FR-006).
func (r *Reader) Log(ctx context.Context, key d.Key, operation string, status int, since time.Time) error {
	if key.Test {
		return nil
	}
	now := r.Clock.Now()
	took := min(now.Sub(since).Milliseconds(), math.MaxInt32)
	return r.Keys.Used(ctx, key, d.Call{At: now, Operation: operation, Status: int32(status), Milliseconds: int32(max(took, 0))}, value.DayOf(now)) //nolint:gosec // an HTTP status and a clamped duration
}
