# go-utils/collections

[![Go Reference](https://pkg.go.dev/badge/github.com/t1sk3/go-utils/collections.svg)](https://pkg.go.dev/github.com/t1sk3/go-utils/collections)

Generic containers: sorted, insertion-ordered, double-ended and priority queues,
and plain sets. Part of [go-utils](../README.md), it depends only on the standard
library and [`go-utils/core`](../core).

```bash
go get github.com/t1sk3/go-utils/collections
```

| Package | What it gives you |
|---|---|
| [`sorted`](https://pkg.go.dev/github.com/t1sk3/go-utils/collections/sorted) | `Map[K, V]` and `Set[T]` in comparator order, with floor, ceiling and range queries |
| [`linked`](https://pkg.go.dev/github.com/t1sk3/go-utils/collections/linked) | `Map[K, V]` and `Set[T]` in insertion order, with ordered JSON, and an `LRU` cache |
| [`deque`](https://pkg.go.dev/github.com/t1sk3/go-utils/collections/deque) | `Deque[T]`, a double-ended queue with amortised O(1) pushes and pops at both ends |
| [`pq`](https://pkg.go.dev/github.com/t1sk3/go-utils/collections/pq) | `Queue[T]`, a priority queue ordered by a comparator |
| [`set`](https://pkg.go.dev/github.com/t1sk3/go-utils/collections/set) | `Set[T]`, an unordered set with the usual set algebra and JSON as an array |

## sorted

`Map[K, V]` and `Set[T]` keep their contents in comparator order in an AVL tree, with
`Floor`, `Ceiling`, `Lower`, `Higher` and `Range` in logarithmic time.

```go
prices := sorted.NewMap[time.Time, float64](time.Time.Compare)
prices.Put(t, 9.99)
latest := prices.Floor(now) // the most recent price at or before now
```

**Caveat:** create them with a constructor, as the zero value has no comparator.
`NewOrderedMap` only works for `cmp.Ordered` keys, which `time.Time` is not.

## linked

`Map[K, V]` and `Set[T]` are hash-based and iterate in insertion order, with
constant-time `MoveToBack` and `PopFirst`, which is what an LRU cache needs.

```go
cache := linked.NewMap[string, Page]()
if page, ok := cache.Get(key).Value(); ok {
	cache.MoveToBack(key) // most recently used
	return page
}
cache.Put(key, load(key))
if cache.Len() > limit {
	cache.PopFirst() // least recently used
}
```

`linked.NewLRU[string, Page](limit)` packages this up, with an `OnEvict` callback. A
`Map` also encodes to JSON as an object that keeps its key order.

**Caveat:** not safe for concurrent use; guard a shared cache with a mutex.

## deque

`Deque[T]` is a ring buffer with amortised constant-time pushes and pops at both ends.

```go
var q deque.Deque[Job] // the zero value is ready to use
q.PushBack(a, b)
next, ok := q.PopFront().Value() // FIFO; use PopBack for a stack
```

**Caveat:** a `Deque` must not be copied after first use, so share it through a
pointer. It is not safe for concurrent use.

## pq

`Queue[T]` is a binary heap ordered by a comparator, so `cmp.Compare` gives a min-heap.

```go
tasks := pq.New(func(a, b Task) int { return a.Deadline.Compare(b.Deadline) })
tasks.Push(t1, t2)
next, ok := tasks.Pop().Value() // the earliest deadline
```

**Caveat:** elements that compare equal come out in no particular order; break ties
in the comparator if order matters.

## set

`Set[T]` is an unordered set with `Union`, `Intersection`, `Difference` and friends,
and its zero value is ready to use.

```go
var seen set.Set[string] // the zero value is ready to use
seen.Add("a", "b")
missing := required.Difference(granted)
```

**Caveat:** `Set` is a value type that refers to shared storage, like a map: copying a
non-empty `Set` gives a second handle to the same elements, so use `Clone` for an
independent copy. Copies of an empty zero-value `Set` do not share, because the first
`Add` allocates the storage. NaN and other values not equal to themselves cannot be
found or removed one by one.

See [CHANGELOG.md](CHANGELOG.md) for changes, and the [repository README](../README.md)
for the other modules.
