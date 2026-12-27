// Package envx reads environment variables into typed values and structs.
// An empty variable counts as unset, and errors never include values, which may be secrets.
package envx

import (
	"encoding"
	"errors"
	"os"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/Diaszano/gocore/errorsx"
)

// Errors returned by this package. Use errors.Is to check for them.
var (
	// ErrNotSet reports a required variable that is unset.
	ErrNotSet = errors.New("envx: variable not set")
	// ErrInvalid reports a value that cannot be converted to the wanted type.
	ErrInvalid = errors.New("envx: invalid value")
	// ErrUnsupported reports a Go type that cannot be read from a variable.
	ErrUnsupported = errors.New("envx: unsupported type")
)

// Get reads key as a T, returning [ErrNotSet] if it is unset.
// T may be a string, bool, number, [time.Duration], [encoding.TextUnmarshaler], pointer or slice.
func Get[T any](key string) (T, error) {
	var out, zero T
	raw := os.Getenv(key) //nolint:env-root
	if raw == "" {
		return zero, errorsx.Errorf("%w: %s", ErrNotSet, key)
	}
	if err := set(reflect.ValueOf(&out).Elem(), key, raw); err != nil {
		return zero, errorsx.Wrap(err)
	}
	return out, nil
}

// GetOr is like [Get], but returns fallback if key is unset. An invalid value is still an error.
func GetOr[T any](key string, fallback T) (T, error) {
	if os.Getenv(key) == "" { //nolint:env-root
		return fallback, nil
	}
	out, err := Get[T](key)
	return out, errorsx.Wrap(err)
}

// Parse fills a struct from the tags env:"NAME", default:"value", required:"true" and, on nested
// structs, envPrefix:"DB_". It reports every problem at once, joined in a single error.
func Parse[T any]() (T, error) {
	var out, zero T
	v := reflect.ValueOf(&out).Elem()
	if v.Kind() != reflect.Struct {
		return zero, errorsx.Errorf("%w: %s is not a struct", ErrUnsupported, v.Type())
	}
	if err := parseStruct(v, ""); err != nil {
		return zero, errorsx.Wrap(err)
	}
	return out, nil
}

func parseStruct(v reflect.Value, prefix string) error {
	var errs []error
	for field, value := range v.Fields() {
		if !field.IsExported() && !field.Anonymous {
			if _, tagged := field.Tag.Lookup("env"); tagged {
				errs = append(
					errs,
					errorsx.Errorf("%w: unexported field %s", ErrUnsupported, field.Name),
				)
			}
			continue
		}
		errs = append(errs, parseField(field, value, prefix))
	}
	return errors.Join(errs...)
}

func parseField(field reflect.StructField, value reflect.Value, prefix string) error {
	name, tagged := field.Tag.Lookup("env")
	if !tagged {
		switch {
		case value.Kind() == reflect.Struct:
			return parseStruct(value, prefix+field.Tag.Get("envPrefix"))
		case value.Kind() == reflect.Pointer && value.Type().Elem().Kind() == reflect.Struct:
			return errorsx.Errorf(
				"%w: nested struct %s must not be a pointer",
				ErrUnsupported,
				field.Name,
			)
		}
		return nil
	}

	key := prefix + name
	if !value.CanSet() {
		return errorsx.Errorf("%w: unexported field %s", ErrUnsupported, field.Name)
	}
	raw := os.Getenv(key) //nolint:env-root
	if raw == "" {
		raw = field.Tag.Get("default")
	}
	if raw == "" {
		if field.Tag.Get("required") == "true" {
			return errorsx.Errorf("%w: %s", ErrNotSet, key)
		}
		return nil
	}
	return set(value, key, raw)
}

func set(v reflect.Value, key, raw string) error {
	if u, ok := v.Addr().Interface().(encoding.TextUnmarshaler); ok {
		return invalid(u.UnmarshalText([]byte(raw)), v, key)
	}
	if v.Type() == reflect.TypeFor[time.Duration]() {
		d, err := time.ParseDuration(raw)
		v.SetInt(int64(d))
		return invalid(err, v, key)
	}

	var err error
	switch v.Kind() {
	case reflect.String:
		v.SetString(raw)
	case reflect.Bool:
		var b bool
		b, err = strconv.ParseBool(raw)
		v.SetBool(b)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		var n int64
		n, err = strconv.ParseInt(raw, 10, v.Type().Bits())
		v.SetInt(n)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		var n uint64
		n, err = strconv.ParseUint(raw, 10, v.Type().Bits())
		v.SetUint(n)
	case reflect.Float32, reflect.Float64:
		var n float64
		n, err = strconv.ParseFloat(raw, v.Type().Bits())
		v.SetFloat(n)
	case reflect.Pointer:
		v.Set(reflect.New(v.Type().Elem()))
		return set(v.Elem(), key, raw)
	case reflect.Slice:
		return setSlice(v, key, raw)
	default:
		return errorsx.Errorf("%w: %s for %s", ErrUnsupported, v.Type(), key)
	}
	return invalid(err, v, key)
}

func setSlice(v reflect.Value, key, raw string) error {
	if v.Type().Elem().Kind() == reflect.Uint8 {
		v.SetBytes([]byte(raw))
		return nil
	}
	parts := strings.Split(raw, ",")
	v.Set(reflect.MakeSlice(v.Type(), len(parts), len(parts)))
	for i, part := range parts {
		if err := set(v.Index(i), key, strings.TrimSpace(part)); err != nil {
			return err
		}
	}
	return nil
}

func invalid(err error, v reflect.Value, key string) error {
	if err == nil {
		return nil
	}
	return errorsx.Errorf("%w: %s: expected %s", ErrInvalid, key, v.Type())
}
