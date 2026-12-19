// Package job runs asynchronous work. Queue is the port: in the cloud an
// adapter pushes to Cloud Tasks, which calls back an OIDC-protected internal
// endpoint of the api service; locally LocalQueue runs jobs in-process.
package job

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sync"
)

// Handler processes one job payload. Handlers must be idempotent.
type Handler func(ctx context.Context, payload json.RawMessage) error

// Queue enqueues jobs and routes them to handlers by kind.
type Queue interface {
	Handle(kind string, h Handler)
	Enqueue(ctx context.Context, kind string, payload any) error
}

// LocalQueue runs each job in its own goroutine. It is meant for local
// development and tests, not for production.
type LocalQueue struct {
	log      *slog.Logger
	mu       sync.RWMutex
	handlers map[string]Handler
	wg       sync.WaitGroup
}

// NewLocalQueue returns a LocalQueue that logs failures to log.
func NewLocalQueue(log *slog.Logger) *LocalQueue {
	return &LocalQueue{log: log, handlers: map[string]Handler{}}
}

// Handle registers h for jobs of the given kind.
func (q *LocalQueue) Handle(kind string, h Handler) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.handlers[kind] = h
}

// Enqueue starts the job immediately in the background.
func (q *LocalQueue) Enqueue(ctx context.Context, kind string, payload any) error {
	q.mu.RLock()
	h, ok := q.handlers[kind]
	q.mu.RUnlock()
	if !ok {
		return fmt.Errorf("job: no handler for %q", kind)
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("job %s: %w", kind, err)
	}
	q.wg.Go(func() {
		if err := h(context.WithoutCancel(ctx), raw); err != nil {
			q.log.ErrorContext(ctx, "job failed", "kind", kind, "error_type", fmt.Sprintf("%T", err))
		}
	})
	return nil
}

// Wait blocks until every started job has finished.
func (q *LocalQueue) Wait() { q.wg.Wait() }
