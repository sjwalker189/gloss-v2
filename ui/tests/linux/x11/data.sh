#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Inside the container (Xvfb, no window manager): two test apps side by
# side. A's chip dragged into B's drop zone (XDND, source and target);
# A's selection read as the primary selection; the primary selection
# pasted into B's field by the middle button.
Xvfb :1 -screen 0 1024x768x24 >/dev/null 2>&1 &
export DISPLAY=:1
for i in $(seq 50); do [ -S /tmp/.X11-unix/X1 ] && break; sleep 0.1; done
GLOSS_GUI_SOFT=1 GLOSS_GUI_X11_AT=0,0 /t/wlinput > /t/a.log 2>&1 &
GLOSS_GUI_SOFT=1 GLOSS_GUI_X11_AT=500,0 /t/wlinput > /t/b.log 2>&1 &
sleep 2.5
xdotool mousemove 60 200 sleep 0.2 mousedown 1 sleep 0.2 mousemove 70 205 sleep 0.2 mousemove 90 208 sleep 0.2 mousemove 300 210 sleep 0.2 mousemove 640 210 sleep 0.2 mousemove 650 212 sleep 0.3 mouseup 1
sleep 0.5
grep "dropped:" /t/b.log | tail -1
xdotool mousemove 100 70 click 1 sleep 0.2 type --delay 20 "selected words"
xdotool key ctrl+a
sleep 0.4
echo "primary: $(timeout 3 xclip -o -selection primary)"
printf "from primary" | timeout 3 xclip -selection primary -i -loops 1 &
sleep 0.5
xdotool mousemove 700 70 click 2
sleep 0.5
tail -1 /t/b.log | grep -o "name: [a-z ]*"
