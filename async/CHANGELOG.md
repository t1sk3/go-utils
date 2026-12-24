# Changelog

Notable changes to `github.com/t1sk3/go-utils/async`. Versions follow
[semantic versioning](https://semver.org); while the module is at v0, minor releases
may break the API.

## Unreleased

## v0.1.0 (2026-12-24)

The first release. The packages move here from the root module, which go-utils v0.9.0
removes them from, and import `optional`, `pair` and `constraints` from
`github.com/t1sk3/go-utils/core`:

| Old import path | New import path |
|---|---|
| `github.com/t1sk3/go-utils/future` | `github.com/t1sk3/go-utils/async/future` |
| `github.com/t1sk3/go-utils/concurrent` | `github.com/t1sk3/go-utils/async/concurrent` |

Compared with go-utils v0.8.0:

- No API changes. The documentation states how `concurrent.Map` treats NaN keys and
  that futures are shared through pointers.
- This module holds the more specialised part of go-utils; most code needs only `core`
  and `collections`.
