package concurrent

import (
	"slices"
	"sync"
	"testing"
)

func TestSet(t *testing.T) {
	var s Set[string]
	if s.Has("a") || s.Remove("a") || s.Len() != 0 {
		t.Errorf("the zero value is not empty")
	}
	if got := s.Snapshot(); got == nil || len(got) != 0 {
		t.Errorf("Snapshot() of the zero value = %#v", got)
	}
	s.Clear()
	if !s.Add("a") || s.Add("a") || !s.Add("b") || s.Len() != 2 || !s.Has("a") {
		t.Errorf("Add is wrong: %v", s.Snapshot())
	}
	if got := slices.Sorted(s.All()); !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("All() = %v", got)
	}
	for range s.All() {
		break
	}
	if !s.Remove("a") || s.Remove("a") || s.Has("a") {
		t.Errorf("Remove is wrong")
	}
	s.Clear()
	if s.Len() != 0 {
		t.Errorf("Clear left %d values", s.Len())
	}

	// Add lets exactly one goroutine claim each value.
	var claims Map[int, int]
	var wg sync.WaitGroup
	var ints Set[int]
	for range 8 {
		wg.Go(func() {
			for i := range 200 {
				if ints.Add(i) {
					claims.Merge(i, 1, func(a, b int) int { return a + b })
				}
			}
		})
	}
	wg.Wait()
	if claims.Len() != 200 || claims.RemoveIf(func(_, n int) bool { return n == 1 }) != 200 {
		t.Errorf("some value was claimed by more than one goroutine, or by none")
	}
}
