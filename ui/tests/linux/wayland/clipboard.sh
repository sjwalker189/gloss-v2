#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Inside the container: the clipboard both ways, and the primary
# selection, between the test app and wl-clipboard.
GLOSS_GUI_SOFT=1 /t/wlinput > /t/wlinput.log 2>&1 &
sleep 2
wl-copy "from outside"
wtype -s 700 -k Tab -M ctrl v -m ctrl
sleep 0.3
tail -1 /t/wlinput.log
wtype -s 500 -M ctrl a -m ctrl "inside" -M ctrl a -m ctrl -M ctrl c -m ctrl
sleep 0.5
echo "paste: $(timeout 3 wl-paste -n)"
echo "primary: $(timeout 3 wl-paste -n --primary)"
