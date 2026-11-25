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
shopt -s nullglob
: "${GOROOT:?set GOROOT to the Gloss tree}"
undo=false
if [ "$1" = -undo ]; then
	undo=true
	shift
fi
out=$1
cd "$out"
for drop in $(find . -name DROP -not -path './.targets/*' -not -path './.backup/*'); do
	p=${drop#./}
	p=${p%/DROP}
	dir="$GOROOT/src/$p"
	if $undo; then
		rm -f "$dir"/*.gl
		git -C "$dir" checkout -- .
		# (and the generated files git doesn't track, zbootstrap.go)
		if [ -d "$out/.backup/$p" ]; then
			cp "$out/.backup/$p"/*.go "$dir"/
		fi
		continue
	fi
	for f in "$dir"/*.go; do
		case $f in
		*_test.go) ;;
		*)
			if ! git -C "$dir" ls-files --error-unmatch "$(basename "$f")" >/dev/null 2>&1; then
				mkdir -p "$out/.backup/$p"
				cp "$f" "$out/.backup/$p"/
			fi
			rm -f "$f"
			;;
		esac
	done
	cp "$out/$p"/*.gl "$dir"/ 2>/dev/null || true
done

# Assembly reads the offsets of fields by name (go_asm.h): the fields
# named like a Gloss keyword (fn) are fn_ now.
if ! $undo; then
	find "$GOROOT/src/runtime" "$GOROOT/src/internal" "$GOROOT/src/reflect" -name '*.s' -o -name '*.h' | while read -r f; do
		perl -pi -e 's/\b((?:_defer|cgothreadstart|cleanupFn|finalizer|funcval|libcall|libcCallInfo|reflectMethodValue|specialfinalizer|stkframe)_fn)\b/$1_/g' "$f"
	done
fi
