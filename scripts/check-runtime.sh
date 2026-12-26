#!/bin/bash
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# check-runtime.sh holds a push to the runtime's tests under the settings
# that find what one plain run does not: one processor, two, a
# collection at every chance, the collector checking its own marking,
# and a processor without the optional instructions. About a minute.
#
#	scripts/check-runtime.sh
#
# It runs, each under those settings,
#
#   - the runtime's tests (gloss/std/internal/runtimetest: the scheduler,
#     channels, timers, stacks, the collector on Gloss's own values,
#     locks, the poller, signals, how a program that fails ends, and a
#     short soak that must leave no task and no memory behind)
#     (and once more with -d=ssa/intrinsics/off, which runs the functions
#     that the compiler otherwise makes instructions of);
#   - the tests of the packages that are tasks, sockets, processes and
#     calls into C (sync, net, http, process, time, os, c, ffi, atomic);
#   - the language tests that make Gloss's own values and tasks, with
#     the collector at every chance and checking itself.
#
# The package tests' plain run is CI's own (gloss test gloss/...);
# scripts/runtime-stress.sh is the long form of this one, for a
# release. It uses the toolchain of this checkout (bin/gloss), which
# must be installed, and stops at the first failure, saying how to run
# it again.

set -eo pipefail
unset GLOSS_ROOT
here=$(cd "$(dirname "$(readlink -f "$0")")" && pwd)
. "$here/layout.sh"
cd "$root"
export GLOSS_ROOT=$root PATH=$root/bin:$PATH
# The run's settings are the script's to give.
unset GLOSS_MAXPROCS GLOSS_GC GLOSS_DEBUG GLOSS_MEMLIMIT GLOSS_TRACEBACK
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
. "$here/runtime-tests.sh"

step() {
	local name=$1 start=$SECONDS
	shift
	if ! "$@"; then
		echo "check-runtime.sh: FAILED: $name" >&2
		exit 1
	fi
	echo "check-runtime.sh: ok: $name ($((SECONDS - start))s)"
}

# shellcheck disable=SC2086
step "build the tests" buildtests $rtpkg $conc
# (cpu.all=off: the paths of a processor without the optional
# instructions, which the assembly for bytes and for atomics chooses by.)
for settings in GLOSS_MAXPROCS=1 GLOSS_MAXPROCS=2 GLOSS_GC=1 GLOSS_DEBUG=gccheckmark=1 \
	"GLOSS_MAXPROCS=2 GLOSS_DEBUG=clobberfree=1,gcstoptheworld=1" GLOSS_DEBUG=cpu.all=off; do
	step "the runtime's tests with $settings" runtests "$settings" $rtpkg
done
# A runtime whose calls the compiler makes no instructions of: the
# functions themselves then run, those of the atomics among them.
withcalls() {
	local d
	for d in $rtpkg sys/lib/atomic; do
		(cd "$root/$d" && gloss test -gcflags=all=-d=ssa/intrinsics/off .) || return 1
	done
}
step "the tests of the runtime and of atomic with every operation a call (-d=ssa/intrinsics/off)" withcalls
for settings in GLOSS_MAXPROCS=1 GLOSS_MAXPROCS=2 "GLOSS_GC=1 GLOSS_DEBUG=gccheckmark=1"; do
	# shellcheck disable=SC2086
	step "the tests of sync, net, http, process, time, os, c, ffi and atomic with $settings" runtests "$settings" $conc
done
step "language tests of Gloss's own values with GLOSS_GC=1 GLOSS_DEBUG=gccheckmark=1" \
	gloss run "./${testgloss#"$root"/}" -run "$langtests" -env "GLOSS_GC=1 GLOSS_DEBUG=gccheckmark=1"
echo "check-runtime.sh: every check passed"
