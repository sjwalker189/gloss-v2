#!/usr/bin/env bash
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# runtime.sh compares how fast programs built from this tree run with how
# fast the same programs run built by an earlier release: the benchmarks
# of misc/gloss/perf (glbench: the language; stdbench: the standard
# library), compiled by the tree's toolchain with the tree's library, and
# by the release's toolchain with the library of the release's commit
# (taken from git: commit is the release's tag, fetched if the checkout
# doesn't have it, or any commit it does have).
#
#	misc/gloss/runtime.sh [-max ratio] [-each ratio] [-allow "Name=ratio ..."] [-spent ratio] [-runs n] [-time d] bootstrap-dir commit
#
# The runs alternate between the two. It prints each benchmark's least
# time in both and the ratio, and fails when the geometric mean of the
# ratios times -spent (default 1) is more than -max (default 1.05), or
# one benchmark's ratio is more than -each (default 1.30), or than its
# own limit in -allow, after five more runs of it.
# misc/gloss/perfgate.sh runs it with the anchor's numbers.
set -euo pipefail
max=1.05
each=1.30
spent=1
allow=
runs=3
benchtime=300ms
while [ $# -gt 2 ]; do
	case $1 in
	-max) max=$2; shift 2 ;;
	-each) each=$2; shift 2 ;;
	-allow) allow=$2; shift 2 ;;
	-spent) spent=$2; shift 2 ;;
	-runs) runs=$2; shift 2 ;;
	-time) benchtime=$2; shift 2 ;;
	*) break ;;
	esac
done
if [ $# -ne 2 ]; then
	echo "usage: runtime.sh [-max ratio] [-each ratio] [-allow list] [-spent ratio] [-runs n] [-time d] bootstrap-dir commit" >&2
	exit 2
fi
boot=$(cd "$1" && pwd)
commit=$2
root=$(cd "$(dirname "$(readlink -f "$0")")/../.." && pwd)
unset GLOSS_OS GLOSS_ARCH
unset GLOSSOS GLOSSARCH # (the release's names for them, until the anchor is a release that reads GLOSS_OS)
host=$("$root/bin/gloss" env GLOSS_HOST_OS)_$("$root/bin/gloss" env GLOSS_HOST_ARCH)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

# The release's root: its tools and its commit's library.
if ! git -C "$root" cat-file -e "$commit^{commit}" 2>/dev/null; then
	git -C "$root" fetch -q --depth 1 origin "refs/tags/$commit:refs/tags/$commit"
fi
old=$work/old
mkdir -p "$old/bin" "$old/pkg/tool/$host"
git -C "$root" archive "$commit" src | tar -x -C "$old"
ln -s "$root/pkg/include" "$old/pkg/include"
cp "$boot/bin/gloss" "$old/bin/gloss"
for t in glossc glossasm glosslink; do
	cp "$boot/pkg/tool/$host/$t" "$old/pkg/tool/$host/$t"
done

pkgs="glbench stdbench"
for pkg in $pkgs; do
	(cd "$root/misc/gloss/perf" && GLOSS_ROOT=$root \
		"$root/bin/gloss" test -c -o "$work/new-$pkg.test" "./$pkg")
	# (The release's gloss may read the earlier names, GLOSSROOT and
	# GLOSSCACHE: both are set until the anchor is a release that reads
	# GLOSS_ROOT.)
	(cd "$root/misc/gloss/perf" && GLOSS_ROOT=$old GLOSS_CACHE=$work/cache GLOSSROOT=$old GLOSSCACHE=$work/cache \
		"$old/bin/gloss" test -c -o "$work/old-$pkg.test" "./$pkg")
done

for i in $(seq "$runs"); do
	for name in old new; do
		for pkg in $pkgs; do
			"$work/$name-$pkg.test" -test.run '^$' -test.bench . -test.benchtime "$benchtime" |
				awk -v n=$name '/^Benchmark/ { sub(/-[0-9]+$/, "", $1); print n, $1, $3 }' >>"$work/times"
		done
	done
	echo "run $i done" >&2
done

# A benchmark over its limit runs again, alone and five more times each
# way: one that depends on how the machine schedules it (Spawn, on a
# runner with a few shared processors) has slow runs that are not the
# tree's doing, and its least time settles. One that is slower stays so.
slow=$(awk -v each="$each" -v allow="$allow" '
BEGIN {
	na = split(allow, as, " ")
	for (i = 1; i <= na; i++) { split(as[i], kv, "="); own[kv[1]] = kv[2] + 0 }
}
{ if (!(($1, $2) in best) || $3 + 0 < best[$1, $2]) best[$1, $2] = $3 + 0; seen[$2] = 1 }
END {
	for (k in seen) {
		if (!(("old", k) in best) || !(("new", k) in best)) continue
		name = k; sub(/^Benchmark/, "", name)
		lim = (name in own) ? own[name] : each
		if (best["new", k] / best["old", k] > lim) print k
	}
}' "$work/times")
for b in $slow; do
	echo "again: ${b#Benchmark}" >&2
	for i in 1 2 3 4 5; do
		for name in old new; do
			for pkg in $pkgs; do
				"$work/$name-$pkg.test" -test.run '^$' -test.bench "^$b\$" -test.benchtime "$benchtime" |
					awk -v n=$name '/^Benchmark/ { sub(/-[0-9]+$/, "", $1); print n, $1, $3 }' >>"$work/times"
			done
		done
	done
done

awk -v max="$max" -v each="$each" -v spent="$spent" -v allow="$allow" '
BEGIN {
	na = split(allow, as, " ")
	for (i = 1; i <= na; i++) { split(as[i], kv, "="); own[kv[1]] = kv[2] + 0 }
}
{
	k = $2
	if (!(k in seen)) { seen[k] = 1; order[++n] = k }
	if (!(($1, k) in best) || $3 + 0 < best[$1, k]) best[$1, k] = $3 + 0
}
END {
	printf "%-34s %12s %12s %7s\n", "benchmark (ns/op)", "tree", "release", "ratio"
	for (i = 1; i <= n; i++) {
		k = order[i]
		if (!(("old", k) in best) || !(("new", k) in best)) continue
		r = best["new", k] / best["old", k]
		sum += log(r); m++
		flag = ""
		name = k; sub(/^Benchmark/, "", name)
		lim = each
		if (name in own) { lim = own[name]; flag = sprintf("  (allowed %s)", lim) }
		if (r > lim) { flag = "  SLOWER"; bad++ }
		printf "%-34s %12.1f %12.1f %7.3f%s\n", name, best["new", k], best["old", k], r, flag
	}
	g = exp(sum / m)
	printf "runtime: geometric mean of %d ratios %.3f, with spent %s: %.3f (max %s; each at most %s)\n", m, g, spent, g * spent, max, each
	if (g * spent > max || bad > 0) exit 1
}' "$work/times" || {
	echo "runtime.sh: programs built from the tree run slower than the anchor allows" >&2
	exit 1
}
