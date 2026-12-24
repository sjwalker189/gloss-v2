#!/usr/bin/env bash
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# report-size.sh prints how big what the tree's toolchain builds is, and
# what building it takes: the size of hello world and of the toolchain's
# five programs, and the CPU time and peak memory of building the
# compiler from scratch and of building hello world.
#
#	scripts/report-size.sh          # the tree's toolchain
#	scripts/report-size.sh -pin     # and the pinned release's, with ratios
#	scripts/report-size.sh dir      # and the toolchain in dir's
#
# It is a report, not a gate: it fails only when something does not
# build. CI prints it, so that a jump shows in the log of the push that
# made it; nothing compares the numbers with a limit.
#
# Everything is built from this tree's sources with -trimpath (so the
# sizes do not depend on where the checkout is), into a cache of its
# own:
#
#   - "build cmd/glossc" is gloss build -a -trimpath cmd/glossc: the
#     compiler and all it imports, compiled, assembled and linked from
#     nothing, as scripts/compiletime.sh times it;
#   - "build hello" is the same for docs/byexample/examples/hello-world:
#     the runtime and what fmt imports, from nothing;
#   - CPU is user and system time of the build and every tool it ran;
#   - peak RSS is that of the largest single process (the compiler, on
#     its largest package; or the linker), as /usr/bin/time reports it.
#     Where there is no /usr/bin/time (Debian without the "time"
#     package) it prints "-".
#
# The other toolchain is run on this tree's sources too, as
# compiletime.sh runs it. One that does not trim paths (a release from
# before -trimpath was whole) builds programs a little larger for it.
# One run each: CPU time moves by a few percent between runs, sizes
# and (nearly) peak memory do not.
set -euo pipefail
here=$(cd "$(dirname "$(readlink -f "$0")")" && pwd)
. "$here/layout.sh"
unset GLOSS_OS GLOSS_ARCH
other=
othername=
case ${1:-} in
"") ;;
-pin)
	othername=$(sed -n 's/^pin=//p' "$here/bootstrap.sums")
	other=$("$here/fetch-bootstrap.sh")
	;;
-*)
	echo "usage: report-size.sh [-pin | toolchain-dir]" >&2
	exit 2
	;;
*)
	other=$(cd "$1" && pwd)
	othername=$(basename "$other")
	;;
esac
host=$("$root/bin/gloss" env GLOSS_HOST_OS)_$("$root/bin/gloss" env GLOSS_HOST_ARCH)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

timer=
if /usr/bin/time -l true >/dev/null 2>&1; then
	timer=bsd
elif /usr/bin/time -v true >/dev/null 2>&1; then
	timer=gnu
fi

# measure name command...: runs the command; leaves its CPU seconds in
# $work/name.cpu and its peak RSS, in MB, in $work/name.rss.
measure() {
	local name=$1
	shift
	local ok=0
	TIMEFORMAT='%U %S'
	case $timer in
	bsd) { time /usr/bin/time -l "$@" >"$work/$name.out" 2>"$work/$name.time"; } 2>"$work/$name.cpu0" || ok=1 ;;
	gnu) { time /usr/bin/time -v "$@" >"$work/$name.out" 2>"$work/$name.time"; } 2>"$work/$name.cpu0" || ok=1 ;;
	*) { time "$@" >"$work/$name.out" 2>"$work/$name.time"; } 2>"$work/$name.cpu0" || ok=1 ;;
	esac
	if [ $ok != 0 ]; then
		cat "$work/$name.out" "$work/$name.time" >&2
		echo "report-size.sh: failed: $*" >&2
		exit 1
	fi
	tail -n 1 "$work/$name.cpu0" | awk '{printf "%.1f\n", $1 + $2}' >"$work/$name.cpu"
	case $timer in
	bsd) awk '/maximum resident set size/ {printf "%.0f\n", $1 / 1048576}' "$work/$name.time" >"$work/$name.rss" ;;
	gnu) awk -F: '/Maximum resident set size/ {printf "%.0f\n", $2 / 1024}' "$work/$name.time" >"$work/$name.rss" ;;
	*) echo - >"$work/$name.rss" ;;
	esac
}

# run which from: builds everything with the toolchain in from, on this
# tree's sources, and leaves the numbers in $work/which.*.
run() {
	local which=$1 from=$2 r=$work/$1
	# A root for the toolchain: this tree's sources with its tools, as
	# install.sh's stages have them.
	mkdir -p "$r/bin" "$r/pkg/tool/$host" "$r/out"
	for m in $members; do
		ln -s "$root/$m" "$r/$m"
	done
	ln -s "$root/pkg/include" "$r/pkg/include"
	cp "$from/bin/gloss" "$r/bin/gloss"
	for t in glossc glossasm glosslink; do
		cp "$from/pkg/tool/$host/$t" "$r/pkg/tool/$host/$t"
	done
	export GLOSS_ROOT=$r GLOSS_CACHE=$work/cache-$which
	measure "$which.glossc" "$r/bin/gloss" build -a -trimpath -o "$r/out/glossc" cmd/glossc
	for t in glossasm glosslink glosstool gloss; do
		(cd "$r/compiler/bin/$t" && "$r/bin/gloss" build -trimpath -o "$r/out/$t" .)
	done
	mkdir -p "$r/src"
	cp -R "$examples/hello-world" "$r/src/hello-world"
	(cd "$r/src/hello-world" && measure "$which.hello" "$r/bin/gloss" build -a -trimpath -o "$r/out/hello" .)
	[ "$("$r/out/hello")" = "hello world" ] || {
		echo "report-size.sh: the $which toolchain's hello world does not say hello world" >&2
		exit 1
	}
	for t in hello gloss glossc glossasm glosslink glosstool; do
		wc -c <"$r/out/$t" | tr -d ' ' >"$work/$which.size.$t"
	done
	unset GLOSS_ROOT GLOSS_CACHE
}
run tree "$root"
if [ -n "$other" ]; then
	if [ ! -x "$other/bin/gloss" ] || [ ! -x "$other/pkg/tool/$host/glossc" ]; then
		echo "report-size.sh: no toolchain in $other (bin/gloss, pkg/tool/$host/glossc)" >&2
		exit 2
	fi
	run other "$other"
fi

# row label file: one line of the table.
row() {
	local a b
	a=$(cat "$work/tree.$2")
	if [ -z "$other" ]; then
		printf '%-34s %12s\n' "$1" "$a"
		return
	fi
	b=$(cat "$work/other.$2")
	printf '%-34s %12s %12s %7s\n' "$1" "$a" "$b" "$(awk -v a="$a" -v b="$b" 'BEGIN { if (a + 0 > 0 && b + 0 > 0) printf "%.3f", a / b; else print "-" }')"
}
commit=$(cd "$root" && git rev-parse --short=10 HEAD 2>/dev/null || echo unknown)
echo "report-size.sh: ${host%_*}/${host#*_} at $commit$([ -n "$other" ] && echo ", against $othername")"
if [ -z "$other" ]; then
	printf '%-34s %12s\n' "" tree
else
	printf '%-34s %12s %12s %7s\n' "" tree other ratio
fi
row "hello world, bytes" size.hello
for t in gloss glossc glossasm glosslink glosstool; do
	row "$t, bytes" "size.$t"
done
row "build cmd/glossc, CPU seconds" glossc.cpu
row "build cmd/glossc, peak RSS MB" glossc.rss
row "build hello, CPU seconds" hello.cpu
row "build hello, peak RSS MB" hello.rss
