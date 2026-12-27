package keyedmap_test

import (
	"fmt"
	"maps"
	"strings"
	"testing"

	"github.com/Diaszano/gocore/keyedmap"
)

func TestMap(t *testing.T) {
	m := keyedmap.New[int](strings.ToLower)
	m.Set("Go", 1)
	m.Set("GO", 2)
	m.Set("c", 3)

	if v, ok := m.Get("go"); !ok || v != 2 || m.Len() != 2 {
		t.Errorf("Get = %d, %t; Len = %d", v, ok, m.Len())
	}
	if got := maps.Collect(m.All()); !maps.Equal(got, map[string]int{"GO": 2, "c": 3}) {
		t.Errorf("All = %v", got)
	}

	visited := 0
	for range m.All() {
		visited++
		break
	}
	if visited != 1 {
		t.Errorf("visited %d entries after break", visited)
	}

	m.Delete("gO")
	m.Delete("missing")
	if _, ok := m.Get("go"); ok || m.Len() != 1 {
		t.Errorf("after Delete: Len = %d", m.Len())
	}
}

func ExampleNew() {
	type user struct {
		email string
		tags  []string
	}
	visits := keyedmap.New[int](func(u user) string { return u.email })
	visits.Set(user{email: "ana@example.com", tags: []string{"admin"}}, 3)

	fmt.Println(visits.Get(user{email: "ana@example.com"}))
	// Output: 3 true
}
