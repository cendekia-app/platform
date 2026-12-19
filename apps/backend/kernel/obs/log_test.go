package obs_test

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"go.opentelemetry.io/otel/trace"

	"github.com/cendekia-app/platform/apps/backend/kernel/obs"
)

func TestLoggerRedactsPersonalData(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	log := obs.NewLogger(&buf, "info")
	log.Info("student created", "nisn", "0098765432", "phone", "08123456789", "student_id", "abc")

	out := buf.String()
	for _, secret := range []string{"0098765432", "08123456789"} {
		if strings.Contains(out, secret) {
			t.Fatalf("log leaked %q: %s", secret, out)
		}
	}
	if !strings.Contains(out, `"student_id":"abc"`) {
		t.Fatalf("non-sensitive attribute missing: %s", out)
	}
}

func TestLoggerAddsTraceIDs(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	log := obs.NewLogger(&buf, "info").With("module", "finance")
	sc := trace.NewSpanContext(trace.SpanContextConfig{
		TraceID: trace.TraceID{1}, SpanID: trace.SpanID{2}, TraceFlags: trace.FlagsSampled,
	})
	ctx := trace.ContextWithSpanContext(context.Background(), sc)

	log.InfoContext(ctx, "deposit recorded")
	out := buf.String()
	for _, want := range []string{`"trace_id":"` + sc.TraceID().String(), `"span_id":"` + sc.SpanID().String()} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %s: %s", want, out)
		}
	}

	buf.Reset()
	log.Info("no span")
	if strings.Contains(buf.String(), "trace_id") {
		t.Fatalf("trace_id without a span: %s", buf.String())
	}
}

func TestErrorAttributesHideQuery(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	log := obs.NewLogger(&buf, "info")
	err := errors.New("GET /lookup?cardCode=SYNTHETIC_CARD_SENTINEL")
	log.Error("failed", "err", err, "error", err, "panic", err.Error(), "status", 403)
	if strings.Contains(buf.String(), "SYNTHETIC_CARD_SENTINEL") || !strings.Contains(buf.String(), `"status":403`) {
		t.Fatal("unsafe error attributes or missing status")
	}
}
