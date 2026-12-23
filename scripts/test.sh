#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# test.sh runs the tree's tests, and checks the tests that were skipped
# against scripts/skips.allow:
#
#	scripts/test.sh language [testgloss's arguments]
#	scripts/test.sh packages [gloss test's arguments]   (default gloss/... cmd/glossc/...)
#
# language runs the language tests (tools/bin/testgloss); packages runs
# the packages' (gloss test -v), printing a line for each package and
# everything a failed one wrote. $GLOSS_TEST_LOG, if set, is a file that
# gets all of it.
#
# A test that skips itself passes, so a test that has stopped running (a
# program the machine lacks, a variable nobody sets any more) looks like
# one that ran. So the skipped tests are listed, and one that
# scripts/skips.allow doesn't allow on this platform fails the run: add a
# line there, with the reason, or make the test run.
here=$(cd "$(dirname "$(readlink -f "$0")")" && pwd)
. "$here/layout.sh"
allow=$here/skips.allow
PATH=$root/bin:$PATH
export PATH
cd "$root" || exit 2
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
log=${GLOSS_TEST_LOG:-$work/log}
platform=$(gloss env GLOSS_HOST_OS)/$(gloss env GLOSS_HOST_ARCH)

# skips reads the skipped tests of $work/skipped ("package test" lines),
# lists them, and fails if skips.allow doesn't allow one of them here.
skips() {
	sort -u "$work/skipped" >"$work/skipped.sorted"
	bad=0
	n=0
	: >"$work/used"
	while read -r pkg test; do
		n=$((n + 1))
		ok=
		while read -r p k t _; do
			case $p in '' | '#'*) continue ;; esac
			# (Patterns, as the shell matches file names: unquoted.)
			# shellcheck disable=SC2254
			case $platform in $p) ;; *) continue ;; esac
			# shellcheck disable=SC2254
			case $pkg in $k) ;; *) continue ;; esac
			# shellcheck disable=SC2254
			case $test in $t)
				ok=1
				echo "$p $k $t" >>"$work/used"
				break
				;;
			esac
		done <"$allow"
		if [ -n "$ok" ]; then
			echo "skipped: $pkg $test"
		else
			echo "SKIPPED, and scripts/skips.allow does not allow it on $platform: $pkg $test" >&2
			bad=1
		fi
	done <"$work/skipped.sorted"
	# What the list allows here by name (no pattern for the platform) and
	# did not skip: said, and no failure, as a machine may have what
	# another lacks.
	while read -r p k t _; do
		case $p in '' | '#'* | *'*'*) continue ;; esac
		[ "$p" = "$platform" ] || continue
		grep -qxF "$p $k $t" "$work/used" || echo "not skipped, though scripts/skips.allow allows it on $platform: $k $t"
	done <"$allow"
	if [ "$bad" != 0 ]; then
		echo "test.sh: FAILED: tests were skipped that scripts/skips.allow does not list (above)" >&2
		return 1
	fi
	echo "test.sh: $n skipped tests, each allowed by scripts/skips.allow"
}

mode=$1
[ $# -gt 0 ] && shift
case $mode in
language)
	# (Shown as it runs: it takes minutes.)
	{
		gloss run "./${testgloss#"$root"/}" "$@" 2>&1
		echo $? >"$work/status"
	} | tee "$log"
	status=$(cat "$work/status")
	# SKIP compiler/tests/name.gl
	sed -n 's|^SKIP .*/\([^/]*\)$|testgloss \1|p' "$log" >"$work/skipped"
	;;
packages)
	[ $# -gt 0 ] || set -- gloss/... cmd/glossc/...
	gloss test -v "$@" >"$log" 2>&1
	status=$?
	# A package's lines end with its ok, FAIL or ? line: that line is
	# printed, and before it all the lines of a package that failed.
	awk '
	/^(ok  |FAIL|\?   )\t/ {
		if ($1 == "FAIL") printf "%s", buf
		print
		buf = ""
		next
	}
	{ buf = buf $0 "\n" }
	END { printf "%s", buf }
	' "$log"
	# "--- SKIP: TestName (0.00s)", of the package whose line follows;
	# a subtest's name may hold spaces.
	awk '
	/^[[:space:]]*--- SKIP: / {
		name = $0
		sub(/^[[:space:]]*--- SKIP: /, "", name)
		sub(/ \([0-9.]+s\)$/, "", name)
		gsub(/[[:space:]]/, "_", name)
		pending[++n] = name
		next
	}
	/^(ok  |FAIL|\?   )\t/ {
		for (i = 1; i <= n; i++) print $2, pending[i]
		n = 0
	}
	' "$log" >"$work/skipped"
	;;
*)
	echo "usage: test.sh language|packages [arguments]" >&2
	exit 2
	;;
esac
if [ "$status" != 0 ]; then
	echo "test.sh: FAILED: $mode tests (exit status $status)" >&2
	exit 1
fi
skips
