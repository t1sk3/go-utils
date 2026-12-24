# go-utils/async

[![Go Reference](https://pkg.go.dev/badge/github.com/t1sk3/go-utils/async.svg)](https://pkg.go.dev/github.com/t1sk3/go-utils/async)

Futures and a concurrent map: the smaller, more specialised part of go-utils. Part of [go-utils](../README.md), it depends only on the standard
library and [`go-utils/core`](../core).

```bash
go get github.com/t1sk3/go-utils/async
```

| Package | What it gives you |
|---|---|
| [`future`](https://pkg.go.dev/github.com/t1sk3/go-utils/async/future) | `Future[T]`, the result of a goroutine, with `Then`, `All` and `Any` |
| [`concurrent`](https://pkg.go.dev/github.com/t1sk3/go-utils/async/concurrent) | `Map[K, V]`, a typed map safe for concurrent use with atomic compound updates |

## future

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

## concurrent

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

See [CHANGELOG.md](CHANGELOG.md) for changes, and the [repository README](../README.md)
for the other modules.
