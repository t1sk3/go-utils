#!/usr/bin/env bash
# modules.sh prints the directory of every module in this repository, relative to the
# root, one per line: "." first, then the nested modules in sorted order.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
echo .
find . -mindepth 2 -name go.mod -not -path './.git/*' -exec dirname {} \; | sed 's#^\./##' | sort
