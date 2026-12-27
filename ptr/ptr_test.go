package ptr_test

import (
	"fmt"
	"testing"

	"github.com/Diaszano/gocore/ptr"
)

func TestValueOr(t *testing.T) {
	if got := ptr.ValueOr(new(0), 10); got != 0 {
		t.Errorf("ValueOr(&0) = %d", got)
	}
	if got := ptr.ValueOr(nil, 10); got != 10 {
		t.Errorf("ValueOr(nil) = %d", got)
	}
}

func ExampleValueOr() {
	var timeout *int
	fmt.Println(ptr.ValueOr(timeout, 30))
	// Output: 30
}
