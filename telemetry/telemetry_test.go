package telemetry_test

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"go.opentelemetry.io/otel"

	"github.com/Diaszano/gocore/logx"
	"github.com/Diaszano/gocore/telemetry"
)

func TestSetup(t *testing.T) {
	var mu sync.Mutex
	received := map[string]bool{}
	collector := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		received[r.URL.Path] = true
	}))
	defer collector.Close()
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", collector.URL)

	shutdown, err := telemetry.Setup(t.Context(), telemetry.Config{ServiceName: "test"})
	if err != nil {
		t.Fatal(err)
	}

	ctx, span := otel.Tracer("test").Start(t.Context(), "work")
	if got := telemetry.LogAttrs(ctx); len(got) != 2 || got[0].Key != "trace_id" {
		t.Errorf("LogAttrs = %v", got)
	}
	span.End()
	counter, err := otel.Meter("test").Int64Counter("jobs")
	if err != nil {
		t.Fatal(err)
	}
	counter.Add(ctx, 1)
	logx.New(logx.Options{Handlers: []slog.Handler{telemetry.LogHandler("test")}}).
		InfoContext(ctx, "done")

	if err := shutdown(t.Context()); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	if !received["/v1/traces"] || !received["/v1/metrics"] || !received["/v1/logs"] {
		t.Errorf("collector received %v", received)
	}
}

func TestSetupSkipsDisabledSignals(t *testing.T) {
	var mu sync.Mutex
	received := map[string]bool{}
	collector := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		received[r.URL.Path] = true
	}))
	defer collector.Close()
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", collector.URL)

	shutdown, err := telemetry.Setup(t.Context(), telemetry.Config{
		ServiceName: "test", DisableMetrics: true, DisableLogs: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx, span := otel.Tracer("test").Start(t.Context(), "work")
	span.End()
	counter, err := otel.Meter("test").Int64Counter("jobs")
	if err != nil {
		t.Fatal(err)
	}
	counter.Add(ctx, 1)
	logx.New(logx.Options{Handlers: []slog.Handler{telemetry.LogHandler("test")}}).
		InfoContext(ctx, "done")

	if err := shutdown(t.Context()); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	if !received["/v1/traces"] || received["/v1/metrics"] || received["/v1/logs"] {
		t.Errorf("collector received %v", received)
	}
}

func TestSetupNeedsServiceName(t *testing.T) {
	_, err := telemetry.Setup(t.Context(), telemetry.Config{})
	if !errors.Is(err, telemetry.ErrNoServiceName) {
		t.Errorf("err = %v", err)
	}
}

func TestLogAttrsWithoutSpan(t *testing.T) {
	if got := telemetry.LogAttrs(context.Background()); got != nil {
		t.Errorf("LogAttrs = %v", got)
	}
}

func ExampleSetup() {
	ctx := context.Background()
	shutdown, err := telemetry.Setup(ctx, telemetry.Config{ServiceName: "api"})
	if err != nil {
		panic(err)
	}
	defer func() { _ = shutdown(ctx) }()

	log := logx.New(logx.Options{
		Handlers:    []slog.Handler{telemetry.LogHandler("api")},
		FromContext: telemetry.LogAttrs,
	})
	ctx, span := otel.Tracer("api").Start(ctx, "startup")
	defer span.End()
	log.InfoContext(ctx, "ready")
}
