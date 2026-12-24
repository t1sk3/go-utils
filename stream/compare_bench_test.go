package stream

import (
	"maps"
	"slices"
	"testing"
)

// The benchmarks in this file compare a stream with the code you would write without
// one: a plain loop, and where it applies the slices and maps packages. Each workload
// is a sub-benchmark per implementation, so benchstat can put them side by side:
//
//	go test -run '^$' -bench '^BenchmarkVs' -benchmem -count=10 ./stream | tee new.txt
//	benchstat -col /impl new.txt
//
// The results are in the README's Performance section.

var (
	vsInts  = data(10_000)
	vsWords = func() []string {
		words := []string{"alpha", "beta", "gamma", "delta", "epsilon", "zeta", "eta", "theta"}
		out := make([]string, 10_000)
		for i := range out {
			out[i] = words[(i*7919)%len(words)]
		}
		return out
	}()
	vsMap = func() map[int]int {
		m := make(map[int]int, 1_000)
		for i := range 1_000 {
			m[(i*7919)%10007] = i
		}
		return m
	}()
)

func isEven(i int) bool { return i%2 == 0 }
func triple(i int) int  { return i * 3 }

// Filter, Map and Sum over 10,000 ints: the per-element cost of a pipeline.
func BenchmarkVsFilterMapSum(b *testing.B) {
	b.Run("impl=loop", func(b *testing.B) {
		for b.Loop() {
			total := 0
			for _, v := range vsInts {
				if isEven(v) {
					total += triple(v)
				}
			}
			sink = total
		}
	})
	b.Run("impl=stream", func(b *testing.B) {
		for b.Loop() {
			sink = Sum(FromSlice(vsInts).Filter(isEven).Map(triple))
		}
	})
}

// Filter and Map into a new slice of 10,000 ints.
func BenchmarkVsFilterMapCollect(b *testing.B) {
	b.Run("impl=loop", func(b *testing.B) {
		for b.Loop() {
			var out []int
			for _, v := range vsInts {
				if isEven(v) {
					out = append(out, triple(v))
				}
			}
			sink = out
		}
	})
	b.Run("impl=stream", func(b *testing.B) {
		for b.Loop() {
			sink = FromSlice(vsInts).Filter(isEven).Map(triple).ToSlice()
		}
	})
}

// The first element over a threshold, found early in 10,000 ints.
func BenchmarkVsFindFirst(b *testing.B) {
	over := func(i int) bool { return i > 9_000 }
	b.Run("impl=loop", func(b *testing.B) {
		for b.Loop() {
			for _, v := range vsInts {
				if over(v) {
					sink = v
					break
				}
			}
		}
	})
	b.Run("impl=slices", func(b *testing.B) {
		for b.Loop() {
			sink = vsInts[slices.IndexFunc(vsInts, over)]
		}
	})
	b.Run("impl=stream", func(b *testing.B) {
		for b.Loop() {
			sink = FromSlice(vsInts).Filter(over).FindFirst().MustGet()
		}
	})
}

// Sorting a copy of 10,000 ints.
func BenchmarkVsSort(b *testing.B) {
	b.Run("impl=slices", func(b *testing.B) {
		for b.Loop() {
			s := slices.Clone(vsInts)
			slices.Sort(s)
			sink = s
		}
	})
	b.Run("impl=stream", func(b *testing.B) {
		for b.Loop() {
			sink = Sort(FromSlice(vsInts)).ToSlice()
		}
	})
}

// Sorting by a key with a custom comparator, which Sorted keeps stable.
func BenchmarkVsSortFunc(b *testing.B) {
	cmpLen := func(a, b string) int { return len(a) - len(b) }
	b.Run("impl=slices", func(b *testing.B) {
		for b.Loop() {
			s := slices.Clone(vsWords)
			slices.SortStableFunc(s, cmpLen)
			sink = s
		}
	})
	b.Run("impl=stream", func(b *testing.B) {
		for b.Loop() {
			sink = FromSlice(vsWords).Sorted(cmpLen).ToSlice()
		}
	})
}

// Removing duplicates from 10,000 ints, keeping the first occurrence.
func BenchmarkVsDistinct(b *testing.B) {
	b.Run("impl=loop", func(b *testing.B) {
		for b.Loop() {
			seen := make(map[int]struct{})
			var out []int
			for _, v := range vsInts {
				if _, ok := seen[v]; !ok {
					seen[v] = struct{}{}
					out = append(out, v)
				}
			}
			sink = out
		}
	})
	b.Run("impl=stream", func(b *testing.B) {
		for b.Loop() {
			sink = Distinct(FromSlice(vsInts)).ToSlice()
		}
	})
}

// Counting 10,000 words by value.
func BenchmarkVsCountBy(b *testing.B) {
	b.Run("impl=loop", func(b *testing.B) {
		for b.Loop() {
			counts := make(map[string]int)
			for _, w := range vsWords {
				counts[w]++
			}
			sink = counts
		}
	})
	b.Run("impl=stream", func(b *testing.B) {
		for b.Loop() {
			sink = FromSlice(vsWords).CountBy(Identity)
		}
	})
}

// Grouping 10,000 ints by remainder.
func BenchmarkVsGroupBy(b *testing.B) {
	mod := func(i int) int { return i % 16 }
	b.Run("impl=loop", func(b *testing.B) {
		for b.Loop() {
			groups := make(map[int][]int)
			for _, v := range vsInts {
				k := mod(v)
				groups[k] = append(groups[k], v)
			}
			sink = groups
		}
	})
	b.Run("impl=stream", func(b *testing.B) {
		for b.Loop() {
			sink = FromSlice(vsInts).GroupBy(mod)
		}
	})
}

// The sorted keys of a map of 1,000 entries.
func BenchmarkVsSortedKeys(b *testing.B) {
	b.Run("impl=slices", func(b *testing.B) {
		for b.Loop() {
			sink = slices.Sorted(maps.Keys(vsMap))
		}
	})
	b.Run("impl=stream", func(b *testing.B) {
		for b.Loop() {
			sink = Sort(FromSeq(maps.Keys(vsMap))).ToSlice()
		}
	})
}
