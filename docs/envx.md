# envx

Reads environment variables into typed values and structs.

## One variable

```go
level, err := envx.Get[slog.Level]("LOG_LEVEL") // ErrNotSet if unset
workers, err := envx.GetOr("WORKERS", 4)        // 4 if unset, error if invalid
```

## A struct

```go
package main

import (
	"fmt"
	"log"
	"time"

	"github.com/Diaszano/gocore/envx"
)

type Database struct {
	URL  string `env:"URL"  default:"postgres://localhost/app"`
	Pool int    `env:"POOL" default:"10"`
}

type Config struct {
	Port    int           `env:"PORT"    default:"8080"`
	Timeout time.Duration `env:"TIMEOUT" default:"5s"`
	Origins []string      `env:"ORIGINS" default:"a.com,b.com"`
	DB      Database      `envPrefix:"DB_"`
}

func main() {
	cfg, err := envx.Parse[Config]()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%+v\n", cfg)
}
```

| Tag | Meaning |
|---|---|
| `env:"NAME"` | variable to read |
| `default:"value"` | used when the variable is unset |
| `required:"true"` | unset is an error |
| `envPrefix:"DB_"` | on a nested struct, prefixes its variables |

## Supported types

Strings, booleans, integers, floats, `time.Duration`, any `encoding.TextUnmarshaler`
(such as `time.Time` or `slog.Level`), pointers and comma-separated slices. A `[]byte`
takes the raw text. Maps are not supported, and nested structs must not be pointers.

## Errors

| Error | When |
|---|---|
| `ErrNotSet` | a required variable, or the one passed to `Get`, is unset |
| `ErrInvalid` | the value does not fit the type |
| `ErrUnsupported` | the Go type cannot be read |

An empty variable counts as unset. `Parse` reports every problem at once, and messages name
the variable but never its value, so secrets do not reach the logs.
