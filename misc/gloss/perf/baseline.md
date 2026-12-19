# Go baseline

What the benchmarks of this directory take in Go, for knowing where
Gloss stands: the gates (`../perfgate.sh`) compare the tree with an
earlier Gloss release, not with Go, and no Go is needed to build or
check Gloss.

Measured on 20 December 2026 at 5b7a76c380, on an Apple M5 Pro
(darwin/arm64, 15 threads), against Go 1.27.0: the median of 4 runs of
each, the two alternating. Ratios are Gloss / Go; under 1 is faster
than Go. "Was" is the ratio at a70980fea9, the day before, when the
first measurement was made: before JSON went straight to and from
text, and before the hashes and AES used the processor's instructions.

## stdbench: the standard library

| Benchmark | Gloss | Go | Ratio | Was | In Go |
|---|---|---|---|---|---|
| JsonEncode | 1.7 µs | 1.9 µs | 0.90 | 4.87 | `json.Marshal` of the same struct |
| JsonDecode | 3.6 µs | 3.5 µs | 1.01 | 3.92 | `json.Unmarshal` into the struct |
| JsonParse | 5.3 µs | 7.2 µs | 0.74 | 0.85 | `json.Unmarshal` into an `any` |
| Sha256_64K | 20.1 µs | 20.1 µs | 1.00 | 10.48 | `sha256.Sum256` |
| Gzip256K | 531.0 µs | 348.0 µs | 1.53 | 1.52 | `gzip.NewWriter` at the default level, into a `bytes.Buffer` |
| Gunzip256K | 236.5 µs | 126.0 µs | 1.88 | 1.88 | `gzip.NewReader`, `io.ReadAll` |
| RegexFindAllWords | 858.2 µs | 434.0 µs | 1.98 | 1.99 | `FindAllStringIndex` |
| RegexFindDate | 2.3 µs | 1.4 µs | 1.73 | 1.74 | `FindStringSubmatchIndex` |
| SortInts100K | 4.24 ms | 4.21 ms | 1.01 | 1.00 | `slices.Sort` |
| MapStringInt | 410.8 µs | 410.1 µs | 1.00 | 1.01 | `map[string]int` |
| Sprintf | 85 ns | 80 ns | 1.06 | 1.05 | `fmt.Sprintf` |
| HttpGet | 24.7 µs | 34.2 µs | 0.72 | 0.98 | `httptest.NewServer`, its client, `json.NewEncoder(w).Encode` |
| AesGcmSeal8K | 1.0 µs | 968 ns | 1.08 | 36.71 | `cipher.NewGCM(aes.NewCipher(key)).Seal` |

Geometric mean 1.14 (was 2.34). What is left is compression
and regular expressions, at 1.5 to 2 times Go's.

## glbench: the language

The Go side is `misc/gloss/perf/gobench` as of 5ca6703f12^ (git history
has it): each workload written the way Go would have it.

| Benchmark | Gloss | Go | Ratio |
|---|---|---|---|
| ListChain | 4.0 µs | 4.8 µs | 0.82 |
| ListChainPipe | 4.0 µs | 4.8 µs | 0.84 |
| TopNames | 122.6 µs | 127.2 µs | 0.96 |
| GroupBy | 77.6 µs | 76.9 µs | 1.01 |
| Generator | 2.5 µs | 2.5 µs | 1.00 |
| ChainWalk | 9.7 µs | 9.7 µs | 1.00 |
| Clone | 6.7 µs | 6.9 µs | 0.97 |
| Cmp | 2.4 µs | 2.3 µs | 1.06 |
| Spawn | 29.1 µs | 28.5 µs | 1.02 |
| ChanPipe | 202.0 µs | 189.4 µs | 1.07 |
| VecSum | 8.8 µs | 8.8 µs | 1.00 |
| ErrorsHappy | 21.3 µs | 20.8 µs | 1.02 |
| ErrorsFailing | 23.6 µs | 22.7 µs | 1.04 |
| Shapes | 25.8 µs | 30.2 µs | 0.85 |
| ExprEval | 1.1 µs | 1.1 µs | 1.09 |
| ExprBuild | 4.8 µs | 4.1 µs | 1.17 |
| PipelineSum | 4.0 µs | 4.7 µs | 0.86 |
| PipelineCollect | 211.7 µs | 211.4 µs | 1.00 |
| Lookup | 10.0 µs | 10.1 µs | 0.99 |
| Encode | 54.8 µs | 58.7 µs | 0.93 |
| Context | 10.1 µs | 13.1 µs | 0.77 |
| Format | 62 ns | 81 ns | 0.76 |
| Tuples | 956 ns | 956 ns | 1.00 |

Geometric mean 0.96.

## Compiling

| Build | Gloss | Was | Go |
|---|---|---|---|
| The compiler and all it imports, from scratch | 816k lines, 39.5 CPU s, 8.2 s | 40.6 CPU s, 9.0 s | 982k lines (`cmd/compile`), 39.2 CPU s, 8.1 to 8.7 s |
| Lines per CPU second | 20.7k | 20.1k | 25.0k |
| hello, world: from an empty cache | 1.69 s | 1.84 s | 1.25 s |
| hello, world: after an edit | 0.09 s | 0.11 s | 0.08 s |
| hello, world: nothing changed | 0.04 s | 0.10 s | 0.03 s |
| hello, world: the program | 4.5 MB | 4.5 MB | 2.4 MB |
| stdbench's tests: after an edit | 0.19 s | 0.25 s | 0.11 s |
| stdbench's tests: functions in its object | 137 | 416 | |

A line of Gloss still costs about 1.2 times the CPU a line of Go does.
Of the functions compiled for stdbench and all it imports, 15% are
instances of generic functions that another package of the build
compiles too (8% of the code): Go's compiler has the same habit, and
sharing them between packages is the next thing to try.
