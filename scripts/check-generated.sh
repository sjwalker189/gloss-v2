#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# check-generated.sh holds generated source files to their generators:
#
#   - each file a generator in the tree writes is what the generator
#     writes now (it is run and the two compared):
#         ui/lib/html/tags.gl    cd ui/lib/html && gloss run ./gen
#         editor/zed-gloss/languages/gloss/highlights.scm
#                                editor/zed-gloss/queries.sh
#         editor/tree-sitter-gloss/src/{parser.c,grammar.json,node-types.json}
#                                cd editor/tree-sitter-gloss && tree-sitter generate
#     The last needs the tree-sitter CLI, of the version that wrote the
#     files (another version writes another parser for the same
#     grammar): without it, as on CI's machines, that one is SKIPPED
#     and the script says so; the others are still checked.
#         docs/reference/site    cd docs/reference && gloss run ./gen
#     The reference's pages are the doc comments of gloss/std: a
#     comment changed without the site written again is found here, and
#     so is a [name] in a comment that names nothing (gen -check).
#   - no other tracked .gl, .s or .h file says "Code generated ... DO
#     NOT EDIT.": a file with that header and no generator here can
#     only be edited by hand, so the header would be false. (The files
#     Go's generators wrote say "Originally generated"; docs/generated.md
#     lists them and what each is held to.)
#
# A new generator is added to both lists here. It takes a few seconds
# and wants the tree's toolchain installed (scripts/install.sh).
#
#	scripts/check-generated.sh
set -e
here=$(cd "$(dirname "$(readlink -f "$0")")" && pwd)
. "$here/layout.sh"
cd "$root"
export GLOSS_ROOT=$root PATH=$root/bin:$PATH
unset GLOSS_OS GLOSS_ARCH
status=0
skipped=
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

# regen file dir command...: the command, run in dir, must print file.
regen() {
	file=$1
	dir=$2
	shift 2
	if ! (cd "$dir" && "$@") >"$work/out" 2>"$work/err"; then
		echo "check-generated.sh: $file: its generator failed (cd $dir && $*):" >&2
		sed 's/^/  /' "$work/err" >&2
		status=1
	elif ! cmp -s "$work/out" "$file"; then
		echo "check-generated.sh: $file is not what its generator writes (cd $dir && $* >$(basename "$file")):" >&2
		diff "$file" "$work/out" | head -n 20 | sed 's/^/  /' >&2
		status=1
	else
		echo "check-generated.sh: ok: $file"
	fi
}
regen ui/lib/html/tags.gl ui/lib/html gloss run ./gen

# incopy file...: copies of the files and directories named, in $work/copy,
# for a generator that writes where it is.
incopy() {
	rm -rf "$work/copy"
	mkdir -p "$work/copy"
	git ls-files -z -- "$@" | tar --null -T - -cf - | tar -C "$work/copy" -xf -
}
# written file how: the copy's file must be the tree's.
written() {
	if ! cmp -s "$work/copy/$1" "$1"; then
		echo "check-generated.sh: $1 is not what its generator writes ($2):" >&2
		(diff "$1" "$work/copy/$1" || true) | head -n 20 | sed 's/^/  /' >&2
		status=1
	else
		echo "check-generated.sh: ok: $1"
	fi
}

# Zed's highlights, from the grammar's (written for Neovim).
incopy editor/zed-gloss editor/tree-sitter-gloss/queries
if sh "$work/copy/editor/zed-gloss/queries.sh" >"$work/err" 2>&1; then
	written editor/zed-gloss/languages/gloss/highlights.scm editor/zed-gloss/queries.sh
else
	echo "check-generated.sh: editor/zed-gloss/queries.sh failed:" >&2
	sed 's/^/  /' "$work/err" >&2
	status=1
fi

# The standard library's reference, from its doc comments: every page,
# and no page the generator no longer writes.
incopy docs/reference docs/byexample/site/site.css
rm -rf "$work/copy/docs/reference/site"
if ! (cd docs/reference && gloss run ./gen -check) >"$work/out" 2>&1; then
	if grep '^unresolved' "$work/out" >"$work/links"; then
		echo "check-generated.sh: docs/reference: doc comments of gloss/std have [links] that name nothing (cd docs/reference && gloss run ./gen -check):" >&2
		sed 's/^/  /' "$work/links" >&2
	else
		echo "check-generated.sh: docs/reference: its generator failed (cd docs/reference && gloss run ./gen -check):" >&2
		sed 's/^/  /' "$work/out" >&2
	fi
	status=1
elif ! (cd "$work/copy/docs/reference" && gloss run ./gen) >"$work/err" 2>&1; then
	echo "check-generated.sh: docs/reference/site: its generator failed (cd docs/reference && gloss run ./gen):" >&2
	sed 's/^/  /' "$work/err" >&2
	status=1
elif [ "$(find "$work/copy/docs/reference/site" -name '*.html' | wc -l)" -lt 10 ]; then
	echo "check-generated.sh: docs/reference/site: its generator wrote next to no pages: it has read the wrong tree" >&2
	status=1
elif ! diff -r docs/reference/site "$work/copy/docs/reference/site" >"$work/out" 2>&1; then
	echo "check-generated.sh: docs/reference/site is not what its generator writes (cd docs/reference && gloss run ./gen):" >&2
	head -n 20 "$work/out" | sed 's/^/  /' >&2
	status=1
else
	echo "check-generated.sh: ok: docs/reference/site ($(find docs/reference/site -name '*.html' | wc -l | tr -d ' ') pages)"
fi

# The tree-sitter parser, from grammar.js, when the CLI that wrote it is
# here. (Its version is not in the files it writes: this is where it is
# kept. Change it when the files are written by another.)
treesitter="0.26.8"
have=$(tree-sitter --version 2>/dev/null | awk '{print $2; exit}' || true)
if [ "$have" = "$treesitter" ]; then
	incopy editor/tree-sitter-gloss
	if (cd "$work/copy/editor/tree-sitter-gloss" && tree-sitter generate) >"$work/err" 2>&1; then
		for f in parser.c grammar.json node-types.json; do
			written "editor/tree-sitter-gloss/src/$f" "cd editor/tree-sitter-gloss && tree-sitter generate"
		done
	else
		echo "check-generated.sh: tree-sitter generate failed:" >&2
		sed 's/^/  /' "$work/err" >&2
		status=1
	fi
else
	skipped=" (editor/tree-sitter-gloss/src was SKIPPED)"
	echo "check-generated.sh: ******** SKIPPED: editor/tree-sitter-gloss/src was not held to grammar.js (wants tree-sitter $treesitter; ${have:+this is }${have:-there is none}) ********" >&2
fi

# The files regen covers, one a line.
cat >"$work/known" <<'KNOWN'
ui/lib/html/tags.gl
KNOWN
git ls-files -z -- '*.gl' '*.s' '*.h' |
	xargs -0 awk 'FNR > 30 { nextfile } /^(\/\/|#|;|\/\*) *Code generated .*DO NOT EDIT/ { print FILENAME; nextfile }' |
	sort >"$work/marked"
stray=$(grep -vxF -f "$work/known" "$work/marked" || true)
if [ -n "$stray" ]; then
	echo "check-generated.sh: marked \"Code generated ... DO NOT EDIT\" with no generator this script runs:" >&2
	echo "$stray" | sed 's/^/  /' >&2
	status=1
fi
missing=$(grep -vxF -f "$work/marked" "$work/known" || true)
if [ -n "$missing" ]; then
	echo "check-generated.sh: generated here, and not marked \"Code generated ... DO NOT EDIT.\":" >&2
	echo "$missing" | sed 's/^/  /' >&2
	status=1
fi
if [ "$status" != 0 ]; then
	echo "check-generated.sh: FAILED" >&2
	exit 1
fi
echo "check-generated.sh: ok$skipped: generated files are their generators'; no other file says DO NOT EDIT ($(git grep -lE '^// Originally generated' -- '*.gl' '*.s' '*.h' | wc -l | tr -d ' ') say they once were generated: docs/generated.md)"
