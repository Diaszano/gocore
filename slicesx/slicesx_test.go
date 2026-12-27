package slicesx_test

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"testing"

	"github.com/Diaszano/gocore/errorsx"
	"github.com/Diaszano/gocore/slicesx"
)

func isEven(n int) bool { return n%2 == 0 }

func TestSelection(t *testing.T) {
	in := []int{1, 2, 2, 3, 4}
	if got := slicesx.Filter(in, isEven); !slices.Equal(got, []int{2, 2, 4}) {
		t.Errorf("Filter = %v", got)
	}
	even, odd := slicesx.Partition(in, isEven)
	if !slices.Equal(even, []int{2, 2, 4}) || !slices.Equal(odd, []int{1, 3}) {
		t.Errorf("Partition = %v, %v", even, odd)
	}
	if got := slicesx.Unique(in); !slices.Equal(got, []int{1, 2, 3, 4}) {
		t.Errorf("Unique = %v", got)
	}
	if got := slicesx.CountFunc(in, isEven); got != 3 {
		t.Errorf("CountFunc = %d", got)
	}
	if !slices.Equal(in, []int{1, 2, 2, 3, 4}) {
		t.Errorf("input was modified: %v", in)
	}
}

func TestMapErr(t *testing.T) {
	got, err := slicesx.MapErr([]string{"1", "2"}, strconv.Atoi)
	if err != nil || !slices.Equal(got, []int{1, 2}) {
		t.Errorf("MapErr = %v, %v", got, err)
	}
	got, err = slicesx.MapErr([]string{"1", "x"}, strconv.Atoi)
	if !errors.Is(err, strconv.ErrSyntax) || errorsx.Stack(err) == "" || got != nil {
		t.Errorf("MapErr with bad input = %v, %v", got, err)
	}
}

func ExampleMap() {
	fmt.Println(slicesx.Map([]int{1, 2, 3}, strconv.Itoa))
	// Output: [1 2 3]
}

func ExampleGroupBy() {
	groups := slicesx.GroupBy(
		[]string{"go", "c", "rust", "d"},
		func(s string) int { return len(s) },
	)
	fmt.Println(groups)
	// Output: map[1:[c d] 2:[go] 4:[rust]]
}
