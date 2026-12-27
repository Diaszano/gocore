# logx

Builds `slog` loggers that write JSON to stdout.

```go
package main

import (
	"context"
	"io"
	"log/slog"

	"github.com/Diaszano/gocore/errorsx"
	"github.com/Diaszano/gocore/logx"
)

func main() {
	log := logx.New(logx.Options{
		Level: slog.LevelDebug,
		Attrs: []slog.Attr{slog.String("service", "api")},
	})

	ctx := logx.With(context.Background(), slog.String("request_id", "42"))

	log.InfoContext(ctx, "request received", "path", "/users")
	log.ErrorContext(ctx, "request failed", "err", errorsx.Wrap(io.ErrUnexpectedEOF))
}
```

## Options

| Field | Default | Meaning |
|---|---|---|
| `Writer` | stdout | where the JSON goes |
| `Level` | Info | minimum level, for every destination |
| `Attrs` | none | fields added to every record |
| `FromContext` | none | function returning fields from the `context` |
| `Handlers` | none | extra destinations, such as `telemetry.LogHandler` |

## What is added automatically

- The fields stored with `logx.With`, when you log with a `...Context` method.
- A `stack` field, when an argument of the call is an error made with `errorsx`.

Errors passed to `log.With(...)` do not get a `stack`, and after `WithGroup` the added fields
are placed inside the group.
