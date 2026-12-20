#!/usr/bin/env bash
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# zerocost.sh holds Gloss's abstractions to costing nothing: it runs the
# pairs of misc/gloss/perf/zerocost, each an abstraction (FooAbs) and
# the same thing written out by hand (FooHand), and fails if an
# abstraction takes more than -max (default 1.25) of its hand-written
# twin's time. misc/gloss/perf/zerocost/known lists the pairs that are
# not there yet, each with the limit it is held to meanwhile.
#
#	misc/gloss/zerocost.sh [-max ratio] [-layouts n] [-runs n] [-time d]
#
# The pairs are built into -layouts programs (default 3), the same code
# with its functions in a different order in each (the linker's
# -randlayout). Where a loop happens to land can make identical machine
# code half as fast again, and that is luck, not a cost: a pair's ratio
# is the median of its ratios in the layouts, so it takes a cost in most
# of them to fail. In each program the two of a pair run one after the
# other, -runs times (default 2); each one's least time counts. A pair
# over its limit runs five more times in each layout before it fails.
set -euo pipefail
max=1.25
layouts=3
runs=2
benchtime=200ms
while [ $# -gt 0 ]; do
	case $1 in
	-max) max=$2; shift 2 ;;
	-layouts) layouts=$2; shift 2 ;;
	-runs) runs=$2; shift 2 ;;
	-time) benchtime=$2; shift 2 ;;
	*) echo "usage: zerocost.sh [-max ratio] [-layouts n] [-runs n] [-time d]" >&2; exit 2 ;;
	esac
done
root=$(cd "$(dirname "$(readlink -f "$0")")/../.." && pwd)
unset GLOSSOS GLOSSARCH GOOS GOARCH GOFLAGS
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
known=$root/misc/gloss/perf/zerocost/known

# (-ldflags needs the all= pattern: a test's main package isn't one the
# command line names.)
for l in $(seq "$layouts"); do
	(cd "$root/misc/gloss/perf" && GLOSSROOT=$root GOROOT=$root \
		"$root/bin/gloss" test -c "-ldflags=all=-randlayout=$l" -o "$work/zerocost$l.test" ./zerocost)
done

# (The processor: some pairs differ by its model, not by the compiler.)
if [ -r /proc/cpuinfo ]; then
	grep -m1 'model name' /proc/cpuinfo || true
fi

# run runs the benchmarks matching $2 in layout $1, adding "layout name
# ns/op" lines to the times.
run() {
	"$work/zerocost$1.test" -test.run '^$' -test.bench "$2" -test.benchtime "$benchtime" |
		awk -v l="$1" '/^Benchmark/ { sub(/-[0-9]+$/, "", $1); sub(/^Benchmark/, "", $1); print l, $1, $3 }' >>"$work/times"
}
for i in $(seq "$runs"); do
	for l in $(seq "$layouts"); do
		run "$l" .
	done
done

# report prints the table (or with quiet=1 only the pairs over their
# limits) and exits 1 if any pair is over.
report() {
	awk -v max="$max" -v quiet="$1" '
	FNR == NR {
		sub(/#.*/, "")
		if (NF >= 2) own[$1] = $2 + 0
		next
	}
	{
		l = $1; k = $2; t = $3 + 0
		if (!(k in seen)) { seen[k] = 1; order[++n] = k }
		if (!(l in lseen)) { lseen[l] = 1; layout[++nl] = l }
		if (!((l, k) in best) || t < best[l, k]) best[l, k] = t
	}
	END {
		if (!quiet) printf "%-18s %12s %12s %7s  %s\n", "pair (ns/op)", "abstraction", "by hand", "ratio", "in each layout"
		for (i = 1; i <= n; i++) {
			k = order[i]
			if (k !~ /Abs$/) continue
			name = substr(k, 1, length(k) - 3)
			h = name "Hand"
			if (!(h in seen)) continue
			# The ratio in each layout, sorted; the median counts.
			m = 0; each = ""
			for (j = 1; j <= nl; j++) {
				l = layout[j]
				if (!((l, k) in best) || !((l, h) in best)) continue
				r = best[l, k] / best[l, h]
				each = each sprintf(" %.2f", r)
				m++; rs[m] = r; as[m] = best[l, k]; hs[m] = best[l, h]
				for (q = m; q > 1 && rs[q] < rs[q - 1]; q--) {
					tr = rs[q]; rs[q] = rs[q - 1]; rs[q - 1] = tr
					ta = as[q]; as[q] = as[q - 1]; as[q - 1] = ta
					th = hs[q]; hs[q] = hs[q - 1]; hs[q - 1] = th
				}
			}
			if (m == 0) continue
			mid = int((m + 1) / 2)
			r = rs[mid]
			lim = max; flag = ""
			if (name in own) { lim = own[name]; flag = sprintf("  (known: held to %s)", lim) }
			if (r > lim) { flag = flag "  COSTS"; bad++; if (quiet) print name }
			else if (name in own && r <= max) flag = flag "  free now: take it off the list"
			if (!quiet) printf "%-18s %12.1f %12.1f %7.2f %s%s\n", name, as[mid], hs[mid], r, each, flag
			if (!(name in own)) { free++ }
			pairs++
		}
		if (!quiet) printf "zerocost: %d of %d pairs within %s of written by hand (median of %d layouts); %d known to cost\n", free, pairs, max, nl, pairs - free
		if (bad > 0) exit 1
	}' "$known" "$work/times"
}

# A pair over its limit is measured again, each side in a process of its
# own and in place of the times above: there the abstraction runs just
# before its twin, in whatever state the benchmarks before it left, and
# the first pair's abstraction is the first thing the process does (on
# a runner, a push that compiles to its twin's instructions measured
# 1.5 times it).
for name in $(report 1 || true); do
	echo "again: $name" >&2
	grep -v -E "^[0-9]+ ${name}(Abs|Hand) " "$work/times" >"$work/times.kept" || true
	mv "$work/times.kept" "$work/times"
	for i in 1 2 3 4 5; do
		for l in $(seq "$layouts"); do
			run "$l" "^Benchmark${name}Abs\$"
			run "$l" "^Benchmark${name}Hand\$"
		done
	done
done
report 0 || {
	echo "zerocost.sh: an abstraction costs more than it is allowed to" >&2
	exit 1
}
