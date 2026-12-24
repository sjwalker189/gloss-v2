#!/bin/bash
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# runtime-stress.sh is the long form of check-runtime.sh, for before a
# release and after a change to the runtime, the scheduler's users
# (gloss/std/sync, net, process) or the compiler's layout of values. It
# looks for what happens one time in many: there is no race detector, so
# running the tests many times, with every number of processors and
# every setting of the collector, is what there is. About a quarter of
# an hour on an idle machine with the defaults.
#
#	scripts/runtime-stress.sh [-count n] [-soak rounds] [-procs "1 2 4 ..."] [-k]
#
#   -count n       how many times each test runs in a step (10)
#   -soak rounds   the rounds of the leak check (3000; 40 in a plain run)
#   -procs list    the numbers of processors (1 2 3 4, as many as the
#                  machine has, and twice that)
#   -k             go on after a failure, and list them all at the end
#
# It runs
#
#   - the runtime's tests (gloss/std/internal/runtimetest) -count times
#     with each number of processors;
#   - the same under each of the collector's and the scheduler's
#     settings: GLOSS_GC=1 (collect at every chance) and GLOSS_GC=off,
#     and GLOSS_DEBUG's gccheckmark (the collector marks twice and
#     compares), gcstoptheworld=1 and 2 (no concurrent marking, or
#     sweeping), clobberfree (freed memory is overwritten),
#     gcshrinkstackoff, asyncpreemptoff, cpu.all=off (the assembly's
#     paths for a processor without the optional instructions), and a
#     small GLOSS_MEMLIMIT;
#   - the tests of sync, net, http, process, time, os, c, ffi and atomic
#     -count times with each number of processors, and with the
#     collector at every chance;
#   - every language test with the collector at every chance and
#     checking itself, and again with one processor;
#   - the leak check: the soak for -soak rounds, with one processor and
#     with all, which fails if a round leaves a task behind or if the
#     heap, the stacks or the resident memory at the end are past what
#     they were a quarter of the way through.
#
# It uses the toolchain of this checkout (bin/gloss), which must be
# installed. A failure says how to run that test again; one that does
# not come back is still a failure: write down the settings.

set -eo pipefail
unset GLOSS_ROOT
here=$(cd "$(dirname "$(readlink -f "$0")")" && pwd)
. "$here/layout.sh"
cd "$root"
export GLOSS_ROOT=$root PATH=$root/bin:$PATH
unset GLOSS_MAXPROCS GLOSS_GC GLOSS_DEBUG GLOSS_MEMLIMIT GLOSS_TRACEBACK RUNTIMETEST_SOAK

count=10
soak=3000
cpus=$(getconf _NPROCESSORS_ONLN)
procs=$(printf '%s\n' 1 2 3 4 "$cpus" $((cpus * 2)) | sort -n | uniq | tr '\n' ' ')
keep=
while [ $# -gt 0 ]; do
	case $1 in
	-count) count=$2; shift 2 ;;
	-soak) soak=$2; shift 2 ;;
	-procs) procs=$2; shift 2 ;;
	-k) keep=1; shift ;;
	*) echo "usage: runtime-stress.sh [-count n] [-soak rounds] [-procs \"1 2 4 ...\"] [-k]" >&2; exit 2 ;;
	esac
done

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
. "$here/runtime-tests.sh"

failed=()
step() {
	local name=$1 start=$SECONDS
	shift
	if ! "$@"; then
		echo "runtime-stress.sh: FAILED: $name" >&2
		[ -z "$keep" ] && exit 1
		failed+=("$name")
		return 0
	fi
	echo "runtime-stress.sh: ok: $name ($((SECONDS - start))s)"
}

# shellcheck disable=SC2086
step "build the tests" buildtests $rtpkg $conc

for p in $procs; do
	step "the runtime's tests, $count times with GLOSS_MAXPROCS=$p" \
		runtests "GLOSS_MAXPROCS=$p" $rtpkg -- -test.count="$count"
done

few=$(((count + 2) / 3))
for settings in GLOSS_GC=1 GLOSS_GC=off GLOSS_DEBUG=gccheckmark=1 GLOSS_DEBUG=gcstoptheworld=1 GLOSS_DEBUG=gcstoptheworld=2 \
	GLOSS_DEBUG=clobberfree=1 GLOSS_DEBUG=gcshrinkstackoff=1 GLOSS_DEBUG=asyncpreemptoff=1 GLOSS_DEBUG=cpu.all=off \
	"GLOSS_GC=1 GLOSS_DEBUG=gccheckmark=1,clobberfree=1" "GLOSS_GC=1 GLOSS_MAXPROCS=1" "GLOSS_GC=1 GLOSS_MAXPROCS=2" \
	"GLOSS_GC=off GLOSS_MEMLIMIT=64MiB"; do
	step "the runtime's tests, $few times with $settings" runtests "$settings" $rtpkg -- -test.count="$few"
done

for p in $procs; do
	# shellcheck disable=SC2086
	step "the tests of sync, net, http, process, time, os, c, ffi and atomic, $count times with GLOSS_MAXPROCS=$p" \
		runtests "GLOSS_MAXPROCS=$p" $conc -- -test.count="$count"
done
for settings in "GLOSS_GC=1 GLOSS_DEBUG=gccheckmark=1" "GLOSS_GC=1 GLOSS_MAXPROCS=1" GLOSS_DEBUG=clobberfree=1; do
	# shellcheck disable=SC2086
	step "the tests of sync, net, http, process, time, os, c, ffi and atomic, $few times with $settings" \
		runtests "$settings" $conc -- -test.count="$few"
done

for settings in "GLOSS_GC=1 GLOSS_DEBUG=gccheckmark=1" "GLOSS_MAXPROCS=1 GLOSS_DEBUG=clobberfree=1"; do
	step "every language test with $settings" gloss run "./${testgloss#"$root"/}" -env "$settings"
done

for p in 1 "$cpus"; do
	step "the leak check, $soak rounds with GLOSS_MAXPROCS=$p" \
		runtests "GLOSS_MAXPROCS=$p RUNTIMETEST_SOAK=$soak" $rtpkg -- -test.run='^TestSoak$' -test.v
done

if [ ${#failed[@]} -gt 0 ]; then
	echo "runtime-stress.sh: ${#failed[@]} failed:" >&2
	printf '	%s\n' "${failed[@]}" >&2
	exit 1
fi
echo "runtime-stress.sh: every check passed ($SECONDS s) on $(uname -s | tr '[:upper:]' '[:lower:]')/$(uname -m) at $(git rev-parse --short=10 HEAD)$(git diff --quiet HEAD || echo ' (with uncommitted changes)')"
