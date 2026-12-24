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
# It then counts the files that gloss fmt would change. The tree is not
# formatted today (the translated packages of the compiler's back end
# and the runtime mostly), so the count is reported and does not fail;
# -strict makes it fail, for the day the tree is formatted, and -l lists
# the files.
#
#	scripts/check-fmt.sh [-strict] [-l]
#
# It takes about ten seconds, and wants the tree's toolchain installed
# (scripts/install.sh).

set -eo pipefail
here=$(cd "$(dirname "$(readlink -f "$0")")" && pwd)
. "$here/layout.sh"
cd "$root"
export GLOSS_ROOT=$root PATH=$root/bin:$PATH
unset GLOSS_OS GLOSS_ARCH

strict=false
list=false
for a in "$@"; do
	case $a in
	-strict) strict=true ;;
	-l) list=true ;;
	*)
		echo "usage: scripts/check-fmt.sh [-strict] [-l]" >&2
		exit 2
		;;
	esac
done

status=0
gloss test cmd/glossc/format || status=1

# The files gloss fmt would change. (Those it refuses are testTree's to
# judge: their errors are not shown again.)
unformatted=$(git ls-files -z '*.gl' | xargs -0 -n 400 gloss tool glosstool fmt -l 2>/dev/null || true)
total=$(git ls-files '*.gl' | wc -l | tr -d ' ')
count=0
if [ -n "$unformatted" ]; then
	count=$(wc -l <<<"$unformatted" | tr -d ' ')
fi
if $list && [ -n "$unformatted" ]; then
	echo "$unformatted"
fi
echo "check-fmt.sh: $count of $total tracked .gl files are not as gloss fmt writes them"
if [ "$count" != 0 ]; then
	sed 's|^\([^/]*/[^/]*\)/.*|\1|' <<<"$unformatted" | sort | uniq -c | sort -rn | sed 's/^/check-fmt.sh:   /'
	if $strict; then
		echo "check-fmt.sh: FAILED (-strict): run gloss fmt on them" >&2
		status=1
	fi
fi

if [ $status != 0 ]; then
	echo "check-fmt.sh: FAILED" >&2
	exit 1
fi
echo "check-fmt.sh: ok"
