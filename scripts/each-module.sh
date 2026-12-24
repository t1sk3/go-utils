#!/usr/bin/env bash
# each-module.sh runs a command in the directory of every module in this repository,
# with GOWORK=off so that each module builds against its published requirements, as
# its users' builds do:
#
#	scripts/each-module.sh go vet ./...
#	scripts/each-module.sh go test -race ./...
#
# The modules are the directories that hold a go.mod, the root first. It runs the
# command in all of them and fails if it failed in any.
set -uo pipefail

if [ $# -eq 0 ]; then
	echo "usage: $0 command [args...]" >&2
	exit 2
fi
cd "$(git rev-parse --show-toplevel)" || exit 1
export GOWORK=off

failed=()
while IFS= read -r dir; do
	echo "::group::$dir: $*"
	if ! (cd "$dir" && "$@"); then
		failed+=("$dir")
	fi
	echo "::endgroup::"
done < <(scripts/modules.sh)

if [ ${#failed[@]} -ne 0 ]; then
	echo "Failed in: ${failed[*]}" >&2
	exit 1
fi
