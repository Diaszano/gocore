// Package ptr helps with optional values held in pointers.
// To get a pointer to a value, use the built-in new, as in new(42).
package ptr

// ValueOr returns *p, or fallback if p is nil.
func ValueOr[T any](p *T, fallback T) T {
	if p == nil {
		return fallback
	}
	return *p
}
