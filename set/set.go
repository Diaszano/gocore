// Package set implements a set of comparable values on top of the built-in map.
package set

import (
	"iter"
	"maps"
)

// Set is a set of values; len gives its size. Create it with [New], as a nil Set cannot be added to.
type Set[E comparable] map[E]struct{}

// New returns a set holding values.
func New[E comparable](values ...E) Set[E] {
	s := make(Set[E], len(values))
	s.Add(values...)
	return s
}

// Add inserts values into s.
func (s Set[E]) Add(values ...E) {
	for _, v := range values {
		s[v] = struct{}{}
	}
}

// Delete removes values from s; missing values are ignored.
func (s Set[E]) Delete(values ...E) {
	for _, v := range values {
		delete(s, v)
	}
}

// Contains reports whether v is in s.
func (s Set[E]) Contains(v E) bool {
	_, ok := s[v]
	return ok
}

// All iterates over the values of s in no particular order.
func (s Set[E]) All() iter.Seq[E] {
	return maps.Keys(s)
}

// Union returns a new set with the values in s or other.
func (s Set[E]) Union(other Set[E]) Set[E] {
	out := make(Set[E], max(len(s), len(other)))
	maps.Copy(out, s)
	maps.Copy(out, other)
	return out
}

// Intersection returns a new set with the values in both s and other.
func (s Set[E]) Intersection(other Set[E]) Set[E] {
	out := New[E]()
	for v := range s {
		if other.Contains(v) {
			out.Add(v)
		}
	}
	return out
}

// Difference returns a new set with the values of s that are not in other.
func (s Set[E]) Difference(other Set[E]) Set[E] {
	out := New[E]()
	for v := range s {
		if !other.Contains(v) {
			out.Add(v)
		}
	}
	return out
}

// IsSubset reports whether every value of s is in other.
func (s Set[E]) IsSubset(other Set[E]) bool {
	if len(s) > len(other) {
		return false
	}
	for v := range s {
		if !other.Contains(v) {
			return false
		}
	}
	return true
}
