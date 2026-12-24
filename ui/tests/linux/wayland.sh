#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Runs a Gloss interface on a headless Wayland compositor (sway, in a
# container) and checks typing and clicking reach it; the screenshot is
# left in $HOME/.cache/gloss-wayland/wayland-input.png.
# Usage: ui/tests/linux/wayland.sh [arm64|amd64]
set -e
arch=${1:-arm64}
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../.." && pwd)
out="$HOME/.cache/gloss-wayland"
mkdir -p "$out"
docker build -q --platform "linux/$arch" -t "gloss-fonts:$arch" "$here" >/dev/null
docker build -q --platform "linux/$arch" --build-arg ARCH="$arch" -t "gloss-wayland:$arch" "$here/wayland" >/dev/null
(cd "$here/wlinput" && GLOSS_OS=linux GLOSS_ARCH="$arch" gloss build -o "$out/wlinput" .)
(cd "$here/vptr" && GLOSS_OS=linux GLOSS_ARCH="$arch" gloss build -o "$out/vptr" .)
(cd "$here/ime" && GLOSS_OS=linux GLOSS_ARCH="$arch" gloss build -o "$out/ime" .)
(cd "$here/dnd" && GLOSS_OS=linux GLOSS_ARCH="$arch" gloss build -o "$out/dndhelper" .)
cp "$here/wayland/sway.sh" "$here/wayland/input.sh" "$here/wayland/clipboard.sh" "$here/wayland/ime.sh" "$here/wayland/vulkan.sh" "$here/wayland/dnd.sh" "$here/wayland/csd.sh" "$here/wayland/frac.sh" "$here/wayland/xcursor.sh" "$out/"
got=$(docker run --rm --platform "linux/$arch" -v "$out":/t "gloss-wayland:$arch" /t/sway.sh /t/input.sh | tail -1)
echo "$got"
[ "$got" = "name: Gloss! clicks: 2" ] || { echo "FAIL"; exit 1; }
clip=$(docker run --rm --platform "linux/$arch" -v "$out":/t "gloss-wayland:$arch" /t/sway.sh /t/clipboard.sh | tr '\n' '|')
echo "$clip"
[ "$clip" = "name: from outside clicks: 0|paste: inside|primary: inside|" ] || { echo "FAIL"; exit 1; }
ime=$(docker run --rm --platform "linux/$arch" -v "$out":/t "gloss-wayland:$arch" /t/sway.sh /t/ime.sh | tr '\n' '|')
echo "$ime"
[ "$ime" = "ime: active|name: 日本x clicks: 0|" ] || { echo "FAIL"; exit 1; }
vk=$(docker run --rm --platform "linux/$arch" -v "$out":/t "gloss-wayland:$arch" /t/sway.sh /t/vulkan.sh | tr '\n' '|')
echo "$vk"
[ "$vk" = "Vulkan on llvmpipe|framed|" ] || { echo "FAIL"; exit 1; }
dnd=$(docker run --rm --platform "linux/$arch" -v "$out":/t "gloss-wayland:$arch" /t/sway.sh /t/dnd.sh | tr '\n' '|')
echo "$dnd"
[ "$dnd" = "dropped: hello from dnd|dropped: /tmp/dropped file.txt|received: from gloss|" ] || { echo "FAIL"; exit 1; }
csd=$(docker run --rm --platform "linux/$arch" -e SWAY_EXTRA='for_window [app_id="gloss"] floating enable' -v "$out":/t "gloss-wayland:$arch" /t/sway.sh /t/csd.sh | tr '\n' '|')
echo "$csd"
[ "$csd" = "resized|0|<nil>|" ] || { echo "FAIL"; exit 1; }
frac=$(docker run --rm --platform "linux/$arch" -e SCALE=1.5 -v "$out":/t "gloss-wayland:$arch" /t/sway.sh /t/frac.sh)
echo "$frac"
[ "$frac" = "frame 1023×768 pixels, scale 1.5" ] || { echo "FAIL"; exit 1; }
xc=$(docker run --rm --platform "linux/$arch" -v "$out":/t "gloss-wayland:$arch" /t/sway.sh /t/xcursor.sh | tr '\n' '|')
echo "$xc"
[ "$xc" = "cursor default from the theme|cursor text from the theme|0|" ] || { echo "FAIL"; exit 1; }
echo PASS
