#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# dist.sh packages this checkout's installed toolchain (install.sh's) for
# the machine it was built on, as a release's assets:
#
#	misc/gloss/dist.sh outdir tag
#
# outdir gets gloss-<version>-<goos>-<goarch>.tar.gz (the version is the
# tag, without a bootstrap- prefix), a distribution (the
# committed tree, with bin/gloss and pkg/ built: unpack it anywhere and
# put its bin on PATH), and gloss-bootstrap-<goos>-<goarch>.tar.gz, the
# toolchain alone, for install.sh on a machine with no Gloss
# (fetch-bootstrap.sh).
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
	echo "dist.sh: no toolchain installed for $host (run misc/gloss/install.sh)" >&2
	exit 2
fi
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

# The distribution: what's committed, and the toolchain.
d=$work/gloss
mkdir -p "$d"
(cd "$root" && git archive --format=tar HEAD) | tar -C "$d" -xf -
mkdir -p "$d/bin" "$d/pkg/tool/$host" "$d/pkg/include"
cp "$root/bin/gloss" "$d/bin/"
cp "$root/pkg/tool/$host/"* "$d/pkg/tool/$host/"
cp "$root/pkg/include/"* "$d/pkg/include/"
echo "$tag $(cd "$root" && git rev-parse HEAD)" >"$d/RELEASE"
version=${tag#bootstrap-}
COPYFILE_DISABLE=1 tar --no-xattrs -C "$work" -czf "$out/gloss-$version-$goos-$goarch.tar.gz" gloss

# The bootstrap toolchain.
b=$work/gloss-bootstrap-$goos-$goarch
mkdir -p "$b/bin" "$b/pkg/tool/$host"
cp "$root/bin/gloss" "$b/bin/"
for t in glossc glossasm glosslink glosstool; do
	cp "$root/pkg/tool/$host/$t" "$b/pkg/tool/$host/"
done
COPYFILE_DISABLE=1 tar --no-xattrs -C "$work" -czf "$out/gloss-bootstrap-$goos-$goarch.tar.gz" "gloss-bootstrap-$goos-$goarch"
echo "dist.sh: $out/gloss-$version-$goos-$goarch.tar.gz, $out/gloss-bootstrap-$goos-$goarch.tar.gz"
