# Go baseline

What the benchmarks of this directory take in Go, for knowing where
Gloss stands: the gates (`../perfgate.sh`) compare the tree with an
earlier Gloss release, not with Go, and no Go is needed to build or
check Gloss.

Measured on 20 December 2026 at 2d8ffdddb6, on an Apple M5 Pro
(darwin/arm64, 15 threads), against Go 1.27.0: the median of 4 runs of
each, the two alternating. Ratios are Gloss / Go; under 1 is faster
than Go. "Was" is the ratio at a70980fea9, the day before, when the
first measurement was made: before JSON went straight to and from
text, before the hashes, AES and CRC-32 used the processor's
instructions, and before regex searches and deflate's matches were
reworked.

## stdbench: the standard library

| Benchmark | Gloss | Go | Ratio | Was | In Go |
|---|---|---|---|---|---|
| JsonEncode | 1.7 µs | 1.9 µs | 0.89 | 4.87 | `json.Marshal` of the same struct |
| JsonDecode | 3.6 µs | 3.5 µs | 1.01 | 3.92 | `json.Unmarshal` into the struct |
| JsonParse | 5.4 µs | 7.2 µs | 0.75 | 0.85 | `json.Unmarshal` into an `any` |
| Sha256_64K | 20.1 µs | 20.1 µs | 1.00 | 10.48 | `sha256.Sum256` |
| Gzip256K | 342.4 µs | 345.5 µs | 0.99 | 1.52 | `gzip.NewWriter` at the default level, into a `bytes.Buffer` |
| Gunzip256K | 100.0 µs | 126.2 µs | 0.79 | 1.88 | `gzip.NewReader`, `io.ReadAll` |
| RegexFindAllWords | 236.1 µs | 433.4 µs | 0.54 | 1.99 | `FindAllStringIndex` |
| RegexFindDate | 1.4 µs | 1.4 µs | 1.04 | 1.74 | `FindStringSubmatchIndex` |
| SortInts100K | 4.22 ms | 4.23 ms | 1.00 | 1.00 | `slices.Sort` |
| MapStringInt | 410.9 µs | 411.7 µs | 1.00 | 1.01 | `map[string]int` |
| Sprintf | 84 ns | 81 ns | 1.04 | 1.05 | `fmt.Sprintf` |
| HttpGet | 24.8 µs | 34.4 µs | 0.72 | 0.98 | `httptest.NewServer`, its client, `json.NewEncoder(w).Encode` |
| AesGcmSeal8K | 1.0 µs | 975 ns | 1.07 | 36.71 | `cipher.NewGCM(aes.NewCipher(key)).Seal` |

Geometric mean 0.90 (was 2.34).

## glbench: the language

The Go side is `tools/perf/gobench` as of 5ca6703f12^ (git history <!-- doccheck: ignore -->
has it): each workload written the way Go would have it.

| Benchmark | Gloss | Go | Ratio |
|---|---|---|---|
| ListChain | 4.0 µs | 4.8 µs | 0.84 |
| ListChainPipe | 4.0 µs | 4.8 µs | 0.82 |
| TopNames | 122.3 µs | 124.4 µs | 0.98 |
| GroupBy | 78.0 µs | 77.1 µs | 1.01 |
| Generator | 2.5 µs | 2.5 µs | 1.00 |
| ChainWalk | 9.7 µs | 9.7 µs | 1.00 |
| Clone | 6.7 µs | 6.9 µs | 0.96 |
| Cmp | 2.3 µs | 2.3 µs | 1.00 |
| Spawn | 29.1 µs | 28.7 µs | 1.02 |
| ChanPipe | 206.1 µs | 192.4 µs | 1.07 |
| VecSum | 8.8 µs | 8.8 µs | 1.00 |
| ErrorsHappy | 21.6 µs | 21.0 µs | 1.03 |
| ErrorsFailing | 23.6 µs | 22.8 µs | 1.04 |
| Shapes | 25.8 µs | 30.3 µs | 0.85 |
| ExprEval | 1.2 µs | 1.1 µs | 1.13 |
| ExprBuild | 4.9 µs | 4.1 µs | 1.20 |
| PipelineSum | 4.0 µs | 4.7 µs | 0.86 |
| PipelineCollect | 213.2 µs | 212.1 µs | 1.00 |
| Lookup | 10.2 µs | 10.1 µs | 1.01 |
| Encode | 54.6 µs | 58.7 µs | 0.93 |
| Context | 9.8 µs | 13.1 µs | 0.75 |
| Format | 62 ns | 80 ns | 0.77 |
| Tuples | 956 ns | 956 ns | 1.00 |

Geometric mean 0.96. ExprBuild and ExprEval are a recursive enum against Go's
interface of pointers, and the two furthest behind. An Expr is three
words (a string or an int, and its variant), so the pair an Add holds
is 48 bytes where Go's two interfaces are 32: building the tree makes
the same 267 allocations, of 11.2 KB to Go's 7.5 KB.

## Compiling

| Build | Gloss | Was | Go |
|---|---|---|---|
| The compiler and all it imports, from scratch | 816k lines, 39.4 CPU s, 8.2 s | 40.6 CPU s, 9.0 s | 982k lines (`cmd/compile`), 39.2 CPU s, 8.1 to 8.7 s |
| Lines per CPU second | 20.7k | 20.1k | 25.0k |
| hello, world: from an empty cache | 1.69 s | 1.84 s | 1.25 s |
| hello, world: after an edit | 0.09 s | 0.11 s | 0.08 s |
| hello, world: nothing changed | 0.04 s | 0.10 s | 0.03 s |
| hello, world: the program | 4.5 MB | 4.5 MB | 2.4 MB |
| stdbench's tests: after an edit | 0.18 s | 0.25 s | 0.11 s |
| stdbench's tests: functions in its object | 128 | 416 | |
| stdbench and all it imports: functions compiled | 13,772 | 16,725 | |

hello, world is larger for its debugging information alone: on macOS
Gloss leaves DWARF as lldb and dsymutil read it (2.6 MB), where Go
compresses it (0.7 MB). Its code and data are 1.85 MB to Go's 1.70 MB.

A line of Gloss still costs about 1.2 times the CPU a line of Go does.
Compiling cmd/glossc/unified, 84% of the time is the back end Gloss
has from Go: a line of Gloss is more code by the time it gets there. Of the functions compiled for
stdbench and all it imports, 12% are instances of generic functions
that another package of the build compiles too, 6% of the code:
sharing them between packages would save at most that.
