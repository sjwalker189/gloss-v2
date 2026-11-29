#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# smoke.sh checks a distribution (dist.sh's) works where it's unpacked:
# its gloss, with no GOROOT set, says its version, builds and runs a
# program, and runs a package's tests.
#
#	misc/gloss/smoke.sh gloss-<tag>-<goos>-<goarch>.tar.gz
set -e
tarball=$(cd "$(dirname "$1")" && pwd)/$(basename "$1")
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
tar -C "$work" -xzf "$tarball"
unset GOROOT GOOS GOARCH GOFLAGS GOPATH
export GOPATH="$work/path" GOCACHE="$work/cache" HOME="$work"
gloss=$work/gloss/bin/gloss
"$gloss" version
mkdir "$work/hello"
cat >"$work/hello/main.gl" <<'GL'
package main

import "fmt"

fn main() {
	val greet = (who string) => "hello, " + who
	fmt.println(greet("gloss"))
}
GL
cd "$work/hello"
got=$("$gloss" run main.gl)
[ "$got" = "hello, gloss" ] || { echo "smoke.sh: hello printed \"$got\"" >&2; exit 1; }
echo "smoke.sh: hello ok"
(cd "$work/gloss/src" && "$gloss" test ./gloss/std/strings ./gloss/std/json)
echo "smoke.sh: ok"
