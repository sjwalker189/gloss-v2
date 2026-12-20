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
#	misc/gloss/zerocost.sh [-max ratio] [-runs n] [-time d]
#
# The two of a pair are in one program and run one after the other,
# -runs times (default 5); each one's least time counts. A pair over its
# limit runs five more times before it fails.
set -euo pipefail
max=1.25
runs=5
benchtime=200ms
while [ $# -gt 0 ]; do
	case $1 in
	-max) max=$2; shift 2 ;;
	-runs) runs=$2; shift 2 ;;
	-time) benchtime=$2; shift 2 ;;
	*) echo "usage: zerocost.sh [-max ratio] [-runs n] [-time d]" >&2; exit 2 ;;
	esac
done
root=$(cd "$(dirname "$(readlink -f "$0")")/../.." && pwd)
unset GLOSSOS GLOSSARCH GOOS GOARCH GOFLAGS
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
known=$root/misc/gloss/perf/zerocost/known

(cd "$root/misc/gloss/perf" && GLOSSROOT=$root GOROOT=$root \
	"$root/bin/gloss" test -c -o "$work/zerocost.test" ./zerocost)

# (The processor: some pairs differ by its model, not by the compiler.)
if [ -r /proc/cpuinfo ]; then
	grep -m1 'model name' /proc/cpuinfo || true
fi

run() {
	"$work/zerocost.test" -test.run '^$' -test.bench "$1" -test.benchtime "$benchtime" |
		awk '/^Benchmark/ { sub(/-[0-9]+$/, "", $1); sub(/^Benchmark/, "", $1); print $1, $3 }' >>"$work/times"
}
for i in $(seq "$runs"); do
	run .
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
		if (!($1 in best)) order[++n] = $1
		if (!($1 in best) || $2 + 0 < best[$1]) best[$1] = $2 + 0
	}
	END {
		if (!quiet) printf "%-18s %12s %12s %7s\n", "pair (ns/op)", "abstraction", "by hand", "ratio"
		for (i = 1; i <= n; i++) {
			k = order[i]
			if (k !~ /Abs$/) continue
			name = substr(k, 1, length(k) - 3)
			if (!((name "Hand") in best)) continue
			r = best[k] / best[name "Hand"]
			lim = max; flag = ""
			if (name in own) { lim = own[name]; flag = sprintf("  (known: held to %s)", lim) }
			if (r > lim) { flag = flag "  COSTS"; bad++; if (quiet) print name }
			else if (name in own && r <= max) flag = flag "  free now: take it off the list"
			if (!quiet) printf "%-18s %12.1f %12.1f %7.2f%s\n", name, best[k], best[name "Hand"], r, flag
			if (!(name in own)) { free++ } 
			pairs++
		}
		if (!quiet) printf "zerocost: %d of %d pairs within %s of written by hand; %d known to cost\n", free, pairs, max, pairs - free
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
	grep -v -E "^${name}(Abs|Hand) " "$work/times" >"$work/times.kept" || true
	mv "$work/times.kept" "$work/times"
	for i in 1 2 3 4 5; do
		run "^Benchmark${name}Abs\$"
		run "^Benchmark${name}Hand\$"
	done
done
report 0 || {
	echo "zerocost.sh: an abstraction costs more than it is allowed to" >&2
	exit 1
}
