#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# try.sh FLAG...: compiles the program with ./glossc and these flags, and
# runs it. Status 0 if it prints what is in the file "right"
./glossc -p main -importcfg importcfg -pack -o try.a "$@" \
	ssatests/shapes.gl >said 2>&1 &&
	"$T/glosslink" -importcfg importcfg -o try try.a &&
	./try >got 2>&1 && cmp -s got right
