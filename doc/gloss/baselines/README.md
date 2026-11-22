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

`misc/gloss/perf/gcbench`: three workloads, in Go (`go/`, built with
stock Go 1.27.0) and in Gloss (`gl/`, built with this compiler, so on
Go's runtime). Each prints numbers from `runtime/metrics`; `run.py` runs
Go and Gloss alternately and reports medians. 2026-11-23, GOMAXPROCS 15,
GOGC default:

```sh
cd misc/gloss/perf/gcbench
(cd go && go build -o /tmp/gcbench-go .) && (cd gl && gloss build -o /tmp/gcbench-gl .)
python3 run.py /tmp/gcbench-go /tmp/gcbench-gl 5
```

- `binarytrees`: the Benchmarks Game program at depth 21. Many small,
  short-lived objects.
- `jsonservice`: 2M requests that build a record, encode and decode it
  with `encoding/json`, and keep the latest 100k in a shared cache.
- `liveheap`: an 8M-record pointer-linked heap of about 1 GB, then 40M
  short-lived allocations while part of the heap is rewired.

Pauses come from the runtime's histogram, so each is the upper bound of
its bucket. Peak heap and live heap are sampled every millisecond.

#### binarytrees (median of 5)

| | Go 1.27 | Gloss (reference compiler) |
|---|---|---|
| wall | 1.78 s | 2.74 s |
| allocated | 9823 MB | 19644 MB |
| gc cycles | 88  | 88  |
| gc cpu | 17.4 % | 14.2 % |
| pause p50 | 0.049 ms | 0.049 ms |
| pause p99 | 0.164 ms | 0.164 ms |
| pause max | 0.164 ms | 0.197 ms |
| peak heap | 296 MB | 595 MB |
| peak live | 153 MB | 309 MB |
| peak/live | 1.93  | 1.92  |
| peak memory | 338 MB | 658 MB |

#### jsonservice (median of 5)

| | Go 1.27 | Gloss (reference compiler) |
|---|---|---|
| wall | 2.51 s | 2.67 s |
| allocated | 13177 MB | 14331 MB |
| gc cycles | 64  | 66  |
| gc cpu | 11.1 % | 11.2 % |
| pause p50 | 0.131 ms | 0.131 ms |
| pause p99 | 0.328 ms | 0.328 ms |
| pause max | 0.393 ms | 0.393 ms |
| peak heap | 613 MB | 616 MB |
| peak live | 333 MB | 335 MB |
| peak/live | 1.85  | 1.88  |
| peak memory | 681 MB | 686 MB |

#### liveheap (median of 5)

| | Go 1.27 | Gloss (reference compiler) |
|---|---|---|
| wall | 2.21 s | 2.22 s |
| allocated | 7547 MB | 7676 MB |
| gc cycles | 13  | 13  |
| gc cpu | 7.5 % | 9.7 % |
| pause p50 | 0.025 ms | 0.016 ms |
| pause p99 | 0.057 ms | 0.057 ms |
| pause max | 0.057 ms | 0.057 ms |
| peak heap | 1703 MB | 1961 MB |
| peak live | 914 MB | 1067 MB |
| peak/live | 1.86  | 1.84  |
| peak memory | 1827 MB | 2113 MB |

**The gate for the Odin compiler is the Go 1.27 column**, run as the Gloss
program: p99 pause, GC CPU share, peak heap over live heap and wall time
must match or beat it (port plan, GC parity).

The Gloss column is higher where the reference compiler's layout is:
binarytrees allocates twice as much because `Option[Ref[Node]]` is a tag
plus a pointer, where the Odin compiler represents `None` as a null
pointer (spec §4.5); liveheap's records carry two such Options. With the
same runtime, the collector's own numbers (pauses, peak/live) are the
same.
