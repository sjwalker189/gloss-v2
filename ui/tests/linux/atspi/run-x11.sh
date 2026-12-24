#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Inside the container, in a D-Bus session: the test app on Xvfb, read
# and driven through AT-SPI by atspi/reader.py.
Xvfb :1 -screen 0 1024x768x24 >/dev/null 2>&1 &
export DISPLAY=:1
unset WAYLAND_DISPLAY
for i in $(seq 50); do [ -S /tmp/.X11-unix/X1 ] && break; sleep 0.1; done
GLOSS_GUI_SOFT=1 GLOSS_GUI_DEBUG=1 /t/wlinput > /t/atspi-app.log 2>&1 &
sleep 2
python3 /t/reader.py
sleep 0.5
grep "AT-SPI as" /t/atspi-app.log | sed 's/:1\.[0-9]*/NAME/'
tail -1 /t/atspi-app.log | grep -o "clicks: [0-9]*"
