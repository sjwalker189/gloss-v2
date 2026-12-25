#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# check-internals.sh checks the site that explains how Gloss is made
# (docs/internals): that its pages agree with the compiler's source, and
# that the committed docs/internals/site is what they give now (gloss run
# ./gen -check). docs/internals/README.md says what is compared. Among it:
# the code a page quotes is still there, the tables of token kinds,
# keywords and operators are complete, the lexer the pages describe gives
# the tokens the compiler's does, and every package of the toolchain and
# the runtime is in docs/internals/coverage.txt. It writes nothing in the
# tree, and takes some seconds.
#
# It also checks that the short form of the rewrite rules, in
# docs/internals/rules, gives the code of the compiler's rewrite*.gl
# (gloss run ./rules/check).
#
#	scripts/check-internals.sh
set -e
here=$(cd "$(dirname "$(readlink -f "$0")")" && pwd)
. "$here/layout.sh"
# (GLOSS_ROOT too: with another tree in it, the lexer compared would be
# that tree's, and the source quoted this one's.)
export GLOSS_ROOT=$root PATH=$root/bin:$PATH
unset GLOSS_OS GLOSS_ARCH
cd "$root/docs/internals"
log=$(mktemp)
trap 'rm -f "$log"' EXIT
if ! gloss run ./gen -check >"$log" 2>&1; then
	cat "$log" >&2
	echo "check-internals.sh: FAILED (cd docs/internals && gloss run ./gen -check)" >&2
	exit 1
fi
echo "check-internals.sh: ok: $(tail -n 1 "$log")"
if ! gloss run ./rules/check >"$log" 2>&1; then
	head -n 40 "$log" >&2
	echo "check-internals.sh: FAILED (cd docs/internals && gloss run ./rules/check)" >&2
	exit 1
fi
echo "check-internals.sh: ok: $(tail -n 1 "$log")"
