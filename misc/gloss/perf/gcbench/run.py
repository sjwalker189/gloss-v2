# Runs the GC workloads N times each, Go and Gloss alternately, and prints
# the median of every number as a Markdown table.
#
#	python3 run.py GO_BINARY GLOSS_BINARY [N]
#
# Build the binaries first: stock Go 1.27 for go/, the Gloss toolchain for gl/.
import re, statistics, subprocess, sys

go, gl = sys.argv[1], sys.argv[2]
n = int(sys.argv[3]) if len(sys.argv) > 3 else 5
keys = ["wall", "allocated", "gc cycles", "gc cpu", "pause p50", "pause p99", "pause max",
        "peak heap", "peak live", "peak/live", "peak memory"]
units = {"wall": "s", "allocated": "MB", "gc cpu": "%", "pause p50": "ms", "pause p99": "ms",
         "pause max": "ms", "peak heap": "MB", "peak live": "MB", "peak memory": "MB"}

def run(binary, w):
    out = subprocess.run([binary, "-w", w], capture_output=True, text=True, check=True).stdout
    vals = {}
    for line in out.splitlines():
        for k in keys:
            if line.startswith(k + " "):
                vals[k] = float(re.search(r"[\d.]+", line[len(k):]).group())
    return vals

for w in ["binarytrees", "jsonservice", "liveheap"]:
    res = {"Go": [], "Gloss": []}
    for _ in range(n):
        res["Go"].append(run(go, w))
        res["Gloss"].append(run(gl, w))
    print(f"\n### {w} (median of {n})\n")
    print("| | Go 1.27 | Gloss (reference compiler) |")
    print("|---|---|---|")
    for k in keys:
        a = statistics.median(r[k] for r in res["Go"])
        b = statistics.median(r[k] for r in res["Gloss"])
        u = units.get(k, "")
        fmt = "{:.0f}" if u == "MB" else "{:.3f}" if u == "ms" else "{:.2f}" if k in ("wall", "peak/live") else "{:.1f}" if u == "%" else "{:.0f}"
        print(f"| {k} | {fmt.format(a)} {u} | {fmt.format(b)} {u} |")
