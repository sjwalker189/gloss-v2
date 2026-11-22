# Compares the benchmarks of Gloss standard packages with Go's.
#
#	python3 compare.py [-count N] [-bench REGEXP] gloss/std/unicode/utf8 ...
#
# A ported package's benchmark BenchmarkX has a twin BenchmarkGoX that runs
# Go's package on the same input. This runs both, interleaved by the test
# binary, and prints the median time of each and their ratio.
import argparse, re, statistics, subprocess, sys, collections

ap = argparse.ArgumentParser()
ap.add_argument("-count", type=int, default=6)
ap.add_argument("-bench", default=".")
ap.add_argument("pkgs", nargs="+")
args = ap.parse_args()

ratios = []
for pkg in args.pkgs:
    out = subprocess.run(["go", "test", pkg, "-run", "^$", "-bench", args.bench, "-count", str(args.count)],
                         capture_output=True, text=True)
    if out.returncode != 0:
        sys.exit(out.stdout + out.stderr)
    times = collections.defaultdict(list)
    for line in out.stdout.splitlines():
        m = re.match(r"Benchmark(\S+?)(-\d+)?\s+\d+\s+([\d.]+) ns/op", line)
        if m:
            times[m.group(1)].append(float(m.group(3)))
    print(pkg)
    for name in sorted(times):
        if name.startswith("Go") and name[2:] in times:
            continue
        gl = statistics.median(times[name])
        go = times.get("Go" + name)
        if go is None:
            print(f"  {name:32} {gl:10.1f} ns   (no Go twin)")
            continue
        go = statistics.median(go)
        ratios.append(gl / go)
        print(f"  {name:32} {gl:10.1f} ns  Go {go:10.1f} ns  {gl / go:5.2f}x")
if ratios:
    print(f"geomean {statistics.geometric_mean(ratios):.3f}x Go")
