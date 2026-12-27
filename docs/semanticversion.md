# semanticversion

Parses and compares [Semantic Versioning 2.0.0](https://semver.org) versions.

```go
package main

import (
	"errors"
	"fmt"
	"slices"

	"github.com/Diaszano/gocore/semanticversion"
)

func main() {
	v := semanticversion.MustNew("1.2.3-rc.1+build.5")
	fmt.Println(v.Major(), v.Minor(), v.Patch(), v.PreRelease(), v.BuildMetadata())

	_, err := semanticversion.New("v1.2.3")
	fmt.Println(errors.Is(err, semanticversion.ErrInvalid))

	versions := []semanticversion.SemanticVersion{
		semanticversion.MustNew("1.10.0"),
		semanticversion.MustNew("1.2.0"),
		semanticversion.MustNew("1.10.0-rc.1"),
	}
	slices.SortFunc(versions, semanticversion.SemanticVersion.Compare)
	fmt.Println(versions)
}
```

## Rules

- A `v` prefix is rejected. Remove it with `strings.TrimPrefix` when reading Git tags.
- A pre-release comes before its release: `1.0.0-rc.1 < 1.0.0`.
- `Compare` ignores build metadata, while `==` does not. Use `Compare`.
- `New` returns `ErrEmpty` or `ErrInvalid`. `MustNew` panics, so keep it for constants.
