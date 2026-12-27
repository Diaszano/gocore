// Package slicesx adds the slice operations that the standard slices package lacks.
// No function modifies its input.
package slicesx

import "github.com/Diaszano/gocore/errorsx"

// Filter returns the elements of s for which keep returns true.
func Filter[S ~[]E, E any](s S, keep func(E) bool) S {
	out := make(S, 0)
	for _, v := range s {
		if keep(v) {
			out = append(out, v)
		}
	}
	return out
}

// Partition returns the elements of s that satisfy match, then those that do not.
func Partition[S ~[]E, E any](s S, match func(E) bool) (S, S) {
	matched, rest := make(S, 0), make(S, 0)
	for _, v := range s {
		if match(v) {
			matched = append(matched, v)
		} else {
			rest = append(rest, v)
		}
	}
	return matched, rest
}

// Map returns the result of applying f to every element of s.
func Map[E, R any](s []E, f func(E) R) []R {
	out := make([]R, len(s))
	for i, v := range s {
		out[i] = f(v)
	}
	return out
}

// MapErr is like [Map], but stops at the first error and returns it, with a stack, and a nil slice.
func MapErr[E, R any](s []E, f func(E) (R, error)) ([]R, error) {
	out := make([]R, len(s))
	for i, v := range s {
		r, err := f(v)
		if err != nil {
			return nil, errorsx.Wrap(err)
		}
		out[i] = r
	}
	return out, nil
}

// GroupBy groups the elements of s by the result of key, keeping their order.
func GroupBy[S ~[]E, E any, K comparable](s S, key func(E) K) map[K]S {
	out := make(map[K]S)
	for _, v := range s {
		k := key(v)
		out[k] = append(out[k], v)
	}
	return out
}

// Unique returns the first occurrence of each element of s, in order.
// Unlike [slices.Compact], it does not require s to be sorted.
func Unique[S ~[]E, E comparable](s S) S {
	seen := make(map[E]struct{}, len(s))
	return Filter(s, func(v E) bool {
		_, dup := seen[v]
		seen[v] = struct{}{}
		return !dup
	})
}

// CountFunc returns how many elements of s satisfy match.
func CountFunc[S ~[]E, E any](s S, match func(E) bool) int {
	n := 0
	for _, v := range s {
		if match(v) {
			n++
		}
	}
	return n
}
