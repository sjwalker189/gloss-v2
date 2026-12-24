#!/bin/bash
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# check-ui.sh checks what gloss test gloss/... does not reach of
# gloss/ui: its programs, and its two ends that are not Gloss.
#
#   - Every program of ui/bin builds, and their tests pass (the
#     gallery's: every sample mounts).
#   - The Linux harnesses of ui/tests/linux are shell (sh -n), their
#     helper programs build for linux/amd64 and linux/arm64, and so do
#     the tests of gloss/ui/gui that test.sh runs in its container. The
#     harnesses themselves need Docker and a display server, and are
#     not run here.
#   - The terminal: ui/bin/todo-tui is run on a pseudo terminal
#     (ui/tests/tui/terminal.py, python3): raw mode, the alternate
#     screen, keys, a resize, and the terminal left as it was found
#     after a key, Ctrl-C and SIGTERM.
#   - The browser: the script html.serve puts in a page is run against
#     ui/bin/todo-web (ui/tests/html/client.mjs, node), with a document
#     made from the page: hydration, events, updates, and a server
#     started again.
#
# A step whose tool is absent is SKIPPED and says so; -strict makes that
# a failure. -quick leaves out the builds for the Linux targets that are
# not this machine's.
#
#	scripts/check-ui.sh [-strict] [-quick]
#
# It takes about a quarter of a minute (three seconds with -quick), and
# wants the tree's toolchain installed (scripts/install.sh).

set -o pipefail
here=$(cd "$(dirname "$(readlink -f "$0")")" && pwd)
. "$here/layout.sh"
cd "$root" || exit 2
export GLOSS_ROOT=$root PATH=$root/bin:$PATH
unset GLOSS_OS GLOSS_ARCH

strict=false
quick=false
for a in "$@"; do
	case $a in
	-strict) strict=true ;;
	-quick) quick=true ;;
	*)
		echo "usage: scripts/check-ui.sh [-strict] [-quick]" >&2
		exit 2
		;;
	esac
done

status=0
skipped=0
fail() {
	echo "check-ui.sh: FAILED: $*" >&2
	status=1
}
skip() {
	skipped=$((skipped + 1))
	echo "check-ui.sh: ******** SKIPPED: $* ********" >&2
}
tmp=$(mktemp -d "${TMPDIR:-/tmp}/check-ui.XXXXXX")
trap 'rm -rf "$tmp"' EXIT

# The programs.
n=0
for d in ui/bin/*/; do
	name=$(basename "$d")
	if gloss build -o "$tmp/$name" "./$d"; then
		n=$((n + 1))
	else
		fail "gloss build ./$d"
	fi
done
echo "check-ui.sh: $n programs of ui/bin build"
if out=$(gloss test ./ui/bin/... 2>&1); then
	echo "$out" | grep '^ok' | sed 's/^/check-ui.sh: /'
else
	echo "$out" >&2
	fail "gloss test ./ui/bin/..."
fi

# The Linux harnesses.
for f in ui/tests/linux/*.sh ui/tests/linux/*/*.sh; do
	[ -f "$f" ] || continue
	sh -n "$f" || fail "$f is not shell"
done
host="$(gloss env GLOSS_OS)/$(gloss env GLOSS_ARCH)"
n=0
for target in linux/amd64 linux/arm64; do
	if $quick && [ "$target" != "$host" ]; then
		continue
	fi
	for d in ui/tests/linux/*/; do
		ls "$d"*.gl >/dev/null 2>&1 || continue
		if GLOSS_OS=${target%/*} GLOSS_ARCH=${target#*/} gloss build -o "$tmp/linux-helper" "./$d"; then
			n=$((n + 1))
		else
			fail "gloss build ./$d for $target"
		fi
	done
	# (What ui/tests/linux/test.sh builds, to run in its container.)
	GLOSS_OS=${target%/*} GLOSS_ARCH=${target#*/} gloss test -c -o "$tmp/gui.test" ./ui/lib/gui || fail "gloss test -c ./ui/lib/gui for $target"
done
echo "check-ui.sh: $n builds of the Linux harnesses' programs"

# The terminal.
if command -v python3 >/dev/null; then
	python3 -B ui/tests/tui/terminal.py "$tmp/todo-tui" 2>&1 | sed 's/^terminal.py: /check-ui.sh: /' || fail "ui/tests/tui/terminal.py: tui.run and a terminal"
else
	skip "python3 is not installed: ui/bin/todo-tui was not run on a terminal"
fi

# The browser.
if command -v node >/dev/null; then
	node ui/tests/html/client.mjs "$tmp/todo-web" 2>&1 | sed 's/^client.mjs: /check-ui.sh: /' || fail "ui/tests/html/client.mjs: the page's script and html.serve"
else
	skip "node is not installed: the script of gloss/ui/html's pages was not run"
fi

if [ $skipped != 0 ]; then
	echo "check-ui.sh: $skipped steps SKIPPED (see above)" >&2
	if $strict; then
		fail "-strict: steps were skipped"
	fi
fi
if [ $status != 0 ]; then
	echo "check-ui.sh: FAILED" >&2
	exit 1
fi
echo "check-ui.sh: ok"
