#!/usr/bin/env bash
# check-modules.sh checks the module layout of this repository:
#
#   - only the modules listed below exist, each with the matching module path;
#   - a module requires only the go-utils modules it may depend on, and nothing else;
#   - no go.mod has a replace directive, which the go command ignores in dependencies,
#     so a published module that needs one does not build for its users;
#   - no go.work or go.work.sum is committed; CI and users build with GOWORK=off.
#
# It needs jq. It changes nothing.
set -uo pipefail
cd "$(git rev-parse --show-toplevel)" || exit 1

root=github.com/t1sk3/go-utils

# allowed prints the go-utils modules that the module in dir may require, and fails
# for a directory that is not a known module. (A function rather than an associative
# array, which the bash 3.2 that macOS ships lacks.)
allowed() {
	case $1 in
	.) echo "core collections" ;;
	core) echo "" ;;
	collections | geometry | async) echo "core" ;;
	*) return 1 ;;
	esac
}

failed=0
fail() { printf 'FAIL  %s\n' "$1"; failed=1; }

for f in go.work go.work.sum; do
	if [ -n "$(git ls-files -- "$f")" ]; then
		fail "$f must not be committed; build with GOWORK=off"
	fi
done

while IFS= read -r dir; do
	if ! deps=$(allowed "$dir"); then
		fail "$dir/go.mod is not a known module; see CONTRIBUTING.md before adding one"
		continue
	fi
	want=$root
	[ "$dir" != . ] && want=$root/$dir
	json=$(cd "$dir" && go mod edit -json) || { fail "$dir/go.mod cannot be parsed"; continue; }

	path=$(jq -r '.Module.Path' <<<"$json")
	[ "$path" = "$want" ] || fail "$dir/go.mod declares $path, want $want"

	if [ "$(jq '.Replace // [] | length' <<<"$json")" -ne 0 ]; then
		fail "$dir/go.mod has a replace directive"
	fi

	while IFS= read -r req; do
		[ -z "$req" ] && continue
		case $req in
		"$root"/*)
			name=${req#"$root"/}
			if [[ " $deps " != *" $name "* ]]; then
				fail "$dir may not depend on $req (allowed: ${deps:-nothing})"
			fi
			;;
		"$root")
			fail "$dir may not depend on the root module $root"
			;;
		*)
			fail "$dir requires $req; go-utils has no third-party dependencies"
			;;
		esac
	done < <(jq -r '.Require // [] | .[].Path' <<<"$json")
done < <(scripts/modules.sh)

if [ "$failed" -ne 0 ]; then
	exit 1
fi
echo "ok    module layout: $(scripts/modules.sh | tr '\n' ' ')"
