#!/bin/bash
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# check-sys-linux.sh compiles for Linux, on both architectures, what a
# Mac's own tests never read: the layers under the standard library
# (gloss/sys and its packages, the *_linux.gl files of them and the
# D-Bus, Wayland, X11, xkb, Vulkan and font layers that only Linux has)
# with their tests and the prelude's, the GUI package's tests, and the
# programs of the Linux GUI harnesses (ui/tests/linux), which run only
# in their containers and are otherwise first compiled when someone
# next runs one. Compiling is not running: it finds what no longer
# builds, on any machine, in under a minute.
#
#	scripts/check-sys-linux.sh           # compile only
#	scripts/check-sys-linux.sh -run      # and run the tests of the layers
#	                                     # in containers (wants docker)
#
# With -run each test binary of gloss/prelude, gloss/sys and gloss/sys/...
# is run in a debian:stable-slim container of each architecture docker
# can run here (the other one under emulation, if the machine has it),
# as root and as an ordinary user. The image is pulled if it isn't
# there: the only use of the network, and only with -run.

set -eo pipefail
here=$(cd "$(dirname "$(readlink -f "$0")")" && pwd)
. "$here/layout.sh"
cd "$root"
export GLOSS_ROOT=$root PATH=$root/bin:$PATH
run=
if [ "$1" = -run ]; then
	run=1
fi

out=$(mktemp -d "${TMPDIR:-/tmp}/syslinux.XXXXXX")
trap 'rm -rf "$out"' EXIT
status=0

# The packages with tests: the prelude, and gloss/sys with the packages
# under it that have a test file.
tested="gloss/prelude gloss/sys"
for d in sys/lib/*/; do
	d=${d%/}
	if ls "$d"/*_test.gl >/dev/null 2>&1; then
		tested="$tested gloss/sys/${d##*/}"
	fi
done

for arch in amd64 arm64; do
	export GLOSS_OS=linux GLOSS_ARCH=$arch
	mkdir "$out/$arch"
	# Every package of the layers, with or without tests.
	if ! gloss build gloss/sys/...; then
		echo "check-sys-linux.sh: gloss/sys/... does not build for linux/$arch" >&2
		status=1
	fi
	for p in $tested; do
		name=$(tr / _ <<<"$p")
		# (A package whose tests are another system's alone has none here,
		# which gloss test says on a line beginning with ?.)
		if ! gloss test -c -o "$out/$arch/$name.test" "$p" >"$out/log" 2>&1; then
			cat "$out/log" >&2
			echo "check-sys-linux.sh: the tests of $p do not build for linux/$arch" >&2
			status=1
		elif grep -v '^?' "$out/log" | grep -q .; then
			cat "$out/log"
		fi
	done
	# The GUI package's tests, as ui/tests/linux/test.sh builds them, and
	# the harnesses' programs.
	if ! gloss test -c -o "$out/$arch/gui.test" gloss/ui/gui; then
		echo "check-sys-linux.sh: the tests of gloss/ui/gui do not build for linux/$arch" >&2
		status=1
	fi
	for d in ui/tests/linux/*/; do
		d=${d%/}
		[ -f "$d/main.gl" ] || continue
		if ! (cd "$d" && gloss build -o "$out/$arch/harness-${d##*/}" .); then
			echo "check-sys-linux.sh: $d does not build for linux/$arch" >&2
			status=1
		fi
	done
done
unset GLOSS_OS GLOSS_ARCH

if [ -n "$run" ] && [ $status = 0 ]; then
	if ! docker info >/dev/null 2>&1; then
		echo "check-sys-linux.sh: -run wants docker, and it isn't running" >&2
		exit 1
	fi
	ran=0
	for arch in amd64 arm64; do
		# (An architecture docker can't run here is said, not failed.)
		if ! docker run --rm --platform "linux/$arch" debian:stable-slim true >/dev/null 2>&1; then
			echo "check-sys-linux.sh: docker here doesn't run linux/$arch: its tests are built, not run"
			continue
		fi
		for p in $tested; do
			name=$(tr / _ <<<"$p")
			[ -f "$out/$arch/$name.test" ] || continue
			for user in 0:0 1000:1000; do
				if ! docker run --rm --platform "linux/$arch" --user "$user" \
					-v "$out/$arch:/t:ro" -w /tmp debian:stable-slim "/t/$name.test" >"$out/log" 2>&1; then
					echo "check-sys-linux.sh: the tests of $p fail on linux/$arch as user $user:" >&2
					cat "$out/log" >&2
					status=1
				fi
				ran=$((ran + 1))
			done
		done
	done
	echo "check-sys-linux.sh: $ran test runs in containers"
fi

if [ $status = 0 ]; then
	echo "check-sys-linux.sh: the layers under std, their tests, the GUI's tests and the Linux harnesses build for linux/amd64 and linux/arm64"
fi
exit $status
