// Package mapsx adds the map operations that the standard maps package lacks.
// No function modifies its input.
package mapsx

import (
	"errors"

	"github.com/Diaszano/gocore/errorsx"
)

// ErrDuplicateValue reports a map that cannot be inverted because two keys share a value.
var ErrDuplicateValue = errors.New("mapsx: duplicate value")

// Filter returns the entries of m for which keep returns true.
func Filter[M ~map[K]V, K comparable, V any](m M, keep func(K, V) bool) M {
	out := make(M)
	for k, v := range m {
		if keep(k, v) {
			out[k] = v
		}
	}
	return out
}

// MapValues returns a map with the same keys and f applied to every value.
func MapValues[K comparable, V, R any](m map[K]V, f func(V) R) map[K]R {
	out := make(map[K]R, len(m))
	for k, v := range m {
		out[k] = f(v)
	}
	return out
}

// Invert returns a map from each value of m to its key.
// It returns [ErrDuplicateValue] instead of silently dropping keys.
func Invert[K, V comparable](m map[K]V) (map[V]K, error) {
	out := make(map[V]K, len(m))
	for k, v := range m {
		if _, ok := out[v]; ok {
			return nil, errorsx.Errorf("%w: %v", ErrDuplicateValue, v)
		}
		out[v] = k
	}
	return out, nil
}
