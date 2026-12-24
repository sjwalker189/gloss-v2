#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Inside the container: the test app on Xvfb (no window manager: its
# window at the top left), typed into and clicked by xdotool, its
# clipboard read and written by xclip.
Xvfb :1 -screen 0 1024x768x24 >/dev/null 2>&1 &
export DISPLAY=:1
for i in $(seq 50); do [ -S /tmp/.X11-unix/X1 ] && break; sleep 0.1; done
GLOSS_GUI_SOFT=1 /t/wlinput > /t/x11.log 2>&1 &
sleep 2
xdotool mousemove 100 30
xdotool key Tab
xdotool type --delay 20 "hello x11"
xdotool key ctrl+a
xdotool type --delay 20 "Gloss!"
xdotool key ctrl+a ctrl+c
sleep 0.3
echo "paste: $(timeout 3 xclip -o -selection clipboard)"
xdotool mousemove 200 114 click 1 click 1
sleep 0.5
import -window root /t/x11.png 2>/dev/null
tail -1 /t/x11.log
