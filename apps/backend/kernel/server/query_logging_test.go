package server_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/cendekia-app/platform/apps/backend/kernel/server"
)

func TestQueryOmittedFromTelemetry(t *testing.T) {
	t.Parallel()
	const sentinel = "SYNTHETIC_CARD_SENTINEL"
	for _, method := range []string{"GET", "POST"} {
		path := "/api/v1/finance/savings/accounts"
		if method == "POST" {
			path = "/api/v1/finance/savings/cards/lookup"
		}
		for _, status := range []int{200, 403, 500} {
			var logs bytes.Buffer
			router := server.NewRouter(server.Options{Unit: "api", Timeout: time.Second, Log: slog.New(slog.NewJSONHandler(&logs, nil))})
			router.API().HandleFunc(method+" "+path, func(w http.ResponseWriter, r *http.Request) {
				if method == "POST" {
					var payload struct{ CardCode string }
					if json.NewDecoder(r.Body).Decode(&payload) != nil || payload.CardCode != sentinel || strings.Contains(r.RequestURI, sentinel) {
						t.Error("expected body-only lookup")
					}
				} else if r.URL.Query().Get("cardCode") != sentinel {
					t.Error("handler lost query")
				}
				if status == 500 {
					panic(r.RequestURI)
				}
				w.WriteHeader(status)
			})
			recorder := tracetest.NewSpanRecorder()
			provider := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
			ctx, parent := provider.Tracer("test").Start(t.Context(), "parent")
			req := httptest.NewRequestWithContext(ctx, http.MethodGet, path+"?cardCode="+sentinel, nil)
			if method == "POST" {
				req = httptest.NewRequestWithContext(ctx, method, path, strings.NewReader(`{"cardCode":"`+sentinel+`"}`))
			}
			w := httptest.NewRecorder()
			server.New("", "api", router).Handler.ServeHTTP(w, req)
			spans := recorder.Ended()
			parent.End()
			if err := provider.Shutdown(t.Context()); err != nil {
				t.Fatal(err)
			}
			if w.Code != status || !strings.Contains(logs.String(), path) || !strings.Contains(logs.String(), fmt.Sprintf(`"status":%d`, status)) {
				t.Errorf("missing route or status for %d", status)
			}
			if strings.Contains(logs.String(), sentinel) {
				t.Errorf("query leaked into logs for %d", status)
			}
			if len(spans) != 1 {
				t.Fatalf("expected one server span, got %d", len(spans))
			}
			span := spans[0]
			for _, attr := range span.Attributes() {
				switch string(attr.Key) {
				case "url.query":
					t.Error("query attribute must be absent")
				case "url.full", "http.target":
					if strings.Contains(attr.Value.AsString(), "?") {
						t.Error("request target contains query")
					}
				}
			}
			fields := fmt.Sprint(span.Name(), span.Attributes(), span.Events(), span.Status())
			if strings.Contains(fields, sentinel) || !strings.Contains(fields, path) {
				t.Errorf("unsafe or absent path in span for %d", status)
			}
		}
	}
}
