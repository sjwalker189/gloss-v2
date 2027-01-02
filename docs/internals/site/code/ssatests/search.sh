#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# search.sh: finds a function in which the pass goes wrong, by its hash
good() { ./ssatests/try.sh "-d=gossahash=v$1"; }
good n || { echo "it is wrong without the pass, too"; exit 1; }
! good y || { echo "it is right with the pass"; exit 1; }
end=
while [ "$(grep triggered said | sort -u | wc -l)" -gt 1 ]; do
	if ! good "0$end"; then
		end=0$end
	elif ! good "1$end"; then
		end=1$end
	else
		echo "it takes two functions, with $end"
		exit 1
	fi
done
grep triggered said | sort -u
