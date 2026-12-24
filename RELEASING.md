# Releasing

This repository holds several Go modules, each released on its own. The root module,
`github.com/t1sk3/go-utils`, is released by `vX.Y.Z` tags. A nested module is
released by tags prefixed with its directory: `github.com/t1sk3/go-utils/core` by
`core/vX.Y.Z`, and likewise for `collections`, `geometry` and `async`. Each module has
its own CHANGELOG.md, and `scripts/check-modules.sh` lists the modules and what each may
depend on.

A module can only require versions of the others that are already published. To
change two modules together, release the one that is depended on first, then update
the other's requirement in a second pull request. Never query the module proxy for a
version before its tag is pushed: the proxy can cache the "not found" answer.

Never add a `replace` directive to a `go.mod`: modules that depend on it ignore it,
so the published module would fail to build. Never commit a `go.work`. CI rejects
both, and builds every module with `GOWORK=off`, as its users do.

## Rules

- **Tag only from `main`**, and only a commit whose CI is green. v0.7.0 was tagged from
  an unmerged branch, and its packages disappeared again in v0.7.1.
- **Run `scripts/release-check.sh` first.** Do not tag unless it passes.
- **Never move, delete or reuse a published tag.** The module proxy and checksum
  database keep a version forever, even if the tag changes.
- **Choose the version from the API changes.** While the module is at v0:
  - a **patch** (v0.7.2 → v0.7.3) contains only compatible fixes and documentation;
  - a **minor** (v0.7.x → v0.8.0) is needed for any breaking change, and for new API.

  A breaking change includes removing or renaming an exported identifier and changing
  a signature, even only a return value. Such a change breaks method values and
  interfaces, although ordinary calls may still compile. The informational
  **API changes** job on every pull request lists the changes since the latest release;
  if it reports *Incompatible changes*, the next release is a minor one. v0.6.1, v0.6.2
  and v0.7.1 broke this rule.
- Releasing v1.0.0 commits to the API. Releasing v2 or later requires changing the
  module path to end in `/v2`.

## Cutting a release

1. In a pull request, rename the `Unreleased` section of [CHANGELOG.md](CHANGELOG.md)
   to the new version and date, for example `## v0.7.3 (2026-12-24)`, and start a new
   empty `Unreleased` section. For a nested module, edit that module's CHANGELOG.md.
   Merge it once CI is green.

2. Check out `main` exactly as it is on GitHub, and run the release check:

   ```bash
   git switch main && git pull --ff-only
   scripts/release-check.sh v0.7.3          # the root module
   scripts/release-check.sh core/v0.1.0     # a nested module
   ```

   It fails unless the version has the form `vX.Y.Z`, the directory holds a module,
   the tag exists neither locally nor on `origin`, the working tree is clean, `HEAD` is
   `origin/main`, the module layout is valid, the module's CHANGELOG.md has a section
   for the version, and, with `GOWORK=off`, `go build`, `go vet`, `go mod tidy -diff`
   and `go test -race` pass in the module.

3. Tag and push:

   ```bash
   git tag -a v0.7.3 -m v0.7.3
   git push origin v0.7.3
   ```

   For a nested module the tag is `core/v0.1.0`, for example. The **Tag** workflow
   then checks that the tag ends in a valid semantic version, that its directory holds
   a module, that it points at a commit on `main`, and that the module's CHANGELOG.md
   has its section. A pushed tag
   cannot be taken back, so this only detects mistakes: if it fails, retract the
   version as described below.

4. Ask the proxy for the new version so it shows up on pkg.go.dev straight away:

   ```bash
   GOPROXY=https://proxy.golang.org GO111MODULE=on go list -m github.com/t1sk3/go-utils@v0.7.3
   GOPROXY=https://proxy.golang.org GO111MODULE=on go list -m github.com/t1sk3/go-utils/core@v0.1.0
   ```

   Or open `https://pkg.go.dev/github.com/t1sk3/go-utils@v0.7.3` and press **Request**.

5. Optionally, create a GitHub Release from the tag with the CHANGELOG section as its
   notes.

## Retracting a bad release

A broken version cannot be removed, but it can be retracted. The go command then no
longer selects it, and `go list -m -u` warns anyone who requires it.

1. In a pull request, add a `retract` directive with a reason to `go.mod`, and a line
   in the `Unreleased` section of CHANGELOG.md:

   ```
   retract v0.7.0 // Tagged from an unmerged branch; use v0.7.3 or later.
   ```

   A range such as `retract [v0.6.0, v0.6.2]` retracts several versions at once.

2. Release a new patch version that contains the directive, as above. The retraction
   takes effect only once a version higher than the retracted one, carrying the
   directive, is published. The retracted version itself cannot announce it.

3. Check it from a module outside this repository:

   ```bash
   go list -m -retracted -versions github.com/t1sk3/go-utils
   go list -m -u github.com/t1sk3/go-utils   # in a module that requires the bad version
   ```

Never delete or move the bad tag instead: the proxy keeps serving it either way.

## History

Up to v0.8.0, the root module held every package, under `types/`, `future` and
`concurrent`. v0.9.0 moved them to `core`, `collections`, `geometry` and `async`, each
first released as v0.1.0, with new import paths. The new paths differ from the old
ones, so a build that still includes an older root version gets no "ambiguous import"
errors. For the same reason, never create a module at `/types` or `/stream`.

Up to v0.5.0, `types` was a separate module, `github.com/t1sk3/go-utils/types`,
released with `types/vX.Y.Z` tags. Those versions stay on the proxy. Users who still
require that module should remove it with `go get github.com/t1sk3/go-utils/types@none`
to avoid “ambiguous import” errors.

v0.7.0 is retracted. See [CHANGELOG.md](CHANGELOG.md) for what happened.
