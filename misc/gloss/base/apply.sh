#!/usr/bin/env bash
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# apply.sh puts the translations that translate.sh wrote to outdir in the
# tree: each package's Go files (not its tests) are replaced by its .gl
# files.
#
#	GOROOT=$PWD misc/gloss/base/apply.sh outdir
#	GOROOT=$PWD misc/gloss/base/apply.sh -undo outdir
set -euo pipefail
: "${GOROOT:?set GOROOT to the Gloss tree}"
undo=false
if [ "$1" = -undo ]; then
	undo=true
	shift
fi
out=$1
cd "$out"
for drop in $(find . -name DROP -not -path './.targets/*'); do
	p=${drop#./}
	p=${p%/DROP}
	dir="$GOROOT/src/$p"
	if $undo; then
		rm -f "$dir"/*.gl
		git -C "$dir" checkout -- .
		continue
	fi
	for f in "$dir"/*.go; do
		case $f in
		*_test.go) ;;
		*) rm -f "$f" ;;
		esac
	done
	cp "$out/$p"/*.gl "$dir"/ 2>/dev/null || true
done
