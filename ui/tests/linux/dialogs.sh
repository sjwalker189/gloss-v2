#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Checks Linux's dialogs: file choosers through the desktop portal (a
# stand-in, linux/portal) and an alert drawn by Gloss, answered by keys;
# on sway and on Xvfb, in a container with a D-Bus session.
# Usage: ui/tests/linux/dialogs.sh [arm64|amd64]
set -e
arch=${1:-arm64}
here=$(cd "$(dirname "$0")" && pwd)
out="$HOME/.cache/gloss-dialogs"
mkdir -p "$out"
docker build -q --platform "linux/$arch" -t "gloss-fonts:$arch" "$here" >/dev/null
docker build -q --platform "linux/$arch" --build-arg ARCH="$arch" -t "gloss-wayland:$arch" "$here/wayland" >/dev/null
docker build -q --platform "linux/$arch" --build-arg ARCH="$arch" -t "gloss-atspi:$arch" "$here/atspi" >/dev/null
(cd "$here/portal" && GLOSS_OS=linux GLOSS_ARCH="$arch" gloss build -o "$out/portal" .)
(cd "$here/dialogs" && GLOSS_OS=linux GLOSS_ARCH="$arch" gloss build -o "$out/dialogs" .)
cp "$here/wayland/sway.sh" "$here/wayland/dialogs.sh" "$out/"
cp "$here/x11/dialogs.sh" "$out/dialogs-x11.sh"
want="open: /tmp/picked one.png|save: /tmp/saved.txt|alert: 0|"
for run in "/t/sway.sh /t/dialogs.sh" "/t/dialogs-x11.sh"; do
	got=$(docker run --rm --platform "linux/$arch" -v "$out":/t "gloss-atspi:$arch" dbus-run-session -- $run 2>/dev/null | grep -E "^(open|save|alert):" | tr '\n' '|')
	echo "$got"
	[ "$got" = "$want" ] || { echo FAIL; exit 1; }
done
echo PASS
