package db

import (
	"context"
	"regexp"
	"sync"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/multitracer"
)

type commitKey struct{}

// WithOutboxCommit enables relay requests only on pools built for the API.
func WithOutboxCommit(ctx context.Context, request func(context.Context)) context.Context {
	return context.WithValue(ctx, commitKey{}, request)
}

// pgx serializes calls per connection. A connection owns its pending bit
// across Query, SendBatch and the final COMMIT or ROLLBACK.
type outboxCommit struct {
	pending bool
	request func(context.Context)
}

func traceCommit(request func(context.Context)) func(context.Context, *pgx.ConnConfig) error {
	return func(_ context.Context, c *pgx.ConnConfig) error {
		c.Tracer = multitracer.New(c.Tracer, &outboxCommit{request: request})
		return nil
	}
}

// Includes event.Publish, unqualified batch statements and the sqlc deposit CTE.
var outboxInsert = regexp.MustCompile(`(?i)\binsert\s+into\s+(?:"?[a-z_]+"?\.)?"?outbox\b`)

func (t *outboxCommit) TraceQueryStart(ctx context.Context, _ *pgx.Conn, d pgx.TraceQueryStartData) context.Context {
	t.pending = t.pending || outboxInsert.MatchString(d.SQL)
	return ctx
}

func (t *outboxCommit) TraceQueryEnd(ctx context.Context, c *pgx.Conn, d pgx.TraceQueryEndData) {
	t.finish(ctx, c, d.Err == nil && d.CommandTag.String() != "ROLLBACK")
}
func (t *outboxCommit) TraceBatchStart(ctx context.Context, _ *pgx.Conn, d pgx.TraceBatchStartData) context.Context {
	for _, q := range d.Batch.QueuedQueries {
		t.pending = t.pending || outboxInsert.MatchString(q.SQL)
	}
	return ctx
}
func (*outboxCommit) TraceBatchQuery(context.Context, *pgx.Conn, pgx.TraceBatchQueryData) {}
func (t *outboxCommit) TraceBatchEnd(ctx context.Context, c *pgx.Conn, d pgx.TraceBatchEndData) {
	t.finish(ctx, c, d.Err == nil)
}
func (t *outboxCommit) finish(ctx context.Context, c *pgx.Conn, ok bool) {
	if c.PgConn().TxStatus() != 'I' {
		return
	}
	pending := t.pending
	t.pending = false
	if pending && ok && !c.IsClosed() {
		if a, ok := ctx.Value(deferredKey{}).(*afterRequest); ok {
			a.mu.Lock()
			if !a.finished {
				a.send = func() { t.request(ctx) }
				a.mu.Unlock()
				return
			}
			a.mu.Unlock()
		}
		t.request(ctx)
	}
}

type deferredKey struct{}
type afterRequest struct {
	mu       sync.Mutex
	finished bool
	send     func()
}

// DeferRelay collects commits across pools until the handler has returned its
// connections. A late background commit still requests its own delivery.
func DeferRelay(ctx context.Context) (context.Context, func()) {
	a := &afterRequest{}
	return context.WithValue(ctx, deferredKey{}, a), func() {
		a.mu.Lock()
		a.finished = true
		send := a.send
		a.send = nil
		a.mu.Unlock()
		if send != nil {
			send()
		}
	}
}
