# Contributing

Thanks for helping. This file covers how to check a change locally, what a pull
request needs, and what belongs in these modules. The repository holds five modules:
the root (`stream`), `core`, `collections`, `geometry` and `async`; README.md lists
what each contains and may depend on.

## Local checks

You need Go 1.27 or later and jq. CI runs all of these, and a pull request must pass
them. `scripts/each-module.sh` runs a command in every module with `GOWORK=off`:

```bash
gofmt -l .                                  # must print nothing
scripts/check-modules.sh                    # module list, dependencies, no replace or go.work
scripts/each-module.sh go vet ./...
scripts/each-module.sh go mod tidy -diff    # go.mod and go.sum must be tidy
scripts/each-module.sh go build ./...
scripts/each-module.sh go test -race -cover ./...
scripts/each-module.sh go test -run '^$' -bench . -benchtime 1x ./...
scripts/each-module.sh scripts/fuzz.sh 20s  # every fuzz target, briefly
GOARCH=386 scripts/each-module.sh go test ./...   # on macOS, GOOS=linux GOARCH=386 ... go vet ./...
scripts/each-module.sh go run honnef.co/go/tools/cmd/staticcheck@latest ./...
scripts/each-module.sh go run golang.org/x/vuln/cmd/govulncheck@latest ./...
```

Each module's README Go snippets are compiled by that module's `internal/readme`: if you
change one, change its copy in `internal/readme/snippets_test.go` too, or
`go test ./internal/readme` fails in that module. The root README's snippets may use
only the root module and what it requires (core and collections).

For performance work, compare with [benchstat](https://pkg.go.dev/golang.org/x/perf/cmd/benchstat):

```bash
go test -run '^$' -bench . -benchmem -count=10 ./stream > new.txt
benchstat old.txt new.txt
```

## Pull requests

- **One concern per pull request.** A fix, a feature and a refactor are three pull
  requests. Name the branch `fix/…`, `feat/…`, `docs/…`, `test/…` or `ci/…`.
- **A bug fix starts with a failing test** that the fix makes pass.
- **Update the module's `CHANGELOG.md`** under `## Unreleased` in the same pull request as
  any change a user could notice. A breaking change says how to adapt.
- **Write imperative, specific commit subjects**, such as "Stop PopFirst looping on NaN
  keys", not "fix bug".
- **Describe the pull request** with four headings: *Problem*, *Change*, *How it was
  verified* (the commands you ran and what they showed), and *Compatibility*. CI posts an
  API report against the latest release; if it lists incompatible changes, the
  *Compatibility* section must explain them.
- **Do not weaken a test or a CI check** to get a pull request to pass.
- **No dependencies.** Every module imports only the standard library and the go-utils
  modules it may depend on (see `scripts/check-modules.sh`), and no `go.mod` has a
  `replace` directive. Do not commit a `go.work`. A new module needs the same three
  arguments as a new package, below.
- Exported identifiers need doc comments that say what pkg.go.dev readers need: the zero
  value, whether copies share state, what nil does, when it panics, whether it is safe for
  concurrent use, in what order results come, and the complexity where it is not obvious.

## API conventions

New and changed API follows what most packages already do:

- **Constructors.** A package with one main type uses `Of(values...)` and
  `Collect(seq)`, or `New(...)` when it needs arguments such as a comparator. A package
  with several types names the type: `NewMap`, `NewSet`, `CollectSet`.
- **Common methods.** Containers have `Len`, `Clear` and `All` (an `iter.Seq` or
  `iter.Seq2`), and most have `IsEmpty` and `Clone` (a copy of the container, not of
  the values). Ordered ones add `Backward`, and ordered maps `Keys` and `Values`.
  `concurrent.Map.Snapshot` returns a built-in map instead of a `Clone`, because a copy
  of a locked map is rarely what callers want.
- **Lookups that may miss** return `optional.Optional`. Return `(T, bool)` only where a
  standard interface or idiom expects it, as `PutIfAbsent` and `Optional.Value` do.
  Index access out of range panics, as for slices (`Deque.At`).
- **Mutators.** `Put` returns the previous value as an `Optional`. `Remove(key)` returns
  the removed value as an `Optional`. `Add(values...)` and `Remove(values...)` on sets
  return how many values changed. `Push` returns nothing.
- **Documentation.** Each type's doc states the zero value, whether copies share state,
  whether it is safe for concurrent use, how NaN keys and nil arguments behave, and
  complexity where it is not obvious.
- **Panics** are for programmer errors only, such as a nil function, a non-positive
  size or a dimension mismatch. The message is `"pkg: Func requires ..."`, or describes
  the bad value, as in `"deque: index 5 out of range with length 3"`. Errors use the
  same `"pkg: "` prefix.
- **JSON.** Types that hold data in an order JSON can represent (`optional`, `set`,
  `linked`) implement `MarshalJSON` and `UnmarshalJSON` with a value receiver for
  marshalling, so a struct holding the value encodes it too.

Releases follow [RELEASING.md](RELEASING.md). Report security problems as described in
[SECURITY.md](SECURITY.md), not in a public issue.

## Scope

These modules stay small on purpose: every package is code that has to be maintained,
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
