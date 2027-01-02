#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# check-internals.sh checks the site that explains how Gloss is made
# (docs/internals): that its pages agree with the compiler's source, and
# that the committed docs/internals/site is what they give now (gloss run
# ./gen -check). docs/internals/README.md says what is compared. Among it:
# the code a page quotes is still there, the tables made from the source
# are complete, the dumps of the running program are what the toolchain
# gives, for all three machines, the commands of the pages do what they
# say, the lexer the pages describe gives the tokens the compiler's does,
# and every package of the toolchain and the runtime is in
# docs/internals/coverage.txt. It writes nothing in the tree, and takes
# one or two minutes, most of it on tools that it starts.
#
# It also checks that the short form of the rewrite rules, in
# docs/internals/rules, gives the code of the compiler's rewrite*.gl
# (gloss run ./rules/check), and holds the grammar in
# docs/internals/grammar to the compiler's parser with a small set of
# texts (gloss run ./grammar; -full is the large one).
#
#	scripts/check-internals.sh           # everything, as scripts/ci.sh does
#	scripts/check-internals.sh -pages    # without comparing site/: for a
#	                                     # writer's branch, which has no new one
#	scripts/check-internals.sh -quick    # without what is marked slow, and it
#	                                     # says what that is
#
# A block of commands that is for another kind of machine, or needs a
# program that is not here, is not run, and is counted in a line that
# starts with SKIPPED.
set -e
here=$(cd "$(dirname "$(readlink -f "$0")")" && pwd)
. "$here/layout.sh"
# (GLOSS_ROOT too: with another tree in it, the lexer compared would be
# that tree's, and the source quoted this one's.)
export GLOSS_ROOT=$root PATH=$root/bin:$PATH
unset GLOSS_OS GLOSS_ARCH
mode=-check
quick=
for a in "$@"; do
	case $a in
	-pages) mode=-check-pages ;;
	-quick) quick=-quick ;;
	*)
		echo "usage: scripts/check-internals.sh [-pages] [-quick]" >&2
		exit 2
		;;
	esac
done
# (The generator and what it starts would take 16 GB of a machine that has
# 48: the collector is asked to run sooner.)
export GLOSS_MEMLIMIT=${GLOSS_MEMLIMIT:-3GiB}
cd "$root/docs/internals"
log=$(mktemp)
trap 'rm -f "$log"' EXIT
if ! gloss run ./gen $mode $quick >"$log" 2>&1; then
	cat "$log" >&2
	echo "check-internals.sh: FAILED (cd docs/internals && gloss run ./gen $mode)" >&2
	exit 1
fi
grep -E "^(SKIPPED|left out)" "$log" || true
echo "check-internals.sh: ok: $(tail -n 1 "$log")"
if ! gloss run ./rules/check >"$log" 2>&1; then
	head -n 40 "$log" >&2
	echo "check-internals.sh: FAILED (cd docs/internals && gloss run ./rules/check)" >&2
	exit 1
fi
echo "check-internals.sh: ok: $(tail -n 1 "$log")"
if ! gloss run ./grammar >"$log" 2>&1; then
	head -n 40 "$log" >&2
	echo "check-internals.sh: FAILED (cd docs/internals && gloss run ./grammar)" >&2
	exit 1
fi
echo "check-internals.sh: ok: $(tail -n 1 "$log")"
