package linked

import (
	"math"
	"slices"
	"testing"
)

// checkLinksUnequal is checkLinks for maps that may hold keys that are not equal to
// themselves, such as NaN, which the hash map cannot look up.
func checkLinksUnequal[K comparable, V any](t *testing.T, m *Map[K, V]) {
	t.Helper()
	count := 0
	var prev *node[K, V]
	for n := m.first; n != nil; n = n.next {
		if n.prev != prev {
			t.Fatalf("node %v has the wrong prev", n.key)
		}
		if n.key == n.key && m.nodes[n.key] != n {
			t.Fatalf("node %v is not the one in the hash map", n.key)
		}
		prev = n
		count++
	}
	if prev != m.last {
		t.Fatal("last does not point at the end of the list")
	}
	if count != len(m.nodes) {
		t.Fatalf("list holds %d nodes, hash map holds %d", count, len(m.nodes))
	}
}

func TestPopRemovesNaNKeys(t *testing.T) {
	nan := math.NaN()
	m := NewMap[float64, int]()
	m.Put(nan, 1)
	m.Put(2, 2)
	m.Put(nan, 3)
	m.Put(4, 4)
	if m.Len() != 4 {
		t.Fatalf("Len = %d, want 4: each NaN is a separate key", m.Len())
	}

	if e := m.PopFirst().MustGet(); !math.IsNaN(e.First) || e.Second != 1 {
		t.Errorf("PopFirst = %v, want (NaN, 1)", e)
	}
	checkLinksUnequal(t, m)
	if m.Len() != 3 {
		t.Errorf("Len after PopFirst = %d, want 3", m.Len())
	}
	if !m.Has(2) || !m.Has(4) {
		t.Error("PopFirst of a NaN key lost another key")
	}

	if e := m.PopLast().MustGet(); e.First != 4 {
		t.Errorf("PopLast = %v, want (4, 4)", e)
	}
	if e := m.PopLast().MustGet(); !math.IsNaN(e.First) || e.Second != 3 {
		t.Errorf("PopLast = %v, want (NaN, 3)", e)
	}
	checkLinksUnequal(t, m)
	if got := slices.Collect(m.Values()); !slices.Equal(got, []int{2}) {
		t.Errorf("Values = %v, want [2]", got)
	}
	if got := m.Get(2).OrElse(-1); got != 2 {
		t.Errorf("Get(2) = %d, want 2", got)
	}
}

// The LRU eviction loop from the package documentation must end even when a key is NaN.
func TestEvictionLoopEndsWithNaNKeys(t *testing.T) {
	const limit = 2
	m := NewMap[float64, int]()
	for i, k := range []float64{math.NaN(), 1, math.NaN(), 2, 3} {
		m.Put(k, i)
		for steps := 0; m.Len() > limit; steps++ {
			if steps > 10 {
				t.Fatalf("eviction loop did not end; Len = %d", m.Len())
			}
			m.PopFirst()
		}
	}
	checkLinksUnequal(t, m)
	if got := slices.Collect(m.Keys()); !slices.Equal(got, []float64{2, 3}) {
		t.Errorf("Keys = %v, want [2 3]", got)
	}
}

func TestSetPopRemovesNaN(t *testing.T) {
	nan := math.NaN()
	s := NewSet(nan, 1, nan)
	if s.Len() != 3 {
		t.Fatalf("Len = %d, want 3", s.Len())
	}
	if v := s.PopFirst().MustGet(); !math.IsNaN(v) {
		t.Errorf("PopFirst = %v, want NaN", v)
	}
	if v := s.PopLast().MustGet(); !math.IsNaN(v) {
		t.Errorf("PopLast = %v, want NaN", v)
	}
	if got := slices.Collect(s.All()); !slices.Equal(got, []float64{1}) {
		t.Errorf("All = %v, want [1]", got)
	}
	checkLinksUnequal(t, &s.m)
}

// Get, Has, Remove, MoveToBack and MoveToFront look keys up in the hash map, so they
// never find a NaN key, as with a built-in map.
func TestLookupsDoNotFindNaN(t *testing.T) {
	nan := math.NaN()
	m := NewMap[float64, int]()
	m.Put(nan, 1)
	if m.Has(nan) || m.Get(nan).IsPresent() || m.Remove(nan).IsPresent() ||
		m.MoveToBack(nan) || m.MoveToFront(nan) {
		t.Error("a lookup found a NaN key")
	}
	if m.Len() != 1 {
		t.Errorf("Len = %d, want 1", m.Len())
	}
	m.Clear()
	if m.Len() != 0 || !m.First().IsEmpty() {
		t.Error("Clear left a NaN key behind")
	}
}

// Add and Remove count NaNs the way set.Set does: each NaN added is new, and none can
// be removed.
func TestSetCountsNaN(t *testing.T) {
	s := NewSet[float64]()
	if n := s.Add(math.NaN(), math.NaN(), 1); n != 3 {
		t.Errorf("Add(NaN, NaN, 1) = %d, want 3", n)
	}
	if n := s.Remove(math.NaN(), 1); n != 1 {
		t.Errorf("Remove(NaN, 1) = %d, want 1", n)
	}
}
