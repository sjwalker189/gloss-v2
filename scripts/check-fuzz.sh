#!/bin/bash
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# check-fuzz.sh fuzzes every fuzz target of the standard library, and the
# compiler's lexer, for a few seconds each: the targets are found, not listed, so one that is
# added is run. A plain gloss test runs only a target's seeds and the
# inputs kept under testdata/fuzz; this is what generates new ones.
#
#	scripts/check-fuzz.sh [dir ...]
#
# The directories to look for targets in are std/lib and
# compiler/lib/syntax unless given. A
# target is a function "pub fn fuzzName(f: *testing.F)" of a
# *_gloss_test.gl file.
#
# It fails if any target fails: an input that panics or fails the
# target's checks, or one that runs for a minute (the engine's watchdog
# stops the run and reports the input), or a run that outlives its
# budget by more than five minutes (this script stops it). The engine
# makes a failing input smaller and writes it under the package's
# testdata/fuzz/<Target>/, where every later gloss test runs it: the
# file is to be committed with the fix. The files a run has written
# are listed at the end, and copied to $FUZZ_CRASHERS if that is set
# (for CI to keep).
#
# The environment says how hard to look:
#
#	FUZZTIME      each target's budget: a duration (4s, 1m30s, 1.5h), or
#	              Nx for N inputs (4s; nineteen targets and their builds
#	              take about a minute and a half). FUZZTIME=10m is a
#	              night's work. What is neither is an error.
#	FUZZSEED      the seed of the generator (a number). By default it
#	              is made from the commit, so that a run of the same
#	              commit generates the same inputs again and each new
#	              commit generates others.
#	FUZZTARGETS   a regular expression (grep -E) on "dir:Target" for the
#	              targets to run, such as 'tls|x509' or ':FuzzParse$'
#
# It wants the tree's toolchain installed (scripts/install.sh).

set -o pipefail
here=$(cd "$(dirname "$(readlink -f "$0")")" && pwd)
. "$here/layout.sh"
cd "$root" || exit 2
export GLOSS_ROOT=$root PATH=$root/bin:$PATH
unset GLOSS_OS GLOSS_ARCH

budget=${FUZZTIME:-4s}
seed=${FUZZSEED:-}
if [ -z "$seed" ]; then
	# The first seven hex digits of the commit, as a number; 1 outside
	# a repository.
	commit=$(git rev-parse HEAD 2>/dev/null | cut -c1-7)
	seed=$((16#${commit:-1}))
fi
if [ $# -eq 0 ]; then
	set -- std/lib compiler/lib/syntax
fi

# Each target as "dir:FuzzName".
targets=$(grep -rE --include='*_gloss_test.gl' '^pub fn fuzz[A-Z0-9][A-Za-z0-9_]*\(' "$@" |
	sed -E 's|^(.*)/[^/]*: *pub fn fuzz([A-Za-z0-9_]*)\(.*|\1:Fuzz\2|' | sort -u)
if [ -n "${FUZZTARGETS:-}" ]; then
	targets=$(echo "$targets" | grep -E "$FUZZTARGETS")
fi
if [ -z "$targets" ]; then
	echo "check-fuzz: no fuzz targets under $*" >&2
	exit 2
fi

# The budget in seconds, for the limit this script holds a run to: a
# count of inputs (Nx) has none of its own, and is given ten minutes.
# A duration is what the engine takes: numbers, with fractions or
# without, each with its unit, one after another (90s, 1m30s, 1.5h).
# One the engine would not take is an error here: the engine would run
# its default ten seconds in its place, and say nothing.
case $budget in
*[!0-9]*x | x)
	echo "check-fuzz: FUZZTIME=$budget: a count is a whole number and x, such as 1000x" >&2
	exit 2
	;;
*x) limit=600 ;;
*)
	limit=$(LC_ALL=C awk -v s="$budget" 'BEGIN {
		total = 0
		if (s == "") exit 1
		while (s != "") {
			if (!match(s, /^([0-9]+\.?[0-9]*|\.[0-9]+)/)) exit 1
			n = substr(s, 1, RLENGTH) + 0
			s = substr(s, RLENGTH + 1)
			if (!match(s, /^(ns|us|ms|s|m|h)/)) exit 1
			u = substr(s, 1, RLENGTH)
			s = substr(s, RLENGTH + 1)
			if (u == "h") n *= 3600
			else if (u == "m") n *= 60
			else if (u == "ms") n /= 1000
			else if (u == "us") n /= 1000000
			else if (u == "ns") n /= 1000000000
			total += n
		}
		if (total > 100000000) exit 1
		printf "%d\n", total + 0.999999
	}') || {
		echo "check-fuzz: FUZZTIME=$budget: not a duration (such as 4s, 1m30s or 1.5h) or a count of inputs (such as 1000x)" >&2
		exit 2
	}
	;;
esac
limit=$((limit + 300))

# The inputs kept before the run, to tell which it wrote.
kept() {
	for d in "$@"; do
		[ -d "$d" ] && find "$d" -path '*/testdata/fuzz/*' -type f
	done | sort
}
before=$(kept "$@")

count=$(echo "$targets" | wc -l | tr -d ' ')
echo "check-fuzz: $count targets, $budget each, seed $seed"
log=$(mktemp)
trap 'rm -f "$log"' EXIT
failed=""
for target in $targets; do
	dir=${target%%:*}
	name=${target##*:}
	gloss test -run "^$name\$" -fuzz "^$name\$" -fuzztime "$budget" -fuzzseed "$seed" "./$dir" >"$log" 2>&1 &
	run=$!
	# Stop a run that has outlived its budget: the engine's own watchdog
	# covers an input that hangs, not a hang of the engine or the build.
	(
		waited=0
		while [ $waited -lt $limit ] && kill -0 $run 2>/dev/null; do
			sleep 1
			waited=$((waited + 1))
		done
		if kill -0 $run 2>/dev/null; then
			echo "check-fuzz: $target: still running after $limit seconds; stopped" >>"$log"
			pkill -P $run 2>/dev/null
			kill $run 2>/dev/null
		fi
	) &
	watch=$!
	wait $run
	status=$?
	kill $watch 2>/dev/null
	wait $watch 2>/dev/null
	# A run that fuzzed nothing is a failure too: a target that doesn't
	# build, or a name the pattern no longer finds.
	summary=$(grep -E "^fuzz: $name: [0-9]+ inputs in " "$log" | tail -1)
	if [ $status -eq 0 ] && [ -n "$summary" ]; then
		echo "ok    $target: ${summary#fuzz: $name: }"
	else
		echo "FAIL  $target (FUZZTARGETS='^$target\$' FUZZSEED=$seed FUZZTIME=$budget scripts/check-fuzz.sh repeats it)"
		grep -v ' inputs, [0-9.]*s elapsed' "$log" | sed 's/^/      /'
		failed="$failed $target"
	fi
done

wrote=$(comm -13 <(echo "$before") <(kept "$@"))
if [ -n "$wrote" ]; then
	echo "check-fuzz: failing inputs written (commit them with the fix):"
	echo "$wrote" | sed 's/^/  /'
	if [ -n "${FUZZ_CRASHERS:-}" ]; then
		echo "$wrote" | while read -r f; do
			mkdir -p "$FUZZ_CRASHERS/$(dirname "$f")"
			cp "$f" "$FUZZ_CRASHERS/$f"
		done
	fi
fi
if [ -n "$failed" ]; then
	echo "check-fuzz: FAIL:$failed"
	exit 1
fi
echo "check-fuzz: ok"
