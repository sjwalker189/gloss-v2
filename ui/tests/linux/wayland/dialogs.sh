#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Inside the container, in a D-Bus session: the dialogs app's file
# choosers answered by the stand-in portal, its alert by keys (Tab to
# the first button, Enter).
/t/portal > /t/portal.log 2>&1 &
sleep 0.5
GLOSS_GUI_SOFT=1 /t/dialogs > /t/dialogs.log 2>&1 &
sleep 3.5
wtype -s 600 -k Tab -s 100 -k Return
sleep 1
cat /t/portal.log
cat /t/dialogs.log
