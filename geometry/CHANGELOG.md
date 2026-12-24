# Changelog

Notable changes to `github.com/t1sk3/go-utils/geometry`. Versions follow
[semantic versioning](https://semver.org); while the module is at v0, minor releases
may break the API.

## Unreleased

## v0.1.0 (2026-12-24)

The first release. The packages move here from the root module, which go-utils v0.9.0
removes them from, and import `optional`, `pair` and `constraints` from
`github.com/t1sk3/go-utils/core`:

| Old import path | New import path |
|---|---|
| `github.com/t1sk3/go-utils/types/vector` | `github.com/t1sk3/go-utils/geometry/vector` |

Compared with go-utils v0.8.0:

- `vector`: `AngleTo` and `Project` returned NaN for vectors with components larger
  than about 1e154, and `Project` returned the zero vector when projecting onto a vector
  smaller than about 1e-154. Ordinary inputs give bit-for-bit the same results.
- The documentation states the zero value, concurrency and NaN behaviour.
