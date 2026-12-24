#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Inside the container, in a D-Bus session: the test app on Xvfb, typed
# into through the stand-in IBus (linux/ibus), which composes "nihao"
# and commits 你好 on space.
Xvfb :1 -screen 0 1024x768x24 >/dev/null 2>&1 &
export DISPLAY=:1
unset WAYLAND_DISPLAY
for i in $(seq 50); do [ -S /tmp/.X11-unix/X1 ] && break; sleep 0.1; done
export IBUS_ADDRESS="$DBUS_SESSION_BUS_ADDRESS"
/t/ibus > /t/ibus.log 2>&1 &
sleep 0.5
GLOSS_GUI_SOFT=1 /t/wlinput > /t/ime.log 2>&1 &
sleep 2
xdotool mousemove 100 30 key Tab
xdotool type --delay 30 "nihao"
sleep 0.3
xdotool key space
sleep 0.5
grep -E "^ibus: (context|FocusIn|commit)" /t/ibus.log | sort -u
grep -q "^ibus: cursor [1-9]" /t/ibus.log && echo "cursor: told"
tail -1 /t/ime.log
