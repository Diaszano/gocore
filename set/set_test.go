package set_test

import (
	"fmt"
	"maps"
	"slices"
	"testing"

	"github.com/Diaszano/gocore/set"
)

func TestSet(t *testing.T) {
	a, b := set.New(1, 2, 2), set.New(2, 3)
	for name, tc := range map[string]struct{ got, want set.Set[int] }{
		"New":          {a, set.New(1, 2)},
		"Union":        {a.Union(b), set.New(1, 2, 3)},
		"Intersection": {a.Intersection(b), set.New(2)},
		"Difference":   {a.Difference(b), set.New(1)},
	} {
		if !maps.Equal(tc.got, tc.want) {
			t.Errorf("%s = %v, want %v", name, tc.got, tc.want)
		}
	}

	if !set.New(2).IsSubset(a) || a.IsSubset(b) || a.IsSubset(set.New(1)) {
		t.Error("IsSubset is wrong")
	}

	a.Delete(1, 99)
	if a.Contains(1) || !a.Contains(2) || len(a) != 1 {
		t.Errorf("after Delete: %v", a)
	}
}

func ExampleSet_All() {
	tags := set.New("go", "cli", "go")
	fmt.Println(slices.Sorted(tags.All()))
	// Output: [cli go]
}
