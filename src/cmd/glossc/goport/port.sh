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
work=$(mktemp -d)
trap '[ -n "${KEEPWORK:-}" ] || rm -rf "$work"' EXIT

# dst maps the import path of a package of Go's compiler to its port's.
dst() {
	case $1 in
	cmd/compile/internal/*) echo "cmd/glossc/goport/${1#cmd/compile/internal/}" ;;
	cmd/link/internal/*) echo "cmd/glossc/goport/link/${1#cmd/link/internal/}" ;;
	cmd/asm/internal/*) echo "cmd/glossc/goport/asm/${1#cmd/asm/internal/}" ;;
	cmd/go/internal/*) echo "cmd/glossc/goport/gocmd/${1#cmd/go/internal/}" ;;
	cmd/go) echo "cmd/glossc/goport/gomain" ;;
	cmd/link) echo "cmd/glossc/goport/linkmain" ;;
	cmd/asm) echo "cmd/glossc/goport/asmmain" ;;
	cmd/compile/glosstool) echo "cmd/glossc/goport/glosstoolmain" ;;
	cmd/internal/*) echo "cmd/glossc/internal/${1#cmd/internal/}" ;;
	*) echo "port.sh: no port path for $1" >&2; return 1 ;;
	esac
}

# The systems the toolchain runs on (each on arm64 and amd64): a package
# is translated for each, and the translations merged (see merge).
systems=(darwin linux)

port() { # import path
	local d goos t
	d="$GOROOT/src/$(dst "$1")"
	# (Only the package's files: a package may hold others, inline/inlheur.)
	mkdir -p "$d"
	rm -f "$d"/*.gl
	for goos in "${systems[@]}"; do
		t="$work/$goos"
		rm -rf "$t"
		mkdir -p "$t"
		GOOS=$goos "$tool" port -goos "$goos" -tests -importmap cmd/compile/internal/=cmd/glossc/goport/ -importmap cmd/internal/=cmd/glossc/internal/ -importmap cmd/link/internal/=cmd/glossc/goport/link/ -importmap cmd/asm/internal/=cmd/glossc/goport/asm/ -importmap cmd/go/internal/=cmd/glossc/goport/gocmd/ -o "$t" "$GOROOT/src/$1" 2>&1 | grep -v 'is a keyword in Gloss; it keeps its Go name\|renamed .*Gloss name\|^typecheck: ' || true
	done
	merge "$d"
}

# merge puts the translations for each system in d: a file translated for
# several is the first's (a difference is reported), and the files of one
# system keep their build constraints.
merge() { # dir
	python3 - "$1" "$work" "${systems[@]}" <<'PY'
import os, sys
d, work, systems = sys.argv[1], sys.argv[2], sys.argv[3:]
files = {}
for s in systems:
    for f in sorted(os.listdir(os.path.join(work, s))):
        if f.endswith(".gl"):
            text = open(os.path.join(work, s, f)).read()
            if f in files and files[f] != text:
                print(f"port.sh: {d}/{f}: the translations for {systems[0]} and {s} differ", file=sys.stderr)
            files.setdefault(f, text)
for f, text in files.items():
    open(os.path.join(d, f), "w").write(text)
PY
}

# prune removes the imports that the compiler reports unused in the
# translation of the package (a local variable named like a package hides
# that it is unused from glosstool).
prune() { # import path
	local d goos
	d="$GOROOT/src/$(dst "$1")"
	for goos in "${systems[@]}"; do (cd "$d" && GOOS=$goos gloss build -gcflags=-e . 2>&1; cd "$d" && GOOS=$goos gloss vet . 2>&1); done | python3 -c '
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
    linkname = any("//go:linkname" in l for l in src)
    for n in sorted(nums, reverse=True):
        t = src[n-1].strip()
        if linkname and "\"unsafe\"" in t:
            # //go:linkname needs unsafe imported, for nothing else.
            src[n-1] = src[n-1].replace("\"unsafe\"", "\"unsafe\" as _")
            continue
        if t.startswith("import") or t.startswith("\""):
            del src[n-1]
    open(path, "w").write("\n".join(src))
' "$d" || true
}

# mainpkg makes the translation of a command a package of the name, whose
# run is the command's main: glossc/glossasm and glossc/glosslink call it.
# (A main package isn't exempt from the no-nil rules as ports are.)
mainpkg() { # name
	local f
	for f in "$here/$1"/*.gl; do
		python3 - "$f" "$1" <<'PY'
import sys
path, name = sys.argv[1:]
s = open(path).read()
s = s.replace("package main\n", "package " + name + "\n", 1)
s = s.replace("\nfn main() {", "\n// run is the command's main.\npub fn run() {", 1)
open(path, "w").write(s)
PY
	done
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

# The packages of the compiler for arm64 and amd64, in dependency order.
all=(
	cmd/internal/cov/covcmd cmd/internal/bio cmd/internal/src cmd/internal/sys
	cmd/internal/hash cmd/internal/objabi cmd/internal/dwarf cmd/internal/goobj
	cmd/internal/obj cmd/internal/obj/arm cmd/internal/obj/arm64
	cmd/internal/obj/loong64 cmd/internal/obj/mips cmd/internal/obj/ppc64
	cmd/internal/obj/riscv cmd/internal/obj/s390x cmd/internal/obj/wasm
	cmd/internal/obj/x86 cmd/internal/pgo cmd/internal/archive
	cmd/compile/internal/base cmd/compile/internal/types cmd/compile/internal/ir
	cmd/compile/internal/logopt cmd/compile/internal/bitvec cmd/compile/internal/objw
	cmd/compile/internal/abi cmd/compile/internal/abt cmd/compile/internal/typecheck
	cmd/compile/internal/compare cmd/compile/internal/rttype cmd/compile/internal/staticdata
	cmd/compile/internal/typebits cmd/compile/internal/reflectdata cmd/compile/internal/ssa
	cmd/compile/internal/pgoir cmd/compile/internal/inline/inlheur cmd/compile/internal/inline
	cmd/compile/internal/liveness cmd/compile/internal/ssagen cmd/compile/internal/amd64
	cmd/compile/internal/arm64 cmd/compile/internal/bloop cmd/compile/internal/coverage
	cmd/compile/internal/deadlocals cmd/compile/internal/dwarfgen cmd/compile/internal/escape
	cmd/compile/internal/devirtualize cmd/compile/internal/inline/interleaved
	cmd/compile/internal/loopvar cmd/compile/internal/syntax cmd/compile/internal/types2
	cmd/compile/internal/importer cmd/compile/internal/midway cmd/compile/internal/rangefunc
	cmd/compile/internal/staticinit cmd/compile/internal/noder cmd/compile/internal/pkginit
	cmd/compile/internal/slice cmd/compile/internal/walk cmd/compile/internal/gc
	# The assembler and the linker.
	cmd/internal/codesign cmd/internal/gcprog cmd/internal/macho cmd/internal/quoted
	cmd/asm/internal/flags cmd/asm/internal/lex cmd/asm/internal/arch cmd/asm/internal/asm
	cmd/link/internal/benchmark cmd/link/internal/sym cmd/link/internal/loader
	cmd/link/internal/loadelf cmd/link/internal/loadmacho cmd/link/internal/loadpe
	cmd/link/internal/loadxcoff cmd/link/internal/ld cmd/link/internal/amd64
	cmd/link/internal/arm64 cmd/asm cmd/link
	# The go command (gloss).
	cmd/go/internal/str cmd/go/internal/fsys cmd/internal/par cmd/internal/pathcache
	cmd/go/internal/cfg cmd/go/internal/base cmd/go/internal/cacheprog
	cmd/go/internal/lockedfile/internal/filelock cmd/go/internal/lockedfile
	cmd/go/internal/mmap cmd/go/internal/cache cmd/go/internal/gover
	cmd/go/internal/web/intercept cmd/go/internal/auth cmd/internal/browser
	cmd/go/internal/web cmd/go/internal/modfetch/codehost cmd/go/internal/trace
	cmd/internal/pkgpattern cmd/go/internal/search cmd/go/internal/vcs
	cmd/internal/robustio cmd/go/internal/modfetch cmd/go/internal/fips140
	cmd/go/internal/imports cmd/go/internal/modindex cmd/go/internal/modinfo
	cmd/go/internal/mvs cmd/go/internal/modload cmd/go/internal/load
	cmd/internal/buildid cmd/internal/pkgpath cmd/go/internal/work
	cmd/go/internal/envcmd cmd/go/internal/bug cmd/go/internal/clean
	cmd/go/internal/doc cmd/go/internal/fmtcmd cmd/go/internal/generate
	cmd/go/internal/help cmd/go/internal/list cmd/go/internal/lspcmd
	cmd/go/internal/run cmd/go/internal/toolchain cmd/go/internal/modcmd
	cmd/go/internal/modget cmd/go/internal/telemetrycmd cmd/go/internal/telemetrystats
	cmd/go/internal/cmdflag cmd/internal/test2json cmd/go/internal/test
	cmd/go/internal/tool cmd/go/internal/version cmd/go/internal/vet
	cmd/go/internal/workcmd cmd/go
	# glosstool (gloss fmt, gloss lsp).
	cmd/compile/glosstool
)
pkgs=("$@")
[ ${#pkgs[@]} -eq 0 ] && pkgs=("${all[@]}")
for p in "${pkgs[@]}"; do
	port "$p"
	case $p in
	cmd/compile/internal/types2)
		# Gloss has no complex numbers: a complex constant's map key
		# (duplicate switch cases) is its parts.
		fix types2/expr.gl '			return complex(r, i)' '			return [2]f64([r, i])'
		;;
	cmd/asm)
		mainpkg asmmain
		;;
	cmd/compile/glosstool)
		mainpkg glosstoolmain
		;;
	cmd/go)
		# The go command's tests drive whole builds and scripts.
		rm -f "$GOROOT/src/cmd/glossc/goport/gomain/"*_test.gl
		mainpkg gomain
		;;
	cmd/go/internal/fsys)
		# Gloss has no goto: goto Loop, which skips the search, is a
		# continue that skips it.
		fix gocmd/fsys/fsys.gl '			for {
				// Search for next child: first entry in overlay >= target.
				j, _ := slices.binarySearchFunc(' '			var j int
			again := false // (goto Loop in Go: skip the search)
			for {
				// Search for next child: first entry in overlay >= target.
				if !again {
					j, _ = slices.binarySearchFunc('
		fix gocmd/fsys/fsys.gl '					return cmp(r.from, t)
				})

			Loop:
' '					return cmp(r.from, t)
				})
				}
				again = false
'
		fix gocmd/fsys/fsys.gl '					j++
					goto Loop' '					j++
					again = true
					continue'
		;;
	cmd/link)
		# Only the ported architectures; the link tests drive go builds.
		python3 - "$GOROOT/src/cmd/glossc/goport/linkmain/main.gl" <<'PY'
import re, sys
p = sys.argv[1]
s = open(p).read()
gone = ["arm", "loong64", "mips", "mips64", "ppc64", "riscv64", "s390x", "wasm", "x86"]
for a in gone:
    s = s.replace('\t"cmd/link/internal/%s"\n' % a, "")
s = re.sub(r'\tcase "(386|arm|loong64|mips", "mipsle|mips64", "mips64le|ppc64", "ppc64le|riscv64|s390x|wasm)":\n\t\tarch, theArch = \w+\.init\(\)\n', "", s)
open(p, "w").write(s)
PY
		rm -f "$GOROOT/src/cmd/glossc/goport/linkmain/"*_test.gl
		mainpkg linkmain
		;;
	cmd/compile/internal/syntax)
		# The tests read Go's sources and test files where they are.
		fix syntax/parser_test.gl '"parser.go", "source file to parse"' '"../../../compile/internal/syntax/parser.go", "source file to parse"'
		fix syntax/error_test.gl 'const testdata = "testdata"' 'const testdata = "../../../compile/internal/syntax/testdata"'
		;;
	esac
	prune "$p"
done
# What the translations are made from (see stamp.sh), when all are made.
if [ $# -eq 0 ]; then
	"$here/stamp.sh" >"$here/SOURCES"
fi
