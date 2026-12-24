#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Inside the container: drags between the test app (left half) and the
# dnd helper (right half), by a virtual pointer: text and a file into the
# app, then the app's chip out to the helper.
for mode in text files; do
	GLOSS_GUI_SOFT=1 /t/wlinput > /t/dnd-app.log 2>&1 &
	app=$!
	sleep 1.5
	/t/dndhelper $mode > /t/dnd-helper.log 2>&1 &
	helper=$!
	sleep 1.5
	/t/vptr sleep 600 move 700 150 sleep 100 down sleep 100 move 700 400 sleep 50 move 500 420 sleep 50 move 300 420 sleep 100 move 310 425 sleep 100 up sleep 300
	sleep 0.5
	grep "dropped:" /t/dnd-app.log | tail -1
	kill $app $helper
	sleep 0.5
done
# Out: the chip (at the app's left) onto the helper.
GLOSS_GUI_SOFT=1 /t/wlinput > /t/dnd-app.log 2>&1 &
sleep 1.5
/t/dndhelper text > /t/dnd-helper.log 2>&1 &
sleep 1.5
/t/vptr sleep 600 move 60 220 sleep 100 down sleep 100 move 70 225 sleep 50 move 90 230 sleep 50 move 300 300 sleep 50 move 700 150 sleep 100 move 710 155 sleep 100 up sleep 500
sleep 0.5
grep "received:" /t/dnd-helper.log | tail -1
