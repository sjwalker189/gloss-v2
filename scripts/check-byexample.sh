#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# check-byexample.sh runs every program of Gloss by Example
# (docs/byexample) and compares what it prints with what its page says:
# gloss run ./gen -check, which writes nothing.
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
if ! gloss run ./gen -check >"$log" 2>&1; then
	cat "$log"
	echo "check-byexample.sh: FAILED (cd docs/byexample && gloss run ./gen -check)" >&2
	exit 1
fi
# (A line an example: only those that are not ok are worth reading.)
grep -v '^ok ' "$log" || true
echo "check-byexample.sh: ok: $(grep -c '^ok ' "$log") examples"
