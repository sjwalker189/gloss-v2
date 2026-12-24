#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Runs a Gloss interface on an X server (Xvfb, in a container, no window
# manager) and checks typing, clicking, the clipboard, the primary
# selection, drag and drop (XDND, between two of them) and an input
# method (a stand-in IBus) reach it; the screenshot is left in
# $HOME/.cache/gloss-x11/x11.png.
# Usage: ui/tests/linux/x11.sh [arm64|amd64]
set -e
arch=${1:-arm64}
here=$(cd "$(dirname "$0")" && pwd)
out="$HOME/.cache/gloss-x11"
mkdir -p "$out"
docker build -q --platform "linux/$arch" -t "gloss-fonts:$arch" "$here" >/dev/null
docker build -q --platform "linux/$arch" --build-arg ARCH="$arch" -t "gloss-x11:$arch" "$here/x11" >/dev/null
docker build -q --platform "linux/$arch" --build-arg ARCH="$arch" -t "gloss-wayland:$arch" "$here/wayland" >/dev/null
docker build -q --platform "linux/$arch" --build-arg ARCH="$arch" -t "gloss-atspi:$arch" "$here/atspi" >/dev/null
(cd "$here/wlinput" && GLOSS_OS=linux GLOSS_ARCH="$arch" gloss build -o "$out/wlinput" .)
(cd "$here/ibus" && GLOSS_OS=linux GLOSS_ARCH="$arch" gloss build -o "$out/ibus" .)
cp "$here/x11/run.sh" "$here/x11/data.sh" "$here/x11/ime.sh" "$out/"
got=$(docker run --rm --platform "linux/$arch" -v "$out":/t "gloss-x11:$arch" /t/run.sh | tr '\n' '|')
echo "$got"
[ "$got" = "paste: Gloss!|name: Gloss! clicks: 2|" ] || { echo FAIL; exit 1; }
data=$(docker run --rm --platform "linux/$arch" -v "$out":/t "gloss-x11:$arch" /t/data.sh | tr '\n' '|')
echo "$data"
[ "$data" = "dropped: from gloss|primary: selected words|name: from primary clicks|" ] || { echo FAIL; exit 1; }
ime=$(docker run --rm --platform "linux/$arch" -v "$out":/t "gloss-atspi:$arch" dbus-run-session -- /t/ime.sh 2>/dev/null | grep -E "^(ibus|cursor|name):" | tr '\n' '|')
echo "$ime"
[ "$ime" = "ibus: FocusIn|ibus: commit 你好|ibus: context for gloss|cursor: told|name: 你好 clicks: 0|" ] || { echo FAIL; exit 1; }
echo PASS
