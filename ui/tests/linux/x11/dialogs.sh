#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Inside the container, in a D-Bus session: the dialogs app on Xvfb, its
# file choosers answered by the stand-in portal, its alert by keys.
Xvfb :1 -screen 0 1024x768x24 >/dev/null 2>&1 &
export DISPLAY=:1
unset WAYLAND_DISPLAY
for i in $(seq 50); do [ -S /tmp/.X11-unix/X1 ] && break; sleep 0.1; done
/t/portal > /t/portal.log 2>&1 &
sleep 0.5
GLOSS_GUI_SOFT=1 /t/dialogs > /t/dialogs.log 2>&1 &
sleep 3.5
xdotool mousemove 100 60 key Tab key Return
sleep 1
cat /t/portal.log
cat /t/dialogs.log
