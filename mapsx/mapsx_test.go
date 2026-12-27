package mapsx_test

import (
	"errors"
	"fmt"
	"maps"
	"testing"

	"github.com/Diaszano/gocore/errorsx"
	"github.com/Diaszano/gocore/mapsx"
)

func TestFilter(t *testing.T) {
	in := map[string]int{"a": 1, "b": 2}
	got := mapsx.Filter(in, func(_ string, v int) bool { return v > 1 })
	if !maps.Equal(got, map[string]int{"b": 2}) || len(in) != 2 {
		t.Errorf("Filter = %v, input = %v", got, in)
	}
}

func TestInvert(t *testing.T) {
	got, err := mapsx.Invert(map[string]int{"a": 1, "b": 2})
	if err != nil || !maps.Equal(got, map[int]string{1: "a", 2: "b"}) {
		t.Errorf("Invert = %v, %v", got, err)
	}
	got, err = mapsx.Invert(map[string]int{"a": 1, "b": 1})
	if !errors.Is(err, mapsx.ErrDuplicateValue) || errorsx.Stack(err) == "" || got != nil {
		t.Errorf("Invert with duplicates = %v, %v", got, err)
	}
}

func ExampleMapValues() {
	prices := map[string]int{"pen": 2, "book": 15}
	fmt.Println(mapsx.MapValues(prices, func(p int) int { return p * 100 }))
	// Output: map[book:1500 pen:200]
}
