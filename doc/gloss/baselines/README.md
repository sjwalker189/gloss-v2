# Baselines

Numbers recorded with the Go-based reference compiler (branch `stdlib`)
before the Odin port, on the reference machine: an Apple M5 Pro (15
cores, 48 GB), macOS, darwin/arm64. The Odin compiler's performance gates
compare against these (doc/gloss/plan.md and the Odin port plan).

## Compile time

`misc/gloss/perf/compiletime.py`, 20 runs, `go tool compile -c=1` on one
package (no go command, no cache), 2026-11-23:

| Corpus | Lines | Median | Min | Max | Object |
|---|---|---|---|---|---|
| `gobench` (Go) | 513 | 30.5 ms | 29.9 ms | 31.5 ms | 258 KB |
| `glbench` (Gloss) | 417 | 44.0 ms | 43.2 ms | 48.6 ms | 587 KB |

The gate for the Odin compiler is Go 1.27's time on the Go corpus.

## Runtime: the standard library

`std-bench-2026-11-22.txt`: each ported package's benchmarks against Go's
twin (`misc/gloss/stdport/compare.py`), after the idiom pass: geomean
0.996x Go. Outliers: `strings.Trim` 0.55x, `utf8.RuneCountMixed` 0.76x,
`math/big` about 1.15x (Go's assembly is out of reach), `fmt`'s struct
formatting about 1.11x.

## Runtime: crypto

The crypto packages were ported from Go's portable code (`purego`), with
no assembly, after the measurements above. `cryptobench.gl` (`gloss run`
in a module directory), 2026-11-23:

| | Gloss | Go | Ratio |
|---|---|---|---|
| SHA-256, 64 MB | 413 MB/s | 3459 MB/s | 8.4x slower |
| AES-256-GCM seal, 16 MB | 142 MB/s | 6407 MB/s | 45x slower |

Go uses the CPU's SHA-2 and AES/PMULL instructions here. The Odin
compiler needs crypto intrinsics and SIMD (port plan, performance parity)
to close this gap.

## Garbage collector

Not recorded yet: the GC benchmark set (binary-trees, a JSON-heavy service,
a large live heap) still has to be written. Record p99 pause, GC CPU share,
peak heap against live heap and allocation throughput for Go 1.27 before
the GC parity phase.
