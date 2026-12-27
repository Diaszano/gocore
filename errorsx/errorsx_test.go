package errorsx_test

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/Diaszano/gocore/errorsx"
)

func TestStackStartsAtCaller(t *testing.T) {
	for name, err := range map[string]error{
		"New":    errorsx.New("boom"),
		"Errorf": errorsx.Errorf("read: %w", io.EOF),
		"Wrap":   errorsx.Wrap(io.EOF),
	} {
		first, _, _ := strings.Cut(errorsx.Stack(err), "\n")
		if !strings.HasSuffix(first, "errorsx_test.TestStackStartsAtCaller") {
			t.Errorf("%s: first frame = %q", name, first)
		}
	}
}

func TestChain(t *testing.T) {
	inner := errorsx.Wrap(io.EOF)
	for _, outer := range []error{
		errorsx.Wrap(inner),
		errorsx.Errorf("load: %w", inner),
		fmt.Errorf("load: %w", inner),
	} {
		if !errors.Is(outer, io.EOF) {
			t.Errorf("%v does not match io.EOF", outer)
		}
		if errorsx.Stack(outer) != errorsx.Stack(inner) {
			t.Errorf("%v lost the original stack", outer)
		}
	}
	if got := errorsx.Errorf("load: %w", inner).Error(); got != "load: EOF" {
		t.Errorf("Error() = %q", got)
	}
}

func TestNoStack(t *testing.T) {
	if err := errorsx.Wrap(nil); err != nil {
		t.Errorf("Wrap(nil) = %v", err)
	}
	if got := errorsx.Stack(io.EOF) + errorsx.Stack(nil); got != "" {
		t.Errorf("Stack = %q", got)
	}
}

func ExampleWrap() {
	err := errorsx.Wrap(io.ErrUnexpectedEOF)

	fmt.Println(err)
	fmt.Println(errors.Is(err, io.ErrUnexpectedEOF))
	fmt.Println(errorsx.Stack(err) != "")
	// Output:
	// unexpected EOF
	// true
	// true
}
