# Go baseline

What the benchmarks of this directory take in Go, for knowing where
Gloss stands: the gates (`../perfgate.sh`) compare the tree with an
earlier Gloss release, not with Go, and no Go is needed to build or
check Gloss.

Measured on 20 December 2026 at a70980fea9, on an Apple M5 Pro
(darwin/arm64, 15 threads), against Go 1.27.0: the median of 4 to 6
runs of each, the two alternating. Ratios are Gloss / Go; under 1 is
faster than Go.

## stdbench: the standard library

| Benchmark | Gloss | Go | Ratio | In Go |
|---|---|---|---|---|
| JsonEncode | 9.3 µs | 1.9 µs | 4.87 | `json.Marshal` of the same struct |
| JsonDecode | 13.8 µs | 3.5 µs | 3.92 | `json.Unmarshal` into the struct |
| JsonParse | 6.2 µs | 7.3 µs | 0.85 | `json.Unmarshal` into an `any` |
| Sha256_64K | 210.8 µs | 20.1 µs | 10.48 | `sha256.Sum256` |
| Gzip256K | 528.9 µs | 347.1 µs | 1.52 | `gzip.NewWriter` at the default level, into a `bytes.Buffer` |
| Gunzip256K | 236.6 µs | 125.7 µs | 1.88 | `gzip.NewReader`, `io.ReadAll` |
| RegexFindAllWords | 863.2 µs | 433.5 µs | 1.99 | `FindAllStringIndex` |
| RegexFindDate | 2.3 µs | 1.3 µs | 1.74 | `FindStringSubmatchIndex` |
| SortInts100K | 4.24 ms | 4.25 ms | 1.00 | `slices.Sort` |
| MapStringInt | 415.6 µs | 410.8 µs | 1.01 | `map[string]int` |
| Sprintf | 84 ns | 80 ns | 1.05 | `fmt.Sprintf` |
| HttpGet | 33.5 µs | 34.2 µs | 0.98 | `httptest.NewServer`, its client, `json.NewEncoder(w).Encode` |
| AesGcmSeal8K | 35.4 µs | 964 ns | 36.71 | `cipher.NewGCM(aes.NewCipher(key)).Seal` |

Geometric mean 2.34.

## glbench: the language

The Go side is `misc/gloss/perf/gobench` as of 5ca6703f12^ (git history
has it): each workload written the way Go would have it.

| Benchmark | Gloss | Go | Ratio |
|---|---|---|---|
| ListChain | 4.0 µs | 4.8 µs | 0.82 |
| ListChainPipe | 4.0 µs | 4.8 µs | 0.84 |
| TopNames | 124.1 µs | 124.2 µs | 1.00 |
| GroupBy | 78.0 µs | 76.8 µs | 1.02 |
| Generator | 2.5 µs | 2.5 µs | 1.00 |
| ChainWalk | 9.7 µs | 9.7 µs | 1.00 |
| Clone | 6.7 µs | 6.9 µs | 0.96 |
| Cmp | 2.4 µs | 2.3 µs | 1.04 |
| Spawn | 29.0 µs | 28.6 µs | 1.01 |
| ChanPipe | 201.8 µs | 188.8 µs | 1.07 |
| VecSum | 8.8 µs | 8.8 µs | 1.00 |
| ErrorsHappy | 21.6 µs | 21.0 µs | 1.03 |
| ErrorsFailing | 24.0 µs | 22.8 µs | 1.05 |
| Shapes | 25.8 µs | 30.3 µs | 0.85 |
| ExprEval | 1.2 µs | 1.1 µs | 1.12 |
| ExprBuild | 4.8 µs | 4.1 µs | 1.17 |
| PipelineSum | 4.0 µs | 4.7 µs | 0.86 |
| PipelineCollect | 212.9 µs | 212.2 µs | 1.00 |
| Lookup | 9.8 µs | 9.7 µs | 1.01 |
| Encode | 54.7 µs | 58.8 µs | 0.93 |
| Context | 9.7 µs | 13.2 µs | 0.74 |
| Format | 61 ns | 80 ns | 0.76 |
| Tuples | 957 ns | 957 ns | 1.00 |

Geometric mean 0.96.

## Compiling

| Build | Gloss | Go |
|---|---|---|
| The compiler and all it imports, from scratch | 816k lines, 40.6 CPU s, 9.0 s | 982k lines (`cmd/compile`), 39.2 CPU s, 8.1 to 8.7 s |
| Lines per CPU second | 20.1k | 25.0k |
| hello, world: from an empty cache | 1.84 s | 1.25 s |
| hello, world: after an edit | 0.11 s | 0.08 s |
| hello, world: nothing changed | 0.10 s | 0.03 s |
| hello, world: the program | 4.5 MB | 2.4 MB |
| stdbench's tests: after an edit | 0.25 s | 0.11 s |
| stdbench's tests: the compiler alone | 0.05 s, 0.15 CPU s | 0.02 s, 0.03 CPU s |
