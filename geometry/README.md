# go-utils/geometry

[![Go Reference](https://pkg.go.dev/badge/github.com/t1sk3/go-utils/geometry.svg)](https://pkg.go.dev/github.com/t1sk3/go-utils/geometry)

Euclidean vectors over any integer or floating-point type. Part of [go-utils](../README.md), it depends only on the standard
library and [`go-utils/core`](../core).

```bash
go get github.com/t1sk3/go-utils/geometry
```

| Package | What it gives you |
|---|---|
| [`vector`](https://pkg.go.dev/github.com/t1sk3/go-utils/geometry/vector) | `VecN[T]` of any dimension, and `Vec2[T]` and `Vec3[T]` with the usual arithmetic |

## vector

`VecN[T]` of any dimension, and `Vec2[T]` and `Vec3[T]` with `X`, `Y` and `Z`
fields, over any integer or float type.

```go
pos := vector.Of2(1.0, 2.0) // Vec2[float64]{X: 1, Y: 2}
pos = pos.Add(vel.Scale(dt))
normal := a.Sub(b).Cross(c.Sub(b)).Normalize() // Vec3
```

**Caveat:** arithmetic stays in `T`, but results such as `Normalize` are computed in
`float64` and converted back, which truncates for integer vectors; convert those first
with `Convert2`, `Convert3` or `Convert`. Combining `VecN`s of different dimensions
panics.

See [CHANGELOG.md](CHANGELOG.md) for changes, and the [repository README](../README.md)
for the other modules.
