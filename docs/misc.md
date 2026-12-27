# ptr and gocore

## ptr

Reads an optional value. To create a pointer, use the built-in `new(value)`.

```go
package main

import (
	"fmt"

	"github.com/Diaszano/gocore/gocore"
	"github.com/Diaszano/gocore/ptr"
)

func main() {
	var timeout *int
	fmt.Println(ptr.ValueOr(timeout, 30))
	fmt.Println(ptr.ValueOr(new(10), 30))
	fmt.Println(gocore.Version)
}
```

## gocore

`gocore.Version` is a `semanticversion.SemanticVersion` with the released version of this
module. Each release rewrites it, so do not edit it by hand.
