# telemetry

Sets up OpenTelemetry traces, metrics and logs, exported through OTLP over HTTP.

```go
package main

import (
	"context"
	"log"
	"log/slog"
	"time"

	"go.opentelemetry.io/otel"

	"github.com/Diaszano/gocore/logx"
	"github.com/Diaszano/gocore/telemetry"
)

func main() {
	ctx := context.Background()
	shutdown, err := telemetry.Setup(ctx, telemetry.Config{
		ServiceName:    "api",
		ServiceVersion: "1.0.0",
	})
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := shutdown(ctx); err != nil {
			slog.Error("telemetry shutdown", "err", err)
		}
	}()

	logger := logx.New(logx.Options{
		Handlers:    []slog.Handler{telemetry.LogHandler("api")},
		FromContext: telemetry.LogAttrs,
	})

	ctx, span := otel.Tracer("api").Start(ctx, "startup")
	defer span.End()

	counter, err := otel.Meter("api").Int64Counter("starts")
	if err != nil {
		logger.ErrorContext(ctx, "create counter", "err", err)
		return
	}
	counter.Add(ctx, 1)
	logger.InfoContext(ctx, "ready")
}
```

## Configuration

| Variable | Purpose | Default |
|---|---|---|
| `OTEL_EXPORTER_OTLP_ENDPOINT` | collector or backend address | `http://localhost:4318` |
| `OTEL_EXPORTER_OTLP_HEADERS` | credentials, such as an API key | none |
| `OTEL_SERVICE_NAME` | overrides `ServiceName` | none |
| `OTEL_RESOURCE_ATTRIBUTES` | extra resource attributes | none |

## Guidelines

- Call `shutdown` before exiting: data is sent in batches. `os.Exit` and `log.Fatal` skip it.
- Logs go to stdout and OTLP. If your platform also collects stdout, the backend receives
  them twice.
- The OTLP log exporter is still `v0.x`, so its API may change.
