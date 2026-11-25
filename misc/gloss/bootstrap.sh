#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# bootstrap.sh makes a bootstrap toolchain: the Gloss toolchain that
# install.sh builds Gloss with on a machine that has none
# (GLOSS_BOOTSTRAP=dir). It is this checkout's installed toolchain, built
# for the system given (default: this one):
#
#	misc/gloss/bootstrap.sh dir [goos/goarch]
#
# dir gets bin/gloss and pkg/tool/<goos>_<goarch>/{glossc,glossasm,
# glosslink,glosstool}.
set -e
GOROOT=$(cd "$(dirname "$(readlink -f "$0")")/../.." && pwd)
export GOROOT
dir=${1:?usage: bootstrap.sh dir [goos/goarch]}
target=${2:-$("$GOROOT/bin/gloss" env GOHOSTOS)/$("$GOROOT/bin/gloss" env GOHOSTARCH)}
goos=${target%/*}
goarch=${target#*/}
mkdir -p "$dir/bin" "$dir/pkg/tool/${goos}_$goarch"
cd "$GOROOT/src/cmd"
for t in glossc glossc/glossasm glossc/glosslink glossc/glosstool; do
	GOOS=$goos GOARCH=$goarch "$GOROOT/bin/gloss" build -o "$dir/pkg/tool/${goos}_$goarch/$(basename "$t")" "./$t"
done
GOOS=$goos GOARCH=$goarch "$GOROOT/bin/gloss" build -o "$dir/bin/gloss" ./glossc/gloss
echo "bootstrap.sh: a Gloss toolchain for $target in $dir"
