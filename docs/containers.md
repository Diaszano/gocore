# set and keyedmap

`set.Set` holds unique comparable values. `keyedmap.Map` lets a function decide what
identifies a key.

```go
package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Diaszano/gocore/keyedmap"
	"github.com/Diaszano/gocore/set"
)

func main() {
	a, b := set.New("go", "rust"), set.New("go", "zig")
	a.Add("c")
	a.Delete("rust")

	fmt.Println(a.Contains("go"), len(a))
	fmt.Println(slices.Sorted(a.Union(b).All()))
	fmt.Println(slices.Sorted(a.Intersection(b).All()))
	fmt.Println(slices.Sorted(a.Difference(b).All()))
	fmt.Println(set.New("go").IsSubset(a))

	visits := keyedmap.New[int](strings.ToLower)
	visits.Set("Ana", 1)
	visits.Set("ANA", 2)
	fmt.Println(visits.Get("ana"))
	fmt.Println(visits.Len())
	for name, count := range visits.All() {
		fmt.Println(name, count)
	}
	visits.Delete("ana")
}
```

## Notes

- A `Set` is a map: `len` and `range` work on it, and a `nil` set cannot be added to.
- In `keyedmap.New[V]`, you give the value type; the key and ID types come from the function.
- Setting a key with an existing ID replaces both the stored key and the value.
- Iteration order is random.
