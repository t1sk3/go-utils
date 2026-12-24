#!/usr/bin/env bash
# release-check.sh checks that the current checkout can be tagged as a release of one
# module: the root module with a vX.Y.Z tag, or a nested module with a dir/vX.Y.Z tag.
#
#	scripts/release-check.sh v0.9.0
#	scripts/release-check.sh core/v0.1.0
#
# It fails unless the version has the form vX.Y.Z, dir holds a go.mod, no tag of that
# name exists locally or on origin, the working tree is clean, HEAD is exactly
# origin/main, the module layout is valid, the module's CHANGELOG.md has a section for
# the version, and, with GOWORK=off, the module builds, vets, is tidy and passes its
# tests. It changes nothing: it only fetches origin/main and reads.
set -uo pipefail

if [ $# -ne 1 ]; then
	echo "usage: $0 [dir/]vX.Y.Z" >&2
	exit 2
fi
tag=$1
case $tag in
*/*) dir=${tag%/*} version=${tag##*/} ;;
*) dir=. version=$tag ;;
esac
cd "$(git rev-parse --show-toplevel)" || exit 1
export GOWORK=off

failed=0
pass() { printf 'ok    %s\n' "$1"; }
fail() { printf 'FAIL  %s\n' "$1"; failed=1; }

# Only plain releases are cut with this script; no pre-release or build suffixes.
if [[ $version =~ ^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ ]]; then
	pass "version $version has the form vX.Y.Z"
else
	fail "version $version does not have the form vX.Y.Z (for example v0.9.0 or core/v0.1.0)"
	exit 1
fi

if [ -f "$dir/go.mod" ]; then
	pass "$dir is a module ($(cd "$dir" && go list -m))"
else
	fail "$dir has no go.mod, so $tag would not release a module"
	exit 1
fi

if git rev-parse -q --verify "refs/tags/$tag" >/dev/null; then
	fail "tag $tag already exists locally; never move or reuse a tag"
else
	pass "no local tag $tag"
fi

if ! remote_tags=$(git ls-remote --tags origin "refs/tags/$tag"); then
	fail "could not list the tags on origin"
elif [ -n "$remote_tags" ]; then
	fail "tag $tag already exists on origin; never move or reuse a tag"
else
	pass "no tag $tag on origin"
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

if out=$(scripts/check-modules.sh 2>&1); then
	pass "module layout"
else
	fail "module layout"
	printf '%s\n' "$out" | sed 's/^/      /'
fi

# A section heading names the version, as in "## v0.7.3 (2026-12-24)" or
# "## v0.6.2 and v0.6.3 (2026-11-10)".
changelog=$dir/CHANGELOG.md
[ "$dir" = . ] && changelog=CHANGELOG.md
escaped=${version//./\\.}
if [ -f "$changelog" ] && grep -qE "^## (.* )?${escaped}( |$)" "$changelog"; then
	pass "$changelog has a section for $version"
else
	fail "$changelog has no '## $version' section; rename Unreleased first"
fi

run() {
	local name=$1
	shift
	local out
	if out=$(cd "$dir" && "$@" 2>&1); then
		pass "$name"
	else
		fail "$name"
		printf '%s\n' "$out" | tail -30 | sed 's/^/      /'
	fi
}
run "go build ./... in $dir" go build ./...
run "go vet ./... in $dir" go vet ./...
run "go mod tidy -diff in $dir" go mod tidy -diff
run "go test -race ./... in $dir" go test -race -count=1 ./...

if [ "$failed" -ne 0 ]; then
	echo
	echo "Do not tag $tag until every check passes."
	exit 1
fi
echo
echo "All checks passed. To release:"
echo "  git tag -a $tag -m $tag && git push origin $tag"
