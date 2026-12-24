#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# check-tmp.sh checks that the toolchain leaves nothing behind in the
# temporary directory: it builds, runs and tests a program that has not
# been compiled before with TMPDIR an empty directory, which must be
# empty afterwards. (The compiler once left a file there for every
# compilation: 12 GB of them on one machine, in a directory that then
# took a minute to list.)
#
#	scripts/check-tmp.sh
here=$(cd "$(dirname "$(readlink -f "$0")")" && pwd)
. "$here/layout.sh"
PATH=$root/bin:$PATH
export PATH
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
mkdir "$work/tmp" "$work/prog"
# (A program nobody has compiled: one the cache holds is not compiled.)
stamp="$$ $(date -u +%Y%m%dT%H%M%S) $work"
cat >"$work/prog/main.gl" <<END
package main;

import std.fmt;

fn greeting() string { return "hello from $stamp"; }

fn main() { fmt.println(greeting()); }
END
cat >"$work/prog/main_test.gl" <<END
package main;

import std.testing;

pub fn testGreeting(t: *testing.T) {
	if greeting() != "hello from $stamp" {
		t.error("greeting() = " + greeting());
	}
}
END
cd "$work/prog" || exit 2
for cmd in "build -o $work/prog/prog ." "run ." "test ."; do
	# shellcheck disable=SC2086
	if ! TMPDIR="$work/tmp" gloss $cmd >"$work/log" 2>&1; then
		cat "$work/log" >&2
		echo "check-tmp.sh: FAILED: gloss $cmd" >&2
		exit 1
	fi
	left=$(ls -A "$work/tmp")
	if [ -n "$left" ]; then
		echo "check-tmp.sh: FAILED: gloss $cmd left in the temporary directory:" >&2
		ls -lA "$work/tmp" >&2
		exit 1
	fi
done
echo "check-tmp.sh: ok: gloss build, run and test leave the temporary directory empty"
