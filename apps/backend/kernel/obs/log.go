// Package obs sets up logging and tracing. Personal data (names, NISN, NIK,
// phone numbers, email) never leaves the process through either of them.
package obs

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"strings"

	"go.opentelemetry.io/otel/trace"
)

// sensitiveKeys are attribute keys whose values are always redacted.
var sensitiveKeys = map[string]bool{
	"name": true, "full_name": true, "nisn": true, "nik": true, "nip": true,
	"phone": true, "email": true, "address": true, "password": true,
	"token": true, "authorization": true, "birth_date": true,
}

// NewLogger returns a JSON logger that redacts sensitive attributes and adds
// trace_id and span_id to every record logged with a context (InfoContext and
// friends) inside a sampled or unsampled span, so Grafana can jump from a log
// line to its trace.
func NewLogger(w io.Writer, level string) *slog.Logger {
	var lv slog.Level
	if err := lv.UnmarshalText([]byte(level)); err != nil {
		lv = slog.LevelInfo
	}
	h := slog.NewJSONHandler(w, &slog.HandlerOptions{
		Level:       lv,
		AddSource:   false,
		ReplaceAttr: redact,
	})
	return slog.New(traceHandler{h})
}

// traceHandler adds the active span's IDs to each record.
type traceHandler struct{ slog.Handler }

func (h traceHandler) Handle(ctx context.Context, r slog.Record) error {
	if sc := trace.SpanContextFromContext(ctx); sc.IsValid() {
		r.AddAttrs(slog.String("trace_id", sc.TraceID().String()), slog.String("span_id", sc.SpanID().String()))
	}
	if err := h.Handler.Handle(ctx, r); err != nil {
		return fmt.Errorf("obs: write log: %w", err)
	}
	return nil
}

func (h traceHandler) WithAttrs(as []slog.Attr) slog.Handler {
	return traceHandler{h.Handler.WithAttrs(as)}
}

func (h traceHandler) WithGroup(name string) slog.Handler {
	return traceHandler{h.Handler.WithGroup(name)}
}

func redact(_ []string, a slog.Attr) slog.Attr {
	switch strings.ToLower(a.Key) {
	case "err", "error", "panic":
		return slog.String(a.Key+"_type", fmt.Sprintf("%T", a.Value.Any()))
	}
	if sensitiveKeys[strings.ToLower(a.Key)] {
		return slog.String(a.Key, "[redacted]")
	}
	return a
}

// ContextLogger returns a logger enriched with request-scoped attributes.
func ContextLogger(ctx context.Context, base *slog.Logger) *slog.Logger {
	if id, ok := ctx.Value(requestIDKey{}).(string); ok {
		return base.With("request_id", id)
	}
	return base
}

type requestIDKey struct{}

// WithRequestID stores the request ID for ContextLogger.
func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey{}, id)
}
