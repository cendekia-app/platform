package job_test

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync/atomic"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/job"
)

func TestLocalQueueRunsHandler(t *testing.T) {
	t.Parallel()
	q := job.NewLocalQueue(slog.New(slog.DiscardHandler))
	var calls atomic.Int32
	q.Handle("notify.send", func(context.Context, json.RawMessage) error {
		calls.Add(1)
		return nil
	})
	if err := q.Enqueue(context.Background(), "notify.send", map[string]string{"to": "x"}); err != nil {
		t.Fatal(err)
	}
	q.Wait()
	if calls.Load() != 1 {
		t.Fatalf("want 1 call, got %d", calls.Load())
	}
}

func TestLocalQueueUnknownKind(t *testing.T) {
	t.Parallel()
	q := job.NewLocalQueue(slog.New(slog.DiscardHandler))
	if err := q.Enqueue(context.Background(), "missing", nil); err == nil {
		t.Fatal("want error for unknown kind")
	}
}
