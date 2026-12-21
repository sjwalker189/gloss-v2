#!/bin/bash
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# ci.sh runs on this machine what .github/workflows/ci.yml runs on
# GitHub's, in the same order, for this machine's platform:
#
#	misc/gloss/ci.sh           # every check
#	misc/gloss/ci.sh -quick    # without the three performance gates
#
# It builds the toolchain of this checkout into it (misc/gloss/install.sh,
# from the newest bootstrap release, fetched if the cache lacks it; or
# from $GLOSS_BOOTSTRAP), so it changes bin/ and pkg/. It
# stops at the first check that fails and says which; the performance
# gates want a machine doing nothing else.

set -eo pipefail
root=$(cd "$(dirname "$(readlink -f "$0")")/../.." && pwd)
cd "$root"
export GLOSS_ROOT=$root PATH=$root/bin:$PATH
quick=
if [ "$1" = -quick ]; then
	quick=1
fi

step() {
	name=$1
	shift
	echo "ci.sh: $name"
	start=$SECONDS
	if ! "$@"; then
		echo "ci.sh: FAILED: $name" >&2
		exit 1
	fi
	echo "ci.sh: ok: $name ($((SECONDS - start))s)"
}

# As CI does: built by the newest bootstrap release, not by whatever
# toolchain this checkout has installed, which may accept what the
# release doesn't (or refuse what it accepts).
if [ -z "$GLOSS_BOOTSTRAP" ]; then
	GLOSS_BOOTSTRAP=$(misc/gloss/fetch-bootstrap.sh)
	export GLOSS_BOOTSTRAP
fi
# The release must read the toolchain's sources for every platform, the
# files of the others included (*_linux.gl here on a Mac): CI builds
# each with it, and a cross-build by the tree's own toolchain doesn't
# tell. (The release's driver runs the tools of this checkout, so its
# own are put there; the build below replaces them.)
bootcross() {
	local host t target
	# (Both spellings of each variable, until a release reads the new.)
	benv() { local v; v=$(GLOSSROOT=$root "$GLOSS_BOOTSTRAP/bin/gloss" env "$1"); [ -n "$v" ] || v=$(GLOSSROOT=$root "$GLOSS_BOOTSTRAP/bin/gloss" env "$2"); echo "$v"; }
	host=$(benv GLOSS_HOST_OS GLOSSHOSTOS)_$(benv GLOSS_HOST_ARCH GLOSSHOSTARCH)
	mkdir -p "pkg/tool/$host"
	for t in glossc glossasm glosslink; do
		rm -f "pkg/tool/$host/$t"
		cp "$GLOSS_BOOTSTRAP/pkg/tool/$host/$t" "pkg/tool/$host/$t"
	done
	for target in linux_amd64 linux_arm64 darwin_arm64; do
		[ "$target" = "$host" ] && continue
		for t in glossc glossc/glossasm glossc/glosslink glossc/glosstool glossc/gloss; do
			(cd src/cmd && GLOSS_OS=${target%_*} GLOSS_ARCH=${target#*_} GLOSSOS=${target%_*} GLOSSARCH=${target#*_} GLOSSROOT=$root \
				"$GLOSS_BOOTSTRAP/bin/gloss" build -o /dev/null "./$t") || return 1
		done
	done
}
step "the release builds the toolchain for the other platforms" bootcross
step "build the toolchain with $(basename "$(dirname "$GLOSS_BOOTSTRAP")")" misc/gloss/install.sh
step "fixed point" bash misc/gloss/selfhost.bash
if [ -z "$quick" ]; then
	step "compile time against the anchor" bash misc/gloss/perfgate.sh compile
	step "speed of built programs against the anchor" bash misc/gloss/perfgate.sh runtime
	step "abstractions against the same written by hand" bash misc/gloss/zerocost.sh
fi
step "the language reference against the compiler" gloss run ./misc/gloss/refcheck
step "language tests" gloss run ./misc/gloss/testgloss
step "package tests" bash -c 'cd src && gloss test ./gloss/... ./cmd/glossc/...'
echo "ci.sh: every check passed on $(uname -s | tr '[:upper:]' '[:lower:]')/$(uname -m) at $(git rev-parse --short=10 HEAD)$(git diff --quiet HEAD || echo ' (with uncommitted changes)')"
