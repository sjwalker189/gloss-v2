#!/usr/bin/env bash
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# compiletime.sh compares how long the tree's toolchain takes to build the
# compiler with how long an earlier toolchain (a bootstrap release) takes
# to build the same sources: both compile, assemble and link this tree's
# cmd/glossc and everything it imports, from scratch (-a).
#
#	misc/gloss/compiletime.sh [-max ratio] [-spent ratio] [-runs n] bootstrap-dir
#
# The runs alternate between the two toolchains, so drift in the
# machine's speed shows up in both. It measures CPU time (user and
# system, of the build and every tool it runs), which a busy machine
# changes less than the time on the clock; it prints the least of each
# toolchain's runs and their ratio, and fails when the ratio times
# -spent (default 1) is more than -max (default 1.10, so 10%).
# misc/gloss/perfgate.sh runs it with the anchor's numbers.
# bootstrap-dir is a toolchain as install.sh takes it
# (misc/gloss/fetch-bootstrap.sh prints one).
set -euo pipefail
max=1.10
spent=1
runs=3
while [ $# -gt 1 ]; do
	case $1 in
	-max) max=$2; shift 2 ;;
	-spent) spent=$2; shift 2 ;;
	-runs) runs=$2; shift 2 ;;
	*) break ;;
	esac
done
if [ $# -ne 1 ]; then
	echo "usage: compiletime.sh [-max ratio] [-spent ratio] [-runs n] bootstrap-dir" >&2
	exit 2
fi
boot=$(cd "$1" && pwd)
here=$(cd "$(dirname "$(readlink -f "$0")")" && pwd)
. "$here/layout.sh"
unset GLOSS_OS GLOSS_ARCH
unset GLOSSOS GLOSSARCH # (the release's names for them, until the anchor is a release that reads GLOSS_OS)
host=$("$root/bin/gloss" env GLOSS_HOST_OS)_$("$root/bin/gloss" env GLOSS_HOST_ARCH)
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
	for m in $members; do
		ln -s "$root/$m" "$r/$m"
	done
	ln -s "$root/pkg/include" "$r/pkg/include"
	cp "$from/bin/gloss" "$r/bin/gloss"
	for t in glossc glossasm glosslink; do
		cp "$from/pkg/tool/$host/$t" "$r/pkg/tool/$host/$t"
	done
done

# A release from before the tree was a workspace of projects reads a tree
# with everything in src, and no other: it gets this tree's sources laid
# out so. The packages are the same directories, linked; the toolchain's
# programs are copied, their relative imports written as that layout has
# them (import "../../lib/build" is "../build" there).
if [ "$layout" = projects ] && ! GLOSS_ROOT=$work/old GLOSSROOT=$work/old "$work/old/bin/gloss" env GLOSS_ROOT >/dev/null 2>&1; then
	r=$work/old
	for m in $members; do
		rm "$r/$m"
	done
	mkdir -p "$r/src/gloss" "$r/src/cmd/glossc"
	ln -s "$root/std/lib" "$r/src/gloss/std"
	ln -s "$root/prelude/lib" "$r/src/gloss/core"
	ln -s "$root/sys/lib" "$r/src/gloss/sys"
	ln -s "$root/ui/lib" "$r/src/gloss/ui"
	ln -s "$root/runtime/lib" "$r/src/runtime"
	for d in "$root"/runtime/lib/*/; do
		n=$(basename "$d")
		case $n in
		cgo | secret | testdata) ;;
		*) ln -s "$root/runtime/lib/$n" "$r/src/$n" ;;
		esac
	done
	printf 'compiler/lib\tsrc/cmd/glossc\n' >"$work/srcmap"
	for d in "$root"/compiler/lib/*/; do
		n=$(basename "$d")
		ln -s "$root/compiler/lib/$n" "$r/src/cmd/glossc/$n"
	done
	for d in "$root"/compiler/bin/*/; do
		n=$(basename "$d")
		if [ "$n" = glossc ]; then
			printf 'compiler/bin/glossc\tsrc/cmd/glossc\tcopy\n' >>"$work/srcmap"
		else
			printf 'compiler/bin/%s\tsrc/cmd/glossc/%s\tcopy\n' "$n" "$n" >>"$work/srcmap"
		fi
	done
	python3 "$here/relimports.py" copy "$work/srcmap" "$root" "$r"
fi

# build name: one build of cmd/glossc with that root's toolchain; prints
# the CPU seconds and the seconds on the clock it took.
build() {
	r=$work/$1
	rm -rf "$work/cache-$1"
	TIMEFORMAT='%U %S %R'
	# (The release's gloss may read the earlier names, GLOSSROOT and
	# GLOSSCACHE: both are set until the anchor is a release that reads
	# GLOSS_ROOT.)
	if ! { time (cd "$work" && GLOSS_ROOT=$r GLOSS_CACHE=$work/cache-$1 GLOSSROOT=$r GLOSSCACHE=$work/cache-$1 \
		"$r/bin/gloss" build -a -trimpath -o "$work/glossc-$1" cmd/glossc >&2); } 2>"$work/time-$1"; then
		cat "$work/time-$1" >&2
		echo "compiletime.sh: the $1 toolchain didn't build cmd/glossc" >&2
		kill $$
	fi
	tail -n 1 "$work/time-$1" | awk '{printf "%.2f %.2f\n", $1 + $2, $3}'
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
		read -r cpu wall <<<"$(build $name)"
		echo "run $i $name: ${cpu}s CPU, ${wall}s" >&2
		if [ $name = new ]; then
			best_new=$(least "$best_new" "$cpu")
		else
			best_old=$(least "$best_old" "$cpu")
		fi
	done
done
ratio=$(echo "$best_new $best_old" | awk '{printf "%.3f", $1 / $2}')
total=$(echo "$ratio $spent" | awk '{printf "%.3f", $1 * $2}')
echo "build cmd/glossc: tree ${best_new}s CPU, bootstrap ${best_old}s CPU, ratio $ratio, with spent $spent: $total (max $max)"
if awk -v r="$total" -v m="$max" 'BEGIN { exit !(r > m) }'; then
	echo "compiletime.sh: the tree's toolchain compiles more than $max times slower than the anchor" >&2
	exit 1
fi
