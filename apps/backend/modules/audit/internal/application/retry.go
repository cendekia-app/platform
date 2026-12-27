package application

import (
	"context"
	"errors"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Keep the original WIB day even if the scheduler starts late.
func RetryDigest(ctx context.Context, clock value.Clock, write func(context.Context, value.Date) error, wait func(context.Context, time.Duration) error) error {
	today := value.Today(clock)
	deadline := today.MidnightUTC().Add(-time.Hour)
	for clock.Now().Before(deadline) {
		if err := write(ctx, today.AddDays(-1)); err == nil {
			return nil
		}
		if err := wait(ctx, min(15*time.Minute, deadline.Sub(clock.Now()))); err != nil {
			return err
		}
	}
	return errors.New("digest missing at 06:00 WIB")
}
