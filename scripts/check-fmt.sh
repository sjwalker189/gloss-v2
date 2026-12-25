#!/bin/bash
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# check-fmt.sh holds the formatter to the tree: for every tracked .gl
# file,
#
#   - formatting it twice is formatting it once;
#   - formatting keeps its tokens, comments among them;
#   - the formatter refuses it only if it is a test of syntax errors (an
#     errorcheck test of compiler/tests, or one of the few files listed
#     as Refused in compiler/lib/format/format_test.gl);
#
# and the fixtures of compiler/lib/format/testdata, which are today's
# syntax, format as their golden texts. The package's tests do it
# (testToday, testTree), so gloss test cmd/glossc/... runs the same.
#
# It then fails on a tracked file that gloss fmt would change, and lists
# those there are: run gloss fmt on them. Two kinds of file are left out,
# by what they are:
#
#   - a file the formatter refuses, since it has no formatted form. Which
#     files may be refused is the package's test's to say (above): the
#     layout of the tests of errors that do parse is held like any other;
#   - what a program of Gloss by Example's page on formatting formats
#     (docs/byexample/examples/formatting/testdata): the page shows it
#     unformatted, so its layout is what it is there for. The formatter's
#     own fixtures are named .input and .golden, not .gl.
#
# No file is left out for being generated: a generator writes what gloss
# fmt would (scripts/check-generated.sh compares its output).
#
#	scripts/check-fmt.sh
#
# It takes about ten seconds, and wants the tree's toolchain installed
# (scripts/install.sh).

set -eo pipefail
here=$(cd "$(dirname "$(readlink -f "$0")")" && pwd)
. "$here/layout.sh"
cd "$root"
export GLOSS_ROOT=$root PATH=$root/bin:$PATH
unset GLOSS_OS GLOSS_ARCH

if [ $# != 0 ]; then
	echo "usage: scripts/check-fmt.sh" >&2
	exit 2
fi

status=0
gloss test cmd/glossc/format || status=1

# The formatter as it is installed lists a file it would change and no
# other: a glosstool that is absent, or that does nothing, is not a tree
# with nothing to format.
tmp=$(mktemp -d "${TMPDIR:-/tmp}/check-fmt.XXXXXX")
trap 'rm -rf "$tmp"' EXIT
printf 'package main;\n\nfn main() {\n\tprintln("a");\n}\n' >"$tmp/as_written.gl"
printf 'package main;\nfn main() {\nprintln( "a" );\n}\n' >"$tmp/to_change.gl"
probe=$(gloss tool glosstool fmt -l "$tmp/as_written.gl" "$tmp/to_change.gl" 2>&1) || true
if [ "$probe" != "$tmp/to_change.gl" ]; then
	echo "check-fmt.sh: FAILED: gloss tool glosstool fmt -l does not list the one file of two that it would change; it printed:" >&2
	echo "$probe" >&2
	exit 1
fi

# The files gloss fmt would change. Those it refuses are testTree's to
# judge, and their errors are not shown again; but they are all it may
# say: a line that is not a tracked file's syntax error, or a failure
# with no such line, is the formatter's own failure, not a finding.
fmtstatus=0
unformatted=$(git ls-files -z '*.gl' | xargs -0 -n 400 gloss tool glosstool fmt -l 2>"$tmp/err") || fmtstatus=$?
refused=$(sed -n 's/^\([^ :]*\.gl\): [0-9][0-9]*:[0-9][0-9]*: .*/\1/p' "$tmp/err" | sort -u)
other=$(grep -v '^[^ :]*\.gl: [0-9][0-9]*:[0-9][0-9]*: ' "$tmp/err" || true)
# (xargs exits 1, or GNU's 123, when a run of the command failed, as
# one does that was given a file it refuses.)
if [ -n "$other" ] || { [ $fmtstatus != 0 ] && { { [ $fmtstatus != 1 ] && [ $fmtstatus != 123 ]; } || [ -z "$refused" ]; }; } ||
	[ -n "$(comm -23 <(printf '%s\n%s\n' "$unformatted" "$refused" | sed '/^$/d' | sort -u) <(git ls-files '*.gl' | sort))" ]; then
	echo "check-fmt.sh: FAILED: gloss tool glosstool fmt -l failed over the tree (status $fmtstatus). It said:" >&2
	head -20 "$tmp/err" >&2
	exit 1
fi
if [ -n "$refused" ]; then
	echo "check-fmt.sh: $(wc -l <<<"$refused" | tr -d ' ') files are refused for their syntax (the package's test says which may be)"
fi
unformatted=$(grep -v '^docs/byexample/examples/formatting/testdata/' <<<"$unformatted" | sed '/^$/d' || true)
total=$(git ls-files '*.gl' | wc -l | tr -d ' ')
if [ -n "$unformatted" ]; then
	echo "$unformatted"
	echo "check-fmt.sh: FAILED: these files, $(wc -l <<<"$unformatted" | tr -d ' ') of $total tracked, are not as gloss fmt writes them: run gloss fmt on them" >&2
	status=1
fi

if [ $status != 0 ]; then
	echo "check-fmt.sh: FAILED" >&2
	exit 1
fi
echo "check-fmt.sh: ok: $total tracked .gl files"
