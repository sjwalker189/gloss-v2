#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# bootstrap.sh makes a bootstrap toolchain: the Gloss toolchain that
# install.sh builds Gloss with on a machine that has none
# (GLOSS_BOOTSTRAP=dir). It is this checkout's installed toolchain, built
# for the system given (default: this one):
#
#	scripts/bootstrap.sh dir [goos/goarch]
#
# dir gets bin/gloss and pkg/tool/<goos>_<goarch>/{glossc,glossasm,
# glosslink,glosstool}, built with -trimpath: they are for other
# machines, and do not say where this checkout is.
set -e
here=$(cd "$(dirname "$(readlink -f "$0")")" && pwd)
. "$here/layout.sh"
dir=${1:?usage: bootstrap.sh dir [goos/goarch]}
target=${2:-$("$root/bin/gloss" env GLOSS_HOST_OS)/$("$root/bin/gloss" env GLOSS_HOST_ARCH)}
goos=${target%/*}
goarch=${target#*/}
mkdir -p "$dir/bin" "$dir/pkg/tool/${goos}_$goarch"
dir=$(cd "$dir" && pwd)
for t in glossc glossasm glosslink glosstool; do
	(cd "$(tooldir "$t")" && GLOSS_OS=$goos GLOSS_ARCH=$goarch "$root/bin/gloss" build -trimpath -o "$dir/pkg/tool/${goos}_$goarch/$t" .)
done
(cd "$(tooldir gloss)" && GLOSS_OS=$goos GLOSS_ARCH=$goarch "$root/bin/gloss" build -trimpath -o "$dir/bin/gloss" .)
echo "bootstrap.sh: a Gloss toolchain for $target in $dir"
