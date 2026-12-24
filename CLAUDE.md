# go-utils

Generic, dependency-free Go 1.27 utilities: `stream`, `future`, `concurrent`, and the
collections under `types/`. One module, standard library only. The API uses generic
methods, so Go 1.27 is the minimum.

## Commands

```bash
gofmt -l . && go vet ./... && go mod tidy -diff && go build ./...
go test -race -cover ./...
go test -run '^$' -bench . -benchtime 1x ./...        # benchmarks still run
GOOS=linux GOARCH=386 go vet ./...                     # 32-bit; CI runs the 386 tests
go run honnef.co/go/tools/cmd/staticcheck@latest ./...
go run golang.org/x/vuln/cmd/govulncheck@latest ./...
scripts/release-check.sh vX.Y.Z                        # before proposing a tag
```

## Rules

- Never commit to `main` or force-push it. Work on a `fix/`, `feat/`, `docs/`, `test/`
  or `ci/` branch, one concern per pull request, and merge only with green CI.
- Never push, move, delete or reuse a tag, or create a GitHub Release, without the
  maintainer's explicit approval. Releases follow RELEASING.md.
- Do not remove or rename an exported identifier, or change a signature, without
  approval. Check the CI "API changes" summary for incompatible changes.
- Never skip, delete or weaken a test or CI check to get to green.
- No dependencies, no `replace` directives, no second `go.mod`.
- Bug fixes start with a failing test. User-visible changes update `CHANGELOG.md` under
  `## Unreleased` in the same pull request.
- Verify before you claim: run the command, and report what it printed.
- README Go snippets are compiled from `internal/readme/snippets_test.go`; change both.
- Doc comments state the zero value, copy semantics, nil handling, panics, concurrency
  safety, ordering and complexity where they matter.

## Scope

Do not add packages or features unless asked. A new package needs a real use case, a
reason the standard library is not enough, and an argument for maintaining it here; see
CONTRIBUTING.md.
