# Changelog

Notable changes to `github.com/t1sk3/go-utils/core`. Versions follow
[semantic versioning](https://semver.org); while the module is at v0, minor releases
may break the API.

## Unreleased

## v0.1.0 (2026-12-24)

The first release. The packages move here from the root module's `types` directory,
which go-utils v0.9.0 removes:

| Old import path | New import path |
|---|---|
| `github.com/t1sk3/go-utils/types/optional` | `github.com/t1sk3/go-utils/core/optional` |
| `github.com/t1sk3/go-utils/types/pair` | `github.com/t1sk3/go-utils/core/pair` |
| `github.com/t1sk3/go-utils/types/constraints` | `github.com/t1sk3/go-utils/core/constraints` |

Compared with go-utils v0.8.0:

- Added `optional.Field`, `FieldOf` and `NullField`, which tell a JSON field that was
  left out from one that was null.
- Removed `optional.Optional.Get`, deprecated since v0.8.0. Use `OrZero`.
- The documentation states each type's zero value, copy and concurrency behaviour.
