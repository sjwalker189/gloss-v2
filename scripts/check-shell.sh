#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# check-shell.sh checks that every shell script of the tree parses, by
# the shell its first line names (sh -n, bash -n): most of them run in no
# check (the harnesses of ui/tests/linux, the examples' run.sh, what a
# release is made with), and a slip in one is found the day it is
# needed. It runs none of them.
#
#	scripts/check-shell.sh
here=$(cd "$(dirname "$(readlink -f "$0")")" && pwd)
. "$here/layout.sh"
cd "$root" || exit 2
failed=0
n=0
for f in $(git ls-files '*.sh' '*.bash'); do
	[ -f "$f" ] || continue
	n=$((n + 1))
	case $(sed -n 1p "$f") in
	*bash*) sh=bash ;;
	*) sh=sh ;;
	esac
	if ! $sh -n "$f"; then
		echo "check-shell.sh: FAILED: $sh -n $f" >&2
		failed=1
	fi
done
if [ "$n" -lt 20 ]; then
	echo "check-shell.sh: found only $n scripts" >&2
	failed=1
fi
[ "$failed" = 0 ] || exit 1
echo "check-shell.sh: ok: $n scripts parse"
