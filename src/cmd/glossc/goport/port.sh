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

# dst maps the import path of a package of Go's compiler to its port's.
dst() {
	case $1 in
	cmd/compile/internal/*) echo "cmd/glossc/goport/${1#cmd/compile/internal/}" ;;
	cmd/internal/*) echo "cmd/glossc/goport/internal/${1#cmd/internal/}" ;;
	*) echo "port.sh: no port path for $1" >&2; return 1 ;;
	esac
}

port() { # import path
	local d
	d="$GOROOT/src/$(dst "$1")"
	rm -rf "$d"
	mkdir -p "$d"
	"$tool" port -tests -importmap cmd/compile/internal/=cmd/glossc/goport/ -importmap cmd/internal/=cmd/glossc/goport/internal/ -o "$d" "$GOROOT/src/$1" 2>&1 | grep -v 'is a keyword in Gloss; it keeps its Go name\|renamed .*Gloss name\|^typecheck: ' || true
}

# prune removes the imports that the compiler reports unused in the
# translation of the package (a local variable named like a package hides
# that it is unused from glosstool).
prune() { # import path
	local d
	d="$GOROOT/src/$(dst "$1")"
	(cd "$d" && gloss build -gcflags=-e . 2>&1; cd "$d" && gloss vet . 2>&1) | python3 -c '
import re, sys, os
d = sys.argv[1]
lines = {}
for l in sys.stdin:
    m = re.match(r"\.?/?([^:]+\.gl):(\d+):\d+: \"[^\"]+\" imported and not used", l.strip())
    if m and "/" not in m.group(1):
        lines.setdefault(m.group(1), set()).add(int(m.group(2)))
for name, nums in lines.items():
    path = os.path.join(d, name)
    src = open(path).read().split("\n")
    for n in sorted(nums, reverse=True):
        t = src[n-1].strip()
        if t.startswith("import") or t.startswith("\""):
            del src[n-1]
    open(path, "w").write("\n".join(src))
' "$d"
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
[ ${#pkgs[@]} -eq 0 ] && pkgs=(cmd/compile/internal/syntax)
for p in "${pkgs[@]}"; do
	port "$p"
	prune "$p"
	case $p in
	cmd/compile/internal/syntax)
		# The tests read Go's sources and test files where they are.
		fix syntax/parser_test.gl '"parser.go", "source file to parse"' '"../../../compile/internal/syntax/parser.go", "source file to parse"'
		fix syntax/error_test.gl 'const testdata = "testdata"' 'const testdata = "../../../compile/internal/syntax/testdata"'
		;;
	esac
done
