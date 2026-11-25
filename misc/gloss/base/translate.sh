#!/usr/bin/env bash
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# translate.sh translates packages of the base layer (the runtime and the
# packages that were Go's standard library, doc/gloss/selfhost.md M6) from
# Go to Gloss, with glosstool port -base, for each of Gloss's targets, and
# merges the translations: each Go file becomes the .gl file of its name.
#
#	GOROOT=$PWD misc/gloss/base/translate.sh outdir [package ...]
#
# writes outdir/<import path>/*.gl, and outdir/<import path>/DROP, the Go
# files that no target uses. merge.py reports a file whose translation
# differs between targets. apply.sh puts the translations in the tree.
set -euo pipefail
: "${GOROOT:?set GOROOT to the Gloss tree}"
out=$1
shift
here=$(cd "$(dirname "$0")" && pwd)
tool="$GOROOT/pkg/tool/$(go env GOHOSTOS)_$(go env GOHOSTARCH)/glosstool"
targets=(darwin/arm64 linux/arm64 linux/amd64)
mkdir -p "$out"

one() { # import path
	local p=$1 t d
	for t in "${targets[@]}"; do
		# (Flat: the translation of a package is checked as the files of
		# its directory, which mustn't hold its subpackages'.)
		d="$out/.targets/${t/\//_}/${p//\//%}"
		# (Only the package's own files: its subpackages' are beside them.)
		mkdir -p "$d"
		rm -f "$d"/*.gl
		(cd "$GOROOT/src" && GOOS="${t%/*}" GOARCH="${t#*/}" "$tool" port -base -goos "${t%/*}" -goarch "${t#*/}" -o "$d" "./$p") >"$d.log" 2>&1 || echo "$p: $t: failed (see $d.log)"
	done
	python3 "$here/merge.py" "$GOROOT/src/$p" "$out/$p" "$out/.targets" "$p" "${targets[@]}"
}
export -f one
export out here tool
export targets_s="${targets[*]}"
pkgs=("$@")
for p in "${pkgs[@]}"; do
	echo "$p"
done | xargs -P 8 -I{} bash -c 'targets=($targets_s); one {}'
