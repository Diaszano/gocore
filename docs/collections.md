# slicesx and mapsx

Operations that the standard `slices` and `maps` packages do not have.

```go
package main

import (
	"fmt"
	"strconv"

	"github.com/Diaszano/gocore/mapsx"
	"github.com/Diaszano/gocore/slicesx"
)

func main() {
	numbers := []int{1, 2, 2, 3, 4}
	isEven := func(n int) bool { return n%2 == 0 }

	fmt.Println(slicesx.Filter(numbers, isEven))
	fmt.Println(slicesx.Partition(numbers, isEven))
	fmt.Println(slicesx.Unique(numbers))
	fmt.Println(slicesx.CountFunc(numbers, isEven))
	fmt.Println(slicesx.Map(numbers, strconv.Itoa))
	fmt.Println(slicesx.MapErr([]string{"1", "2"}, strconv.Atoi))
	fmt.Println(slicesx.GroupBy(numbers, isEven))

	stock := map[string]int{"pen": 2, "book": 0}
	fmt.Println(mapsx.Filter(stock, func(_ string, n int) bool { return n > 0 }))
	fmt.Println(mapsx.MapValues(stock, func(n int) bool { return n > 0 }))
	fmt.Println(mapsx.Invert(stock))
}
```

## Notes

- `MapErr` stops at the first error and returns it with a stack, and a `nil` slice.
- `Unique` keeps the first occurrence and does not need a sorted slice.
- `Invert` returns `ErrDuplicateValue` when two keys share a value, instead of dropping one.

## Already in the standard library

| Need | Use |
|---|---|
| any element matches | `slices.ContainsFunc` |
| map keys or values | `maps.Keys`, `maps.Values` |
| merge maps | `maps.Copy` |
| chunks | `slices.Chunk` |
