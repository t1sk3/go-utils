package concurrent

import (
	"maps"
	"math"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/t1sk3/go-utils/types/optional"
)

func TestZeroValue(t *testing.T) {
	var m Map[string, int]
	if m.Len() != 0 || m.Has("a") || m.Get("a").IsPresent() || m.Remove("a").IsPresent() {
		t.Error("the zero value reports a key")
	}
	m.Clear()
	if got := m.Snapshot(); got == nil || len(got) != 0 {
		t.Errorf("Snapshot = %#v", got)
	}
	for range m.All() {
		t.Error("All yielded a value")
	}
	if got := m.Put("a", 1); got.IsPresent() {
		t.Errorf("first Put = %v", got)
	}
}

func TestPutGetRemove(t *testing.T) {
	var m Map[string, int]
	m.Put("a", 1)
	if got := m.Put("a", 2); got != optional.Of(1) {
		t.Errorf("Put returned %v", got)
	}
	if got := m.Get("a"); got != optional.Of(2) || !m.Has("a") || m.Len() != 1 {
		t.Errorf("Get = %v, Len = %d", got, m.Len())
	}
	if got := m.Remove("a"); got != optional.Of(2) || m.Has("a") {
		t.Errorf("Remove = %v", got)
	}
	m.Put("b", 1)
	m.Clear()
	if m.Len() != 0 {
		t.Errorf("Len after Clear = %d", m.Len())
	}
}

func TestPutIfAbsent(t *testing.T) {
	var m Map[string, int]
	if v, stored := m.PutIfAbsent("a", 1); v != 1 || !stored {
		t.Errorf("first = %d, %v", v, stored)
	}
	if v, stored := m.PutIfAbsent("a", 2); v != 1 || stored {
		t.Errorf("second = %d, %v", v, stored)
	}
}

func TestCompute(t *testing.T) {
	var m Map[string, int]
	inc := func(v int, present bool) (int, bool) { return v + 1, true }
	if got := m.Compute("a", inc); got != optional.Of(1) {
		t.Errorf("Compute on a missing key = %v", got)
	}
	if got := m.Compute("a", inc); got != optional.Of(2) {
		t.Errorf("Compute on a present key = %v", got)
	}
	got := m.Compute("a", func(v int, present bool) (int, bool) {
		if !present || v != 2 {
			t.Errorf("f received %d, %v", v, present)
		}
		return 0, false
	})
	if got.IsPresent() || m.Has("a") {
		t.Errorf("after removing: %v", got)
	}
	if got := m.Compute("missing", func(int, bool) (int, bool) { return 0, false }); got.IsPresent() || m.Len() != 0 {
		t.Errorf("removing a missing key: %v", got)
	}
}

func TestMerge(t *testing.T) {
	var m Map[string, int]
	add := func(a, b int) int { return a + b }
	if got := m.Merge("a", 1, add); got != 1 {
		t.Errorf("first Merge = %d", got)
	}
	if got := m.Merge("a", 2, add); got != 3 {
		t.Errorf("second Merge = %d", got)
	}
}

func TestComputeIfAbsentRunsOncePerKey(t *testing.T) {
	var m Map[int, int]
	var calls atomic.Int64
	var wg sync.WaitGroup
	const goroutines, keys = 32, 10
	for range goroutines {
		wg.Go(func() {
			for k := range keys {
				got := m.ComputeIfAbsent(k, func(k int) int {
					calls.Add(1)
					return k * 2
				})
				if got != k*2 {
					t.Errorf("ComputeIfAbsent(%d) = %d", k, got)
				}
			}
		})
	}
	wg.Wait()
	if got := calls.Load(); got != keys {
		t.Errorf("f ran %d times for %d keys", got, keys)
	}
}

// TestConcurrentUpdates loses counts if compound updates are not atomic, and the race
// detector fails it if any path is unlocked.
func TestConcurrentUpdates(t *testing.T) {
	var m Map[string, int]
	var wg sync.WaitGroup
	const goroutines, rounds = 16, 500
	add := func(a, b int) int { return a + b }
	for range goroutines {
		wg.Go(func() {
			for range rounds {
				m.Merge("merge", 1, add)
				m.Compute("compute", func(v int, _ bool) (int, bool) { return v + 1, true })
				m.Get("merge")
				m.Has("compute")
				m.Len()
				for range m.All() {
					break
				}
			}
		})
	}
	wg.Wait()
	want := map[string]int{"merge": goroutines * rounds, "compute": goroutines * rounds}
	if got := m.Snapshot(); !maps.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestSnapshotIsIndependent(t *testing.T) {
	var m Map[string, int]
	m.Put("a", 1)
	s := m.Snapshot()
	s["b"] = 2
	m.Put("c", 3)
	if m.Has("b") || len(s) != 2 {
		t.Errorf("Snapshot shares storage: map %v, snapshot %v", m.Snapshot(), s)
	}
}

func TestAllAllowsCallsDuringLoop(t *testing.T) {
	var m Map[int, int]
	for i := range 10 {
		m.Put(i, i)
	}
	count := 0
	for k := range m.All() { // This would deadlock if the loop held the lock.
		m.Remove(k)
		count++
	}
	if count != 10 || m.Len() != 0 {
		t.Errorf("visited %d, left %d", count, m.Len())
	}
}

func BenchmarkGetParallel(b *testing.B) {
	var m Map[int, int]
	for i := range 1024 {
		m.Put(i, i)
	}
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			m.Get(i & 1023)
			i++
		}
	})
}

func BenchmarkMergeParallel(b *testing.B) {
	var m Map[int, int]
	add := func(a, c int) int { return a + c }
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			m.Merge(i&1023, 1, add)
			i++
		}
	})
}

func TestPanicInFunctionLeavesMapUnchanged(t *testing.T) {
	var m Map[string, int]
	m.Put("a", 1)
	mustPanic := func(name string, f func()) {
		t.Helper()
		defer func() {
			if recover() == nil {
				t.Errorf("%s did not panic", name)
			}
		}()
		f()
	}
	mustPanic("ComputeIfAbsent", func() { m.ComputeIfAbsent("b", func(string) int { panic("boom") }) })
	mustPanic("Compute", func() { m.Compute("a", func(int, bool) (int, bool) { panic("boom") }) })
	mustPanic("Merge", func() { m.Merge("a", 5, func(int, int) int { panic("boom") }) })

	if got := m.Snapshot(); len(got) != 1 || got["a"] != 1 {
		t.Fatalf("after panics, Snapshot() = %v, want map[a:1]", got)
	}
	m.Put("b", 2) // would deadlock if a panic had left the lock held
	if m.Len() != 2 {
		t.Fatalf("Len() = %d, want 2", m.Len())
	}
}

// A lookup with an unhashable key panics. Every method must release its lock on the way
// out, or the Map is unusable for whoever recovers.
func TestUnhashableKeyDoesNotLeakLock(t *testing.T) {
	bad := []int{1}
	calls := map[string]func(m *Map[any, int]){
		"Get":             func(m *Map[any, int]) { m.Get(bad) },
		"Has":             func(m *Map[any, int]) { m.Has(bad) },
		"Put":             func(m *Map[any, int]) { m.Put(bad, 1) },
		"PutIfAbsent":     func(m *Map[any, int]) { m.PutIfAbsent(bad, 1) },
		"Remove":          func(m *Map[any, int]) { m.Remove(bad) },
		"ComputeIfAbsent": func(m *Map[any, int]) { m.ComputeIfAbsent(bad, func(any) int { return 1 }) },
		"Compute":         func(m *Map[any, int]) { m.Compute(bad, func(int, bool) (int, bool) { return 1, true }) },
		"Merge":           func(m *Map[any, int]) { m.Merge(bad, 1, func(a, b int) int { return a + b }) },
		"GetOrDefault":    func(m *Map[any, int]) { m.GetOrDefault(bad, 0) },
		"Replace":         func(m *Map[any, int]) { m.Replace(bad, 1) },
		"ComputeIfPresent": func(m *Map[any, int]) {
			m.ComputeIfPresent(bad, func(int) (int, bool) { return 1, true })
		},
		"CompareAndSwap":   func(m *Map[any, int]) { CompareAndSwap(m, any(bad), 1, 2) },
		"CompareAndDelete": func(m *Map[any, int]) { CompareAndDelete(m, any(bad), 1) },
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			var m Map[any, int]
			m.Put("a", 1)
			func() {
				defer func() {
					if recover() == nil {
						t.Errorf("no panic for an unhashable key")
					}
				}()
				call(&m)
			}()
			done := make(chan struct{})
			go func() {
				defer close(done)
				m.Put("b", 2)
				m.Get("a")
			}()
			select {
			case <-done:
			case <-time.After(5 * time.Second):
				t.Fatal("the Map is still locked after the panic")
			}
		})
	}
}

func TestMapAdditions(t *testing.T) {
	var m Map[string, int]
	if m.GetOrDefault("a", 7) != 7 || m.Has("a") {
		t.Errorf("GetOrDefault of a missing key did not return the fallback, or stored it")
	}
	if m.Replace("a", 1).IsPresent() || m.Has("a") {
		t.Errorf("Replace of a missing key stored a value")
	}
	called := false
	if m.ComputeIfPresent("a", func(int) (int, bool) { called = true; return 1, true }).IsPresent() || called || m.Has("a") {
		t.Errorf("ComputeIfPresent ran for a missing key")
	}
	m.Put("a", 0)
	if m.GetOrDefault("a", 7) != 0 {
		t.Errorf("GetOrDefault of a present zero value returned the fallback")
	}
	if old, ok := m.Replace("a", 5).Value(); !ok || old != 0 || m.Get("a").OrElse(0) != 5 {
		t.Errorf("Replace = %v, %v", old, ok)
	}
	if v, ok := m.ComputeIfPresent("a", func(v int) (int, bool) { return v * 2, true }).Value(); !ok || v != 10 {
		t.Errorf("ComputeIfPresent = %v, %v", v, ok)
	}
	if m.ComputeIfPresent("a", func(int) (int, bool) { return 0, false }).IsPresent() || m.Has("a") {
		t.Errorf("ComputeIfPresent returning false did not remove the entry")
	}

	for i, k := range []string{"a", "b", "c", "d"} {
		m.Put(k, i)
	}
	if got := slices.Sorted(m.Keys()); !slices.Equal(got, []string{"a", "b", "c", "d"}) {
		t.Errorf("Keys() = %v", got)
	}
	if got := slices.Sorted(m.Values()); !slices.Equal(got, []int{0, 1, 2, 3}) {
		t.Errorf("Values() = %v", got)
	}
	for range m.Keys() {
		break
	}
	for range m.Values() {
		break
	}
	if n := m.RemoveIf(func(_ string, v int) bool { return v%2 == 1 }); n != 2 || m.Len() != 2 || m.Has("b") {
		t.Errorf("RemoveIf removed %d, leaving %v", n, m.Snapshot())
	}
	var empty Map[string, int]
	if empty.RemoveIf(func(string, int) bool { return true }) != 0 {
		t.Errorf("RemoveIf on the zero value removed something")
	}
}

func TestCompareAndSwap(t *testing.T) {
	var m Map[string, int]
	if CompareAndSwap(&m, "a", 0, 1) || CompareAndDelete(&m, "a", 0) || m.Has("a") {
		t.Errorf("a compare operation succeeded on a missing key")
	}
	m.Put("a", 1)
	if CompareAndSwap(&m, "a", 2, 3) || !CompareAndSwap(&m, "a", 1, 3) || m.Get("a").OrElse(0) != 3 {
		t.Errorf("CompareAndSwap is wrong: %v", m.Snapshot())
	}
	if CompareAndDelete(&m, "a", 1) || !CompareAndDelete(&m, "a", 3) || m.Has("a") {
		t.Errorf("CompareAndDelete is wrong: %v", m.Snapshot())
	}

	// Many goroutines incrementing with CompareAndSwap lose no update.
	m.Put("n", 0)
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 500 {
				for {
					v := m.Get("n").OrElse(0)
					if CompareAndSwap(&m, "n", v, v+1) {
						break
					}
				}
			}
		})
	}
	wg.Wait()
	if got := m.Get("n").OrElse(0); got != 4000 {
		t.Errorf("counter = %d after 4000 increments", got)
	}
}

// ComputeIfPresent and RemoveIf take functions too, so the promise in the Map
// documentation holds for them: a panic reaches the caller and changes nothing.
func TestPanicInAddedFunctionsLeavesMapUnchanged(t *testing.T) {
	var m Map[int, int]
	for i := range 20 {
		m.Put(i, i)
	}
	mustPanic := func(name string, f func()) {
		t.Helper()
		defer func() {
			if recover() == nil {
				t.Errorf("%s did not panic", name)
			}
		}()
		f()
	}
	mustPanic("ComputeIfPresent", func() { m.ComputeIfPresent(3, func(int) (int, bool) { panic("boom") }) })
	calls := 0
	mustPanic("RemoveIf", func() {
		m.RemoveIf(func(k, v int) bool {
			calls++
			if calls == 10 {
				panic("boom")
			}
			return true
		})
	})
	if m.Len() != 20 {
		t.Errorf("after a panicking RemoveIf the Map holds %d entries, want 20", m.Len())
	}
	m.Put(99, 99) // would deadlock if a panic had left the lock held
}

// RemoveIf counts only what it removed: like delete, it cannot remove a NaN key.
func TestRemoveIfNaNKey(t *testing.T) {
	var m Map[float64, int]
	m.Put(math.NaN(), 1)
	m.Put(2, 2)
	if got := m.RemoveIf(func(float64, int) bool { return true }); got != 1 || m.Len() != 1 {
		t.Errorf("RemoveIf of everything = %d, leaving %d entries; want 1 and 1", got, m.Len())
	}
}
