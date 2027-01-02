#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# which.sh FUNC: the passes that have to be off to make the program
# right. FUNC is any function of the program
passes() {
	GLOSS_SSAFUNC=$1+ ./glossc -p main -importcfg importcfg \
		-o all.o $2 ssatests/shapes.gl |
		sed -n 's/^  pass \(.*\) begin$/\1/p' | tr ' ' _
}
good() { # with these passes off
	./ssatests/try.sh "-d=ssa/~^($(echo $* | tr ' ' '|'))\$/off"
}
search() ( # among those of $1, while those of $2 are off as well
	off=$2
	set -- $1
	if [ $# = 1 ]; then
		echo "$1"
		exit
	fi
	n=$(($# / 2)) one= two=
	for p; do
		if [ $n -gt 0 ]; then one="$one $p"; else two="$two $p"; fi
		n=$((n - 1))
	done
	if good $one $off; then
		search "$one" "$off"
	elif good $two $off; then
		search "$two" "$off"
	else
		found=$(search "$one" "$two $off")
		echo "$found"
		search "$two" "$found $off"
	fi
)
passes "$1" -N >required
optional=$(passes "$1" | grep -vxFf required)
good $optional || { echo "it is wrong without them all, too"; exit 1; }
search "$optional" ""
