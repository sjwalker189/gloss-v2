#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Inside the container: cursors from the Xcursor theme (GLOSS_GUI_XCURSOR,
# as on compositors without cursor-shape-v1): the pointer over the text
# field, captured with the cursor.
XCURSOR_THEME=whiteglass GLOSS_GUI_XCURSOR=1 GLOSS_GUI_SOFT=1 GLOSS_GUI_DEBUG=1 /t/wlinput > /t/xcursor.log 2>&1 &
sleep 2
timeout 10 /t/vptr sleep 600 move 300 70 sleep 2000 &
vp=$!
sleep 1.6
timeout 10 grim -c /t/wayland-xcursor.png
wait $vp
grep -o "cursor [a-z-]* from the theme" /t/xcursor.log | sort -u
grep -c "protocol error" /t/xcursor.log
