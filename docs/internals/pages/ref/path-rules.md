title: Rules by path
tab: Rules by path
chapter: R.6
place: 2
search: The tables of what the Gloss compiler does differently by the import path of a package: which packages keep Go's names and Go's features, which may use nil pointers, channels and tasks, every place of the front end and the back end that asks, and the list of the runtime's packages.
need: Required to compile the runtime, the prelude, the standard library and the back end as they are written. A compiler for programs alone, which finds these packages compiled, needs none of it.

One language is not enough for the whole tree. The back end was translated from Go and still has its pointers that may be `nil`, `goto` and embedded types. The runtime makes tasks and channels, which a program may only use through `std.sync`. The compiler decides by the import path which rules a package gets. There is no mark in the files and no flag on the command line.

The [[import path]] here is the compiler's own, and not what a program writes. `import std.fmt` means the package `gloss/std/fmt`, and [[B.1]] has the rule.

## Kinds of packages

Six functions answer the questions. The table has their answers, and the paths are in the order in which they have to be tried: a path belongs to the first row that has it. Every package of the tree was asked, and those of one row all gave the same six answers.

| Column | What it means |
| --- | --- |
| Runtime layer | the runtime and what it stands on. Its prelude is `internal/core` |
| Base layer | the [[base layer]]: that, and all other packages beside it, whose names are those of Go's library. Their prelude is `internal/core` too |
| `nil` pointers | a pointer may be `nil`, has a zero value, and is used without `unsafe` |
| Go's names | a capital letter makes a name `pub`, and a name is found in either case |
| Go's features | what Gloss has taken out of Go is still there: `goto`, embedding, complex numbers, `new`, constants in functions |
| Tasks | the package may write `go`, `chan`, `<-` and `select` |

{{table path-kinds}}

The path of a program is `main`, and those of its packages begin with the project's name, as in `acme/kit`. The build command refuses a project whose name would give it the rules of the tree: "`net` is the standard library's: choose another owner".

The functions, in `compiler/lib/types/predicates.gl`:

{{code compiler/lib/types/predicates.gl isRuntimeLayer}}

{{code compiler/lib/types/predicates.gl isLegacyPkg}}

{{code compiler/lib/types/predicates.gl isShrunkPkg}}

{{code compiler/lib/types/predicates.gl isBasePkg}}

{{code compiler/lib/types/predicates.gl isGoNamedPkg}}

`isTaskPkg` is `runtime` and `gloss/std/sync`. `Prelude` is `gloss/prelude`. `StrictPkg` is empty but in a tool that asks what a package would have to change. `baseRoots` are the first names of the paths of Go's library:

{{check pathrules-roots}}

| The names |
| --- |
| `archive` `arena` `bufio` `builtin` `bytes` `cmp` `compress` `container` `context` `crypto` `database` `debug` `embed` `encoding` `errors` `expvar` `flag` `fmt` `go` `hash` `html` `image` `index` `internal` `io` `iter` `log` `maps` `math` `mime` `net` `os` `path` `plugin` `reflect` `regexp` `runtime` `simd` `slices` `sort` `strconv` `strings` `structs` `sync` `syscall` `testing` `text` `time` `unicode` `unique` `unsafe` `uuid` `vendor` `weak` |

## What a package may write

Each form was given to the checker as a file of a package with each path. *Yes* means that it had nothing against it. The `x` stands for any name.

{{table path-forms}}

## Every place that asks

The checker asks once for a package and keeps the answers:

| Name in the source | It is |
| --- | --- |
| `shrunk` | `isShrunkPkg`: without Go's features |
| `tasks` | `isTaskPkg` |
| `NilPointers` | `isLegacyPkg`: with `nil` pointers |
| `goNamed` | `goNamedPkg`: a package with Go's names |
| `translatedPkg` | with `nil` pointers, but not under `gloss/` |
| `belowStd` | `gloss/sys`, what is under it, and the base layer |
| `removedOk` | with Go's features, or another name than `new`, `uintptr` and those of complex numbers |
| `isBasePath` | the importer's own copy of `isBasePkg` |
| `Prelude`, `GlossPreludePath` | `gloss/prelude`, in the front end and in the back end |
| `BasePrelude` | `internal/core` |
| `isCorePkg` | one of these two |
| `compilingRuntime` | the package is compiled with `-std` and is one of [the back end's list](#the-runtime-s-packages-to-the-back-end) |
| `runtimeSymName`, `reflectSymName` | the name of a function or a type, if it is one of `runtime` or of `reflect` |
| `isRuntimePkg`, `isNoInstrumentPkg`, `isNoRacePkg` | the same list, asked about another package |

The table has every function of the two ends that asks one of these or compares a path with a text, which is then shown. The functions above are left out. To hold the list to the source, this page's check looks in a second way: every text that is a path, such as `"internal/abi"`, has to stand in a function of the table. Six functions are excepted, for they only name things of the packages: the list of [[intrinsic functions => 4.11]], a place that looks one of them up, and in the linker and the assembler's part the names of symbols, of packages to load and of a kind of program. The packages without a `/`, such as `runtime`, are found in the first way only.

What changes is written by hand. *Runtime* in the part of the back end is `compilingRuntime`. In a line like "with Go's features: ..." the rest of the sentence holds for such packages, and the opposite for all others.

{{table path-rules}}

## The runtime's packages to the back end

The back end has a list of its own, `compiler/lib/internal/objabi/pkgspecial.gl`, with four properties:

- **Runtime**: with the flag `-std`, the package is compiled as a part of the runtime. Nothing in it may be put on the heap without being asked for, and it is always optimized.
- **Not instrumented**: no code for detectors of races and of wrong memory is added.
- **No race calls**: its functions do not report when they begin and end. Both of these are for flags that Gloss's build command does not have.
- **Conventions in assembly**: its assembly files may say which calling convention a symbol has, `<ABIInternal>`.

{{table path-specials}}

## How to test your own

Compile the tree. With a rule missing, a package of the tree is refused, and the message says which form it is. A rule too many is found by the second table: give your checker the samples under each path.
