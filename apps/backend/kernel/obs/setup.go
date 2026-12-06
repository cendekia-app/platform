package obs

import (
	"context"
	"errors"
	"fmt"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.40.0"
)

// Options configures Setup.
type Options struct {
	Service      string // deploy unit, for example "api"
	Version      string
	Env          string
	OTLPEndpoint string // empty disables trace export
}

// Setup starts tracing. Traces go over OTLP/HTTP to whatever
// OTEL_EXPORTER_OTLP_ENDPOINT names (Grafana Cloud in production); errors are
// logged as JSON to stdout. The returned function flushes and stops the
// exporter; call it on shutdown.
func Setup(ctx context.Context, o Options) (func(context.Context) error, error) {
	var shutdowns []func(context.Context) error

	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{}, propagation.Baggage{},
	))

	if o.OTLPEndpoint != "" {
		exp, err := otlptracehttp.New(ctx)
		if err != nil {
			return nil, fmt.Errorf("obs: otlp exporter: %w", err)
		}
		res := resource.NewWithAttributes(semconv.SchemaURL,
			semconv.ServiceName("cendekia-"+o.Service),
			semconv.ServiceVersion(o.Version),
			semconv.DeploymentEnvironmentName(o.Env),
		)
		tp := sdktrace.NewTracerProvider(
			sdktrace.WithBatcher(exp),
			sdktrace.WithResource(res),
			sdktrace.WithSampler(sdktrace.ParentBased(sdktrace.TraceIDRatioBased(0.2))),
		)
		otel.SetTracerProvider(tp)
		shutdowns = append(shutdowns, tp.Shutdown)
	}

	return func(ctx context.Context) error {
		errs := make([]error, 0, len(shutdowns))
		for _, fn := range shutdowns {
			errs = append(errs, fn(ctx))
		}
		return errors.Join(errs...)
	}, nil
}
