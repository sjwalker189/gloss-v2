#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# check-programs.sh builds the programs of the tree that the tests of
# its packages (gloss test gloss/... cmd/glossc/...) do not: the
# examples and tools of ui/bin and tools/bin, the generators of docs/ and
# of gloss/ui/html, and the Linux desktop harnesses of ui/tests/linux
# (for Linux, from any machine). It runs the tests ui/bin and tools/bin
# have, which nothing else runs: the gates run tools/bin's benchmarks
# and not its tests.
#
#	scripts/check-programs.sh
#
# A program that is known not to build is listed, with the reason, in
# scripts/programs.broken.
here=$(cd "$(dirname "$(readlink -f "$0")")" && pwd)
. "$here/layout.sh"
PATH=$root/bin:$PATH
export PATH
cd "$root" || exit 2
log=$(mktemp)
trap 'rm -f "$log"' EXIT
failed=0
built=0

broken() {
	grep -qxF "$1" "$here/programs.broken"
}

# build dir [VAR=value...]: the program in dir builds (for the target the
# variables name), unless it is listed as broken: then it must not.
build() {
	dir=$1
	shift
	if (cd "$dir" && env "$@" gloss build -o /dev/null .) >"$log" 2>&1; then
		if broken "$dir"; then
			echo "check-programs.sh: $dir builds, and scripts/programs.broken says it does not: take it out of the list" >&2
			failed=1
		fi
		built=$((built + 1))
	elif broken "$dir"; then
		echo "check-programs.sh: known broken (scripts/programs.broken): $dir: $(grep -v 'warning:' "$log" | sed -n 2p)"
	else
		echo "check-programs.sh: FAILED: $dir $*" >&2
		cat "$log" >&2
		failed=1
	fi
}

# programs prints the directories under the given ones that hold a
# program: a file with a main function (a program need not say package
# main).
programs() {
	find "$@" -name '*.gl' ! -name '*_test.gl' -exec grep -lE '^fn main\(\)' {} + |
		while read -r f; do dirname "$f"; done | sort -u
}

n=0
for dir in $(programs ui/bin tools/bin docs/byexample/gen docs/reference/gen docs/internals/gen ui/lib/html/gen); do
	build "$dir"
	n=$((n + 1))
done
for dir in $(programs ui/tests/linux); do
	build "$dir" GLOSS_OS=linux
	n=$((n + 1))
done
# (The list is found, not written: a mistake in finding it must not pass.)
if [ "$n" -lt 15 ]; then
	echo "check-programs.sh: found only $n programs" >&2
	failed=1
fi
while read -r dir _; do
	case $dir in '' | '#'*) continue ;; esac
	[ -d "$dir" ] || {
		echo "check-programs.sh: scripts/programs.broken lists $dir, which is no directory" >&2
		failed=1
	}
done <"$here/programs.broken"

for dir in tools/bin ui/bin; do
	if ! (cd "$dir" && gloss test ./...) >"$log" 2>&1; then
		echo "check-programs.sh: FAILED: gloss test ./... in $dir" >&2
		cat "$log" >&2
		failed=1
	else
		grep '^ok' "$log" | sed "s|^|check-programs.sh: $dir: |"
	fi
done

[ "$failed" = 0 ] || exit 1
echo "check-programs.sh: ok: $built of $n programs build (the others are in scripts/programs.broken)"
