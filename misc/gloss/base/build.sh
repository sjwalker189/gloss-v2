#!/usr/bin/env bash
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# build.sh builds the toolchain and the Gloss library on the base layer as
# the tree has it (after apply.sh), for each target,, removing the imports the compiler
# reports unused, until no more are, and prints the errors left.
set -uo pipefail
: "${GOROOT:?set GOROOT to the Gloss tree}"
here=$(cd "$(dirname "$0")" && pwd)
log=$(mktemp)
cd "$GOROOT/src"
all=$(mktemp)
for target in darwin/arm64 linux/arm64 linux/amd64; do
	for i in 1 2 3 4 5 6 7 8 9 10; do
		(GOOS=${target%/*} GOARCH=${target#*/} GLOSSBOOTSTRAP=1 exec -a gloss "$GOROOT/bin/go" build -gcflags=all=-e "$@" std ./cmd/glossc/... ./gloss/...) >"$log" 2>&1
		n=$(python3 "$here/prune.py" <"$log")
		[ "$n" = 0 ] && break
	done
	if [ -s "$log" ]; then
		echo "## $target" >>"$all"
		cat "$log" >>"$all"
	fi
done
cat "$all"
rm -f "$all"
rm -f "$log"
