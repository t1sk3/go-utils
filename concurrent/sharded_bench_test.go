package concurrent

import (
	"math/rand/v2"
	"strconv"
	"testing"
)

// BenchmarkContended compares Map's single lock with ShardedMap under parallel load:
// each goroutine does a mix of Get and Put on random keys from a shared key space. Run
// it with -cpu 1,4,10 (for example) to see how each scales.
func BenchmarkContended(b *testing.B) {
	keys := make([]string, 1<<14)
	for i := range keys {
		keys[i] = "key-" + strconv.Itoa(i)
	}
	run := func(b *testing.B, get func(string) (int, bool), put func(string, int), writePct int) {
		b.RunParallel(func(pb *testing.PB) {
			r := rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
			for pb.Next() {
				k := keys[r.IntN(len(keys))]
				if r.IntN(100) < writePct {
					put(k, 1)
				} else {
					get(k)
				}
			}
		})
	}
	for _, w := range []int{0, 10, 50} {
		b.Run("impl=Map/writes="+strconv.Itoa(w), func(b *testing.B) {
			var m Map[string, int]
			run(b, func(k string) (int, bool) { return m.Get(k).Value() }, func(k string, v int) { m.Put(k, v) }, w)
		})
		b.Run("impl=ShardedMap/writes="+strconv.Itoa(w), func(b *testing.B) {
			m := NewShardedMap[string, int](0)
			run(b, func(k string) (int, bool) { return m.Get(k).Value() }, func(k string, v int) { m.Put(k, v) }, w)
		})
		b.Run("impl=ShardedMap/shards=1024/writes="+strconv.Itoa(w), func(b *testing.B) {
			m := NewShardedMap[string, int](1024)
			run(b, func(k string) (int, bool) { return m.Get(k).Value() }, func(k string, v int) { m.Put(k, v) }, w)
		})
	}
}
