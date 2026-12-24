#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Inside the container: the test app drawing its own decorations
# (GLOSS_GUI_CSD), floating: its right edge dragged to widen it, its
# title bar dragged to move it, then closed by its close button (run
# with SWAY_EXTRA making it float).
GLOSS_GUI_CSD=1 GLOSS_GUI_SOFT=1 GLOSS_GUI_DEBUG=1 /t/wlinput > /t/csd.log 2>&1 &
sleep 2
grim /t/wayland-csd.png
# Floating, centred: 400×260 at (312, 254). The right edge, then the bar,
# then the close button (where the move left it).
/t/vptr sleep 600 move 709 384 sleep 100 down sleep 100 move 760 384 sleep 100 move 810 384 sleep 200 up sleep 400
sleep 0.5
grim /t/wayland-csd-resized.png
/t/vptr sleep 600 move 450 270 sleep 100 down sleep 100 move 430 250 sleep 100 move 400 220 sleep 200 up sleep 400
sleep 0.5
grim /t/wayland-csd-moved.png
w=$(grep -o "frame [0-9]*×" /t/csd.log | tail -1 | tr -dc 0-9)
[ "$w" -gt 400 ] && echo resized
# The close button, where the move left it.
/t/vptr sleep 600 move 737 222 sleep 100 click sleep 300
sleep 1
grep -c "protocol error" /t/csd.log
tail -1 /t/csd.log
