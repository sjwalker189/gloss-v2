#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Inside the container: an input method (linux/ime) composes and commits
# text into the test app's field, while a virtual keyboard holds the
# focus there.
GLOSS_GUI_SOFT=1 /t/wlinput > /t/wlinput.log 2>&1 &
sleep 2
/t/ime > /t/ime.log 2>&1 &
wtype -s 500 -k Tab -s 3000 x
sleep 0.3
cat /t/ime.log
tail -1 /t/wlinput.log
