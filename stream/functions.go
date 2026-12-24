package stream

import (
	"cmp"
	"iter"
	"slices"
	"strings"

	"github.com/t1sk3/go-utils/collections/set"
	"github.com/t1sk3/go-utils/core/constraints"
	"github.com/t1sk3/go-utils/core/optional"
	"github.com/t1sk3/go-utils/core/pair"
)

// This file holds the operations that cannot be methods on Stream, because they
// constrain T. See methods.go for details.

// Distinct returns a Stream of the elements of s with duplicates removed, keeping
// the first occurrence of each.
//
// Elements are compared the way map keys are. A NaN is not equal to itself, so every
// NaN is kept, and if T is an interface type, an element holding something unhashable,
// such as a slice, makes the terminal operation panic. Use DistinctBy with a key that
// avoids both when that matters. Distinct remembers every element it has seen, so
// memory grows with the number of distinct elements, including on an infinite stream.
func Distinct[T comparable](s Stream[T]) Stream[T] {
	return s.DistinctBy(func(v T) T { return v })
}

// Sum returns the sum of the elements of s, or zero for an empty stream. Integer sums
// wrap around on overflow, as Go's + does.
func Sum[T constraints.Number](s Stream[T]) T {
	var total T
	for v := range s.All() {
		total += v
	}
	return total
}

// Average returns the arithmetic mean of the elements of s, or an empty Optional if s
// is empty. The elements are summed as float64, so very large integers may lose
// precision.
func Average[T constraints.Number](s Stream[T]) optional.Optional[float64] {
	var total float64
	n := 0
	for v := range s.All() {
		total += float64(v)
		n++
	}
	if n == 0 {
		return optional.Empty[float64]()
	}
	return optional.Of(total / float64(n))
}

// Summary holds the statistics computed by Summarize.
type Summary[T constraints.Number] struct {
	// Count is the number of elements. The other fields are zero when it is zero.
	Count int
	// Sum is the total, which can overflow T just as it does with the Sum function.
	Sum T
	// Min and Max are the smallest and largest elements. They follow cmp.Compare, as the
	// Min and Max functions do, so NaN counts as smaller than any other float.
	Min, Max T
	// Average is the arithmetic mean. It is computed from a separate float64 total, so
	// small integer types cannot wrap around, but very large integers may lose precision.
	Average float64
}

// Summarize returns the count, sum, minimum, maximum and average of the elements of s
// in a single pass, which suits streams that can only be consumed once.
func Summarize[T constraints.Number](s Stream[T]) Summary[T] {
	var sum Summary[T]
	var total float64
	for v := range s.All() {
		if sum.Count == 0 {
			sum.Min, sum.Max = v, v
		} else {
			if cmp.Compare(v, sum.Min) < 0 {
				sum.Min = v
			}
			if cmp.Compare(v, sum.Max) > 0 {
				sum.Max = v
			}
		}
		sum.Count++
		sum.Sum += v
		total += float64(v)
	}
	if sum.Count > 0 {
		sum.Average = total / float64(sum.Count)
	}
	return sum
}

// Sort returns a Stream of the elements of s in ascending natural order, as cmp.Compare
// defines it, so NaNs come first. Use Stream.Sorted for a custom ordering. Like Sorted,
// it buffers every element when the terminal operation starts, so the stream must be
// finite, and sorting takes O(n log n) time.
func Sort[T cmp.Ordered](s Stream[T]) Stream[T] {
	return s.sortedWith(slices.Sort[[]T])
}

// Min returns the smallest element of s, or an empty Optional if s is empty. It follows
// cmp.Compare, so a NaN is smaller than any other float.
func Min[T cmp.Ordered](s Stream[T]) optional.Optional[T] {
	return s.Min(cmp.Compare[T])
}

// Max returns the largest element of s, or an empty Optional if s is empty. It follows
// cmp.Compare, so a NaN is smaller than any other float and is only returned when every
// element is NaN.
func Max[T cmp.Ordered](s Stream[T]) optional.Optional[T] {
	return s.Max(cmp.Compare[T])
}

// Identity returns v unchanged. It is useful as a key or value function when the
// element itself is what you want:
//
//	lengths := words.ToMap(stream.Identity, func(w string) int { return len(w) })
func Identity[T any](v T) T {
	return v
}

// ToSet collects the elements of s into a set.Set.
func ToSet[T comparable](s Stream[T]) set.Set[T] {
	return set.Collect(s.All())
}

// ToSeq2 returns a stream of pairs as an iter.Seq2, for use with two-value range
// loops or functions such as maps.Collect:
//
//	byID := maps.Collect(stream.ToSeq2(ids.Zip(users)))
func ToSeq2[K, V any](s Stream[pair.Pair[K, V]]) iter.Seq2[K, V] {
	src := s.All()
	return func(yield func(K, V) bool) {
		for p := range src {
			if !yield(p.First, p.Second) {
				return
			}
		}
	}
}

// Join concatenates the elements of s, placing sep between them.
func Join[T ~string](s Stream[T], sep string) string {
	var b strings.Builder
	first := true
	for v := range s.All() {
		if !first {
			b.WriteString(sep)
		}
		first = false
		b.WriteString(string(v))
	}
	return b.String()
}
