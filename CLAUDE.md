# go-utils

Generic, dependency-free Go 1.27 utilities in five modules, standard library only:

- root `github.com/t1sk3/go-utils`: `stream` (requires core, collections)
- `core`: `optional`, `pair`, `constraints` (requires nothing)
- `collections`: `sorted`, `linked`, `deque`, `pq`, `set` (requires core)
- `geometry`: `vector` (requires core)
- `async`: `future`, `concurrent` (requires core)

A module can only require published versions of the others, so a change across modules
is released in dependency order; see RELEASING.md. Never create a module at `/types` or
`/stream`: reusing an old package path causes "ambiguous import" errors. The API uses
generic methods, so Go 1.27 is the minimum.

## Commands

```bash
gofmt -l . && scripts/check-modules.sh
scripts/each-module.sh go vet ./...                    # runs in every module, GOWORK=off
scripts/each-module.sh go mod tidy -diff
scripts/each-module.sh go test -race -cover ./...
scripts/each-module.sh go test -run '^$' -bench . -benchtime 1x ./...
GOOS=linux GOARCH=386 scripts/each-module.sh go vet ./...   # CI runs the 386 tests
scripts/each-module.sh go run honnef.co/go/tools/cmd/staticcheck@latest ./...
scripts/each-module.sh go run golang.org/x/vuln/cmd/govulncheck@latest ./...
scripts/release-check.sh vX.Y.Z | core/vX.Y.Z          # before proposing a tag
```

## Rules

- Never commit to `main` or force-push it. Work on a `fix/`, `feat/`, `docs/`, `test/`
  or `ci/` branch, one concern per pull request, and merge only with green CI.
- Never push, move, delete or reuse a tag, or create a GitHub Release, without the
  maintainer's explicit approval. Releases follow RELEASING.md.
- Do not remove or rename an exported identifier, or change a signature, without
  approval. Check the CI "API changes" summary for incompatible changes.
- Never skip, delete or weaken a test or CI check to get to green.
- No third-party dependencies, no `replace` directives, no committed `go.work`, and no
  module beyond those `scripts/check-modules.sh` allows.
- Bug fixes start with a failing test. User-visible changes update the module's own
  `CHANGELOG.md` under `## Unreleased` in the same pull request.
- Verify before you claim: run the command, and report what it printed.
- Each module's README Go snippets are compiled from its
  `internal/readme/snippets_test.go`; change both.
- Doc comments state the zero value, copy semantics, nil handling, panics, concurrency
  safety, ordering and complexity where they matter.

## Scope

Do not add packages, modules or features unless asked. A new package needs a real use case, a
reason the standard library is not enough, and an argument for maintaining it here; see
CONTRIBUTING.md.
