// Package telemetry sets up OpenTelemetry traces, metrics and logs, exported through OTLP over HTTP.
// The destination comes from the standard OTEL_EXPORTER_OTLP_* environment variables.
package telemetry

import (
	"context"
	"errors"
	"log/slog"

	"go.opentelemetry.io/contrib/bridges/otelslog"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploghttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	sdklog "go.opentelemetry.io/otel/sdk/log"
	"go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	"go.opentelemetry.io/otel/sdk/trace"
	oteltrace "go.opentelemetry.io/otel/trace"

	"github.com/Diaszano/gocore/errorsx"
)

// ErrNoServiceName reports a [Config] without a service name.
var ErrNoServiceName = errors.New("telemetry: service name is required")

// Config identifies the service. OTEL_SERVICE_NAME and OTEL_RESOURCE_ATTRIBUTES override it.
type Config struct {
	ServiceName    string
	ServiceVersion string
	// DisableMetrics and DisableLogs are for receivers that only accept traces.
	DisableMetrics bool
	DisableLogs    bool
}

// Setup installs the global tracer, meter, logger and propagator.
// Call shutdown before exiting, or buffered data is lost.
func Setup(ctx context.Context, cfg Config) (func(context.Context) error, error) {
	if cfg.ServiceName == "" {
		return nil, errorsx.Wrap(ErrNoServiceName)
	}
	res, err := resource.New(ctx,
		resource.WithTelemetrySDK(),
		resource.WithAttributes(
			attribute.String("service.name", cfg.ServiceName),
			attribute.String("service.version", cfg.ServiceVersion),
		),
		resource.WithFromEnv(),
	)
	if err != nil {
		return nil, errorsx.Errorf("telemetry: resource: %w", err)
	}

	spans, err := otlptracehttp.New(ctx)
	if err != nil {
		return nil, errorsx.Errorf("telemetry: trace exporter: %w", err)
	}
	tracer := trace.NewTracerProvider(trace.WithBatcher(spans), trace.WithResource(res))
	stops := []func(context.Context) error{tracer.Shutdown}
	shutdown := func(ctx context.Context) error {
		errs := make([]error, 0, len(stops))
		for _, stop := range stops {
			errs = append(errs, stop(ctx))
		}
		return errorsx.Wrap(errors.Join(errs...))
	}

	if !cfg.DisableMetrics {
		metrics, err := otlpmetrichttp.New(ctx)
		if err != nil {
			err = errors.Join(err, shutdown(ctx))
			return nil, errorsx.Errorf("telemetry: metric exporter: %w", err)
		}
		meter := metric.NewMeterProvider(
			metric.WithReader(metric.NewPeriodicReader(metrics)),
			metric.WithResource(res),
		)
		otel.SetMeterProvider(meter)
		stops = append(stops, meter.Shutdown)
	}
	if !cfg.DisableLogs {
		records, err := otlploghttp.New(ctx)
		if err != nil {
			err = errors.Join(err, shutdown(ctx))
			return nil, errorsx.Errorf("telemetry: log exporter: %w", err)
		}
		logger := sdklog.NewLoggerProvider(
			sdklog.WithProcessor(sdklog.NewBatchProcessor(records)),
			sdklog.WithResource(res),
		)
		otel.SetLoggerProvider(logger)
		stops = append(stops, logger.Shutdown)
	}

	otel.SetTracerProvider(tracer)
	otel.SetTextMapPropagator(
		propagation.NewCompositeTextMapPropagator(
			propagation.TraceContext{},
			propagation.Baggage{},
		),
	)

	return shutdown, nil
}

// LogHandler sends [slog] records over OTLP, for logx.Options.Handlers. name is the logger scope.
// Records are dropped until [Setup] is called.
func LogHandler(name string) slog.Handler {
	return otelslog.NewHandler(name)
}

// LogAttrs returns the trace_id and span_id of the span in ctx, for logx.Options.FromContext.
func LogAttrs(ctx context.Context) []slog.Attr {
	span := oteltrace.SpanContextFromContext(ctx)
	if !span.IsValid() {
		return nil
	}
	return []slog.Attr{
		slog.String("trace_id", span.TraceID().String()),
		slog.String("span_id", span.SpanID().String()),
	}
}
