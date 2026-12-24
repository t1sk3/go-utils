# Changelog

Notable changes to this module. Versions follow [semantic versioning](https://semver.org).
The module is at v0, so minor releases may break the API. Patch releases are meant to
be compatible, but v0.6.1, v0.6.2 and v0.7.1 were not; their sections say what broke.
v0.7.0 is retracted.

## Unreleased

### Added

- `types/multimap`: `Multimap[K, V]`, a map with any number of values per key, kept in
  insertion order. Ported from v0.7.0, with a fix: a panic in `RemoveFunc`'s predicate
  could lose and duplicate the key's values.
- `types/ring`: `Ring[T]`, a fixed-size buffer that overwrites its oldest value when
  full. Ported from v0.7.0.
- `types/bimap`: `BiMap[K, V]`, a one-to-one map that looks up from either side. Ported
  from v0.7.0, with fixes: `Put` with a NaN key or value broke the one-to-one invariant
  and now panics instead, and a `Put` that panicked on an unhashable value left the two
  directions out of step.
- `stream.ParallelStream`: `WithContext`, which stops reading the source and starting
  stage calls once a context ends, and `Unordered`, which passes results on as they
  finish instead of in source order. Ported from v0.7.0.
- `stream`: `Reverse`, `Intersperse`, `Cycle`, `TakeLast`, `Top`, `MinBy`, `MaxBy`,
  `ZipWith`, `TryMap`, `ToChannel` and the functions `Unzip`, `Flatten`,
  `CollectResults` and `FromChannel`. Ported from v0.7.0, with a fix: `FromChannel` and
  `ToChannel` kept going after their context ended whenever a value was also ready,
  because `select` picks a ready case at random.
- `future`: `GoCtx`; `Future.IsDone`, `TryGet`, `Recover` and `OrElse`; `AllSettled`,
  which keeps every outcome as a `result.Result`; `Promise`, a Future completed by hand;
  and `Pool`, which limits how many functions run at once. Ported from v0.7.0.
- `types/result`: `Result[T]`, the `(T, error)` of a fallible call held as one value,
  for slices, channels and generic code. Ported from v0.7.0, ahead of the `future` and
  `stream` additions that return it.
- `concurrent`: `Set`, a set safe for concurrent use whose `Add` reports atomically
  whether a value was new, and `ShardedMap`, a `Map` split into independently locked
  shards for parallel load. Ported from v0.7.0, with ShardedMap's documentation
  corrected: it is several times faster than `Map` under parallel load but does not
  scale linearly with cores, as v0.7.0 claimed. `BenchmarkContended` measures it.
- `concurrent.Map`: `GetOrDefault`, `Replace`, `ComputeIfPresent`, `RemoveIf`, `Keys`
  and `Values`, and the functions `CompareAndSwap` and `CompareAndDelete`. Ported from
  v0.7.0, with a fix: a panic in `RemoveIf`'s predicate left the entries visited
  before it removed, breaking the Map's promise that a panicking function changes
  nothing.
- `vector`: `Vec4` with `Of4` and `Convert4`; `Floor`, `Ceil`, `Round`, `ClampLength`
  and `Slerp` on every vector type; `Vec3.Rotate` around an axis and `Vec3.Extend`;
  `VecN.ToVec4` and the allocation-free `AddInPlace`, `SubInPlace` and `ScaleInPlace`.
  Ported from v0.7.0, with a fix: `Slerp` returned NaN for vectors longer than about
  1e154, because their dot product overflowed.
- `sorted.Map` and `sorted.Set`: `RangeClosed`, `From`, `Until`, `BackwardFrom` and
  `BackwardRange` for the other kinds of bounds, and `Rank` and `At` for order
  statistics in logarithmic time. Ported from v0.7.0. Each node now also stores its
  subtree size; `Put` and `Get` benchmarks are unchanged within noise.
- `linked`: `LRU`, a fixed-capacity cache with an eviction callback, and JSON encoding
  for `Map` (an object that keeps its key order) and `Set` (an array). Ported from
  v0.7.0, with fixes: a struct holding a `Map` or `Set` by value encoded it as `{}`; a
  key such as `"null"` or `" 1"` decoded into an integer key instead of failing; and a
  failed decode left the `Map` half replaced.
- `optional`: `Field`, `FieldOf` and `NullField` tell a JSON field that was left out from
  one that was null, for partial updates; `Equal` and `EqualFunc` compare Optionals as
  function values. Ported from v0.7.0.
- `pq`: `NewMin` and `NewMax` for ordered values, `Collect` from an iterator, and
  `Queue.PushPop` and `Queue.RemoveFunc`. Ported from v0.7.0, with a fix: a panic in
  `RemoveFunc`'s predicate could lose and duplicate elements; the queue is now left
  unchanged.
- `deque.Deque`: `Set` replaces a value by position, `Rotate` turns the Deque, and
  `MarshalJSON` and `UnmarshalJSON` encode it as a JSON array from front to back. Ported
  from v0.7.0, with `MarshalJSON` taking the Deque by value, so that a struct holding a
  Deque encodes it even when the struct is passed by value; v0.7.0 encoded it as `{}`.
- `set.Set`: `AddSeq` adds the values of an iterator, `Pop` removes and returns one value,
  `HasAll` and `HasAny` test several values at once, and `ToSlice` returns the values as
  a slice. Ported from v0.7.0, with a fix: popping a NaN no longer gives the Set new
  storage, which broke the sharing between copies that `set.Set` documents.

### Fixed

- `vector`: `AngleTo` and `Project` returned NaN for vectors with components larger
  than about 1e154, because the dot product overflowed, and `Project` returned the zero
  vector when projecting onto a vector smaller than about 1e-154, because o·o
  underflowed. Ordinary inputs give bit-for-bit the same results as before.

### Documentation

- Each package section of the README ends with a link to that package's reference on
  pkg.go.dev.

## v0.8.0 (2026-12-24)

A minor release, because it changes four signatures. Upgrading from v0.7.x:

- If you assign `linked.Set` or `sorted.Set` `Add` or `Remove` to a function value or use
  them through an interface, add the `int` result (see Changed). Plain calls compile
  unchanged.
- Uses of `Optional.Get` keep working, but staticcheck now reports them; replace them
  with `OrZero`, which behaves the same.

### Added

- `Stream.TryMapConcurrent(ctx, n, mapper)` maps on at most n goroutines with a function
  that takes a context and can fail, such as an HTTP request, and returns the results in
  source order. The first error cancels the context passed to the other calls, stops
  reading the source and is returned with a nil slice; if `ctx` ends first, its error is
  returned. It returns only after every call it started has finished, and panics are
  raised again on the caller, as for `Parallel`. The README's I/O example uses it. (#41)

### Changed (breaking)

- `linked.Set.Add`, `linked.Set.Remove`, `sorted.Set.Add` and `sorted.Set.Remove` now
  return how many values they changed, like `set.Set`'s do. Calls that ignore the result
  compile unchanged. Code that stores these methods in a function value or relies on them
  in an interface breaks, for example `var add func(...int) = s.Add` or an interface with
  `Add(...T)`: change the function type to `func(...int) int`, or wrap the call. (#42)

### Deprecated

- `optional.Optional.Get` is deprecated in favour of `OrZero` (same behaviour, clearer
  name), `Value` (to tell an absent value from a present zero value) and `MustGet` (to
  panic when empty). It still works; staticcheck reports its uses (SA1019). (#42)

### Documentation

- Every Go snippet in the README is now compiled by `go test` (`internal/readme`), and the
  test fails when a README snippet changes without its compiled copy. Snippets that did
  not compile were fixed: `User` was used both with fields (`u.Age`) and with methods
  (`User.Age`), several lines were bare expressions whose values were unused, `{ ... }`
  stood in for loop bodies, and the `pq` example compared deadlines with `cmp.Compare`,
  which a `time.Time` does not support. The `future` examples overwrote the first error
  without checking it; they now return it. (#38)
- The README is now an overview: what the module is for, a "When not to use this"
  section, one short section per package with its main caveat, and the stability
  policy. The detail it dropped moved into the package documentation, including the
  `stream` API overview. The README's examples no longer ignore errors, `MapConcurrent`
  is shown with a function that cannot fail, and `concurrent.Map` now documents that
  the function passed to `ComputeIfAbsent`, `Compute` or `Merge` blocks every other
  operation on the map, including `Get` of an unrelated key. (#39)
- Package documentation now states, where it matters, the zero value, copy semantics,
  nil handling, panics, concurrency safety, ordering and complexity. Among others:
  `set.Set` is a value type that shares storage like a map, except that copies of an
  empty zero-value `Set` do not; `linked` and `sorted` collections are used through
  pointers; the zero `pq.Queue`, `sorted.Map` and `sorted.Set` panic when used; the zero
  `future.Future` never completes; a panic in a `concurrent.Map` callback leaves the map
  unchanged; `stream` functions panic on nil functions and out-of-range counts when the
  stage is built. The `pq` package example no longer uses `cmp.Compare` on a
  `time.Time`. (#40)
- New runnable examples: `types`, `constraints`, `future.Any` and nested
  collectors. (#40)
- The README's performance section now compares streams with plain loops and the
  `slices` and `maps` packages, measured with `-benchmem -count=10`. The old table,
  which compared against an earlier implementation of this library, is gone. (#40)
- Added CONTRIBUTING.md, with the local checks, what a pull request needs and the scope
  policy for new packages, and CLAUDE.md for AI coding agents. (#40)

## v0.7.3 (2026-12-24)

Compatible fixes only. It also carries the retraction of v0.7.0.

### Fixed

- `vector.VecN` `Length` and `Distance` return `+Inf` instead of NaN when more than one
  component is infinite, as `Vec2`, `Vec3` and `math.Hypot` do. (#27)
- `future.Any` returns the joined errors when every future has already failed, even if
  the context has ended. It used to return the context's error. (#27)
- `linked.Map` and `linked.Set` `PopFirst` and `PopLast` remove an entry whose key is not
  equal to itself, such as NaN. They used to return it without removing it, so `Len`
  never dropped and an eviction loop such as `for m.Len() > limit { m.PopFirst() }` never
  ended. Popping such an entry takes time linear in `Len`; other pops stay constant time.
  (#29)
- The `sorted` example in the README and package documentation used
  `sorted.NewOrderedMap[time.Time, float64]()`, which does not compile because
  `time.Time` is not `cmp.Ordered`. It now uses
  `sorted.NewMap[time.Time, float64](time.Time.Compare)`, and `ExampleNewMap` runs it. (#28)

### Retracted

- v0.7.0, which was tagged from a branch that never reached `main`. Once v0.7.3 is
  published, `go get` no longer selects v0.7.0 and `go list -m -u` reports it as
  retracted. (#35)

### Release process

Not part of the module's API: the CHANGELOG now covers every release (#35), and
`scripts/release-check.sh`, a tag workflow and an informational API report guard
future releases (#36).

## v0.7.2 (2026-11-18)

### Added

- `triple.Triple[A, B, C]`, three values of possibly different types, with `Of`, `Unpack`,
  `Reverse` and `String`, in the new `types/triple` package. The retracted v0.7.0 had a
  `types/triple` package without `Reverse`; v0.7.1 had none.

## v0.7.1 (2026-11-16)

**This patch release removes most of v0.7.0's API.** v0.7.0 was tagged from the branch
`feat/additions`, which was never merged into `main` (see [v0.7.0](#v070-2026-11-13-retracted)).
v0.7.1 was tagged from `main` and does not contain that branch's packages and APIs, so
code written against v0.7.0 may not compile with v0.7.1 or later. Code written against
v0.6.3 still compiles, apart from the `Put` change below.

### Removed (compared with v0.7.0)

- The packages `types/result`, `types/multimap`, `types/bimap`, `types/ring`,
  `types/trie`, `retry` and `ratelimit`, and the v0.7.0 version of `types/triple`
  (a new `types/triple` arrived in v0.7.2).
- `stream`: `Stream.Reverse`, `Intersperse`, `Cycle`, `TakeLast`, `Top`, `MinBy`, `MaxBy`,
  `ZipWith`, `TryMap` and `ToChannel`; the functions `Unzip`, `Flatten`, `CollectResults`
  and `FromChannel`; `ParallelStream.WithContext` and `ParallelStream.Unordered`.
- `future`: `GoCtx`, `Future.IsDone`, `Future.TryGet`, `Future.Recover`, `Future.OrElse`,
  `AllSettled`, `Promise`, `NewPromise`, `Pool` and `NewPool`.
- `concurrent`: `Map.GetOrDefault`, `Map.Replace`, `Map.ComputeIfPresent`, `Map.RemoveIf`,
  `Map.Keys` and `Map.Values`; the functions `CompareAndSwap` and `CompareAndDelete`;
  `ShardedMap`, `NewShardedMap` and `Set`.
- `vector`: `Vec4`, `Of4` and `Convert4`; `Slerp`, `ClampLength`, `Floor`, `Ceil` and
  `Round` on every vector type; `Vec3.Rotate` and `Vec3.Extend`; `VecN.AddInPlace`,
  `VecN.SubInPlace`, `VecN.ScaleInPlace` and `VecN.ToVec4`.
- `optional`: `Equal`, `EqualFunc`, `Field`, `FieldOf` and `NullField`.
- `linked`: `LRU` and `NewLRU`; JSON marshalling of `Map` and `Set`.
- `set`: `Set.AddSeq`, `Pop`, `HasAll`, `HasAny` and `ToSlice`.
- `deque`: `Deque.Set`, `Rotate` and JSON marshalling.
- `pq`: `NewMin`, `NewMax`, `Collect`, `Queue.PushPop` and `Queue.RemoveFunc`.
- `sorted`: `RangeClosed`, `From`, `Until`, `BackwardFrom`, `BackwardRange`, `Rank` and
  `At` on `Map` and `Set`.

`apidiff` between the two tags reports 270 removed identifiers and no other incompatible
change.

### Fixed

- `concurrent.Map.ComputeIfAbsent` no longer leaves the Map read-locked when the lookup
  panics on an unhashable key. Every later write used to deadlock.
- `future.All` and `future.Any` panic on the caller's goroutine for a nil `*Future`,
  instead of crashing the program from a goroutine the caller cannot guard.
- `future.All` returns an outcome that is already available even if the context has
  ended, as `Get` does; it used to return the context's error. `future.Any` did this
  only for a value, not when every future had failed; that was fixed in v0.7.3.
- `stream`: `Distinct`, `DistinctBy`, `ToMap`, `ToMapMerge`, `Chunk` and `Window` no longer
  size a buffer from the stream's size or the caller's `n`. `Distinct(Range(0, 50_000_000)).Limit(3)`
  allocated 1.1 GB and `Chunk(math.MaxInt)` panicked; buffers now start at no more than
  1024 elements and grow.
- `vector`: `Vec3` and `VecN` `Length` and `Distance` no longer overflow to `+Inf` or
  underflow to 0 for components whose length is representable, matching `Vec2`.
  `Normalize` of a very short vector now returns a unit vector.
- `set.Set.RemoveIf` removes values that are not equal to themselves, such as NaN.
- `stream.And`, `stream.Or` and `stream.Concat` copy their arguments, so changing the
  slice passed as `xs...` afterwards no longer changes or breaks the result.

### Changed

- `future.PanicError.Error` no longer includes the stack trace, which leaked source
  paths into logs and responses. Read the `Stack` field to log it.
- `set.Set.MarshalJSON` sorts the elements by their encoded form, so the output is the
  same on every run.
- `deque.Deque` halves its buffer when only a quarter is in use, instead of keeping its
  largest size forever.
- `linked.Map.Put` and `sorted.Map.Put` return the previous value as an `Optional`, as
  `concurrent.Map.Put` does. Calls that ignore the result are unaffected, but method
  values such as `m.Put` assigned to a `func(K, V)`, or interfaces with that method,
  no longer match.

### Added

- `stream.RangeFrom`, an infinite Stream of consecutive integers that ends after the
  largest value of the type instead of wrapping around.
- `stream.FixedPoint(f)`, a predicate that reports whether `v == f(v)`, so
  `Filter(func(i int) bool { return i == f(i) })` becomes `Filter(stream.FixedPoint(f))`.
- `stream.Add` and `stream.Multiply`, generic `+` and `*` for any numeric type that can be
  passed to `Fold`, `Reduce`, `Scan` and `Folding` without instantiation:
  `s.Fold(1, stream.Multiply)` is the product of `s`.
- `optional.Optional.OrZero`, a name for `Get` that says what happens when empty.
- `pq.Queue.String`.
- Fuzz tests for `sorted.Map`, `linked.Map`, `deque.Deque` and `pq.Queue`.
- CI runs `staticcheck`, `govulncheck` and the tests on a 32-bit platform.

## v0.7.0 (2026-11-13, retracted)

**Do not use this version.** It was tagged from commit `dd1b520` on the branch
`feat/additions`, which was never merged into `main`: its pull request was merged into
`fix/review-findings` after that branch had already been merged. No later release
contains its additions; v0.7.1 removed them again (listed under v0.7.1). It is retracted
in `go.mod` from v0.7.3 on: `go get` then no longer selects it, and `go list -m -u`
reports it as retracted to anyone who requires it.

Besides the fixes and changes that v0.7.1 also has (apart from `RangeFrom`, `FixedPoint`,
`Add` and `Multiply`), v0.7.0 contained:

- New packages `types/result`, `types/triple`, `types/multimap`, `types/bimap`,
  `types/ring`, `types/trie`, `retry` and `ratelimit`.
- The extra `stream`, `future`, `concurrent`, `vector`, `optional`, `linked`, `set`,
  `deque`, `pq` and `sorted` APIs listed under v0.7.1's *Removed*.
- Fixes for `VecN` `Length` and `Distance` with several infinite components and for
  `future.Any` with an ended context, which reached `main` in v0.7.3.

## v0.6.2 and v0.6.3 (2026-11-10)

The two tags are the same commit. **v0.6.2 is a patch release with breaking changes**:
code that uses the removed functions below does not compile with it.

`Zip`, `Enumerate`, `Chunk` and `Window` are methods, and the functions are gone:

| Removed | Use instead |
|---|---|
| `stream.Zip(a, b)` | `a.Zip(b)` |
| `stream.Enumerate(s)` | `s.Enumerate()` |
| `stream.Chunk(s, n)`, `stream.Window(s, n)` | `s.Chunk(n)`, `s.Window(n)` |

The results have the same types as before (`Stream[[]T]`, `Stream[pair.Pair[...]]`).

## v0.6.1 (2026-11-10)

**A patch release with breaking changes**: it removes the package functions that v0.6.0
kept next to the new generic methods. Rewrite each call with its first argument as the
receiver:

| Removed | Use instead |
|---|---|
| `stream.Map(s, f)`, `stream.FlatMap`, `stream.DistinctBy`, `stream.Fold`, `stream.Scan`, `stream.GroupBy`, `stream.CountBy`, `stream.ToMap`, `stream.ToMapMerge`, `stream.Collect`, `stream.MapConcurrent` | `s.Map(f)`, `s.FlatMap(…)`, … |
| `stream.ParallelMap(p, f)` | `p.Map(f)` |
| `optional.Map(o, f)`, `optional.FlatMap(o, f)` | `o.Map(f)`, `o.FlatMap(f)` |
| `future.Then(fut, f)` | `fut.Then(f)` |
| `stream.FromArray(s)` (already deprecated) | `stream.FromSlice(s)` |

With explicit type arguments, drop the first one, which the receiver now supplies:
`stream.Map[int, string](s, nil)` becomes `s.Map[string](nil)`.

## v0.6.0 (2026-11-10)

Operations that change the element type became methods, using Go 1.27 generic methods:
`Stream.Map`, `FlatMap`, `DistinctBy`, `Fold`, `Scan`, `GroupBy`, `CountBy`, `ToMap`,
`ToMapMerge`, `Collect` and `MapConcurrent`, `ParallelStream.Map`, `Optional.Map` and
`FlatMap`, and `Future.Then`. `Stream.Map` and `ParallelStream.Map`, which used to keep
the element type, gained a type parameter for the result. The package functions the
methods replace were kept and removed in v0.6.1. The minimum Go version is 1.27.

## v0.5.4 (2026-11-10)

CI only: it checks the single module directly instead of looping over modules.

## v0.5.3 (2026-11-10)

Documentation only: README and RELEASING describe the single module. An unused `go.sum`
entry was removed.

## v0.5.2 (2026-11-10)

Removes the `go.work` file that v0.5.1 still shipped.

## v0.5.1 (2026-11-10)

`types` is no longer a separate module. Versions up to v0.5.0 shipped it as
`github.com/t1sk3/go-utils/types`; if your `go.mod` still requires it, remove it with
`go get github.com/t1sk3/go-utils/types@none` to avoid “ambiguous import” errors.

## v0.5.0 (2026-11-09)

- Package `types/vector`: `VecN`, `Vec2` and `Vec3`, tagged with the separate `types`
  module as `types/v0.5.0`.

## v0.4.0 (2026-11-04)

- Packages `future` (`Future`, `All`, `Any`) and `concurrent` (`Map`).
- `stream`: parallel streams with ordered results, nestable collectors, `IterateWhile`,
  `Summarize`, `Identity`, `NilsFirst`, `NilsLast`, `Comparing`, `Reversed`,
  `ThenComparing`, `Average`, `CountBy`, `ToMapMerge` and `RangeClosed`.
- `types`: packages `deque`, `pq`, `sorted` and `linked`; `Optional.OrElseErr`,
  `optional.FromMap` and more `Set` operations. These live in the separate `types`
  module, which was not tagged again until `types/v0.5.0`, so with v0.4.0 they are only
  available by also requiring `github.com/t1sk3/go-utils/types v0.5.0`.

## v0.3.0 (2026-11-04)

- `Stream.FindLast`.

## v0.2.0 (2026-11-01)

- Ready-made stream predicates and the `Not`, `And` and `Or` combinators.

## v0.1.0 (2026-10-29)

First release: lazy `stream.Stream`, and the separate `types` module (`types/v0.1.0`)
with the zero-allocation `optional.Optional`, `pair`, `set` and `constraints`.
