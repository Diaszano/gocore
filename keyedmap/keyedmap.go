// Package keyedmap implements a map whose key identity is derived by a function.
// Use it when keys are not comparable, or when only some of their fields identify them.
package keyedmap

import "iter"

type entry[K, V any] struct {
	key   K
	value V
}

// Map stores values under keys that are equal when their IDs are equal. Create it with [New].
type Map[K any, ID comparable, V any] struct {
	id      func(K) ID
	entries map[ID]entry[K, V]
}

// New returns an empty Map that identifies each key by id(key).
func New[V, K any, ID comparable](id func(K) ID) *Map[K, ID, V] {
	return &Map[K, ID, V]{id: id, entries: make(map[ID]entry[K, V])}
}

// Set stores value under key, replacing the previous key and value with the same ID.
func (m *Map[K, ID, V]) Set(key K, value V) {
	m.entries[m.id(key)] = entry[K, V]{key, value}
}

// Get returns the value stored under key and whether it was found.
func (m *Map[K, ID, V]) Get(key K) (V, bool) {
	e, ok := m.entries[m.id(key)]
	return e.value, ok
}

// Delete removes key; a missing key is ignored.
func (m *Map[K, ID, V]) Delete(key K) {
	delete(m.entries, m.id(key))
}

// Len returns the number of entries.
func (m *Map[K, ID, V]) Len() int {
	return len(m.entries)
}

// All iterates over the keys and values in no particular order.
func (m *Map[K, ID, V]) All() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		for _, e := range m.entries {
			if !yield(e.key, e.value) {
				return
			}
		}
	}
}
