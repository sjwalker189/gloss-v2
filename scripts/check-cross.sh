#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# check-cross.sh builds, with this checkout's toolchain, for each
# platform that is not this machine's (GLOSS_OS, GLOSS_ARCH): every
# package of the libraries and the compiler, the toolchain's five
# programs, and a program linked whole (hello world). The files of the
# other platforms (*_linux.gl on a Mac, *_amd64.s on arm64) are
# otherwise compiled only on their own machines. Nothing built is run.
#
# (ci.sh's first step builds the toolchain for the other platforms with
# the bootstrap release, which says the release can read the tree; this
# says the tree's compiler can.)
#
#	scripts/check-cross.sh
set -e
here=$(cd "$(dirname "$(readlink -f "$0")")" && pwd)
. "$here/layout.sh"
PATH=$root/bin:$PATH
export PATH
unset GLOSS_OS GLOSS_ARCH
host=$(gloss env GLOSS_HOST_OS)_$(gloss env GLOSS_HOST_ARCH)
log=$(mktemp)
trap 'rm -f "$log"' EXIT

# try what command...: runs it, and prints what it wrote only if it fails.
try() {
	what=$1
	shift
	if ! "$@" >"$log" 2>&1; then
		cat "$log" >&2
		echo "check-cross.sh: FAILED: $what" >&2
		exit 1
	fi
}

for target in darwin_arm64 linux_amd64 linux_arm64; do
	[ "$target" = "$host" ] && continue
	export GLOSS_OS=${target%_*} GLOSS_ARCH=${target#*_}
	cd "$root"
	try "$target: gloss build gloss/... cmd/glossc/..." gloss build gloss/... cmd/glossc/...
	for t in glossc glossasm glosslink glosstool gloss; do
		cd "$(tooldir "$t")"
		try "$target: $t" gloss build -o /dev/null .
	done
	cd "$examples/hello-world"
	try "$target: hello world" gloss build -o /dev/null .
	echo "check-cross.sh: ok: $GLOSS_OS/$GLOSS_ARCH"
done
