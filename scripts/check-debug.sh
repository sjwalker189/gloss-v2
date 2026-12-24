#!/bin/bash
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# check-debug.sh checks what a debugger is given.
#
#   - The debug information of a program built for debugging: the line
#     table takes main.main's addresses to its lines, variables and
#     parameters have their types, and the program names the runtime's
#     gdb script where it is (the tests testDebugLines,
#     testDebugVariables, testGdbScript and testGlossVariantParts of
#     cmd/glossc/backend/link/ld, which gloss test cmd/glossc/... runs
#     too).
#   - The debuggers' scripts are Python (python3): scripts/lldb/gloss.py
#     and runtime/lib/runtime-gdb.py; and the gdb script loads, with a
#     stand-in for gdb's module (scripts/gdb/fakegdb.py), registers its
#     commands and prints a string and a slice.
#   - In lldb, if there is one that can run a program: the program
#     scripts/lldb/testdata/main.gl is stopped at its last line with
#     scripts/lldb/gloss.py loaded, and its variables print as Gloss
#     writes them: a string, Lists, a Map, Options, enums, a tuple and a
#     union.
#
# gdb itself is not run: there is none on macOS, and none on the CI
# machines.
#
# A step whose tool is absent, or that the machine does not allow (lldb
# may not start a program where debugging is not permitted), is SKIPPED
# and says why; -strict makes that a failure.
#
#	scripts/check-debug.sh [-strict]
#
# It takes about twenty-five seconds, some sixteen of them
# testGlossVariantParts and the rest mostly lldb, and wants the tree's
# toolchain installed (scripts/install.sh).

set -o pipefail
here=$(cd "$(dirname "$(readlink -f "$0")")" && pwd)
. "$here/layout.sh"
cd "$root" || exit 2
export GLOSS_ROOT=$root PATH=$root/bin:$PATH
unset GLOSS_OS GLOSS_ARCH

strict=false
for a in "$@"; do
	case $a in
	-strict) strict=true ;;
	*)
		echo "usage: scripts/check-debug.sh [-strict]" >&2
		exit 2
		;;
	esac
done

status=0
skipped=0
fail() {
	echo "check-debug.sh: FAILED: $*" >&2
	status=1
}
skip() {
	skipped=$((skipped + 1))
	echo "check-debug.sh: ******** SKIPPED: $* ********" >&2
}
tmp=$(mktemp -d "${TMPDIR:-/tmp}/check-debug.XXXXXX")
trap 'rm -rf "$tmp"' EXIT

# The debug information.
if out=$(gloss test -v -run '^(TestDebugLines|TestDebugVariables|TestGdbScript|TestGlossVariantParts)$' cmd/glossc/backend/link/ld 2>&1) && [ "$(grep -c -- '^--- PASS' <<<"$out")" = 4 ]; then
	echo "check-debug.sh: the debug information: lines, variables, variants, the gdb script's path"
else
	echo "$out" >&2
	fail "the debug information (cmd/glossc/backend/link/ld)"
fi

# The scripts.
if command -v python3 >/dev/null; then
	for f in scripts/lldb/gloss.py runtime/lib/runtime-gdb.py scripts/gdb/fakegdb.py; do
		# (Compiled in memory: nothing is written beside the script.)
		python3 -B -c 'import sys; compile(open(sys.argv[1]).read(), sys.argv[1], "exec")' "$f" || fail "$f is not Python"
	done
	python3 -B scripts/gdb/fakegdb.py runtime/lib/runtime-gdb.py | sed 's/^fakegdb.py: /check-debug.sh: /' || fail "runtime/lib/runtime-gdb.py does not load (scripts/gdb/fakegdb.py)"
else
	skip "python3 is not installed: the debuggers' scripts were not read"
fi

# A session of lldb.
lldb_session() {
	if ! command -v lldb >/dev/null; then
		skip "lldb is not installed: scripts/lldb/gloss.py was not tried in a debugger"
		return
	fi
	# (An lldb without Python cannot load the formatters.)
	if ! lldb -b -o 'script print(40 + 2)' 2>&1 | grep -q '^42$'; then
		skip "this lldb has no Python: scripts/lldb/gloss.py was not tried in a debugger"
		return
	fi
	src=scripts/lldb/testdata/main.gl
	line=$(grep -n '// break here' "$src" | cut -d: -f1)
	if ! (cd scripts/lldb/testdata && gloss build -gcflags=all="-N -l" -o "$tmp/app" main.gl); then
		fail "gloss build of $src"
		return
	fi
	# lldb is given a minute: a program it cannot start may leave it
	# waiting. The wait is this shell's own, looking five times a second:
	# a sleep left behind would hold the script's output open, and a
	# caller reading it through a pipe would wait the minute out.
	# (Python keeps its compiled files out of the tree.)
	PYTHONDONTWRITEBYTECODE=1 lldb -b \
		-o "command script import $root/scripts/lldb/gloss.py" \
		-o "breakpoint set -f main.gl -l $line" \
		-o run \
		-o 'frame variable name xs words ages some none ptr shape empty pair id' \
		-o kill "$tmp/app" >"$tmp/lldb.out" 2>&1 </dev/null &
	pid=$!
	deadline=$((SECONDS + 60))
	while kill -0 $pid 2>/dev/null; do
		if [ $SECONDS -ge $deadline ]; then
			kill -9 $pid 2>/dev/null
			break
		fi
		sleep 0.2
	done
	wait $pid 2>/dev/null
	if ! grep -q 'stop reason = breakpoint' "$tmp/lldb.out"; then
		# lldb could not run the program to the breakpoint. Where the
		# machine forbids debugging (no developer mode, a container
		# without ptrace) that is not the formatters' failure.
		why=$(grep -i -m1 -E 'error:|not permitted|not allowed|developer mode|failed to' "$tmp/lldb.out")
		if grep -q -i -E 'process launch failed|not permitted|not allowed|developer mode|debugserver|personality|ptrace|attach failed|lost connection' "$tmp/lldb.out" || ! [ -s "$tmp/lldb.out" ]; then
			skip "lldb cannot run a program here (${why:-it gave no output in a minute}): scripts/lldb/gloss.py was not tried in a debugger"
			return
		fi
		cat "$tmp/lldb.out" >&2
		fail "lldb did not stop at $src:$line"
		return
	fi
	# An lldb that stops in main and finds none of its variables does
	# not read Gloss's debug information at all. The lldb of GitHub's
	# macos-15 image (lldb-1700) was one while the compile units named
	# a language of their own (GLOSS.md, "Debugging"; they name none
	# now, and LLVM 19's lldb reads them). That is the debugger's
	# version, not the
	# formatters: said loudly, with the session, and not a failure
	# unless GLOSS_TEST_REQUIRE names lldb.
	if [ "$(grep -c "error: no variable named" "$tmp/lldb.out")" -eq 11 ]; then
		cat "$tmp/lldb.out" >&2
		case ",${GLOSS_TEST_REQUIRE:-}," in
		*,lldb,*) fail "lldb ($(lldb --version | head -1)) finds no variable of the program" ;;
		*) skip "lldb ($(lldb --version | head -1)) finds no variable of the program (its session is above): scripts/lldb/gloss.py was not tried in a debugger" ;;
		esac
		return
	fi
	n=0
	while IFS= read -r want; do
		n=$((n + 1))
		if ! grep -q -F -- "$want" "$tmp/lldb.out"; then
			fail "lldb with scripts/lldb/gloss.py does not print: $want"
			bad=1
		fi
	done <<'WANT'
(string) name = "gloss"
([]int) xs = [1, 2, 3]
([]string) words = ["a", "bc"]
(map[string]int) ages = 
 {2 entries}
(internal/core.Option[int]) some = Some(7)
(internal/core.Option[int]) none = None
(internal/core.Option[*main.Point]) ptr = Some(0x
(main.Shape) shape = Shape.Rect(w: 2, h: 3)
  w = 2
  h = 3
(main.Shape) empty = Shape.Empty
 pair = (1, "a")
 id = "x"
WANT
	if [ -n "$bad" ]; then
		sed -n '/frame variable/,$p' "$tmp/lldb.out" >&2
	else
		echo "check-debug.sh: lldb ($(lldb --version | head -1)) prints the program's values as Gloss writes them: $n lines"
	fi
}
bad=
lldb_session

if [ $skipped != 0 ]; then
	echo "check-debug.sh: $skipped steps SKIPPED (see above)" >&2
	if $strict; then
		fail "-strict: steps were skipped"
	fi
fi
if [ $status != 0 ]; then
	echo "check-debug.sh: FAILED" >&2
	exit 1
fi
echo "check-debug.sh: ok"
