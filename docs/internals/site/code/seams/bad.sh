#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

"$T/glossc" -p main -importcfg importcfg -pack -o 1.a "$1" >said 2>&1 &&
	yours/glossc -p main -importcfg importcfg -pack -o 2.a "$1" >said 2>&1 &&
	! cmp -s 1.a 2.a
