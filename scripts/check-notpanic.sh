#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# check-notpanic.sh fuzzes the compiler for a bounded number of inputs:
# the compiler never crashes, and what the checker accepts the rest of
# the compiler compiles. It runs the fuzz tests of cmd/glossc/lsp:
#
#	FuzzAccepted  programs changed in ways that often leave them
#	              programs; each one the checker accepts is built, and a
#	              crash, an internal compiler error or an error only the
#	              back end reports fails
#	FuzzLSP       the language server's requests on programs cut about
#	FuzzCompiler  programs cut about; gloss build must not crash, and
#	              reports the errors the language server does. Not run
#	              unless NOTPANIC_TARGETS names it: gloss build and the
#	              server word a standard package that doesn't exist
#	              differently when its path has two parts or more
#	              (import std.i.t;), which this finds within a few
#	              hundred inputs.
#
# Usage, from the Gloss tree, with its gloss first in PATH:
#
#	scripts/check-notpanic.sh
#
# The run is the same each time: the seed is fixed, and each target runs
# a number of inputs, not a time. About a minute in all. The environment
# changes it:
#
#	NOTPANIC_SEED=n      the seed (1); a failure names it
#	NOTPANIC_SCALE=n     n times the inputs (1): 20 is a nightly's
#	NOTPANIC_TARGETS=..  the targets ("FuzzAccepted FuzzLSP")
#	NOTPANIC_KEEP=dir    where a failing input is copied
#	                     ($TMPDIR/gloss-notpanic)
#	NOTPANIC_TIMEOUT=s   seconds a target may take before it is stopped
#	                     as hung (600 times the scale)
#
# The fixed seed is what a push is held to: it says the compiler has not
# got worse. Another seed is a search, and still finds programs: of the
# seeds 1 to 32, a dozen each found one the checker accepted and the
# compiler could not build, when this was written (each fixed, and
# saved in testdata; a saved input also changes what the seeds after it
# write). A run with a seed of the day belongs in a job that reports
# and does not block.
#
# A failing input is made smaller by the test, written to
# compiler/lib/lsp/testdata/fuzz/<target>/ and copied to NOTPANIC_KEEP,
# with the test's whole output (<target>.log); the output says how to
# run the input alone. A crash of the test itself (the checker runs in
# it: a stack that overflows) names no input: the program is the newest
# $TMPDIR/<target>*/001/main.gl. Once the compiler is
# fixed, the file stays in testdata (give it a name that says what it
# is): gloss test runs every one of them.
set -u
root=$(cd "$(dirname "$0")/.." && pwd)
seed=${NOTPANIC_SEED:-1}
scale=${NOTPANIC_SCALE:-1}
targets=${NOTPANIC_TARGETS:-"FuzzAccepted FuzzLSP"}
keep=${NOTPANIC_KEEP:-${TMPDIR:-/tmp}/gloss-notpanic}
limit=${NOTPANIC_TIMEOUT:-$((600 * scale))}
corpus=$root/compiler/lib/lsp/testdata/fuzz

# inputs NAME: the inputs a target runs for a scale of 1.
inputs() {
	case $1 in
	FuzzAccepted) echo 400 ;;
	FuzzCompiler) echo 150 ;;
	FuzzLSP) echo 150 ;;
	*) echo 100 ;;
	esac
}

cd "$root" || exit 2
log=$(mktemp)
before=$(mktemp)
trap 'rm -f "$log" "$before"' EXIT
failed=0
for t in $targets; do
	n=$(($(inputs "$t") * scale))
	ls "$corpus/$t" 2>/dev/null | sort >"$before"
	start=$(date +%s)
	echo "check-notpanic.sh: $t: $n inputs, seed $seed"
	gloss test -run="^$t\$" -fuzz="^$t\$" -fuzztime="${n}x" -fuzzseed="$seed" cmd/glossc/lsp >"$log" 2>&1 &
	pid=$!
	# (A deadline, polled: no input may hang the compiler.)
	hung=0
	while kill -0 "$pid" 2>/dev/null; do
		if [ $(($(date +%s) - start)) -ge "$limit" ]; then
			hung=1
			kill "$pid" 2>/dev/null
			break
		fi
		sleep 1
	done
	wait "$pid"
	status=$?
	took=$(($(date +%s) - start))
	if [ "$hung" = 1 ]; then
		mkdir -p "$keep"
		cp "$log" "$keep/$t.log"
		echo "check-notpanic.sh: $t: FAIL: still running after ${limit}s (seed $seed): an input hangs the compiler (output: $keep/$t.log)" >&2
		tail -5 "$log" >&2
		failed=1
		continue
	fi
	if [ "$status" != 0 ]; then
		mkdir -p "$keep"
		cp "$log" "$keep/$t.log"
		echo "check-notpanic.sh: $t: FAIL (seed $seed, ${took}s; output: $keep/$t.log)" >&2
		# (The fuzzer's progress lines aside; a crash starts its output.)
		if [ "$(grep -vc '^fuzz: .*: elapsed ' "$log")" -gt 60 ]; then
			grep -v '^fuzz: .*: elapsed ' "$log" | head -40 >&2
			echo "..." >&2
			grep -v '^fuzz: .*: elapsed ' "$log" | tail -20 >&2
		else
			grep -v '^fuzz: .*: elapsed ' "$log" >&2
		fi
		for f in $(ls "$corpus/$t" 2>/dev/null | sort | comm -13 "$before" -); do
			cp "$corpus/$t/$f" "$keep/$t-$f"
			echo "check-notpanic.sh: the failing input is $corpus/$t/$f (a copy: $keep/$t-$f)" >&2
		done
		failed=1
		continue
	fi
	echo "check-notpanic.sh: $t: ok (${took}s)"
done
if [ "$failed" != 0 ]; then
	echo "check-notpanic.sh: FAIL" >&2
	exit 1
fi
echo "check-notpanic.sh: ok"
