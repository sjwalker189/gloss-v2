#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# dist.sh packages this checkout's installed toolchain (install.sh's) for
# the machine it was built on, as a release's assets:
#
#	scripts/dist.sh outdir tag
#
# outdir gets gloss-<version>-<goos>-<goarch>.tar.gz (the version is the
# tag, without a bootstrap- prefix), a distribution (the
# committed tree, with bin/gloss and pkg/ built: unpack it anywhere and
# put its bin on PATH), and gloss-bootstrap-<goos>-<goarch>.tar.gz, the
# toolchain alone, for install.sh on a machine with no Gloss
# (fetch-bootstrap.sh). Both hold the licence: LICENSE, PATENTS and
# NOTICE.
#
# The tarballs are the same bytes whenever they are made from the same
# files on the same system: members in sorted order, owned by 0, with
# the modes of a umask of 022 and the commit's time, and no time in the
# gzip header. (scripts/check-repro.sh builds twice and compares; the
# programs themselves are the same bytes only when built with
# scripts/install.sh -release.)
set -e
here=$(cd "$(dirname "$(readlink -f "$0")")" && pwd)
. "$here/layout.sh"
out=${1:?usage: dist.sh outdir tag}
tag=${2:?usage: dist.sh outdir tag}
mkdir -p "$out"
out=$(cd "$out" && pwd)
goos=$("$root/bin/gloss" env GLOSS_HOST_OS)
goarch=$("$root/bin/gloss" env GLOSS_HOST_ARCH)
host=${goos}_$goarch
if [ ! -x "$root/pkg/tool/$host/glossc" ]; then
	echo "dist.sh: no toolchain installed for $host (run scripts/install.sh)" >&2
	exit 2
fi
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
if strings -a "$root/bin/gloss" | grep -q "^$root/"; then
	echo "dist.sh: warning: bin/gloss names this directory ($root): it was not built with scripts/install.sh -release, and another build of this commit will not be the same bytes" >&2
fi

# pack dir file writes $work/dir to $out/file: the same bytes for the
# same files, whoever packs them, wherever and whenever.
if tar --version 2>/dev/null | grep -q 'GNU tar'; then
	owner="--owner=0 --group=0 --numeric-owner"
else
	owner="--uid 0 --gid 0 --numeric-owner"
fi
pack() {
	# The modes of a umask of 022, whatever the umask is; the time of
	# the commit (which git archive gave the first file it wrote).
	chmod -R u+rwX,go+rX,go-w "$work/$1"
	find "$work/$1" -type l -exec chmod -h 755 {} + 2>/dev/null || true
	find "$work/$1" -exec touch -h -r "$work/stamp" {} +
	(cd "$work" && find "$1" -print | LC_ALL=C sort >"$work/list")
	# (No extended attributes: macOS adds its own, which GNU tar warns about.)
	(cd "$work" && COPYFILE_DISABLE=1 tar --no-xattrs --format=ustar $owner --no-recursion -cf - -T "$work/list") | gzip -n >"$out/$2"
}

# The distribution: what's committed, and the toolchain.
d=$work/gloss
mkdir -p "$d"
(cd "$root" && git archive --format=tar HEAD) | tar -C "$d" -xf -
mkdir -p "$d/bin" "$d/pkg/tool/$host" "$d/pkg/include"
cp "$root/bin/gloss" "$d/bin/"
cp "$root/pkg/tool/$host/"* "$d/pkg/tool/$host/"
cp "$root/pkg/include/"* "$d/pkg/include/"
echo "$tag $(cd "$root" && git rev-parse HEAD)" >"$d/RELEASE"
cp -p "$d/LICENSE" "$work/stamp"
version=${tag#bootstrap-}
pack gloss "gloss-$version-$goos-$goarch.tar.gz"

# The bootstrap toolchain.
b=$work/gloss-bootstrap-$goos-$goarch
mkdir -p "$b/bin" "$b/pkg/tool/$host"
cp "$root/bin/gloss" "$b/bin/"
for t in glossc glossasm glosslink glosstool; do
	cp "$root/pkg/tool/$host/$t" "$b/pkg/tool/$host/"
done
# (The licence goes with the programs: the BSD licence asks that
# binaries carry it.)
cp "$d/LICENSE" "$d/PATENTS" "$d/NOTICE" "$b/"
pack "gloss-bootstrap-$goos-$goarch" "gloss-bootstrap-$goos-$goarch.tar.gz"
echo "dist.sh: $out/gloss-$version-$goos-$goarch.tar.gz, $out/gloss-bootstrap-$goos-$goarch.tar.gz"
