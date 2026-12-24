package concurrent

import (
	"maps"
	"math"
	"sync"
	"testing"
)

func TestShardedMap(t *testing.T) {
	for _, shards := range []int{0, 1, 3, 16} {
		m := NewShardedMap[int, int](shards)
		if n := len(m.shards); n&(n-1) != 0 || n < max(shards, 1) || n > maxShards {
			t.Errorf("NewShardedMap(%d) has %d shards, want a power of two at least that", shards, n)
		}
		want := map[int]int{}
		for i := range 200 {
			if m.Put(i, i).IsPresent() {
				t.Fatalf("Put of new key %d returned a previous value", i)
			}
			want[i] = i
		}
		if m.Len() != 200 || !maps.Equal(m.Snapshot(), want) {
			t.Errorf("%d shards: Len() = %d", shards, m.Len())
		}
		if v, ok := m.Get(7).Value(); !ok || v != 7 || !m.Has(7) || m.Has(999) || m.GetOrDefault(999, -1) != -1 {
			t.Errorf("lookups are wrong")
		}
		if old, ok := m.Put(7, 70).Value(); !ok || old != 7 {
			t.Errorf("Put over a key = %v, %v", old, ok)
		}
		if v, stored := m.PutIfAbsent(7, 0); stored || v != 70 {
			t.Errorf("PutIfAbsent on a present key = %v, %v", v, stored)
		}
		if old, ok := m.Replace(7, 71).Value(); !ok || old != 70 || m.Replace(999, 1).IsPresent() {
			t.Errorf("Replace is wrong")
		}
		if m.ComputeIfAbsent(1000, func(k int) int { return k * 2 }) != 2000 {
			t.Errorf("ComputeIfAbsent is wrong")
		}
		if v := m.ComputeIfPresent(1000, func(v int) (int, bool) { return v + 1, true }).OrElse(0); v != 2001 {
			t.Errorf("ComputeIfPresent = %d", v)
		}
		if v := m.Compute(1000, func(v int, ok bool) (int, bool) { return v + 1, ok }).OrElse(0); v != 2002 {
			t.Errorf("Compute = %d", v)
		}
		if m.Merge(1000, 8, func(a, b int) int { return a + b }) != 2010 {
			t.Errorf("Merge is wrong")
		}
		if v, ok := m.Remove(1000).Value(); !ok || v != 2010 || m.Has(1000) {
			t.Errorf("Remove = %v, %v", v, ok)
		}
		if n := m.RemoveIf(func(k, _ int) bool { return k >= 100 }); n != 100 || m.Len() != 100 {
			t.Errorf("RemoveIf removed %d, leaving %d", n, m.Len())
		}
		for range m.All() {
			break
		}
		m.Clear()
		if m.Len() != 0 || len(m.Snapshot()) != 0 {
			t.Errorf("Clear left %d entries", m.Len())
		}
	}
}

func TestShardedMapShardLimit(t *testing.T) {
	if got := len(NewShardedMap[int, int](math.MaxInt).shards); got != maxShards {
		t.Errorf("a huge shard count gave %d shards, want %d", got, maxShards)
	}
}

func TestShardedMapConcurrent(t *testing.T) {
	m := NewShardedMap[int, int](8)
	var wg sync.WaitGroup
	for g := range 8 {
		wg.Go(func() {
			for i := range 500 {
				m.Merge(i%50, 1, func(a, b int) int { return a + b })
				m.Get(i)
				m.Len()
				if g == 0 && i%100 == 0 {
					for range m.All() {
					}
				}
			}
		})
	}
	wg.Wait()
	total := 0
	for _, v := range m.All() {
		total += v
	}
	if total != 4000 || m.Len() != 50 {
		t.Errorf("total = %d over %d keys, want 4000 over 50", total, m.Len())
	}
}

// A panic in RemoveIf leaves the shard it happened in unchanged and the map usable.
func TestShardedMapRemoveIfPanic(t *testing.T) {
	m := NewShardedMap[int, int](1) // one shard, so the whole map is that shard
	for i := range 20 {
		m.Put(i, i)
	}
	calls := 0
	func() {
		defer func() { recover() }()
		m.RemoveIf(func(int, int) bool {
			if calls++; calls == 10 {
				panic("boom")
			}
			return true
		})
	}()
	if m.Len() != 20 {
		t.Errorf("after a panicking RemoveIf the shard holds %d entries, want 20", m.Len())
	}
	m.Put(99, 99) // would deadlock if the panic had left the lock held
}
