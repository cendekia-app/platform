// Package server builds the HTTP router shared by every deploy unit and runs it
// with graceful shutdown.
package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/go-chi/cors"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"

	"github.com/cendekia-app/platform/apps/backend/kernel/obs"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Middleware wraps an http.Handler.
type Middleware func(http.Handler) http.Handler

// Options configures the router.
type Options struct {
	Unit        string
	Version     string
	Commit      string
	Timeout     time.Duration
	CORSOrigins []string
	Log         *slog.Logger
	// APIMiddleware wraps every route under /api/, for example authentication.
	APIMiddleware []Middleware
	// TrustedProxy accepts forwarding headers, which only Cloud Run guarantees.
	// BalancerIP is the load balancer in front of it, if there is one.
	TrustedProxy bool
	BalancerIP   string
}

// Router is the root handler of a deploy unit. /health and /version are served
// directly; everything under /api/ goes through Options.APIMiddleware to the
// mux modules register on.
type Router struct {
	api     *http.ServeMux
	handler http.Handler
}

// Health and Version are public root responses outside module OpenAPI documents.
type Health struct {
	Status string `json:"status"`
	Unit   string `json:"unit"`
}

type Version struct {
	Commit  string `json:"commit"`
	Unit    string `json:"unit"`
	Version string `json:"version"`
}

// NewRouter returns a Router with the standard middleware stack. Modules
// register routes such as "GET /api/v1/<module>/..." on API().
func NewRouter(o Options) *Router {
	root := http.NewServeMux()
	api := http.NewServeMux()
	root.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		WriteJSON(w, http.StatusOK, Health{Status: "ok", Unit: o.Unit})
	})
	root.HandleFunc("GET /version", func(w http.ResponseWriter, _ *http.Request) {
		WriteJSON(w, http.StatusOK, Version{Version: o.Version, Commit: o.Commit, Unit: o.Unit})
	})
	root.Handle("/api/", chain(api, o.APIMiddleware...))

	c := cors.New(cors.Options{
		AllowedOrigins: o.CORSOrigins,
		AllowedMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{
			"Authorization", "Content-Type", tenancy.Header, "Idempotency-Key", "If-Match", tenancy.FoundationHeader, tenancy.ChildHeader,
			"X-Invitation-Token", "X-Gate-Credential",
		},
		// Idempotent-Replayed tells the web app a create was answered from an
		// earlier request with the same Idempotency-Key.
		ExposedHeaders:   []string{"Idempotent-Replayed"},
		AllowCredentials: true,
		MaxAge:           300,
	})
	h := chain(root, requestID, clientIP(o.TrustedProxy, o.BalancerIP), requestLogger(o.Log), recoverer(o.Log), c.Handler, timeout(o.Timeout))
	return &Router{api: api, handler: h}
}

// API returns the mux that serves /api/. Patterns must include the full path.
func (r *Router) API() *http.ServeMux { return r.api }

// ServeHTTP implements http.Handler.
func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) { r.handler.ServeHTTP(w, req) }

// chain applies mw so that mw[0] is the outermost handler.
func chain(h http.Handler, mw ...Middleware) http.Handler {
	for i := len(mw) - 1; i >= 0; i-- {
		h = mw[i](h)
	}
	return h
}

// New returns the HTTP server for h, traced with OpenTelemetry.
func New(addr, unit string, h http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           tracePath(h, "cendekia-"+unit),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
}

// Start listens on srv.Addr and serves in the background. A port that cannot
// be bound fails Start, so the process never reports healthy without serving.
func Start(ctx context.Context, srv *http.Server, log *slog.Logger) error {
	l, err := (&net.ListenConfig{}).Listen(ctx, "tcp", srv.Addr)
	if err != nil {
		return fmt.Errorf("server: listen %s: %w", srv.Addr, err)
	}
	go func() {
		if err := srv.Serve(l); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("server stopped", "error_type", fmt.Sprintf("%T", err))
		}
	}()
	log.Info("listening", "addr", srv.Addr)
	return nil
}

// Stop drains in-flight requests until ctx ends (Cloud Run allows 10 s after
// SIGTERM).
func Stop(ctx context.Context, srv *http.Server, log *slog.Logger) error {
	log.Info("shutting down")
	if err := srv.Shutdown(ctx); err != nil {
		return fmt.Errorf("server shutdown: %w", err)
	}
	return nil
}

// RequestIDHeader carries the request ID back to the caller.
const RequestIDHeader = "X-Request-ID"

func requestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := value.NewID().String()
		w.Header().Set(RequestIDHeader, id)
		next.ServeHTTP(w, r.WithContext(obs.WithRequestID(r.Context(), id)))
	})
}

// timeout gives every request a deadline. Handlers and database calls that
// honour the context stop when it passes.
func timeout(d time.Duration) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx, cancel := context.WithTimeout(r.Context(), d)
			defer cancel()
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// statusWriter records the status code and body size of a response.
type statusWriter struct {
	http.ResponseWriter
	status int
	bytes  int
}

func (w *statusWriter) WriteHeader(code int) {
	if w.status == 0 {
		w.status = code
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	n, err := w.ResponseWriter.Write(b)
	w.bytes += n
	return n, err //nolint:wrapcheck // http.ResponseWriter contract: return the error as is.
}

// Unwrap lets http.ResponseController reach the underlying writer.
func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func requestLogger(log *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			sw := &statusWriter{ResponseWriter: w}
			next.ServeHTTP(sw, r)
			if r.URL.Path == "/health" {
				return
			}
			ctx := r.Context()
			obs.ContextLogger(ctx, log).InfoContext(ctx, "request",
				"method", r.Method,
				"path", r.URL.Path,
				"status", sw.status,
				"bytes", sw.bytes,
				"duration_ms", time.Since(start).Milliseconds(),
			)
		})
	}
}

func recoverer(log *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			defer func() {
				if rec := recover(); rec != nil {
					if err, ok := rec.(error); ok && errors.Is(err, http.ErrAbortHandler) {
						panic(rec)
					}
					obs.ContextLogger(ctx, log).ErrorContext(ctx, "panic", "panic_type", fmt.Sprintf("%T", rec))
					WriteProblem(w, Problem{Status: http.StatusInternalServerError, Title: "Terjadi kesalahan di server"})
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}

// tracePath keeps the query off the request seen by otelhttp, even when a
// semantic convention starts collecting URL attributes. Route handlers get
// a separate request with the original query and the active trace context.
func tracePath(h http.Handler, name string) http.Handler {
	type rawTarget struct {
		query, uri string
		force      bool
	}
	type targetKey struct{}
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		target, ok := r.Context().Value(targetKey{}).(rawTarget)
		if ok {
			appReq := r.WithContext(r.Context())
			u := *r.URL
			u.RawQuery, u.ForceQuery = target.query, target.force
			appReq.URL, appReq.RequestURI = &u, target.uri
			r = appReq
		}
		h.ServeHTTP(w, r)
	})
	traced := otelhttp.NewHandler(inner, name)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.RawQuery != "" || r.URL.ForceQuery {
			target := rawTarget{r.URL.RawQuery, r.RequestURI, r.URL.ForceQuery}
			r = r.WithContext(context.WithValue(r.Context(), targetKey{}, target))
			u := *r.URL
			u.RawQuery, u.ForceQuery = "", false
			r.URL, r.RequestURI = &u, u.RequestURI()
		}
		traced.ServeHTTP(w, r)
	})
}
