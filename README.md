# go-utils

[![Go Reference](https://pkg.go.dev/badge/github.com/t1sk3/go-utils.svg)](https://pkg.go.dev/github.com/t1sk3/go-utils)
[![CI](https://github.com/t1sk3/go-utils/actions/workflows/ci.yml/badge.svg)](https://github.com/t1sk3/go-utils/actions/workflows/ci.yml)

Generic, dependency-free building blocks for Go: lazy streams, typed futures, a
concurrent map with atomic compound updates, and the collections the standard library
does not have, such as a deque, a priority queue, and sorted and insertion-ordered maps.

It is for application code that would otherwise grow the same helpers again and
again, and for anyone who misses Java's streams and collections. Libraries can depend
on the `types` packages alone, which import nothing from the rest of this module.

> **Requires Go 1.27 or later.** The API is built on generic methods, which Go gained in
> 1.27, so that pipelines such as `s.Filter(f).Map(g)` can change the element type and
> still read left to right. There is no fallback for older toolchains.

## Getting started

```bash
go get github.com/t1sk3/go-utils
```

Everything is one module, and only the packages you import are compiled into your
program.

```go
import "github.com/t1sk3/go-utils/stream"

// The ten most common words of more than three letters.
counts := stream.FromSlice(lines).
	FlatMap(func(line string) stream.Stream[string] { return stream.FromSlice(strings.Fields(line)) }).
	Map(strings.ToLower).
	Filter(func(w string) bool { return len(w) > 3 }).
	CountBy(stream.Identity)
top := stream.FromMap(counts).
	Sorted(stream.Reversed(stream.Comparing(func(e pair.Pair[string, int]) int { return e.Second }))).
	Limit(10).
	ToSlice()
```

| Package | What it gives you |
|---|---|
| [`stream`](https://pkg.go.dev/github.com/t1sk3/go-utils/stream) | Lazy, chainable pipelines over slices, iterators and generators |
| [`future`](https://pkg.go.dev/github.com/t1sk3/go-utils/future) | `Future[T]`, the typed result of work on another goroutine, with `All`, `Any` and `Then` |
| [`concurrent`](https://pkg.go.dev/github.com/t1sk3/go-utils/concurrent) | `Map[K, V]`, a typed map with atomic `ComputeIfAbsent`, `Compute` and `Merge` |
| [`optional`](https://pkg.go.dev/github.com/t1sk3/go-utils/types/optional) | `Optional[T]`, a zero-allocation container for a value that may be absent |
| [`result`](https://pkg.go.dev/github.com/t1sk3/go-utils/types/result) | `Result[T]`, a value or an error as one value, for slices and channels of outcomes |
| [`set`](https://pkg.go.dev/github.com/t1sk3/go-utils/types/set) | `Set[T]`, an unordered collection of distinct values |
| [`deque`](https://pkg.go.dev/github.com/t1sk3/go-utils/types/deque) | `Deque[T]`, a double-ended queue, also a FIFO queue or a stack |
| [`ring`](https://pkg.go.dev/github.com/t1sk3/go-utils/types/ring) | `Ring[T]`, a fixed-size buffer that overwrites its oldest value |
| [`pq`](https://pkg.go.dev/github.com/t1sk3/go-utils/types/pq) | `Queue[T]`, a priority queue ordered by a comparator |
| [`sorted`](https://pkg.go.dev/github.com/t1sk3/go-utils/types/sorted) | `Map[K, V]` and `Set[T]` in comparator order, with floor, ceiling and range queries |
| [`multimap`](https://pkg.go.dev/github.com/t1sk3/go-utils/types/multimap) | `Multimap[K, V]`, any number of values per key, in insertion order |
| [`bimap`](https://pkg.go.dev/github.com/t1sk3/go-utils/types/bimap) | `BiMap[K, V]`, a one-to-one map looked up from either side |
| [`linked`](https://pkg.go.dev/github.com/t1sk3/go-utils/types/linked) | `Map[K, V]` and `Set[T]` in insertion order, and an `LRU` cache built on them |
| [`pair`](https://pkg.go.dev/github.com/t1sk3/go-utils/types/pair), [`triple`](https://pkg.go.dev/github.com/t1sk3/go-utils/types/triple) | Two or three values of possibly different types |
| [`vector`](https://pkg.go.dev/github.com/t1sk3/go-utils/types/vector) | `VecN[T]` of any dimension, and `Vec2[T]`, `Vec3[T]` and `Vec4[T]` |
| [`constraints`](https://pkg.go.dev/github.com/t1sk3/go-utils/types/constraints) | `Integer`, `Number`, `Numeric` and friends for generic code |

## When not to use this

- **A plain loop is clear enough.** Most filtering and summing reads fine as a `for`
  loop, and nobody has to learn an API to read it.
- **Hot paths.** Every stage is a function call through a closure: a Filter → Map → Sum
  pipeline is about 9× slower than the equivalent loop; see [Performance](#performance).
  `Parallel` and `MapConcurrent` cost about half a microsecond per element.
- **Code that must build with Go older than 1.27.**
- **The standard library already covers it.** `slices` (`Sort`, `Index`, `Contains`,
  `Collect`), `maps` (`Keys`, `Values`, `Clone`), `iter` for lazy sequences,
  `container/heap` and `container/list`, and `sync.Map` for a read-mostly cache with
  stable keys. Reach for this module when those get awkward, not before.

## Packages

### stream

Lazy pipelines: nothing runs until a terminal operation such as `ToSlice`, and `Limit`
or `FindFirst` stop reading the source early, so infinite streams work. Operations that
change the element type are methods; those that need `comparable`, `cmp.Ordered` or a
number, such as `Sum`, `Sort` and `Distinct`, are functions. The
[package documentation](https://pkg.go.dev/github.com/t1sk3/go-utils/stream) covers
iterators, collectors, predicates, comparators and parallel stages.

```go
for batch := range rows.Chunk(500).All() {
	if err := db.InsertMany(batch); err != nil {
		return err
	}
}
thumbnails := stream.FromSlice(images).MapConcurrent(8, resize).ToSlice()
pages, err := stream.FromSlice(urls).TryMapConcurrent(ctx, 8, fetch) // fetch(ctx, url) (Page, error)
```

**Caveat:** `MapConcurrent` and `Parallel` take functions that can neither fail nor be
cancelled, so use them for computation. For I/O, use `TryMapConcurrent`: the first error
cancels the context passed to the other calls and is returned.

Reference: [`stream` on pkg.go.dev](https://pkg.go.dev/github.com/t1sk3/go-utils/stream)

### future

`Go` runs a function on a new goroutine and returns a `Future[T]` of its result, which
can be read any number of times. `Then` chains a step, `All` waits for every future and
fails fast, and `Any` returns the first success. A panic becomes a `*future.PanicError`.

```go
user := future.Go(func() (User, error) { return fetchUser(ctx, id) })
orders := future.Go(func() ([]Order, error) { return fetchOrders(ctx, id) })

u, err := user.Get(ctx)
if err != nil {
	return err
}
o, err := orders.Get(ctx)
```

**Caveat:** cancelling the context passed to `Get`, `All` or `Any` stops the wait, not
the work. To cancel the work, have the function watch a context of its own, as above.

Reference: [`future` on pkg.go.dev](https://pkg.go.dev/github.com/t1sk3/go-utils/future)

### concurrent

`Map[K, V]` is safe for concurrent use and makes compound updates atomic:
`ComputeIfAbsent`, `Compute`, `Merge` and `PutIfAbsent`.

```go
var lengths concurrent.Map[string, int] // the zero value is ready to use
n := lengths.ComputeIfAbsent(word, func(w string) int { return utf8.RuneCountInString(w) })
hits.Merge(path, 1, func(a, b int) int { return a + b })
```

**Caveat:** the function runs while the whole map is write-locked: while a
`ComputeIfAbsent` function runs for 300 ms, a `Get` of an unrelated key waits 300 ms. Keep it cheap; for slow loads, compute outside the map and store the result with
`PutIfAbsent`. One lock guards the whole map, so prefer `sync.Map` for read-mostly
maps that need no compound updates.

Reference: [`concurrent` on pkg.go.dev](https://pkg.go.dev/github.com/t1sk3/go-utils/concurrent)

### optional

`Optional[T]` is a plain value that never allocates. It marshals to JSON as its value
or `null`, and scans nullable database columns.

```go
port := optional.OfOk(os.LookupEnv("PORT")).OrElse("8080")
name := findUser(id).Map(User.Name).OrElse("anonymous")
u, err := findUser(id).OrElseErr(ErrNotFound)
```

**Caveat:** `Value() (T, bool)` rules out `driver.Valuer`, so write one to a database
with `opt.SQL()` or declare the field as `optional.Null[T]`.

Reference: [`optional` on pkg.go.dev](https://pkg.go.dev/github.com/t1sk3/go-utils/types/optional)

### result

`Result[T]` holds the `(T, error)` of a fallible call as one value, so outcomes fit in
a slice, a channel or a generic type parameter.

```go
outcomes := make([]result.Result[int], len(inputs))
for i, s := range inputs {
	outcomes[i] = result.Of(strconv.Atoi(s))
}
port := result.Of(os.ReadFile(path)).FlatMap(parsePort).OrElse(8080)
```

**Caveat:** ordinary functions should keep returning `(T, error)`; `Result` is for the
places where one value has to carry both.

Reference: [`result` on pkg.go.dev](https://pkg.go.dev/github.com/t1sk3/go-utils/types/result)

### set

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

Reference: [`set` on pkg.go.dev](https://pkg.go.dev/github.com/t1sk3/go-utils/types/set)

### deque

`Deque[T]` is a ring buffer with amortised constant-time pushes and pops at both ends.

```go
var q deque.Deque[Job] // the zero value is ready to use
q.PushBack(a, b)
next, ok := q.PopFront().Value() // FIFO; use PopBack for a stack
```

**Caveat:** a `Deque` must not be copied after first use, so share it through a
pointer. It is not safe for concurrent use.

Reference: [`deque` on pkg.go.dev](https://pkg.go.dev/github.com/t1sk3/go-utils/types/deque)

### ring

`Ring[T]` keeps the last n values in fixed memory: recent log lines, the latest samples
of a metric. `Push` returns the value it overwrote, if any.

```go
recent := ring.New[string](100)
recent.Push(line) // the 101st line pushes out the first
lines := recent.ToSlice() // oldest to newest
```

**Caveat:** create it with `ring.New`; the zero value has no room. Unlike `Deque`, it
never grows. Not safe for concurrent use.

Reference: [`ring` on pkg.go.dev](https://pkg.go.dev/github.com/t1sk3/go-utils/types/ring)

### pq

`Queue[T]` is a binary heap ordered by a comparator, so `cmp.Compare` gives a min-heap.

```go
tasks := pq.New(func(a, b Task) int { return a.Deadline.Compare(b.Deadline) })
tasks.Push(t1, t2)
next, ok := tasks.Pop().Value() // the earliest deadline
```

**Caveat:** elements that compare equal come out in no particular order; break ties
in the comparator if order matters.

Reference: [`pq` on pkg.go.dev](https://pkg.go.dev/github.com/t1sk3/go-utils/types/pq)

### sorted

`Map[K, V]` and `Set[T]` keep their contents in comparator order in an AVL tree, with
`Floor`, `Ceiling`, `Lower`, `Higher` and `Range` in logarithmic time.

```go
prices := sorted.NewMap[time.Time, float64](time.Time.Compare)
prices.Put(t, 9.99)
latest := prices.Floor(now) // the most recent price at or before now
```

**Caveat:** create them with a constructor, as the zero value has no comparator.
`NewOrderedMap` only works for `cmp.Ordered` keys, which `time.Time` is not.

Reference: [`sorted` on pkg.go.dev](https://pkg.go.dev/github.com/t1sk3/go-utils/types/sorted)

### linked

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

Reference: [`linked` on pkg.go.dev](https://pkg.go.dev/github.com/t1sk3/go-utils/types/linked)

### multimap

`Multimap[K, V]` replaces the `map[K][]V` bookkeeping: appending to a missing key, and
deleting a key when its last value goes. `Len` counts values, `KeyLen` keys.

```go
var byTag multimap.Multimap[string, Page]
byTag.Put("go", a, b)
goPages := byTag.Get("go") // [a b], in the order they were added
```

**Caveat:** `Get` returns the Multimap's own storage, valid until the next change; copy
it to keep it. Not safe for concurrent use.

Reference: [`multimap` on pkg.go.dev](https://pkg.go.dev/github.com/t1sk3/go-utils/types/multimap)

### bimap

`BiMap[K, V]` keeps a one-to-one mapping and looks it up from either side in constant
time; a `Put` that reuses a key or a value replaces the old pair.

```go
var codes bimap.BiMap[string, int]
codes.Put("NL", 31)
country := codes.GetKey(31).OrElse("") // "NL"
```

**Caveat:** a NaN key or value is rejected with a panic, since it could never be found
again. Not safe for concurrent use.

Reference: [`bimap` on pkg.go.dev](https://pkg.go.dev/github.com/t1sk3/go-utils/types/bimap)

### pair and triple

`pair.Pair[A, B]` and `triple.Triple[A, B, C]` hold two or three values. `Pair` is what
`Zip`, `Enumerate` and `FromMap` produce.

```go
name, age := pair.Of("Ada", 36).Unpack()
```

**Caveat:** the fields are named `First`, `Second` and `Third`; for anything that lives
longer than an expression, a named struct reads better.

Reference: [`pair` on pkg.go.dev](https://pkg.go.dev/github.com/t1sk3/go-utils/types/pair) · [`triple` on pkg.go.dev](https://pkg.go.dev/github.com/t1sk3/go-utils/types/triple)

### vector

`VecN[T]` of any dimension, and `Vec2[T]`, `Vec3[T]` and `Vec4[T]` with `X`, `Y`, `Z`
and `W` fields, over any integer or float type.

```go
pos := vector.Of2(1.0, 2.0) // Vec2[float64]{X: 1, Y: 2}
pos = pos.Add(vel.Scale(dt))
normal := a.Sub(b).Cross(c.Sub(b)).Normalize() // Vec3
```

**Caveat:** arithmetic stays in `T`, but results such as `Normalize` are computed in
`float64` and converted back, which truncates for integer vectors; convert those first
with `Convert2`, `Convert3`, `Convert4` or `Convert`. Combining `VecN`s of different dimensions
panics.

Reference: [`vector` on pkg.go.dev](https://pkg.go.dev/github.com/t1sk3/go-utils/types/vector)

### constraints

Type constraints that use `~`, so named types such as `time.Duration` satisfy them.

```go
func Clamp[T constraints.Number](v, lo, hi T) T { return max(lo, min(v, hi)) }
```

**Caveat:** `cmp.Ordered` is often what you want instead. `Number` leaves out strings,
and `Numeric` includes complex numbers, which cannot be ordered.

Reference: [`constraints` on pkg.go.dev](https://pkg.go.dev/github.com/t1sk3/go-utils/types/constraints)

## Performance

A stream is never faster than the loop you would write instead, and for cheap
per-element work it is a lot slower: every stage is a call through a closure, and the
pipeline is a chain of iterators. Measured with `-benchmem -count=10` and summarised by
benchstat (medians; all differences p < 0.01 unless noted). Apple M5, 10 cores, Go 1.27.5,
darwin/arm64:

| Workload, 10,000 ints or words | Loop or stdlib | Stream | Stream is |
|---|---:|---:|---|
| Filter → Map → Sum | 2.98 µs · 1 alloc | 28.1 µs · 7 allocs | **9.4× slower** |
| Filter → Map → collect to a slice | 11.5 µs · 17 allocs | 33.0 µs · 24 allocs | **2.9× slower** |
| First element over a threshold (found early) | 5.9 ns (`slices.IndexFunc`) | 45.2 ns | **7.6× slower** |
| Sort a copy | 110 µs · 80 KiB (`slices.Sort`) | 131 µs · 160 KiB | 1.19× slower, 2× memory |
| Stable sort by a key | 170 µs · 160 KiB (`slices.SortStableFunc`) | 200 µs · 320 KiB | 1.18× slower, 2× memory |
| Sorted keys of a 1,000-entry map | 33.5 µs (`slices.Sorted(maps.Keys(m))`) | 36.3 µs | 1.08× slower, 2× memory |
| Remove duplicates | 297 µs | 300 µs | no significant difference (p = 0.32) |
| Count words | 55.1 µs | 72.0 µs | 1.31× slower |
| Group by a key | 69.0 µs | 78.7 µs | 1.14× slower |

So the overhead matters when the work per element is a few nanoseconds, and fades when
each element costs a map operation, an allocation or a comparison sort. The code is in
[`stream/compare_bench_test.go`](stream/compare_bench_test.go); run it with
`go test -run '^$' -bench '^BenchmarkVs' -benchmem -count=10 ./stream`.

`MapConcurrent` against `Map` over 1,000 ints with `runtime.GOMAXPROCS(0)` (10) goroutines,
for functions of different cost (`BenchmarkMap*` in `stream/parallel_test.go`):

| Function cost per element | `Map` | `MapConcurrent` | `MapConcurrent` is |
|---:|---:|---:|---|
| 2.4 ns | 2.4 µs | 508 µs | 208× slower |
| 0.7 µs | 681 µs | 767 µs | 1.13× slower |
| 2.1 µs | 2.07 ms | 1.26 ms | 1.6× faster |
| 6.9 µs | 6.91 ms | 2.51 ms | 2.8× faster |
| 70 µs | 69.5 ms | 13.8 ms | 5.0× faster |

Each element costs about half a microsecond of coordination, so parallel stages pay off
only from a few microseconds of work per element.

## Stability

The module is at v0. Minor releases (v0.8.0) may break the API, and every break is
listed in [CHANGELOG.md](CHANGELOG.md) with how to adapt. Patch releases contain only
compatible fixes. v0.6.1, v0.6.2 and v0.7.1 broke that rule, and v0.7.0 is retracted;
the changelog explains both. Every pull request reports its API changes against the
latest release, and releases follow [RELEASING.md](RELEASING.md). To report a security
problem, see [SECURITY.md](SECURITY.md).

Upgrading from a version before v0.5.1, when `types` was a separate module? Remove it
with `go get github.com/t1sk3/go-utils/types@none` to avoid "ambiguous import" errors.
