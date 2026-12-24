# Contributing

Thanks for helping. This file covers how to check a change locally, what a pull
request needs, and what belongs in this module.

## Local checks

You need Go 1.27 or later. CI runs all of these, and a pull request must pass them:

```bash
gofmt -l .                  # must print nothing
go vet ./...
go mod tidy -diff           # go.mod and go.sum must be tidy
go build ./...
go test -race -cover ./...
go test -run '^$' -bench . -benchtime 1x ./...   # benchmarks still compile and run
GOARCH=386 go test ./...    # 32-bit; on macOS, use GOOS=linux GOARCH=386 go vet ./... instead
go run honnef.co/go/tools/cmd/staticcheck@latest ./...
go run golang.org/x/vuln/cmd/govulncheck@latest ./...
```

The README's Go snippets are compiled by `internal/readme`: if you change one, change its
copy in `internal/readme/snippets_test.go` too, or `go test ./internal/readme` fails.

For performance work, compare with [benchstat](https://pkg.go.dev/golang.org/x/perf/cmd/benchstat):

```bash
go test -run '^$' -bench . -benchmem -count=10 ./stream > new.txt
benchstat old.txt new.txt
```

## Pull requests

- **One concern per pull request.** A fix, a feature and a refactor are three pull
  requests. Name the branch `fix/…`, `feat/…`, `docs/…`, `test/…` or `ci/…`.
- **A bug fix starts with a failing test** that the fix makes pass.
- **Update `CHANGELOG.md`** under `## Unreleased` in the same pull request as any change a
  user could notice. A breaking change says how to adapt.
- **Write imperative, specific commit subjects**, such as "Stop PopFirst looping on NaN
  keys", not "fix bug".
- **Describe the pull request** with four headings: *Problem*, *Change*, *How it was
  verified* (the commands you ran and what they showed), and *Compatibility*. CI posts an
  API report against the latest release; if it lists incompatible changes, the
  *Compatibility* section must explain them.
- **Do not weaken a test or a CI check** to get a pull request to pass.
- **No dependencies.** The module imports only the standard library, has no `replace`
  directives, and stays a single module with one `go.mod`.
- Exported identifiers need doc comments that say what pkg.go.dev readers need: the zero
  value, whether copies share state, what nil does, when it panics, whether it is safe for
  concurrent use, in what order results come, and the complexity where it is not obvious.

Releases follow [RELEASING.md](RELEASING.md). Report security problems as described in
[SECURITY.md](SECURITY.md), not in a public issue.

## Scope

This module stays small on purpose: every package is code that has to be maintained,
documented and kept compatible. Before writing a new package or a large feature, open an
issue that makes three arguments:

1. **A real use case.** Code that exists, or will, and needs this. "It might be useful"
   is not enough.
2. **Why the standard library is not enough.** `slices`, `maps`, `iter`, `sync`,
   `container/*` and plain loops cover a lot. Say what they cannot do, or do badly, for
   this use case.
3. **Why it is worth maintaining here.** Who will keep it correct, why it fits the
   existing packages, and why it should not live in its own module or in the code that
   needs it.

Bug fixes, documentation and tests are always welcome without an issue first.
