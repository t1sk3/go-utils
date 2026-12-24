# go-utils

[![Go Reference](https://pkg.go.dev/badge/github.com/t1sk3/go-utils.svg)](https://pkg.go.dev/github.com/t1sk3/go-utils)
[![CI](https://github.com/t1sk3/go-utils/actions/workflows/ci.yml/badge.svg)](https://github.com/t1sk3/go-utils/actions/workflows/ci.yml)

Generic, dependency-free building blocks for Go: lazy streams, the collections the
standard library does not have, such as a deque, a priority queue, and sorted and
insertion-ordered maps, plus an optional value type, vectors, futures and a concurrent
map.

They come as a few small modules, so you depend only on what you use. None of them
imports anything outside the standard library and the other go-utils modules.

> **Requires Go 1.27 or later.** The API is built on generic methods, which Go gained in
> 1.27, so that pipelines such as `s.Filter(f).Map(g)` can change the element type and
> still read left to right. There is no fallback for older toolchains.

## Modules

| Module | Packages | Depends on |
|---|---|---|
| [`github.com/t1sk3/go-utils`](https://pkg.go.dev/github.com/t1sk3/go-utils) | [`stream`](https://pkg.go.dev/github.com/t1sk3/go-utils/stream): lazy, chainable pipelines over slices, iterators and generators | core, collections |
| [`github.com/t1sk3/go-utils/core`](core) | `optional`, `pair`, `constraints`: the value types and constraints the others share | nothing |
| [`github.com/t1sk3/go-utils/collections`](collections) | `sorted`, `linked` (with `LRU`), `deque`, `pq`, `set` | core |
| [`github.com/t1sk3/go-utils/geometry`](geometry) | `vector`: `VecN`, `Vec2` and `Vec3` | core |
| [`github.com/t1sk3/go-utils/async`](async) | `future`, `concurrent`: futures and a concurrent map | core |

Each module has its own README, CHANGELOG and version. A library that only needs
`Optional` in its API can depend on `core` alone.

## Getting started

```bash
go get github.com/t1sk3/go-utils            # stream
go get github.com/t1sk3/go-utils/core       # optional, pair, constraints
```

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

## stream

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
  stable keys. Reach for these modules when those get awkward, not before.

## Migrating from v0.8.0

go-utils v0.9.0 moves every package except `stream` into the modules above. Only the
import paths change; the API is that of v0.8.0 minus the removals below. Update the
imports, then run `go get` for each module you now import and `go mod tidy`.

| Old import path (v0.8.0) | New import path |
|---|---|
| `github.com/t1sk3/go-utils/stream` | unchanged |
| `github.com/t1sk3/go-utils/types/optional` | `github.com/t1sk3/go-utils/core/optional` |
| `github.com/t1sk3/go-utils/types/pair` | `github.com/t1sk3/go-utils/core/pair` |
| `github.com/t1sk3/go-utils/types/constraints` | `github.com/t1sk3/go-utils/core/constraints` |
| `github.com/t1sk3/go-utils/types/sorted` | `github.com/t1sk3/go-utils/collections/sorted` |
| `github.com/t1sk3/go-utils/types/linked` | `github.com/t1sk3/go-utils/collections/linked` |
| `github.com/t1sk3/go-utils/types/deque` | `github.com/t1sk3/go-utils/collections/deque` |
| `github.com/t1sk3/go-utils/types/pq` | `github.com/t1sk3/go-utils/collections/pq` |
| `github.com/t1sk3/go-utils/types/set` | `github.com/t1sk3/go-utils/collections/set` |
| `github.com/t1sk3/go-utils/types/vector` | `github.com/t1sk3/go-utils/geometry/vector` |
| `github.com/t1sk3/go-utils/future` | `github.com/t1sk3/go-utils/async/future` |
| `github.com/t1sk3/go-utils/concurrent` | `github.com/t1sk3/go-utils/async/concurrent` |

Removed, and what to use instead:

| Removed | Use instead |
|---|---|
| `types/triple` | a named struct, or a `pair.Pair` holding a `Pair` |
| `optional.Optional.Get` (deprecated in v0.8.0) | `OrZero`, which behaves the same; `Value` or `MustGet` to tell absent from zero |

Packages that only ever existed on main after v0.8.0 (`result`, `bimap`, `multimap`,
`ring`, `concurrent.ShardedMap` and `Set`, `future.Promise` and `Pool`, `vector.Vec4`
and others) were never released and are gone; see [CHANGELOG.md](CHANGELOG.md).

`stream` returns and accepts the types from `core` and `collections`, so a program that
uses `stream` together with `optional`, `pair` or `set` must import those from their new
paths too: `types/optional.Optional` and `core/optional.Optional` are different types.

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

Every module is at v0. Minor releases may break the API, and every break is listed in
that module's CHANGELOG with how to adapt. Patch releases contain only compatible fixes.
For the root module, v0.6.1, v0.6.2 and v0.7.1 broke that rule, and v0.7.0 is
retracted; [CHANGELOG.md](CHANGELOG.md) explains both. Every pull request reports its
API changes against each module's latest release, and releases follow
[RELEASING.md](RELEASING.md). To report a security problem, see
[SECURITY.md](SECURITY.md).

Upgrading from a version before v0.5.1, when `types` was a separate module? Remove it
with `go get github.com/t1sk3/go-utils/types@none` to avoid "ambiguous import" errors.
