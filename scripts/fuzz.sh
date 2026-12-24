#!/usr/bin/env bash
# fuzz.sh runs every fuzz target of the module in the current directory for a short
# time each against fresh inputs:
#
#	scripts/fuzz.sh 20s
#
# CI runs it in every module through scripts/each-module.sh. It fails at the first
# target that finds a failure.
set -euo pipefail
fuzztime=${1:-20s}
for pkg in $(go list ./...); do
	for target in $(go test -list '^Fuzz' "$pkg" | grep '^Fuzz' || true); do
		echo "fuzz $pkg $target for $fuzztime"
		go test "$pkg" -run '^$' -fuzz "^${target}\$" -fuzztime "$fuzztime"
	done
done
