# errorsx

Records the call stack at the point where an error started. It works with the standard
`errors` package.

| Function | Behaviour |
|---|---|
| `New(message)` | new error with a stack |
| `Errorf(format, args...)` | like `fmt.Errorf`, with a stack |
| `Wrap(err)` | adds a stack to an existing error; `Wrap(nil)` is `nil` |
| `Stack(err)` | the stack as text, or `""` |

## Example

```go
package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/Diaszano/gocore/errorsx"
)

func load() error {
	_, err := os.ReadFile("missing.txt")
	return errorsx.Wrap(err)
}

func main() {
	err := errorsx.Errorf("start: %w", load())

	fmt.Println(err)
	fmt.Println(errors.Is(err, fs.ErrNotExist))
	fmt.Println(errorsx.Stack(err))
}
```

The stack points at `load`, not at `main`'s `Errorf`: it is captured once and kept.

## Guidelines

- Wrap where the error enters your code, such as a call into the standard library or a driver.
- Declare sentinel errors with `errors.New`. A sentinel made with `errorsx.New` would record
  the package initialization instead of the place that returned it.
- `fmt.Errorf` with `%w` keeps the stack; `%v` loses it.
- Capturing a stack costs allocations. Avoid it for errors used as ordinary control flow in
  hot paths.
