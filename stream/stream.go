// Package stream provides Stream, a lazy, chainable pipeline over a sequence of values.
//
//	adults := stream.FromSlice(users).
//		Filter(func(u User) bool { return u.Age() >= 18 }).
//		Sorted(func(a, b User) int { return cmp.Compare(a.Name(), b.Name()) }).
//		Limit(10).
//		ToSlice()
//
// # Laziness
//
// Intermediate operations (Filter, Map, Limit, Sorted, ...) only describe work; nothing
// runs until a terminal operation (ToSlice, ForEach, Count, Reduce, ...) is called.
// Elements then flow through the whole pipeline one at a time, so no intermediate
// slices are allocated, and operations such as Limit, FindFirst and AnyMatch stop
// pulling from the source as soon as they have their answer. This also makes
// infinite streams (Iterate, Generate, RangeFrom) safe to use with Limit or TakeWhile:
//
//	powers := stream.Iterate(1, func(i int) int { return i * 2 }).Limit(10).ToSlice() // [1 2 4 ... 512]
//
// Sorted, Sort and FindLast are the exceptions: they have to see every element first.
//
// # Methods and functions
//
// Operations that change the element type, such as Map, FlatMap, Scan and Fold, are
// methods, using the generic methods of Go 1.27, so pipelines chain from left to right:
//
//	names := stream.FromSlice(users).Filter(User.IsActive).Map(User.Name).ToSlice()
//
// Operations that need a constraint on the element type, such as Sum, Sort and
// Distinct, are package-level functions, because a method cannot add a constraint to
// its receiver's type parameter:
//
//	total := stream.Sum(stream.FromSlice(orders).Map(Order.Total))
//	csv := stream.Join(stream.Distinct(stream.Of("a", "b", "a")), ",") // "a,b"
//
// When a method's type argument cannot be inferred, as with a bare nil, give it
// explicitly: s.Map[string](nil).
//
// # Iterators
//
// Streams interoperate with iter.Seq: FromSeq wraps one and All returns one, so streams
// work with range loops and the standard library. Two-value iterators come in as
// streams of pair.Pair with FromSeq2 or FromMap, and go back out with ToSeq2:
//
//	for k := range stream.Sort(stream.FromSeq(maps.Keys(m))).All() { ... }
//	for i, name := range stream.ToSeq2(names.Enumerate()) { ... }
//	byID := maps.Collect(stream.ToSeq2(ids.Zip(users)))
//
// # Batches, windows and running totals
//
// Chunk, Window and Scan work on infinite streams too:
//
//	for batch := range rows.Chunk(500).All() { ... }  // slices of up to 500 rows
//	avg := prices.Window(7).Map(mean)                  // 7-day moving average
//	balance := changes.Scan(0, stream.Add)             // running total
//
// # Collectors
//
// Collect reduces a stream with a Collector. Collectors are the counterparts of Java's
// Collectors, and their strength is that they nest, so a grouping can reduce each group
// instead of keeping its elements:
//
//	averageAge := users.Collect(stream.GroupingBy(User.Team, stream.Averaging(User.Age)))
//	activeByTeam := users.Collect(stream.GroupingBy(User.Team,
//		stream.Filtering(User.IsActive, stream.Counting[User]())))
//
// For a single reduction, GroupBy, CountBy, Sum and Join are shorter and faster. Go
// cannot infer a collector's element type from where it is used, so the collectors
// without a function argument need it spelled out: Counting[User]().
//
// # Predicates, operators and comparators
//
// Ready-made predicates (IsEven, Between, In, ...) and the combinators Not, And and Or
// can be passed to Filter, TakeWhile, AnyMatch and the like. A plain generic predicate
// is inferred, but one passed to a combinator must be instantiated explicitly:
//
//	stream.Range(0, 10).Filter(stream.IsEven)                  // 0 2 4 6 8
//	stream.Range(0, 10).Filter(stream.Not(stream.IsEven[int])) // 1 3 5 7 9
//
// Add and Multiply are generic + and * for Fold, Reduce, Scan and Folding:
// s.Fold(1, stream.Multiply) is the product of s. Integer results wrap around on
// overflow, as Go's operators do.
//
// Comparing, Reversed, ThenComparing, NilsFirst and NilsLast build comparators for
// Sorted, Min and Max. They are ordinary comparison functions, so they also work with
// slices.SortFunc:
//
//	byAge := stream.Comparing(User.Age)
//	oldestFirst := users.Sorted(stream.Reversed(byAge))
//
// # Parallel stages
//
// Parallel runs the stages after it on several goroutines until Sequential, keeping
// results in source order. Infinite sources work, and a panic in a stage comes back on
// the consuming goroutine. MapConcurrent is the shorthand for a single stage:
//
//	ok := stream.FromSlice(images).Parallel(runtime.GOMAXPROCS(0)).
//		Map(resize).
//		Filter(isValid).
//		Sequential().
//		Count()
//
// Each element costs on the order of a microsecond of coordination, so this suits I/O
// and heavy computation, not cheap functions. See ParallelStream for its guarantees.
//
// Parallel stages take functions that can neither fail nor be cancelled. For work that
// can, such as I/O, use TryMapConcurrent, which passes a context to each call and stops
// at the first error:
//
//	pages, err := stream.FromSlice(urls).TryMapConcurrent(ctx, 8, fetch)
//
// # Overview
//
//   - Sources: Of, FromSlice, FromSeq, FromSeq2, FromMap, FromOptional, OfNullable, Range,
//     RangeClosed, RangeFrom, Iterate, IterateWhile, Generate, Concat, Flatten,
//     FromChannel, Empty.
//   - Intermediate methods: Filter, Map, TryMap, FlatMap, DistinctBy, Scan, Zip, ZipWith,
//     Enumerate, Chunk, Window, Intersperse, MapConcurrent, Peek, Limit, Skip, TakeLast,
//     TakeWhile, DropWhile, Sorted, Top, Reverse, Cycle, Parallel.
//   - Terminal methods: ToSlice, ToChannel, ForEach, Count, Reduce, Fold, Collect, Min,
//     Max, MinBy, MaxBy, FindFirst, FindLast, AnyMatch, AllMatch, NoneMatch, Partition,
//     GroupBy, CountBy, ToMap, ToMapMerge, TryMapConcurrent, All.
//   - Functions: Distinct, Sort, Sum, Average, Summarize, Min, Max, ToSet, ToSeq2, Join,
//     Unzip, CollectResults, Identity.
//   - Comparators: Comparing, Reversed, ThenComparing, NilsFirst, NilsLast.
//   - Operators, for Fold, Reduce and Scan: Add, Multiply.
//   - Predicates: IsEven, IsOdd, IsPositive, IsNegative, IsZero, Equal, FixedPoint,
//     GreaterThan, LessThan, AtLeast, AtMost, Between, In, Not, And, Or.
//   - Collectors: IntoSlice, IntoSet, Joining, Counting, Summing, Averaging, MinBy, MaxBy,
//     Folding, GroupingBy, PartitioningBy, Mapping, FlatMapping, Filtering,
//     CollectingAndThen, Teeing, and NewCollector for your own.
//
// # Arguments
//
// Functions passed to a Stream must not be nil, and counts and sizes must be in range
// (Limit and Skip take n >= 0; Chunk, Window, Parallel, MapConcurrent and
// TryMapConcurrent take n > 0).
// A violation panics when the stage is built, not later in the terminal operation.
// A panic inside a function you pass propagates to the caller of the terminal
// operation, as it would from a loop.
//
// # Reuse
//
// Streams are values and every operation returns a new Stream, so a Stream can be
// shared and extended freely. A Stream built from a slice, range or generator can be
// consumed any number of times; one built with FromSeq is only as reusable as the
// iter.Seq it wraps. The zero value is an empty Stream. Every terminal operation keeps
// its state to itself, so several goroutines may consume the same Stream at once if
// its source and the functions passed to it are safe for concurrent use.
package stream

import (
	"iter"
	"maps"
	"math"
	"slices"

	"github.com/t1sk3/go-utils/types/constraints"
	"github.com/t1sk3/go-utils/types/optional"
	"github.com/t1sk3/go-utils/types/pair"
)

// Stream is a lazy sequence of elements of type T. See the package documentation.
type Stream[T any] struct {
	// seq produces the elements. When nil, the stream is exactly slice with no
	// pending operations, which lets terminal operations take fast paths.
	seq   iter.Seq[T]
	slice []T
	// size is the exact number of elements when known, or -1. It is only used to
	// pre-size buffers.
	size int
}

// Of returns a Stream of the given values.
func Of[T any](values ...T) Stream[T] {
	return FromSlice(values)
}

// FromSlice returns a Stream over the elements of s. The slice is not copied, so it
// must not be modified while the stream is in use.
func FromSlice[T any](s []T) Stream[T] {
	return Stream[T]{slice: s, size: len(s)}
}

// FromSeq returns a Stream over an iterator, such as maps.Keys(m) or slices.Values(s).
func FromSeq[T any](seq iter.Seq[T]) Stream[T] {
	if seq == nil {
		return Stream[T]{}
	}
	return Stream[T]{seq: seq, size: -1}
}

// FromSeq2 returns a Stream of the key-value pairs of an iterator, such as
// maps.All(m) or slices.All(s). Use ToSeq2 to turn it back into an iter.Seq2.
func FromSeq2[K, V any](seq iter.Seq2[K, V]) Stream[pair.Pair[K, V]] {
	if seq == nil {
		return Stream[pair.Pair[K, V]]{}
	}
	return Stream[pair.Pair[K, V]]{size: -1, seq: func(yield func(pair.Pair[K, V]) bool) {
		for k, v := range seq {
			if !yield(pair.Of(k, v)) {
				return
			}
		}
	}}
}

// FromMap returns a Stream of the entries of m, in no particular order. The map is
// not copied, so it must not be modified while the stream is in use.
func FromMap[K comparable, V any](m map[K]V) Stream[pair.Pair[K, V]] {
	s := FromSeq2(maps.All(m))
	s.size = len(m)
	return s
}

// FromOptional returns a Stream of the value of o, or an empty Stream if o is empty.
func FromOptional[T any](o optional.Optional[T]) Stream[T] {
	if v, ok := o.Value(); ok {
		return Of(v)
	}
	return Stream[T]{}
}

// OfNullable returns a Stream of *p, or an empty Stream if p is nil. The pointed-to
// value is copied, so later changes made through p are not observed.
func OfNullable[T any](p *T) Stream[T] {
	return FromOptional(optional.OfNullable(p))
}

// Empty returns a Stream with no elements. It is equivalent to the zero value.
func Empty[T any]() Stream[T] {
	return Stream[T]{}
}

// Range returns a Stream of the integers from start (inclusive) to end (exclusive).
func Range[T constraints.Integer](start, end T) Stream[T] {
	size := 0
	if end > start {
		size = -1
		if d := end - start; d > 0 && uint64(d) <= math.MaxInt {
			size = int(d)
		}
	}
	return Stream[T]{size: size, seq: func(yield func(T) bool) {
		for v := start; v < end; v++ {
			if !yield(v) {
				return
			}
		}
	}}
}

// RangeClosed returns a Stream of the integers from start to end, both inclusive. It
// is empty if start > end, and end may be the largest value of T.
func RangeClosed[T constraints.Integer](start, end T) Stream[T] {
	size := 0
	if end >= start {
		size = -1
		if d := end - start; d >= 0 && uint64(d) < math.MaxInt {
			size = int(d) + 1
		}
	}
	return Stream[T]{size: size, seq: func(yield func(T) bool) {
		if start > end {
			return
		}
		// Check for the end before incrementing, as v <= end would never be false
		// when end is the largest value of T.
		for v := start; yield(v) && v != end; v++ {
		}
	}}
}

// RangeFrom returns an infinite Stream of the integers start, start+1, start+2, ...
// It ends after the largest value of T instead of wrapping around. Bound it with
// Limit or TakeWhile before calling a terminal operation that consumes every element:
//
//	stream.RangeFrom(1).Filter(isAnswer).FindFirst()
func RangeFrom[T constraints.Integer](start T) Stream[T] {
	return Stream[T]{size: -1, seq: func(yield func(T) bool) {
		// v+1 > v is false only when v is the largest value of T, where v++ would wrap.
		for v := start; yield(v) && v+1 > v; v++ {
		}
	}}
}

// Iterate returns an infinite Stream of seed, next(seed), next(next(seed)), ...
// Bound it with Limit or TakeWhile before calling a terminal operation that
// consumes every element.
func Iterate[T any](seed T, next func(T) T) Stream[T] {
	checkFunc(next == nil, "Iterate")
	return Stream[T]{size: -1, seq: func(yield func(T) bool) {
		for v := seed; yield(v); v = next(v) {
		}
	}}
}

// IterateWhile returns a Stream of seed, next(seed), next(next(seed)), ... that ends at
// the first value for which hasNext reports false. It is the equivalent of a for loop,
// and is empty if hasNext(seed) is false:
//
//	stream.IterateWhile(1, func(i int) bool { return i < 100 }, func(i int) int { return i * 2 })
func IterateWhile[T any](seed T, hasNext func(T) bool, next func(T) T) Stream[T] {
	checkFunc(hasNext == nil || next == nil, "IterateWhile")
	return Stream[T]{size: -1, seq: func(yield func(T) bool) {
		for v := seed; hasNext(v) && yield(v); v = next(v) {
		}
	}}
}

// Generate returns an infinite Stream whose elements are produced by calling supplier.
// Bound it with Limit or TakeWhile before calling a terminal operation that
// consumes every element.
func Generate[T any](supplier func() T) Stream[T] {
	checkFunc(supplier == nil, "Generate")
	return Stream[T]{size: -1, seq: func(yield func(T) bool) {
		for yield(supplier()) {
		}
	}}
}

// Concat returns a Stream of the elements of each stream in turn.
func Concat[T any](streams ...Stream[T]) Stream[T] {
	streams = slices.Clone(streams)
	size := 0
	for _, s := range streams {
		if s.size < 0 || size > math.MaxInt-s.size {
			size = -1
			break
		}
		size += s.size
	}
	return Stream[T]{size: size, seq: func(yield func(T) bool) {
		for _, s := range streams {
			for v := range s.All() {
				if !yield(v) {
					return
				}
			}
		}
	}}
}

// All returns the stream as an iter.Seq, for use with range-over-func or other
// iterator-based APIs:
//
//	for v := range s.All() { ... }
func (s Stream[T]) All() iter.Seq[T] {
	if s.seq != nil {
		return s.seq
	}
	return slices.Values(s.slice)
}

// Filter returns a Stream of the elements that satisfy predicate.
func (s Stream[T]) Filter(predicate func(T) bool) Stream[T] {
	checkFunc(predicate == nil, "Filter")
	src := s.All()
	return Stream[T]{size: -1, seq: func(yield func(T) bool) {
		for v := range src {
			if predicate(v) && !yield(v) {
				return
			}
		}
	}}
}

// Map returns a Stream of the results of applying mapper to each element. The result
// may have a different element type.
func (s Stream[T]) Map[R any](mapper func(T) R) Stream[R] {
	checkFunc(mapper == nil, "Map")
	src := s.All()
	return Stream[R]{size: s.size, seq: func(yield func(R) bool) {
		for v := range src {
			if !yield(mapper(v)) {
				return
			}
		}
	}}
}

// Peek returns a Stream that calls action on each element as it flows through,
// which is mainly useful for debugging.
func (s Stream[T]) Peek(action func(T)) Stream[T] {
	checkFunc(action == nil, "Peek")
	src := s.All()
	return Stream[T]{size: s.size, seq: func(yield func(T) bool) {
		for v := range src {
			action(v)
			if !yield(v) {
				return
			}
		}
	}}
}

// Limit returns a Stream of at most the first n elements. It never pulls more than
// n elements from the source, so it can be used to bound an infinite stream.
func (s Stream[T]) Limit(n int) Stream[T] {
	if n < 0 {
		panic("stream: Limit requires a non-negative count")
	}
	if s.seq == nil {
		return FromSlice(s.slice[:min(n, len(s.slice))])
	}
	size := -1
	if s.size >= 0 {
		size = min(n, s.size)
	}
	src := s.seq
	return Stream[T]{size: size, seq: func(yield func(T) bool) {
		if n == 0 {
			return
		}
		i := 0
		for v := range src {
			if !yield(v) {
				return
			}
			if i++; i == n {
				return
			}
		}
	}}
}

// Skip returns a Stream without the first n elements.
func (s Stream[T]) Skip(n int) Stream[T] {
	if n < 0 {
		panic("stream: Skip requires a non-negative count")
	}
	if s.seq == nil {
		return FromSlice(s.slice[min(n, len(s.slice)):])
	}
	size := -1
	if s.size >= 0 {
		size = max(s.size-n, 0)
	}
	src := s.seq
	return Stream[T]{size: size, seq: func(yield func(T) bool) {
		i := 0
		for v := range src {
			if i < n {
				i++
				continue
			}
			if !yield(v) {
				return
			}
		}
	}}
}

// TakeWhile returns a Stream of the leading elements that satisfy predicate,
// stopping at the first element that does not.
func (s Stream[T]) TakeWhile(predicate func(T) bool) Stream[T] {
	checkFunc(predicate == nil, "TakeWhile")
	src := s.All()
	return Stream[T]{size: -1, seq: func(yield func(T) bool) {
		for v := range src {
			if !predicate(v) || !yield(v) {
				return
			}
		}
	}}
}

// DropWhile returns a Stream that skips the leading elements that satisfy predicate
// and yields everything from the first element that does not.
func (s Stream[T]) DropWhile(predicate func(T) bool) Stream[T] {
	checkFunc(predicate == nil, "DropWhile")
	src := s.All()
	return Stream[T]{size: -1, seq: func(yield func(T) bool) {
		dropping := true
		for v := range src {
			if dropping && predicate(v) {
				continue
			}
			dropping = false
			if !yield(v) {
				return
			}
		}
	}}
}

// Sorted returns a Stream of the elements in the order defined by comparator, which
// returns a negative number when a < b, zero when a == b and a positive number when
// a > b (cmp.Compare and strings.Compare are suitable). The sort is stable. To sort
// ordered types in their natural order, use the package-level Sort function. Sorted
// buffers every element when the terminal operation starts, so the stream must be
// finite; sorting takes O(n log n) time.
func (s Stream[T]) Sorted(comparator func(a, b T) int) Stream[T] {
	checkFunc(comparator == nil, "Sorted")
	return s.sortedWith(func(buf []T) { slices.SortStableFunc(buf, comparator) })
}

// sortedWith returns a Stream that buffers every element, sorts the buffer in place
// with sortFn and then yields it. Sorting happens at iteration time, so the stream
// stays lazy.
func (s Stream[T]) sortedWith(sortFn func([]T)) Stream[T] {
	return Stream[T]{size: s.size, seq: func(yield func(T) bool) {
		buf := s.ToSlice()
		sortFn(buf)
		for _, v := range buf {
			if !yield(v) {
				return
			}
		}
	}}
}

// ForEach calls action for every element.
func (s Stream[T]) ForEach(action func(T)) {
	checkFunc(action == nil, "ForEach")
	for v := range s.All() {
		action(v)
	}
}

// AllMatch reports whether every element satisfies predicate. It returns true for
// an empty stream and stops at the first element that does not match.
func (s Stream[T]) AllMatch(predicate func(T) bool) bool {
	checkFunc(predicate == nil, "AllMatch")
	for v := range s.All() {
		if !predicate(v) {
			return false
		}
	}
	return true
}

// AnyMatch reports whether any element satisfies predicate. It stops at the first match.
func (s Stream[T]) AnyMatch(predicate func(T) bool) bool {
	checkFunc(predicate == nil, "AnyMatch")
	for v := range s.All() {
		if predicate(v) {
			return true
		}
	}
	return false
}

// NoneMatch reports whether no element satisfies predicate. It stops at the first match.
func (s Stream[T]) NoneMatch(predicate func(T) bool) bool {
	checkFunc(predicate == nil, "NoneMatch")
	return !s.AnyMatch(predicate)
}

// FindFirst returns the first element, or an empty Optional if the stream is empty.
func (s Stream[T]) FindFirst() optional.Optional[T] {
	if s.seq == nil {
		if len(s.slice) == 0 {
			return optional.Empty[T]()
		}
		return optional.Of(s.slice[0])
	}
	for v := range s.seq {
		return optional.Of(v)
	}
	return optional.Empty[T]()
}

// FindAny returns some element, or an empty Optional if the stream is empty.
// Streams are sequential, so this is the same as FindFirst.
func (s Stream[T]) FindAny() optional.Optional[T] {
	return s.FindFirst()
}

// FindLast returns the last element, or an empty Optional if the stream is empty.
// Unless the stream comes straight from a slice, it has to consume every element, so
// bound an infinite stream with Limit or TakeWhile first.
func (s Stream[T]) FindLast() optional.Optional[T] {
	if s.seq == nil {
		if len(s.slice) == 0 {
			return optional.Empty[T]()
		}
		return optional.Of(s.slice[len(s.slice)-1])
	}
	var last T
	found := false
	for v := range s.seq {
		last, found = v, true
	}
	if !found {
		return optional.Empty[T]()
	}
	return optional.Of(last)
}

// Count returns the number of elements.
func (s Stream[T]) Count() int {
	if s.seq == nil {
		return len(s.slice)
	}
	n := 0
	for range s.seq {
		n++
	}
	return n
}

// Min returns the smallest element according to comparator, or an empty Optional if
// the stream is empty. If several elements are equally small, the first is returned.
func (s Stream[T]) Min(comparator func(a, b T) int) optional.Optional[T] {
	checkFunc(comparator == nil, "Min")
	return s.Reduce(func(acc, v T) T {
		if comparator(v, acc) < 0 {
			return v
		}
		return acc
	})
}

// Max returns the largest element according to comparator, or an empty Optional if
// the stream is empty. If several elements are equally large, the first is returned.
func (s Stream[T]) Max(comparator func(a, b T) int) optional.Optional[T] {
	checkFunc(comparator == nil, "Max")
	return s.Reduce(func(acc, v T) T {
		if comparator(v, acc) > 0 {
			return v
		}
		return acc
	})
}

// Reduce combines the elements from left to right with accumulator, or returns an
// empty Optional if the stream is empty. To reduce into a different type or start
// from an initial value, use Fold.
func (s Stream[T]) Reduce(accumulator func(acc, v T) T) optional.Optional[T] {
	checkFunc(accumulator == nil, "Reduce")
	var result T
	first := true
	for v := range s.All() {
		if first {
			result, first = v, false
		} else {
			result = accumulator(result, v)
		}
	}
	if first {
		return optional.Empty[T]()
	}
	return optional.Of(result)
}

// Partition collects the elements that satisfy predicate into matched and the rest
// into rest, preserving their order, in a single pass. Neither result is nil.
func (s Stream[T]) Partition(predicate func(T) bool) (matched, rest []T) {
	checkFunc(predicate == nil, "Partition")
	matched, rest = []T{}, []T{}
	for v := range s.All() {
		if predicate(v) {
			matched = append(matched, v)
		} else {
			rest = append(rest, v)
		}
	}
	return matched, rest
}

// ToSlice collects the elements into a new slice. The result is never nil and never
// shares memory with the stream's source.
func (s Stream[T]) ToSlice() []T {
	if s.seq == nil {
		out := make([]T, len(s.slice))
		copy(out, s.slice)
		return out
	}
	out := make([]T, 0, max(s.size, 0))
	for v := range s.seq {
		out = append(out, v)
	}
	return out
}

func checkFunc(isNil bool, op string) {
	if isNil {
		panic("stream: " + op + " requires a non-nil function")
	}
}
