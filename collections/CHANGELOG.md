# Changelog

Notable changes to `github.com/t1sk3/go-utils/collections`. Versions follow
[semantic versioning](https://semver.org); while the module is at v0, minor releases
may break the API.

## Unreleased

## v0.1.0 (2026-12-24)

The first release. The packages move here from the root module, which go-utils v0.9.0
removes them from, and import `optional`, `pair` and `constraints` from
`github.com/t1sk3/go-utils/core`:

| Old import path | New import path |
|---|---|
| `github.com/t1sk3/go-utils/types/sorted` | `github.com/t1sk3/go-utils/collections/sorted` |
| `github.com/t1sk3/go-utils/types/linked` | `github.com/t1sk3/go-utils/collections/linked` |
| `github.com/t1sk3/go-utils/types/deque` | `github.com/t1sk3/go-utils/collections/deque` |
| `github.com/t1sk3/go-utils/types/pq` | `github.com/t1sk3/go-utils/collections/pq` |
| `github.com/t1sk3/go-utils/types/set` | `github.com/t1sk3/go-utils/collections/set` |

Compared with go-utils v0.8.0:

- `linked`: added `LRU`, a fixed-capacity cache with an eviction callback, and JSON
  encoding for `Map` (an object that keeps its key order) and `Set` (an array).
- No other API changes; the documentation records the conventions the packages share.
