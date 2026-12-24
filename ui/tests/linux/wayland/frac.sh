#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Inside the container (sway at scale 1.5): the test app drawn at the
# fractional scale, shown at its size by a viewport.
GLOSS_GUI_SOFT=1 GLOSS_GUI_DEBUG=1 /t/wlinput > /t/frac.log 2>&1 &
sleep 3
grim /t/wayland-frac.png
grep -o "frame [0-9]*×[0-9]* pixels, scale [0-9.]*" /t/frac.log | tail -1
