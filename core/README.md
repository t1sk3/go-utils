# go-utils/core

[![Go Reference](https://pkg.go.dev/badge/github.com/t1sk3/go-utils/core.svg)](https://pkg.go.dev/github.com/t1sk3/go-utils/core)

The value types and constraints that the other [go-utils](../README.md) modules share.
It depends on nothing outside the standard library, so a library can put these types in
its API without pulling in anything else.

```bash
go get github.com/t1sk3/go-utils/core
```

| Package | What it gives you |
|---|---|
| [`optional`](https://pkg.go.dev/github.com/t1sk3/go-utils/core/optional) | `Optional[T]`, a value that may be absent, with JSON and SQL support, and `Field[T]` for absent-versus-null JSON fields |
| [`pair`](https://pkg.go.dev/github.com/t1sk3/go-utils/core/pair) | `Pair[A, B]`, two values of possibly different types |
| [`constraints`](https://pkg.go.dev/github.com/t1sk3/go-utils/core/constraints) | `Integer`, `Number`, `Numeric` and friends for generic code |

## optional

`Optional[T]` is a plain value that never allocates. It marshals to JSON as its value
or `null`, and scans nullable database columns.

```go
port := optional.OfOk(os.LookupEnv("PORT")).OrElse("8080")
name := findUser(id).Map(User.Name).OrElse("anonymous")
u, err := findUser(id).OrElseErr(ErrNotFound)
```

**Caveat:** `Value() (T, bool)` rules out `driver.Valuer`, so write one to a database
with `opt.SQL()` or declare the field as `optional.Null[T]`.

## pair

```go
name, age := pair.Of("Ada", 36).Unpack()
```

**Caveat:** the fields are named `First` and `Second`; for anything that lives longer
than an expression, a named struct reads better.

## constraints

Type constraints that use `~`, so named types such as `time.Duration` satisfy them.

```go
func Clamp[T constraints.Number](v, lo, hi T) T { return max(lo, min(v, hi)) }
```

**Caveat:** `cmp.Ordered` is often what you want instead. `Number` leaves out strings,
and `Numeric` includes complex numbers, which cannot be ordered.

See [CHANGELOG.md](CHANGELOG.md) for changes, and the [repository README](../README.md)
for the other modules.
