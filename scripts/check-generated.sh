#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# check-generated.sh holds generated source files to their generators:
#
#   - each file a generator in the tree writes is what the generator
#     writes now (it is run and the two compared):
#         ui/lib/html/tags.gl    cd ui/lib/html && gloss run ./gen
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
echo "check-generated.sh: ok: $(wc -l <"$work/known" | tr -d ' ') generated file is its generator's; no other file says DO NOT EDIT ($(git grep -lE '^// Originally generated' -- '*.gl' '*.s' '*.h' | wc -l | tr -d ' ') say they once were generated: docs/generated.md)"
