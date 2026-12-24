#!/bin/bash
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# check-repro.sh checks that a release's files can be built again from
# its commit: it builds HEAD's toolchain twice (scripts/install.sh, from
# the pinned bootstrap), packages each (scripts/dist.sh), and compares
# the five programs and both tarballs byte for byte. The two builds
# differ in everything a build should not depend on: the directory of
# the tree (and its length), GLOSS_CACHE, HOME, TMPDIR, the time zone,
# the locale, the umask, and the time (the second starts when the first
# has finished).
#
#	scripts/check-repro.sh           # build twice and compare
#	scripts/check-repro.sh -keep     # and leave the work directory
#
# It prints "same" or "DIFFERENT" for each file; for a tarball that
# differs, the members whose bytes or whose listing (mode, owner, size,
# time, order) differ; and exits 1 if anything did. It builds what is
# committed (a clone of HEAD), takes several minutes, and belongs to
# a release, not to every push: the push's check is the fixed point
# (scripts/selfhost.bash). docs/releases.md says what it does and does
# not show.

set -eo pipefail
here=$(cd "$(dirname "$(readlink -f "$0")")" && pwd)
. "$here/layout.sh"
keep=
if [ "$1" = -keep ]; then
	keep=1
fi
cd "$root"
if ! git diff --quiet HEAD; then
	echo "check-repro.sh: note: the tree has uncommitted changes; HEAD is what is built" >&2
fi
commit=$(git rev-parse HEAD)
boot=${GLOSS_BOOTSTRAP:-$("$here/fetch-bootstrap.sh")}
work=$(mktemp -d)
if [ -z "$keep" ]; then
	trap 'rm -rf "$work"' EXIT
fi
tag=repro-$(git rev-parse --short=10 HEAD)
# HEAD as it is now, for both builds.
git clone -q --depth 1 "file://$root" "$work/src"
if [ "$(git -C "$work/src" rev-parse HEAD)" != "$commit" ]; then
	echo "check-repro.sh: HEAD moved while it was cloned" >&2
	exit 2
fi

# build n dir zone locale umask: a clone of HEAD in dir, built and packaged.
build() {
	local n=$1 dir=$2
	echo "check-repro.sh: build $n in $dir (TZ=$3 LC_ALL=$4 umask $5)"
	mkdir -p "$dir" "$work/home$n" "$work/tmp$n" "$work/cache$n"
	(
		umask "$5"
		git clone -q "$work/src" "$dir/gloss"
		cd "$dir/gloss"
		unset GLOSS_ROOT GLOSS_OS GLOSS_ARCH XDG_CACHE_HOME
		export HOME="$work/home$n" TMPDIR="$work/tmp$n" GLOSS_CACHE="$work/cache$n" \
			TZ="$3" LC_ALL="$4" GLOSS_BOOTSTRAP="$boot"
		scripts/install.sh -release >"$work/install$n.log" 2>&1 || {
			cat "$work/install$n.log" >&2
			exit 1
		}
		scripts/dist.sh "$work/out$n" "$tag" >/dev/null
	)
}
t1=$work/a/gloss
t2=$work/second/and/longer/directory/gloss
build 1 "$(dirname "$t1")" UTC C 022
build 2 "$(dirname "$t2")" Pacific/Auckland en_US.UTF-8 027

host=$("$t1/bin/gloss" env GLOSS_HOST_OS)_$("$t1/bin/gloss" env GLOSS_HOST_ARCH)
status=0
same() {
	if cmp -s "$2" "$3"; then
		echo "same: $1 ($(wc -c <"$2" | tr -d ' ') bytes)"
	else
		echo "DIFFERENT: $1 ($(wc -c <"$2" | tr -d ' ') and $(wc -c <"$3" | tr -d ' ') bytes; $(cmp -l "$2" "$3" 2>/dev/null | wc -l | tr -d ' ') bytes differ, the first at $(cmp "$2" "$3" 2>&1 | sed 's/.*differ: //'))"
		status=1
		return 1
	fi
}
same bin/gloss "$t1/bin/gloss" "$t2/bin/gloss" || true
for t in glossc glossasm glosslink glosstool; do
	same "pkg/tool/$host/$t" "$t1/pkg/tool/$host/$t" "$t2/pkg/tool/$host/$t" || true
done
for f in "$work/out1"/*.tar.gz; do
	b=$(basename "$f")
	if ! same "$b" "$f" "$work/out2/$b"; then
		# What in it differs: members' bytes, then their listing.
		mkdir -p "$work/x1/$b" "$work/x2/$b"
		tar -C "$work/x1/$b" -xzf "$f"
		tar -C "$work/x2/$b" -xzf "$work/out2/$b"
		(diff -rq "$work/x1/$b" "$work/x2/$b" 2>/dev/null || true) | sed "s|$work/x[12]/$b/||g; s/^/  bytes: /" | head -n 40
		tar -tvzf "$f" >"$work/list1"
		tar -tvzf "$work/out2/$b" >"$work/list2"
		if ! cmp -s "$work/list1" "$work/list2"; then
			echo "  listing: $( (diff "$work/list1" "$work/list2" || true) | grep -c '^[<>]') lines differ; the first:"
			(diff "$work/list1" "$work/list2" || true) | grep '^[<>]' | head -n 6 | sed 's/^/    /'
		else
			echo "  listing: the same members, modes, owners, sizes and times in the same order (the difference is in the compression or the archive's own headers)"
		fi
	fi
done
if [ -n "$keep" ]; then
	echo "check-repro.sh: left $work"
fi
if [ "$status" != 0 ]; then
	echo "check-repro.sh: FAILED: two builds of $commit differ" >&2
	exit 1
fi
echo "check-repro.sh: ok: two builds of $commit are the same bytes"
