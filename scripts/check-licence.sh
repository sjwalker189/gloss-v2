#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# check-licence.sh checks that the tree and its release tarballs say
# whose they are:
#
#   - every tracked source file (.gl .s .h .c .sh .bash .py .js .lua
#     .scm) has a copyright notice in its first lines, or is one of the
#     kinds that go without (below);
#   - every copyright holder a source file names, other than the Go
#     Authors and the Gloss Authors (whose licence is LICENSE), is named
#     in NOTICE, which the programs' distributions carry in place of the
#     source files;
#   - LICENSE, PATENTS and NOTICE are in the tree, and in each tarball
#     given (scripts/dist.sh's two).
#
#	scripts/check-licence.sh [tarball...]
#
# It prints how many files have which notice and fails, naming them, on
# a file with none, a holder NOTICE does not name, or a tarball without
# the three files. It takes a second or two and needs no toolchain.
#
# The files that go without a notice of their own:
#
#   - docs/byexample/examples: the examples, shown whole on the site;
#   - testdata directories: inputs of tests;
#   - files that say they were generated ("Originally generated",
#     "Code generated"): Go's generated files had no notice, and the
#     tree's own generators write none (docs/generated.md);
#   - the tree-sitter grammar's inherited and generated files
#     (editor/tree-sitter-gloss: go.js, grammar.js, queries, src/parser.c,
#     src/tree_sitter), whose notices are LICENSE-tree-sitter-go beside
#     them and NOTICE;
#   - runtime/lib/defs_*.gl and runtime/lib/internal/runtime/sys/empty.s,
#     which came from Go without one.
set -e
here=$(cd "$(dirname "$(readlink -f "$0")")" && pwd)
. "$here/layout.sh"
cd "$root"
status=0
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

for f in LICENSE PATENTS NOTICE editor/tree-sitter-gloss/LICENSE-tree-sitter-go ui/lib/gui/hyphen/en/LICENSE; do
	if [ ! -s "$f" ]; then
		echo "check-licence.sh: $f is missing" >&2
		status=1
	fi
done

# Each source file's notice, from its first 60 lines: "go", "gloss",
# "other" (a holder's line follows, for NOTICE), "exempt" or "none".
# (git writes a file, not a pipe: the shell would not see it fail, and a
# tree git cannot read would pass with nothing checked.)
if ! git ls-files -z -- '*.gl' '*.s' '*.h' '*.c' '*.sh' '*.bash' '*.py' '*.js' '*.lua' '*.scm' >"$work/files"; then
	echo "check-licence.sh: git cannot list $root's files: nothing was checked" >&2
	echo "check-licence.sh: FAILED" >&2
	exit 1
fi
if [ ! -s "$work/files" ]; then
	echo "check-licence.sh: git lists no source files in $root: nothing was checked" >&2
	echo "check-licence.sh: FAILED" >&2
	exit 1
fi
xargs -0 awk <"$work/files" '
	function finish() {
		if (file == "") return
		if (go) class = "go"
		else if (gloss) class = "gloss"
		else if (other) class = "other"
		else if (generated || file ~ /^docs\/byexample\/examples\// || file ~ /\/testdata\// ||
			file ~ /^editor\/tree-sitter-gloss\/(go\.js|grammar\.js|queries\/|src\/parser\.c|src\/tree_sitter\/)/ ||
			file ~ /^runtime\/lib\/defs_[a-z0-9_]*\.gl$/ || file == "runtime/lib/internal/runtime/sys/empty.s")
			class = "exempt"
		else class = "none"
		print class "\t" file
	}
	FNR == 1 { finish(); file = FILENAME; go = gloss = other = generated = 0 }
	FNR > 60 { nextfile }
	/Copyright [0-9, -]*The Go Authors/ { go = 1 }
	/Copyright [0-9, -]*The Gloss Authors/ { gloss = 1 }
	/Originally generated|Code generated/ { generated = 1 }
	/Copyright (©|\(c\)|\(C\))? ?[0-9]/ && !/The Go Authors|The Gloss Authors/ {
		other = 1
		h = $0
		sub(/^.*Copyright (©|\(c\)|\(C\))? ?[0-9][0-9, -]*/, "", h)
		sub(/^by /, "", h)
		sub(/[.,]? +All [Rr]ights.*$/, "", h)
		sub(/ \(.*$/, "", h)
		sub(/ and others$/, "", h)
		sub(/[. ]+$/, "", h)
		if (h != "") print "holder\t" h "\t" FILENAME
	}
	END { finish() }
	' >"$work/classes"
# Every file git listed has a class: awk read them all.
listed=$(tr -cd '\0' <"$work/files" | wc -c | tr -d ' ')
classed=$(awk -F '\t' '$1 != "holder"' "$work/classes" | wc -l | tr -d ' ')
if [ "$listed" != "$classed" ]; then
	echo "check-licence.sh: git lists $listed source files and $classed were read" >&2
	status=1
fi

count() { awk -F '\t' -v c="$1" '$1 == c { n++ } END { print n + 0 }' "$work/classes"; }
echo "check-licence.sh: source files: $(count go) of the Go Authors, $(count gloss) of the Gloss Authors alone, $(count other) with another notice, $(count exempt) that go without, $(count none) with none"
if [ "$(count none)" != 0 ]; then
	echo "check-licence.sh: no copyright notice in the first 60 lines of:" >&2
	awk -F '\t' '$1 == "none" { print "  " $2 }' "$work/classes" >&2
	status=1
fi
awk -F '\t' '$1 == "holder" { print $2 }' "$work/classes" | sort -u >"$work/holders"
while IFS= read -r h; do
	if ! grep -qF -- "$h" NOTICE; then
		echo "check-licence.sh: NOTICE does not name \"$h\", whose notice is in $(awk -F '\t' -v h="$h" '$1 == "holder" && $2 == h { print $3; exit }' "$work/classes")" >&2
		status=1
	fi
done <"$work/holders"
echo "check-licence.sh: $(wc -l <"$work/holders" | tr -d ' ') other copyright holders, each named in NOTICE: $(tr '\n' ';' <"$work/holders" | sed 's/;$//; s/;/; /g')"

for t in "$@"; do
	if ! tar -tzf "$t" >"$work/list" || [ ! -s "$work/list" ]; then
		echo "check-licence.sh: $t cannot be read as a tarball" >&2
		status=1
		continue
	fi
	top=$(head -n 1 "$work/list" | sed 's|/.*||')
	for f in LICENSE PATENTS NOTICE; do
		if ! grep -qx "$top/$f" "$work/list"; then
			echo "check-licence.sh: $t has no $top/$f" >&2
			status=1
		fi
	done
	echo "check-licence.sh: $(basename "$t"): LICENSE, PATENTS and NOTICE looked for in $top/"
done
if [ "$status" != 0 ]; then
	echo "check-licence.sh: FAILED" >&2
	exit 1
fi
echo "check-licence.sh: ok"
