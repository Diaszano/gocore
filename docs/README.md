# gocore documentation

Guides for each package. For the exact signatures, run `go doc -all ./<package>`.

## Packages

| Guide | Use it to |
|---|---|
| [errorsx](./errorsx.md) | know where an error started |
| [envx](./envx.md) | load typed configuration from the environment |
| [logx](./logx.md) | write structured logs |
| [telemetry](./telemetry.md) | export traces, metrics and logs with OpenTelemetry |
| [semanticversion](./semanticversion.md) | parse and compare versions |
| [slicesx and mapsx](./collections.md) | transform slices and maps |
| [set and keyedmap](./containers.md) | hold unique values and custom keys |
| [ptr and gocore](./misc.md) | read optional values and the module version |

## Contributing

- [Development](./development.md): tasks, conventions, coverage and releases.

## Common conventions

- **Errors:** errors returned by gocore carry a stack. Check them with `errors.Is`, never `==`.
- **Inputs:** functions that take a slice or a map do not modify it.
- **Concurrency:** `set.Set` and `keyedmap.Map` are like built-in maps and need a lock for
  concurrent writes.
- **Dependencies:** only `telemetry` imports third-party modules.
