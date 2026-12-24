#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# pack.sh writes a directory as a release's tarball, the same bytes for
# the same files whoever packs them, wherever and whenever:
#
#	scripts/pack.sh dir stamp out.tar.gz
#
# out.tar.gz gets dir under its own name: members in sorted order, owned
# by 0, with the modes of a umask of 022 and the time of the file stamp
# (the commit's, for a release), and no time in the gzip header. dir's
# files are given those modes and that time. scripts/dist.sh and
# scripts/release-bootstrap.sh -local pack with it.
#
# It fails, and leaves no out.tar.gz, when tar does: the ustar format it
# writes cannot hold a member whose name is over 100 characters with no
# directory to split it at, and a tarball without that file must not be
# taken for the release.
set -e
dir=${1:?usage: pack.sh dir stamp out.tar.gz}
stamp=${2:?usage: pack.sh dir stamp out.tar.gz}
out=${3:?usage: pack.sh dir stamp out.tar.gz}
parent=$(cd "$(dirname "$dir")" && pwd)
name=$(basename "$dir")
case $out in /*) ;; *) out=$(pwd)/$out ;; esac
if [ ! -d "$parent/$name" ] || [ ! -e "$stamp" ]; then
	echo "pack.sh: no directory $dir, or no file $stamp" >&2
	exit 2
fi
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
rm -f "$out"
if tar --version 2>/dev/null | grep -q 'GNU tar'; then
	owner="--owner=0 --group=0 --numeric-owner"
else
	owner="--uid 0 --gid 0 --numeric-owner"
fi
# The modes of a umask of 022, whatever the umask is.
chmod -R u+rwX,go+rX,go-w "$parent/$name"
find "$parent/$name" -type l -exec chmod -h 755 {} + 2>/dev/null || true
find "$parent/$name" -exec touch -h -r "$stamp" {} +
(cd "$parent" && find "$name" -print) >"$work/found"
LC_ALL=C sort "$work/found" >"$work/list"
# (No extended attributes: macOS adds its own, which GNU tar warns about.)
# tar writes a file, not a pipe to gzip: the shell would not see it fail.
if ! (cd "$parent" && COPYFILE_DISABLE=1 tar --no-xattrs --format=ustar $owner --no-recursion -cf "$work/tar" -T "$work/list"); then
	echo "pack.sh: tar failed: $out is not written" >&2
	exit 1
fi
# What was packed is what was listed: every member, once.
tar -tf "$work/tar" | sed 's|/$||' | LC_ALL=C sort >"$work/packed"
if ! cmp -s "$work/list" "$work/packed"; then
	echo "pack.sh: the tarball's members are not $dir's files: $out is not written" >&2
	diff "$work/list" "$work/packed" | sed -n '1,10p' >&2
	exit 1
fi
gzip -n <"$work/tar" >"$work/tar.gz"
mv "$work/tar.gz" "$out"
