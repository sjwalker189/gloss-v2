#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# -toolexec both.sh: runs the real tool, then yours
real=$1
shift
"$real" "$@" || exit $?
yours=$YOURS/$(basename "$real")
[ -x "$yours" ] || exit 0
# find the output and the package among the words
out= pkg= last=
for w in "$@"; do
	case $last in
	-o) out=$w ;;
	-p) pkg=$w ;;
	esac
	last=$w
	[ "$w" != -V=full ] || exit 0
done
[ -n "$out" ] || exit 0
mv "$out" "$out.real"
"$yours" "$@" >"$out.said" 2>&1
status=$?
if [ $status != 0 ]; then
	echo "status $status $pkg: $(head -n 1 "$out.said")" >>"$LOG"
elif cmp -s "$out.real" "$out"; then
	echo "same $pkg" >>"$LOG"
else
	echo "DIFFERENT $pkg" >>"$LOG"
fi
mv "$out.real" "$out"
exit 0
