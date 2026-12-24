#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Inside the container: runs the input test app, types into its field by
# a virtual keyboard, clicks its button twice by a virtual pointer, and
# screenshots it.
GLOSS_GUI_SOFT=1 /t/wlinput > /t/wlinput.log 2>&1 &
sleep 2
# One virtual keyboard, after a pause for the client to take it.
wtype -s 700 -k Tab -s 50 "hello wayland" -M ctrl a -m ctrl -s 50 "Gloss!"
sleep 0.3
/t/vptr sleep 700 move 300 114 sleep 100 click sleep 100 click
sleep 0.5
grim /t/wayland-input.png
tail -1 /t/wlinput.log
