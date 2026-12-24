#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Starts a headless sway, then runs "$@" as its client.
export XDG_RUNTIME_DIR=/tmp/xdg
mkdir -p -m 700 $XDG_RUNTIME_DIR
cat > /tmp/sway.cfg <<CFG
output HEADLESS-1 resolution 1024x768 scale ${SCALE:-1}
default_border none
${SWAY_EXTRA:-}
CFG
WLR_BACKENDS=headless WLR_RENDERER=pixman WLR_LIBINPUT_NO_DEVICES=1 sway -c /tmp/sway.cfg >/tmp/sway.log 2>&1 &
for i in $(seq 100); do [ -S $XDG_RUNTIME_DIR/wayland-1 ] && break; sleep 0.1; done
[ -S $XDG_RUNTIME_DIR/wayland-1 ] || { echo "no sway"; cat /tmp/sway.log; exit 1; }
export WAYLAND_DISPLAY=wayland-1
"$@"
