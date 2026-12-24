#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# check-byexample.sh runs every program of Gloss by Example
# (docs/byexample): each command of an example must succeed (or fail,
# where its run.sh says so). On macOS, where docs/byexample/site is
# written, it also compares the pages the examples give now with the
# committed ones (gloss run ./gen -check), so that a program whose output
# changed, or a stale page, fails. Elsewhere it only runs them
# (gloss run ./gen -run): a page may show the system it was written on
# (building-and-running prints "on macOS"). BYEXAMPLE_COMPARE=1 or =0
# chooses. It writes nothing.
#
#	scripts/check-byexample.sh
set -e
here=$(cd "$(dirname "$(readlink -f "$0")")" && pwd)
. "$here/layout.sh"
PATH=$root/bin:$PATH
export PATH
cd "$root/docs/byexample"
log=$(mktemp)
trap 'rm -f "$log"' EXIT
compare=${BYEXAMPLE_COMPARE:-}
if [ -z "$compare" ]; then
	compare=0
	[ "$(uname -s)" = Darwin ] && compare=1
fi
flag=-run
what="run, pages not compared"
if [ "$compare" = 1 ]; then
	flag=-check
	what="run and compared with site/"
fi
if ! gloss run ./gen $flag >"$log" 2>&1; then
	grep -v "^ok " "$log" || true
	echo "check-byexample.sh: FAILED (cd docs/byexample && gloss run ./gen $flag)" >&2
	exit 1
fi
# (A line an example: only those that are not ok are worth reading.)
grep -v '^ok ' "$log" || true
echo "check-byexample.sh: ok: $(grep -c '^ok ' "$log") examples ($what)"
