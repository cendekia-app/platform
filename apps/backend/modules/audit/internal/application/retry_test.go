package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func TestDigestRetry(t *testing.T) {
	for _, recoverAt := range []int{7, 0} {
		clock := value.FixedClock{T: time.Date(2027, 1, 11, 17, 30, 0, 0, time.UTC)}
		attempts := 0
		err := RetryDigest(t.Context(), &clock, func(_ context.Context, day value.Date) error {
			if day.String() != "2027-01-11" {
				t.Fatal(day)
			}
			attempts++
			if attempts == recoverAt {
				return nil
			}
			return errors.New("offline")
		}, func(_ context.Context, d time.Duration) error {
			if d != 15*time.Minute {
				t.Fatal(d)
			}
			clock.T = clock.T.Add(d)
			return nil
		})
		if recoverAt == 0 && (attempts != 22 || err == nil) || recoverAt != 0 && (err != nil || attempts != recoverAt) {
			t.Fatal(attempts, err)
		}
	}
}
