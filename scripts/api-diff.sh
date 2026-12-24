#!/usr/bin/env bash
# api-diff.sh compares the exported API of each module with that module's latest
# release and writes the result to the GitHub job summary. The root module is
# released by vX.Y.Z tags, a nested module in dir by dir/vX.Y.Z tags. It always
# succeeds: the report is informational. CI runs it with APIDIFF (the apidiff module
# and version) and ROOT (the root module path) set.
set -uo pipefail
cd "$(git rev-parse --show-toplevel)" || exit 1
: "${APIDIFF:?}" "${ROOT:?}"
export GOWORK=off
tmp=${RUNNER_TEMP:-$(mktemp -d)}
summary_file=${GITHUB_STEP_SUMMARY:-/dev/stdout}
summary() { printf '%s\n' "$@" >> "$summary_file"; }

n=0
while IFS= read -r dir; do
	n=$((n + 1))
	if [ "$dir" = . ]; then
		prefix="" module=$ROOT
	else
		prefix="$dir/" module=$ROOT/$dir
	fi
	base=$(git tag -l "${prefix}v*" --sort=-v:refname | grep -E "^${prefix}v[0-9]+\.[0-9]+\.[0-9]+$" | head -n 1)
	if [ -z "$base" ]; then
		summary "## $module" "" "No release yet, so nothing to compare with." ""
		continue
	fi
	work="$tmp/base-$n"
	git worktree add --quiet --detach "$work" "$base"
	report="$tmp/report-$n.txt"
	if ! (cd "$work/$dir" && go run "$APIDIFF" -m -w "$tmp/base-$n.api" "$module") ||
		! (cd "$dir" && go run "$APIDIFF" -m -w "$tmp/head-$n.api" "$module") ||
		! go run "$APIDIFF" -m "$tmp/base-$n.api" "$tmp/head-$n.api" > "$report"; then
		echo "::warning::apidiff could not compare $module with $base."
		summary "## $module" "" "apidiff could not compare the API with $base; see the job log." ""
		git worktree remove --force "$work"
		continue
	fi
	git worktree remove --force "$work"
	summary "## $module: API changes since $base" ""
	if [ -s "$report" ]; then
		summary '```' "$(cat "$report")" '```'
	else
		summary "No changes to the exported API."
	fi
	if grep -q '^Incompatible changes:' "$report"; then
		echo "::notice::$module has incompatible API changes since $base: its next release needs a new minor version."
		summary "" "**Incompatible changes**: release $module in a new minor version, not a patch."
	fi
	summary ""
	echo "== $module since $base"
	cat "$report"
done < <(scripts/modules.sh)
exit 0
