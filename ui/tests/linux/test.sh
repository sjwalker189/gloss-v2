#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Runs gloss/ui/gui's tests on Linux (arm64, or amd64 emulated) in a
# container with the font libraries and the fonts the Linux goldens were
# made with. Usage: ui/tests/linux/test.sh [arm64|amd64] [test flags]
# (GLOSS_GUI_UPDATE=1 remakes the goldens).
set -e
arch=${1:-arm64}
[ $# -gt 0 ] && shift
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../.." && pwd)
# Under $HOME: Docker's VM (colima, Docker Desktop) shares it.
mkdir -p "$HOME/.cache"
out=$(mktemp -d "$HOME/.cache/gloss-linux-test.XXXXXX")
docker build -q --platform "linux/$arch" -t "gloss-fonts:$arch" "$here" >/dev/null
(cd "$root/src" && GLOSS_OS=linux GLOSS_ARCH="$arch" gloss test -c -o "$out/gui.test" ./gloss/ui/gui)
docker run --rm --platform "linux/$arch" -e GLOSS_GUI_UPDATE -v "$root/ui/lib/gui":/pkg -v "$out":/t -w /pkg "gloss-fonts:$arch" /t/gui.test "$@"
rm -rf "$out"
