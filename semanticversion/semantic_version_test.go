package semanticversion

import (
	"cmp"
	"errors"
	"testing"

	"github.com/Diaszano/gocore/errorsx"
)

func TestNew(t *testing.T) {
	got, err := New(" 1.2.3-alpha.1+build.123 ")
	want := SemanticVersion{1, 2, 3, "alpha.1", "build.123"}
	if err != nil || got != want {
		t.Fatalf("New() = %+v, %v; want %+v", got, err, want)
	}

	for input, wantErr := range map[string]error{
		"   ":                      ErrEmpty,
		"1.2":                      ErrInvalid,
		"v1.2.3":                   ErrInvalid,
		"01.2.3":                   ErrInvalid,
		"1.2.3-01":                 ErrInvalid,
		"99999999999999999999.0.0": ErrInvalid,
	} {
		if got, err := New(input); got != (SemanticVersion{}) || !errors.Is(err, wantErr) {
			t.Errorf("New(%q) = %+v, %v; want %v", input, got, err, wantErr)
		}
	}
}

func TestString(t *testing.T) {
	for _, input := range []string{"0.0.0", "1.2.3-rc.1", "1.2.3+build.1", "1.2.3-rc.1+build.1"} {
		sv, err := New(input)
		if err != nil || sv.String() != input {
			t.Errorf("New(%q).String() = %v, %v", input, sv, err)
		}
	}
}

func TestCompare(t *testing.T) {
	ordered := []string{
		"1.0.0-alpha", "1.0.0-alpha.1", "1.0.0-alpha.beta", "1.0.0-beta", "1.0.0-beta.2",
		"1.0.0-beta.11", "1.0.0-beta.99999999999999999999", "1.0.0-rc.1", "1.0.0",
		"1.0.1", "1.2.0", "2.0.0",
	}
	for i, a := range ordered {
		for j, b := range ordered {
			va, errA := New(a)
			vb, errB := New(b)
			if errA != nil || errB != nil {
				t.Fatal(errA, errB)
			}
			if got := va.Compare(vb); got != cmp.Compare(i, j) {
				t.Errorf("Compare(%q, %q) = %d", a, b, got)
			}
		}
	}

	a, b := SemanticVersion{
		major:         1,
		buildMetadata: "a",
	}, SemanticVersion{
		major:         1,
		buildMetadata: "b",
	}
	if got := a.Compare(b); got != 0 {
		t.Errorf("build metadata must be ignored, got %d", got)
	}
}

func TestMustNew(t *testing.T) {
	if got := MustNew("1.2.3").String(); got != "1.2.3" {
		t.Errorf("MustNew() = %s", got)
	}

	defer func() {
		if err, _ := recover().(error); !errors.Is(err, ErrInvalid) {
			t.Errorf("panic = %v, want %v", err, ErrInvalid)
		}
	}()
	MustNew("1.2")
}

func TestErrorsCarryStack(t *testing.T) {
	for _, input := range []string{"", "x", "99999999999999999999.0.0"} {
		if _, err := New(input); errorsx.Stack(err) == "" {
			t.Errorf("New(%q) error has no stack", input)
		}
	}
}
