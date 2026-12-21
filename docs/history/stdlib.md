# The Gloss standard library

**Superseded in part (2026-11-27):** [stdlib-v2.md](stdlib-v2.md) is the
library's design now. Its packages replace this port's `io`, `io/fs`,
`os`, `time` and `sync`, and add `text`, `fs`, `process`, `log`, `test`,
`regex`, `codec`, `json`, `toml`, `csv`, `url`, `net`, `http`, `cli`,
`config`, `sql`, `crypto`, `id` and `random`. The ported `fmt`,
`strings`, `strconv`, `errors`, `cmp`, `slices`, `iter`, `unicode`,
`reflect` and `testing` stay, as described below.

Gloss's standard library is a rewrite of Go's in idiomatic Gloss. The v1
compiler is this fork of Go's toolchain; the next compiler will be written
in Gloss itself. So the library must not depend on Go's packages, and it
must perform as well as Go's.

**v1 scope.** The library is the smallest core that Gloss programs (and
later the self-hosted compiler) need: `fmt`, `strings`, `strconv`, `math`,
`errors`, `io`, `os` and `testing`, plus the packages they are built on
(`cmp`, `io/fs`, `iter`, `math/bits`, `reflect`, `slices`, `sync`,
`sync/atomic`, `time`, `unicode`, `unicode/utf8`, `internal/stringslite`,
`internal/golden`).
A package is added only when something needs it. The earlier port of the
rest of Go's library is in the git history (branch `stdlib`); in the
meantime `import "P"` of any other standard package imports Go's.

## Layout

| Path | What | Written in |
|---|---|---|
| `src/gloss/std/P` | the Gloss version of Go's package `P` (`gloss/std/strings`, `gloss/std/unicode/utf8`, ...) | restricted Gloss (no pointers, `uintptr`, embedding, ...) |
| `src/gloss/sys` | the only layer that touches Go: memory and byte primitives, system calls, the runtime's clocks, semaphores and timers | unrestricted Gloss, and Go where it must be |
| `src/gloss/sys/P` | the wrappers of Go's package `P` for `gloss/std/P` (package `Psys`, `P` without slashes: `gloss/sys/os/exec` is `osexecsys`) | as `gloss/sys` |
| `src/gloss/core` | the prelude: imports only `gloss/sys` and its subpackages, which don't import it | unrestricted Gloss |

**Dependency rule.** A `gloss/std` package imports only other `gloss/std`
packages, `gloss/sys`, `gloss/sys/...` and (implicitly) `gloss/core`.
Swapping out `gloss/sys` and its subpackages, and the compiler intrinsics
listed below, is all that a new compiler or runtime needs to carry the
library over.

**Pay for what you import.** `gloss/sys` itself imports only what the
runtime-level packages need (no `net`, `crypto`, `testing`, `plugin`,
`runtime/pprof`, ...). The wrappers of a Go package `P` are the package
`gloss/sys/P`, imported only by `gloss/std/P`, so a program links Go's
`P` only if it uses `P`. Putting them in `gloss/sys` made every program
link most of Go's standard library: importing `plugin` alone turns off
the linker's dead code elimination of methods, and a hello world was
7.5 MB and took 0.5 s to link.

## Importing

In a Gloss package, `import "P"` of a standard package `P` imports
`gloss/std/P` when that exists (the Gloss version shadows Go's), and
Go's `P` otherwise. `import "golang/P"` always imports Go's `P`.
The standard library's vendored `golang.org/x/...` packages are shadowed
the same way for the Gloss standard packages (`gloss/std/golang.org/x/crypto/cryptobyte`).
`gloss/sys` and `gloss/sys/...` are not shadowed: they import Go's packages, and they are the only
Gloss packages that do (tests that compare with Go aside). They are also the only Gloss packages
without the prelude, which imports them.
Go packages never see the Gloss versions.

The go command does this when it loads imports (`cmd/go/internal/load`),
and the compiler receives it as an `importmap` line of its import
configuration, like vendored packages. The compiled package's path is
`gloss/std/P`, and its name is `P`.

## Compiler intrinsics

The Go compiler replaces calls of some functions by instructions, by
package path and name (`math.Sqrt`, `math/bits.TrailingZeros64`,
`sync/atomic.AddInt64`, ...). The Gloss versions of those packages are
registered under their `gloss/std` paths too
(`ssagen/intrinsics.go`), so they compile the same. The vectorized byte
routines (`IndexByte`, `Count`, `Equal`, `Compare`, `Index`) are in
`gloss/sys` and call Go's `internal/bytealg` assembly.

## Runtime-coupled packages

Some packages are the runtime's interface more than libraries: their
types are what the scheduler, the garbage collector and the memory model
know (`sync`, `sync/atomic`), what generators and range-over-func are
built on (`iter`), or the runtime's clocks and timers (`time`). Their Gloss versions alias Go's types through
`gloss/sys`, so Gloss and Go code share them, and their functions
wrap Go's. A later runtime written for Gloss will implement them natively. Library code,
the rest, is rewritten in Gloss.

`misc/gloss/stdport/facade` writes such a package from Go's: the
wrappers of its functions, variables and constants
(`src/gloss/sys/P`, package `Psys`) and the Gloss package that
aliases its types and calls the wrappers, with Go's doc comments (`go run
misc/gloss/stdport/facade/main.go [-skip Names] os`).

Go's internal packages that the library code uses reach it the same way:
`glosstool port` rewrites `bytealg.IndexByteString` to
`sys.indexByteString`, `godebug.New` to `sys.godebugNew` (GODEBUG
settings), `oserror.ErrNotExist` to `sys.oserrorErrNotExist` and
`chacha8rand.State` to `sys.Chacha8randState` (`sysPackages` in
`cmd/compile/glosstool/port.go`). Pure ones, like `internal/byteorder` and
`internal/stringslite`, are ported.

## API conventions

The port keeps each package's purpose and algorithms, and changes its
API where Gloss has a better way to say it:

1. **Absence is an `Option`.** No `-1`, `nil` or `ok bool` results:
   `strings.index(s, sub) Option<int>`, `strings.cut(s, sep)
   Option<(string, string)>`, `utf8.decodeRune` still returns
   `(rune, int)` because `RuneError` is a value, not an absence.
2. **Failure is a `Result`**, and its error type says what can go wrong:
   a closed set of failures is an enum (`strconv.NumErrorKind`), an open
   one is `error`. An error value larger than a word or two is returned as
   a `Ref` (`Result<int, Ref<strconv.NumError>>`), so that the Result fits
   in registers; build it in a `//go:noinline` function so the success path
   stays small. A failure with a single cause is an `Option`
   (`strconv.unquote`).
3. **Collections returned are `List`s** (`strings.split` returns
   `List<string>`) so that they chain; parameters take slices (`[]T`),
   which a `List` is assignable to.
4. **Names** are lowerCamel, from Go's: `strings.ToUpper` is
   `strings.toUpper`, a leading initialism is lower case (`io.eof`,
   `utf8.utfMax`). A Go function whose job changes gets a new name. A name
   that is also a predeclared one (`bits.len`, `math.max`) is used with
   its Go spelling inside its package (`Len(x)`), where the lowerCamel
   name is the builtin.
5. **Parameters are named for labeled calls**:
   `strings.replace(s, old: "a", new: "b", n: 1)`.
6. **Enums replace constant sets and flag ints** where the set is closed.
7. **No deprecated API**: what Go keeps only for compatibility is left
   out.
8. **Private by default**: only the fields Go exports are `pub`.
9. **Refs only where state is shared** (`strings.Builder` is used through
   a `Ref`).

## Testing

Each ported package has Gloss tests (`*_test.gl`). They were first
differential tests against Go's package (`golang/P`): the same inputs,
from Go's test tables and fuzzing, through both versions had to give the
same answers. Those answers are now frozen in golden files,
`testdata/*.golden`, checked by `internal/golden`. Each file was
recorded while the differential test was still present and passing in
the same run, so it holds Go's answers. The tests run without Go:
inputs come from the package's `testdata/` (Go's fixtures, copied) or
from Gloss `math/rand`. `GLOSS_GOLDEN_UPDATE=1` rewrites a golden file;
do that only for a deliberate change, and check it against Go first.

Files named `*_gotwin_test.gl` are for the Go-based compiler only and
may import `golang/...`: the Go twin benchmarks (`benchmarkGoX`, for
`misc/gloss/stdport/compare.py`), and the few tests of Go interop itself
(Go's HTTP client against a Gloss server, Gloss values as Go types, the
test binary read by Go's `debug/*`). Benchmarks compare each package
with Go's; a port is done when it is within noise of Go's or faster.

## Porting a package

1. `misc/gloss/stdport/pre/P.py` edits a copy of Go's package where Go
   says what Gloss can't: it removes `goto`, renames what collides with
   keywords, and gives the functions whose Gloss API differs `raw` names.
2. `glosstool port -goarch mips64` translates it.
3. `misc/gloss/stdport/post/P.py` edits the result: it routes Go internals
   to `gloss/sys` (or `gloss/sys/P`) and adds the API wrappers.
4. Tests compare against `golang/P` while the port is checked, then are
   frozen into golden files as above; benchmarks with Go twins live in
   `bench_gotwin_test.gl` and go through `compare.py`. A test that needs a
   package importing the one under test is an external test package
   (`package P_test`).

Wrappers that return Options must stay inlinable: call the layer below
directly. The compiler charges enum and tuple literals by their values
(`inline/inl.go`), and keeps Gloss enums and tuples of up to 8 words in
registers (`ssa.CanSSA`), so `Option<(string, string)>` costs what Go's
`(string, string, bool)` does.

## The idiom pass

`glosstool idiom root...` gives the ported and runtime-backed packages
(not `internal/` ones, which are plumbing) their Gloss API, for the pub
package-level functions, and the pub methods of pub types, whose Go shape
it recognizes:

| Go | Gloss |
|---|---|
| `func F(...) (T, error)` | `fn f(...) Result<T, error>` |
| `func F(...) (v T, ok bool)` | `fn f(...) Option<T>` |
| `func IndexX(...) int` returning -1 | `fn indexX(...) Option<int>` |
| `func F(...) []T` (`T` not `byte`) | `fn f(...) List<T>` |

The original becomes the private `fRaw`, which the package's own code
calls, and the pub `f` is a small wrapper the compiler inlines. Callers in
other packages are bridged to the old shape (`f(x).get()`,
`f(x).unwrap(-1)`); a call whose results are unused needs no bridge.
A method keeps Go's shape when an interface may ask for it: when some
interface of a package loaded or imported has a method of that name with
as many parameters and results (`Read`, `Write`, `MarshalJSON`,
`ReadString`). So do methods used as values, functions used as values
outside their package, and functions and methods whose value comes with an
error, which their docs state (the pass reads "before the error",
"partial", "along with" and similar in the doc comment):
counts (`io.readFull`'s bytes read, `fmt.fprintf`'s), partial results
(`go/parser`'s ASTs, `io.readAll`'s data, `net.lookupX`'s records,
`url.parseQuery`'s values, `bytes.Buffer.readString`'s line,
`base64.Encoding.decodeString`'s bytes, `go/types.Config.check`'s package)
and `sort.find`'s insertion point
(`idiomKeep` in `cmd/compile/glosstool/idiom.go`). A package that declares
its own `Result` (`database/sql`) keeps Go's shape for that kind.

After regenerating a package (`glosstool port`, the facade generator),
run the pass again over `src/gloss/std test/gloss doc/byexample`, and
bridge `doc/byexample/gen` by hand if it calls a converted API.

## Calls of APIs that changed

Go code being ported calls Go's APIs, and some of them differ in Gloss
(`strings.Index` returns an Option). `glosstool port` translates such a
call into a call of a helper with Go's signature built on the Gloss API,
which it writes into the package's `compat.gl` (or into the new name, as
for `Clone`); the table is `cmd/compile/glosstool/compat.go`. Making the
code idiomatic removes the helpers.

## Status

| Package | State |
|---|---|
| import shadowing, `golang/`, `gloss/sys`, intrinsics, `glosstool port`, `misc/gloss/stdport/compare.py` | done |
| `unicode/utf8` | done: `runeLen` returns `Option<int>`; matches Go on differential tests; 0.98x Go |
| `math/bits` | done: API as Go's (`bits.len`); intrinsics as Go's; matches Go |
| `math` | done: API as Go's; Go's assembly through `gloss/sys` where Go has it; bit-identical results; 1.00x Go |
| `strconv` | internal since 1.0: `internal/strconv`, for std's own code (`text` is the public API); algorithms from Go's `internal/strconv`; `parseInt`, `parseUint`, `parseFloat`, `parseBool`, `atoi` return `Result<T, Ref<NumError>>` (`NumError.kind` is a `NumErrorKind` enum: `Range`, `Syntax`, `Base(n)`, `BitSize(n)`); `unquote`, `unquoteChar`, `quotedPrefix` return `Option`; no complex numbers; identical to Go on differential tests; 1.04x Go |
| `unicode` | done: API as Go's (`unicode.is(t, r)`, plus `t.contains(r)`), without the deprecated `isOneOf`; `RangeTable`s are statically initialized `Ref`s; tables and every rune identical to Go; 1.00x Go; compiles in 49 ms (Go 41 ms) |
| `cmp` | done: as Go's, without `uintptr` in `Ordered` |
| `errors` | done: `new`, `is`, `join` as Go's; `as<E>(err) Option<E>` replaces `As` and `AsType`; `unwrap` returns `Option<error>`; comparability check through `gloss/sys` |
| `internal/stringslite` | done (shadows Go's for the Gloss packages) |
| `strings` | internal since 1.0: `internal/strings`, for std's own code (`text` is the public API); index functions return `Option<int>`; `cut`, `cutLast` return `Option<(string, string)>`, `cutPrefix`, `cutSuffix` `Option<string>`; splitters return `List<string>`; `Map` is `mapRunes`, `Clone` is `duplicate`; no `title`; identical to Go on differential tests; 1.0x Go (`trim` 0.65x). Made with `misc/gloss/stdport/{pre,post}/strings.py` |
| `iter` | done: the type is the prelude's opaque `Iterator<T>`, made by generators (pairs are `Iterator<(K, V)>`; there is no `Seq2`); `pull`'s next returns `Option<V>`; `iter.Seq` is a deprecated alias until the next bootstrap |
| `slices` | done: `index`, `indexFunc` return `Option<int>`; `min`, `max`, `minFunc`, `maxFunc` return `Option<E>` instead of panicking; `Clone` is `duplicate`; identical to Go (sorts compared on random data); 1.01x Go |
| `sync/atomic` | moved to `gloss/sys/atomic`, outside the standard library: `sync`'s Atomic and AtomicInt are the public atomics |
| `sync` | done: the types are Go's (aliases through `gloss/sys`): they rest on the runtime; `onceFunc`, `onceValue`, `onceValues`. Gloss's concurrency API is here too (`tasks.gl`): `spawn`/`Task`, `Channel`, `select` with `onReceive`/`onSend`/`otherwise`, `after`; it imports Go's `reflect` (select's fallback) and `time` |
| `io` | done: as Go's; the errors (`eof`, ...) are Go's values through `gloss/sys`, so Go's readers and Gloss code agree; unexported types that share an exported constructor's name are `...Impl`; embedded fields are named |
| `fmt` | done: as Go's; prints Go's complex and `uintptr` values (through reflection and `gloss/sys`) but doesn't scan complex numbers; identical to Go's `sprintf` across verbs, flags and kinds of values; uses Go's `reflect` and `internal/fmtsort` for now |
| `os` | done: runtime-backed (system calls): made by `misc/gloss/stdport/facade`; `File`, `FileInfo`, `Process`, ... are Go's; the functions wrap Go's (no deprecated ones); `uintptr` file descriptors are `uint` |
| `testing` | done: runtime-backed, from the facade generator (generic types are generic aliases; functions naming unexported types, like `testing.MainStart`, are left out) |

`glosstool port` picks Go's portable files, as for `mips64le` (a
little-endian architecture without assembly in the standard library),
for each GOOS (`-goos`); the files that depend on the GOOS keep their
build constraints, and the port driver merges the ports for darwin,
linux, windows, plan9, js and wasip1 (`archive/tar`, `mime` and
`path/filepath` have such files). What it can't
translate it lists: `goto` that jumps both ways, `&x` of parameters and
of variables it can't make `Ref`s, `new` of unnamed non-array types,
`uintptr`. It rewrites `fallthrough` (copying the next case), `goto` (a
labeled `switch` that a forward `goto` breaks out of, or a labeled `for`
that a backward one continues), `*p` (`p.get()`, `p.set(v)`),
recover handlers that set a named result through a pointer (`defer
errRecover(&err)` becomes `defer fn() { err = errRecover(recover(), err) }()`),
`return &x`, locals used through their address (`Ref<T>(v)`, with reads
`x.get()` and writes `x.set(v)`), embedded
fields (named, with promoted selections rewritten), and pointers to slice
elements (an index, or `sys.elemRef(s, i)`).
