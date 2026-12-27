package envx_test

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Diaszano/gocore/envx"
)

type port uint16

func check[T any](t *testing.T, raw string, want T) {
	t.Helper()
	t.Setenv("X", raw)
	got, err := envx.Get[T]("X")
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("Get[%T](%q) = %v, %v", want, raw, got, err)
	}
}

func TestGetTypes(t *testing.T) {
	check(t, "a b", "a b")
	check(t, "true", true)
	check(t, "-8", int8(-8))
	check(t, "8080", port(8080))
	check(t, "1.5", 1.5)
	check(t, "1h30m", 90*time.Minute)
	check(t, "warn", slog.LevelWarn)
	check(t, "2026-01-02T03:04:05Z", time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC))
	check(t, "3", new(3))
	check(t, "a, b", []string{"a", "b"})
	check(t, "1s,2s", []time.Duration{time.Second, 2 * time.Second})
	check(t, "a,b", []byte("a,b"))
}

func failure[T any](t *testing.T, raw string, want error) {
	t.Helper()
	t.Setenv("X", raw)
	var zero T
	got, err := envx.Get[T]("X")
	if !errors.Is(err, want) || !reflect.DeepEqual(got, zero) {
		t.Errorf("Get[%T](%q) = %v, %v; want %v", zero, raw, got, err, want)
	}
	if err != nil && raw != "" && strings.Contains(err.Error(), raw) {
		t.Errorf("error leaks the value: %v", err)
	}
}

func TestGetErrors(t *testing.T) {
	failure[int](t, "", envx.ErrNotSet)
	failure[int](t, "s3cret", envx.ErrInvalid)
	failure[int8](t, "128", envx.ErrInvalid)
	failure[uint](t, "-1", envx.ErrInvalid)
	failure[bool](t, "s3cret", envx.ErrInvalid)
	failure[float32](t, "s3cret", envx.ErrInvalid)
	failure[time.Duration](t, "s3cret", envx.ErrInvalid)
	failure[time.Time](t, "s3cret", envx.ErrInvalid)
	failure[[]int](t, "1,s3cret", envx.ErrInvalid)
	failure[*int](t, "s3cret", envx.ErrInvalid)
	failure[map[string]string](t, "s3cret", envx.ErrUnsupported)
}

func TestGetOr(t *testing.T) {
	t.Setenv("X", "")
	if got, err := envx.GetOr("X", 5); got != 5 || err != nil {
		t.Errorf("unset = %d, %v", got, err)
	}
	t.Setenv("X", "7")
	if got, err := envx.GetOr("X", 5); got != 7 || err != nil {
		t.Errorf("set = %d, %v", got, err)
	}
	t.Setenv("X", "x")
	if _, err := envx.GetOr("X", 5); !errors.Is(err, envx.ErrInvalid) {
		t.Errorf("invalid = %v", err)
	}
}

type database struct {
	URL  string `env:"URL"  required:"true"`
	Pool int    `env:"POOL"                 default:"10"`
}

type Shared struct {
	Name string `env:"NAME"`
}

type config struct {
	Shared

	Port    port          `env:"PORT"    default:"8080"`
	Timeout time.Duration `env:"TIMEOUT" default:"5s"`
	Debug   *bool         `env:"DEBUG"`
	DB      database      `                             envPrefix:"DB_"`
	Ignored string
	hidden  string
}

func TestParse(t *testing.T) {
	t.Setenv("NAME", "api")
	t.Setenv("PORT", "9000")
	t.Setenv("DB_URL", "postgres://db")

	got, err := envx.Parse[config]()
	want := config{
		Shared:  Shared{Name: "api"},
		Port:    9000,
		Timeout: 5 * time.Second,
		DB:      database{URL: "postgres://db", Pool: 10},
	}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("Parse = %+v, %v", got, err)
	}
}

func TestParseReportsEveryProblem(t *testing.T) {
	t.Setenv("PORT", "x")
	t.Setenv("DB_URL", "")

	got, err := envx.Parse[config]()
	if !errors.Is(err, envx.ErrInvalid) || !errors.Is(err, envx.ErrNotSet) {
		t.Errorf("err = %v", err)
	}
	if !reflect.DeepEqual(got, config{}) {
		t.Errorf("Parse returned a partial value: %+v", got)
	}
}

func TestParseUnsupported(t *testing.T) {
	_, notStruct := envx.Parse[int]()
	_, unexported := envx.Parse[struct {
		a string `env:"A"`
	}]()
	_, pointer := envx.Parse[struct{ DB *database }]()
	_, embedded := envx.Parse[struct {
		port `env:"A"`
	}]()

	for name, err := range map[string]error{
		"not a struct": notStruct, "unexported": unexported, "pointer": pointer, "embedded": embedded,
	} {
		if !errors.Is(err, envx.ErrUnsupported) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}

func ExampleParse() {
	_ = os.Setenv("APP_PORT", "9000")
	defer func() { _ = os.Unsetenv("APP_PORT") }()

	type Config struct {
		Port    int           `env:"APP_PORT"    required:"true"`
		Timeout time.Duration `env:"APP_TIMEOUT"                 default:"30s"`
	}
	cfg, err := envx.Parse[Config]()
	fmt.Println(cfg.Port, cfg.Timeout, err)
	// Output: 9000 30s <nil>
}
