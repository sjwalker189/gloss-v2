#!/bin/bash
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# ci.sh is the list of checks a commit must pass, for the platform of
# the machine it runs on. It is the one list: GitHub's workflows run
# this script (.github/workflows/checks.yml, for ci.yml on every push and
# for release.yml before anything is published), and so does whoever
# wants to know what they will say:
#
#	scripts/ci.sh                  # every check
#	scripts/ci.sh -quick           # without the three performance gates
#	scripts/ci.sh -tag v1.0.0      # as a release of that tag is checked
#	scripts/ci.sh -dist dir        # keep the release's archives in dir
#	scripts/ci.sh -list            # print the steps, and run nothing
#	scripts/ci.sh -only regexp     # only the steps whose names match, for
#	                               # working on one (the toolchain must be built)
#
# It builds the toolchain of this checkout into it (scripts/install.sh,
# from the bootstrap release the tree pins, scripts/bootstrap.sums,
# fetched if the cache lacks it; or from $GLOSS_BOOTSTRAP), so it changes
# bin/ and pkg/. It stops at the
# first check that fails and says which; the performance gates want a
# machine doing nothing else. docs/releases.md describes the checks.
#
# A check of its own script joins the list by being there: after the
# tests, every executable scripts/check-*.sh is run, in the order of
# their names, from the root of the tree with its bin first on PATH and
# no arguments. It fails by exiting with a status other than 0, and
# should say what failed last. One that needs a program the machine may
# lack (CI's Linux is a bare Debian) says SKIPPED, loudly, for the step
# it leaves out, and still does the rest: it never passes having checked
# nothing.

set -eo pipefail
# Without GLOSS_ROOT, as the runners are: the toolchain finds the tree
# it was built from, and what only works with the variable set (a
# shell that has worked in the tree sets it) fails here and not there.
unset GLOSS_ROOT GLOSS_OS GLOSS_ARCH
here=$(cd "$(dirname "$(readlink -f "$0")")" && pwd)
. "$here/layout.sh"
cd "$root"
export PATH=$root/bin:$PATH
quick=
tag=
dist=
list=
only=
while [ $# -gt 0 ]; do
	case $1 in
	-quick) quick=1 ;;
	-list) list=1 ;;
	-tag)
		tag=${2:?ci.sh: -tag needs a tag}
		shift
		;;
	-only)
		only=${2:?ci.sh: -only needs a regular expression}
		shift
		;;
	-dist)
		dist=${2:?ci.sh: -dist needs a directory}
		shift
		;;
	*)
		echo "usage: ci.sh [-quick] [-tag tag] [-dist dir] [-list] [-only regexp]" >&2
		exit 2
		;;
	esac
	shift
done
# What is packaged is named as a release's is: by the tag given, or as a
# bootstrap release of this commit would be.
release=
if [ -n "$tag" ]; then
	release=1
fi
if [ -z "$tag" ]; then
	tag=bootstrap-$(date -u +%Y%m%d)-$(git rev-parse --short=10 HEAD)
fi
if [ -z "$dist" ]; then
	dist=$(mktemp -d)
	trap 'rm -rf "$dist"' EXIT
fi

# step name command...: runs a check, timed, and stops at one that fails.
# (On GitHub each is a group of the log that folds.)
step() {
	name=$1
	shift
	if [ -n "$only" ] && ! [[ $name =~ $only ]]; then
		return
	fi
	if [ -n "$list" ]; then
		echo "$name"
		return
	fi
	if [ -n "$GITHUB_ACTIONS" ]; then
		echo "::group::$name"
	fi
	echo "ci.sh: $name"
	start=$SECONDS
	if ! "$@"; then
		if [ -n "$GITHUB_ACTIONS" ]; then
			echo "::endgroup::"
			echo "::error title=ci.sh::FAILED: $name"
		fi
		echo "ci.sh: FAILED: $name" >&2
		exit 1
	fi
	if [ -n "$GITHUB_ACTIONS" ]; then
		echo "::endgroup::"
	fi
	echo "ci.sh: ok: $name ($((SECONDS - start))s)"
}

# As CI does: built by the pinned bootstrap release, not by whatever
# toolchain this checkout has installed, which may accept what the
# release doesn't (or refuse what it accepts).
if [ -z "$GLOSS_BOOTSTRAP" ] && [ -z "$list" ] && [ -z "$only" ]; then
	GLOSS_BOOTSTRAP=$("$here/fetch-bootstrap.sh")
	export GLOSS_BOOTSTRAP
fi
# The release must read the toolchain's sources for every platform, the
# files of the others included (*_linux.gl here on a Mac): CI builds
# each with it, and a cross-build by the tree's own toolchain doesn't
# tell (that is scripts/check-cross.sh). (The release's driver runs the
# tools of this checkout, so its own are put there; the build below
# replaces them. Its gloss is not this tree's: GLOSS_ROOT names the tree
# to it, and to nothing else here.)
bootcross() {
	local host t target
	host=$(GLOSS_ROOT=$root "$GLOSS_BOOTSTRAP/bin/gloss" env GLOSS_HOST_OS)_$(GLOSS_ROOT=$root "$GLOSS_BOOTSTRAP/bin/gloss" env GLOSS_HOST_ARCH)
	[ -d "$GLOSS_BOOTSTRAP/pkg/tool/$host" ] || {
		echo "ci.sh: $GLOSS_BOOTSTRAP has no toolchain for this machine (pkg/tool/$host)" >&2
		return 1
	}
	# The headers the runtime's assembly includes, which a fresh checkout
	# has not until it is built (install.sh puts them there, as here).
	mkdir -p "pkg/tool/$host" pkg/include
	for t in textflag.h funcdata.h asm_amd64.h; do
		cp "$rtlib/$t" "pkg/include/$t" || return 1
	done
	for t in glossc glossasm glosslink; do
		rm -f "pkg/tool/$host/$t"
		cp "$GLOSS_BOOTSTRAP/pkg/tool/$host/$t" "pkg/tool/$host/$t" || return 1
	done
	for target in linux_amd64 linux_arm64 darwin_arm64; do
		[ "$target" = "$host" ] && continue
		for t in glossc glossasm glosslink glosstool gloss; do
			(cd "$(tooldir "$t")" && GLOSS_ROOT=$root GLOSS_OS=${target%_*} GLOSS_ARCH=${target#*_} \
				"$GLOSS_BOOTSTRAP/bin/gloss" build -o /dev/null .) || return 1
		done
	done
}

# A v<x.y.z> tag releases the tree whose version is gloss<x.y.z>, in the
# toolchain and in the workspace's manifest, and whose notes are written
# (docs/release-notes; release-notes.sh, docs/releases.md). Any other
# tag (a bootstrap release's) is of whatever version the tree has.
version() {
	local v w
	v=$(gloss version | awk '{print $3}')
	w=$(awk '
		/^\[/ { in_pkg = ($0 == "[workspace.package]") }
		in_pkg && /^version[[:space:]]*=/ { gsub(/^[^"]*"|".*$/, ""); print }
	' gloss.toml)
	echo "tag $tag: gloss version says $v, gloss.toml's [workspace.package] says $w"
	case $tag in
	v*)
		if [ "$v" != "gloss${tag#v}" ]; then
			echo "ci.sh: the tree's version is $v; tag $tag needs gloss${tag#v} (compiler/lib/internal/buildcfg/zbootstrap.gl)" >&2
			return 1
		fi
		if [ "$w" != "${tag#v}" ]; then
			echo "ci.sh: gloss.toml's version is $w; tag $tag needs ${tag#v}" >&2
			return 1
		fi
		"$here/release-notes.sh" "$tag" >/dev/null || return 1
		# What a reader of this tree is told to download.
		if grep -n 'gloss-v2/releases/' README.md docs/first-hour.md | grep -v "releases/download/$tag\$" >&2; then
			echo "ci.sh: these name another release than $tag" >&2
			return 1
		fi
		;;
	esac
}

# The release's archives, made, held to carry the licence and the
# notices, and then used where they are unpacked. For a release (-tag)
# the toolchain is first built as a release's is, install.sh -release:
# its programs name their sources by package and not by this
# directory, and are the same bytes built again from the commit
# (docs/releases.md; scripts/repro.sh compares two builds). The checks
# above ran with the toolchain as a checkout has it.
package() {
	if [ -n "$release" ]; then
		"$here/install.sh" -release || return 1
	fi
	"$here/dist.sh" "$dist" "$tag" &&
		"$here/check-licence.sh" "$dist"/*.tar.gz &&
		"$here/smoke.sh" "$dist/gloss-${tag#bootstrap-}-$(gloss env GLOSS_HOST_OS)-$(gloss env GLOSS_HOST_ARCH).tar.gz" "$tag"
}

step "the release builds the toolchain for the other platforms" bootcross
step "build the toolchain with ${GLOSS_BOOTSTRAP:+$(basename "$(dirname "$GLOSS_BOOTSTRAP")")}${list:+the pinned bootstrap release}" "$here/install.sh"
step "the version against the tag" version
step "fixed point" bash "$here/selfhost.bash"
if [ -z "$quick" ]; then
	step "compile time against the anchor" bash "$here/perfgate.sh" compile
	step "speed of built programs against the anchor" bash "$here/perfgate.sh" runtime
	step "abstractions against the same written by hand" bash "$here/zerocost.sh"
fi
step "the language reference against the compiler" gloss run "./${refcheck#"$root"/}"
step "language tests" "$here/test.sh" language
step "package tests" "$here/test.sh" packages
# Sorted, as the shell expands a pattern.
for check in "$here"/check-*.sh; do
	[ -x "$check" ] || continue
	step "$(basename "$check")" "$check"
done
# A report, with no limit: a jump shows in the log of the push that made it.
step "sizes, and the time and memory of building (a report)" "$here/report-size.sh"
step "package a release and use it" package
[ -n "$list" ] && exit 0
if [ -n "$only" ]; then
	echo "ci.sh: the steps matching \"$only\" passed: NOT every check"
	exit 0
fi
echo "ci.sh: every check passed$([ -n "$quick" ] && echo ' (-quick: the performance gates were NOT run)') on $(uname -s | tr '[:upper:]' '[:lower:]')/$(uname -m) at $(git rev-parse --short=10 HEAD)$(git diff --quiet HEAD || echo ' (with uncommitted changes)')"
