#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Reads a Gloss interface through AT-SPI2 as a screen reader does (pyatspi
# in a container, the app on a headless sway, then on Xvfb, in a D-Bus
# session): its
# tree, a press by its action, and a focus event.
# Usage: ui/tests/linux/atspi.sh [arm64|amd64]
set -e
arch=${1:-arm64}
here=$(cd "$(dirname "$0")" && pwd)
out="$HOME/.cache/gloss-atspi"
mkdir -p "$out"
docker build -q --platform "linux/$arch" -t "gloss-fonts:$arch" "$here" >/dev/null
docker build -q --platform "linux/$arch" --build-arg ARCH="$arch" -t "gloss-wayland:$arch" "$here/wayland" >/dev/null
docker build -q --platform "linux/$arch" --build-arg ARCH="$arch" -t "gloss-atspi:$arch" "$here/atspi" >/dev/null
(cd "$here/wlinput" && GLOSS_OS=linux GLOSS_ARCH="$arch" gloss build -o "$out/wlinput" .)
cp "$here/wayland/sway.sh" "$here/atspi/run.sh" "$here/atspi/run-x11.sh" "$here/atspi/reader.py" "$out/"
check() {
	echo "$1"
	echo "$1" | grep -q "button 'go'" && echo "$1" | grep -q "^pressed" && echo "$1" | grep -q "focus events: \[\"entry 'name'\"\]" && echo "$1" | grep -q "clicks: 1" || { echo FAIL; exit 1; }
}
echo "Wayland:"
check "$(docker run --rm --platform "linux/$arch" -v "$out":/t "gloss-atspi:$arch" dbus-run-session -- /t/sway.sh /t/run.sh 2>/dev/null | grep -v "SpiRegistry")"
echo "X11:"
check "$(docker run --rm --platform "linux/$arch" -v "$out":/t "gloss-atspi:$arch" dbus-run-session -- /t/run-x11.sh 2>/dev/null | grep -v "SpiRegistry")"
echo PASS
