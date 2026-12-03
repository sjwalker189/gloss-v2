#!/usr/bin/env bash
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# compiletime.sh compares how long the tree's toolchain takes to build the
# compiler with how long an earlier toolchain (a bootstrap release) takes
# to build the same sources: both compile, assemble and link this tree's
# cmd/glossc and everything it imports, from scratch (-a).
#
#	misc/gloss/compiletime.sh [-max ratio] [-runs n] bootstrap-dir
#
# The runs alternate between the two toolchains, so drift in the
# machine's speed shows up in both. It prints the fastest run of each and
# their ratio, and fails when the tree's toolchain is more than -max
# (default 1.10, so 10%) slower. bootstrap-dir is a toolchain as
# install.sh takes it (misc/gloss/fetch-bootstrap.sh prints one).
set -euo pipefail
max=1.10
runs=3
while [ $# -gt 1 ]; do
	case $1 in
	-max) max=$2; shift 2 ;;
	-runs) runs=$2; shift 2 ;;
	*) break ;;
	esac
done
if [ $# -ne 1 ]; then
	echo "usage: compiletime.sh [-max ratio] [-runs n] bootstrap-dir" >&2
	exit 2
fi
boot=$(cd "$1" && pwd)
root=$(cd "$(dirname "$(readlink -f "$0")")/../.." && pwd)
unset GLOSSOS GLOSSARCH GOOS GOARCH GOFLAGS
host=$("$root/bin/gloss" env GOHOSTOS)_$("$root/bin/gloss" env GOHOSTARCH)
for d in "$root" "$boot"; do
	if [ ! -x "$d/bin/gloss" ] || [ ! -x "$d/pkg/tool/$host/glossc" ]; then
		echo "compiletime.sh: no toolchain in $d (bin/gloss, pkg/tool/$host/glossc)" >&2
		exit 2
	fi
done
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

# A root for each toolchain: this tree's sources with that toolchain's
# tools, as install.sh's stages have them.
for name in new old; do
	if [ $name = new ]; then from=$root; else from=$boot; fi
	r=$work/$name
	mkdir -p "$r/bin" "$r/pkg/tool/$host"
	ln -s "$root/src" "$r/src"
	ln -s "$root/pkg/include" "$r/pkg/include"
	cp "$from/bin/gloss" "$r/bin/gloss"
	for t in glossc glossasm glosslink; do
		cp "$from/pkg/tool/$host/$t" "$r/pkg/tool/$host/$t"
	done
done

# now: the time in seconds, to the millisecond where the shell or perl
# can tell it.
now() {
	if [ -n "${EPOCHREALTIME:-}" ]; then
		echo "$EPOCHREALTIME"
	elif command -v perl >/dev/null 2>&1; then
		perl -MTime::HiRes=time -e 'printf "%.3f\n", time'
	else
		date +%s
	fi
}

# build name: one build of cmd/glossc with that root's toolchain; prints
# the seconds it took.
build() {
	r=$work/$1
	rm -rf "$work/cache-$1"
	start=$(now)
	(cd "$work" && GLOSSROOT=$r GOROOT=$r GLOSSCACHE=$work/cache-$1 \
		"$r/bin/gloss" build -a -trimpath -o "$work/glossc-$1" cmd/glossc) >&2
	end=$(now)
	echo "$start $end" | awk '{printf "%.2f\n", $2 - $1}'
}

# least a b: the smaller of a and b, a being "" before the first run.
least() {
	if [ -z "$1" ]; then
		echo "$2"
	else
		awk -v a="$1" -v b="$2" 'BEGIN { print (b + 0 < a + 0) ? b : a }'
	fi
}

best_new=
best_old=
for i in $(seq "$runs"); do
	for name in old new; do
		t=$(build $name)
		echo "run $i $name: ${t}s" >&2
		if [ $name = new ]; then
			best_new=$(least "$best_new" "$t")
		else
			best_old=$(least "$best_old" "$t")
		fi
	done
done
ratio=$(echo "$best_new $best_old" | awk '{printf "%.3f", $1 / $2}')
echo "build cmd/glossc: tree ${best_new}s, bootstrap ${best_old}s, ratio $ratio (max $max)"
if awk -v r="$ratio" -v m="$max" 'BEGIN { exit !(r > m) }'; then
	echo "compiletime.sh: the tree's toolchain is more than $max times slower than the bootstrap's" >&2
	exit 1
fi
