#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# check-testgloss.sh checks the runner of the language tests
# (tools/bin/testgloss) on what must not pass: a program that never
# ends is killed at -timeout with the process it started, and the test
# fails saying it hung; a file with no directive fails; a // skip file
# is listed. (The tests of compiler/tests can show none of it: they
# pass.)
#
#	scripts/check-testgloss.sh
here=$(cd "$(dirname "$(readlink -f "$0")")" && pwd)
. "$here/layout.sh"
PATH=$root/bin:$PATH
export PATH
cd "$root" || exit 2
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
mkdir "$work/tests"

cat >"$work/tests/hang.gl" <<'GL'
// run
package main;

import std.fs;
import std.os;
import std.process;

// Starts a program that outlives the timeout, says which, and waits.
fn main() {
	val child = process.command("sleep", "600").spawn().expect("sleep");
	_ = fs.write(os.env("HANG_PID_FILE").unwrap("pid"), i64(child.pid()).toString());
	_ = child.wait();
}
GL
cat >"$work/tests/ok.gl" <<'GL'
// run
package main;

import std.fmt;

fn main() {
	fmt.println("ok");
}
GL
echo ok >"$work/tests/ok.out"
printf 'package main;\n\nfn main() {}\n' >"$work/tests/nodirective.gl"
printf '// skip\npackage main;\n\nfn main() {}\n' >"$work/tests/skipped.gl"

HANG_PID_FILE=$work/pid gloss run "./${testgloss#"$root"/}" -timeout 5 "$work/tests" >"$work/out" 2>&1
status=$?
failed=0
fail() {
	echo "check-testgloss.sh: $*" >&2
	failed=1
}
[ "$status" = 1 ] || fail "testgloss exited with status $status, not 1"
grep -q '^FAIL .*/hang\.gl$' "$work/out" || fail "the test that hangs did not fail"
grep -q 'HUNG: killed after 5 seconds' "$work/out" || fail "the test that hangs was not said to have hung"
grep -q '^FAIL .*/nodirective\.gl$' "$work/out" || fail "the file with no directive did not fail"
grep -q '^SKIP .*/skipped\.gl$' "$work/out" || fail "the // skip file was not listed"
grep -q '^2 of 3 tests failed$' "$work/out" || fail "the count is not 2 of 3 tests failed (the test that passes failed?)"

# What the hung program started is dead too (a zombie nobody has waited
# for counts as dead), at once or in a moment.
alive() {
	kill -0 "$1" 2>/dev/null || return 1
	if [ -r "/proc/$1/stat" ]; then
		case $(sed 's/^.*) //' "/proc/$1/stat" | cut -c1) in
		Z | X) return 1 ;;
		esac
	fi
	return 0
}
if [ -s "$work/pid" ]; then
	pid=$(cat "$work/pid")
	n=0
	while alive "$pid" && [ $n -lt 50 ]; do
		sleep 0.1
		n=$((n + 1))
	done
	if alive "$pid"; then
		if command -v perl >/dev/null 2>&1; then
			fail "the program the hung test started (process $pid) is still running"
		else
			echo "check-testgloss.sh: no perl here: the program a hung test started is left running (killing it now)"
		fi
		kill -9 "$pid" 2>/dev/null
	fi
else
	fail "the test that hangs never started its program"
fi
if [ "$failed" != 0 ]; then
	sed 's/^/	/' "$work/out" >&2
	exit 1
fi
echo "check-testgloss.sh: ok"
