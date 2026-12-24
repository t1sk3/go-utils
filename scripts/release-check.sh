#!/usr/bin/env bash
# release-check.sh checks that the current checkout can be tagged as a release:
#
#	scripts/release-check.sh v0.7.3
#
# It fails unless the version has the form vX.Y.Z, no tag of that name exists locally
# or on origin, the working tree is clean, HEAD is exactly origin/main, CHANGELOG.md
# has a section for the version, and the module builds, vets, is tidy and passes its
# tests. It changes nothing: it only fetches origin/main and reads.
set -uo pipefail

if [ $# -ne 1 ]; then
	echo "usage: $0 vX.Y.Z" >&2
	exit 2
fi
version=$1
cd "$(git rev-parse --show-toplevel)" || exit 1

failed=0
pass() { printf 'ok    %s\n' "$1"; }
fail() { printf 'FAIL  %s\n' "$1"; failed=1; }

# Only plain releases are cut with this script; no pre-release or build suffixes.
if [[ $version =~ ^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ ]]; then
	pass "version $version has the form vX.Y.Z"
else
	fail "version $version does not have the form vX.Y.Z (for example v0.7.3)"
	exit 1
fi

if git rev-parse -q --verify "refs/tags/$version" >/dev/null; then
	fail "tag $version already exists locally; never move or reuse a tag"
else
	pass "no local tag $version"
fi

if ! remote_tags=$(git ls-remote --tags origin "refs/tags/$version"); then
	fail "could not list the tags on origin"
elif [ -n "$remote_tags" ]; then
	fail "tag $version already exists on origin; never move or reuse a tag"
else
	pass "no tag $version on origin"
fi

if [ -n "$(git status --porcelain --untracked-files=normal)" ]; then
	fail "the working tree is not clean (see git status)"
else
	pass "working tree is clean"
fi

if ! git fetch --quiet origin main; then
	fail "could not fetch origin/main"
elif [ "$(git rev-parse HEAD)" != "$(git rev-parse origin/main)" ]; then
	fail "HEAD ($(git rev-parse --short HEAD)) is not origin/main ($(git rev-parse --short origin/main)); tag only from main"
else
	pass "HEAD is origin/main ($(git rev-parse --short HEAD))"
fi

# A section heading names the version, as in "## v0.7.3 (2026-12-24)" or
# "## v0.6.2 and v0.6.3 (2026-11-10)".
escaped=${version//./\\.}
if grep -qE "^## (.* )?${escaped}( |$)" CHANGELOG.md; then
	pass "CHANGELOG.md has a section for $version"
else
	fail "CHANGELOG.md has no '## $version' section; rename Unreleased first"
fi

run() {
	local name=$1
	shift
	local out
	if out=$("$@" 2>&1); then
		pass "$name"
	else
		fail "$name"
		printf '%s\n' "$out" | tail -30 | sed 's/^/      /'
	fi
}
run "go build ./..." go build ./...
run "go vet ./..." go vet ./...
run "go mod tidy -diff" go mod tidy -diff
run "go test -race ./..." go test -race -count=1 ./...

if [ "$failed" -ne 0 ]; then
	echo
	echo "Do not tag $version until every check passes."
	exit 1
fi
echo
echo "All checks passed. To release:"
echo "  git tag -a $version -m $version && git push origin $version"
