#!/usr/bin/env bash
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# port.sh translates the packages of Go's compiler that the self-hosted
# compiler reuses (doc/gloss/selfhost.md) into cmd/glossc/goport/<name>,
# with glosstool port, and applies the few edits the translation can't
# make. Run it from anywhere with GOROOT set to the Gloss tree:
#
#	src/cmd/glossc/goport/port.sh [package ...]
#
# Edit the Go originals or glosstool, not the translations: port.sh
# rewrites them.
set -euo pipefail
: "${GOROOT:?set GOROOT to the Gloss tree}"
here="$GOROOT/src/cmd/glossc/goport"
tool="$GOROOT/pkg/tool/$(go env GOHOSTOS)_$(go env GOHOSTARCH)/glosstool"
compile="$GOROOT/src/cmd/compile/internal"

port() { # name godir
	local name=$1 src=$2 dst="$here/$1"
	rm -rf "$dst"
	mkdir -p "$dst"
	"$tool" port -tests -o "$dst" "$src" 2>&1 | grep -v 'is a keyword in Gloss; it keeps its Go name\|renamed .*Gloss name' || true
}

# fix file old new: replace a line's text in a translation.
fix() {
	local file="$here/$1"
	python3 - "$file" "$2" "$3" <<'PY'
import sys
path, old, new = sys.argv[1:]
s = open(path).read()
if old not in s:
    sys.exit(f"port.sh: {path}: no {old!r}")
open(path, "w").write(s.replace(old, new))
PY
}

pkgs=("$@")
[ ${#pkgs[@]} -eq 0 ] && pkgs=(syntax)
for p in "${pkgs[@]}"; do
	case $p in
	syntax)
		port syntax "$compile/syntax"
		# The tests read Go's sources and test files where they are.
		fix syntax/parser_test.gl '"parser.go", "source file to parse"' '"../../../compile/internal/syntax/parser.go", "source file to parse"'
		fix syntax/error_test.gl 'const testdata = "testdata"' 'const testdata = "../../../compile/internal/syntax/testdata"'
		;;
	*)
		echo "port.sh: unknown package $p" >&2
		exit 2
		;;
	esac
done
