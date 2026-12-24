#!/bin/bash
# (Read by bash scripts with ".", never run: the line above names the
# shell whose syntax this is, for check-shell.sh.)
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# runtime-tests.sh is what check-runtime.sh and runtime-stress.sh share:
# the packages whose tests are held to the runtime's settings, and how
# they are built and run. A script reads it after layout.sh, with work
# set to a directory of its own.
#
# The tests are built once, with the environment's own settings, and the
# programs run under each setting: GLOSS_GC=1 is for the program that is
# tested, and a compiler run under it would be a test of patience.

# The runtime's own tests.
rtpkg=std/lib/internal/runtimetest

# The packages whose tests are tasks, locks, timers, sockets, signals,
# child processes and calls into C: what the scheduler and the collector
# can break without a compiler's help.
conc="std/lib/sync std/lib/net std/lib/http std/lib/process std/lib/time std/lib/os std/lib/c sys/lib/ffi sys/lib/atomic"

# The language tests that make Gloss's own values and tasks: the ones
# check-runtime.sh runs again with the collector at work at every chance.
# (runtime-stress.sh runs them all.)
langtests='^(enumlayout|enumrecursive|enumrecursivefirst|optionptr|optionptrassign|generators|lazy|collections|m5collections|m6context|constgeneric|spawn|tour2chan|threadloop|recoversome|refs|refplaces|foreign|foreign_structs|foreign_threads|unsafe|stringmethods|listops|fusedchains|inplace)\.gl$'

# testbin dir prints the path of the test program of the package in dir.
testbin() {
	echo "$work/$(echo "$1" | tr / _).test"
}

# buildtests dirs... builds the test program of each package.
buildtests() {
	local d
	for d in "$@"; do
		(cd "$root/$d" && gloss test -c -o "$(testbin "$d")" .) || return 1
	done
}

# runtests settings dirs... -- args... runs the test program of each
# package, in its directory, with the settings (NAME=value words, or
# "plain") in its environment and the arguments. A program that fails
# says under which settings, so that the run can be made again by hand.
runtests() {
	local settings=$1 d dirs=() out
	shift
	while [ $# -gt 0 ] && [ "$1" != -- ]; do
		dirs+=("$1")
		shift
	done
	[ $# -gt 0 ] && shift
	[ "$settings" = plain ] && settings=
	for d in "${dirs[@]}"; do
		out=$work/out.$$
		# shellcheck disable=SC2086
		if ! (cd "$root/$d" && env $settings "$(testbin "$d")" -test.timeout=10m "$@") >"$out" 2>&1; then
			cat "$out"
			echo "FAILED: $d with ${settings:-no settings}: (cd $d && env $settings gloss test $(echo "$@" | sed 's/-test\./-/g') .)"
			return 1
		fi
	done
}
