# Self-hosting Gloss

Decided 2026-11-25: the self-hosted compiler is a **hybrid**. Its front end
is new, written in Gloss. Its back end is Go's, translated to Gloss. This
document is the plan. It extends the v1 section of plan.md.

The goal has two parts, reached in order:

1. **Self-hosted.** The Gloss compiler is written in Gloss and compiles
   itself. The programs it builds still link against Go's runtime, and
   `gloss/sys` still imports Go.
2. **Go is gone.** Gloss has its own linker, build command and runtime.
   Nothing in the toolchain or in a Gloss binary comes from Go.

## Why a hybrid

| | New in Gloss | Translated from Go |
|---|---|---|
| **What** | lexer, parser, type checker, lowering | inlining, escape analysis, walk, SSA, code generation, object files |
| **Go lines today** | syntax + types2 + noder ≈ 57k | ≈ 170k (plus generated code, regenerated) |
| **Why** | This is where Gloss differs from Go, and where the fork is hackiest: enums, unions, patterns and Option are rewritten into Go constructs inside Go's type checker, with the "Go name" layer on top. | The back end does not care about the source language. It is tuned, tested and fast to compile, and rewriting it would take years to match. |

A full translation (Go's own route off C in Go 1.5) would carry the
fork's hacks into Gloss. A compiler written entirely from scratch would
spend years on a back end as good as Go's, and generating C or LLVM IR
compiles too slowly for Gloss's compile-speed target.

## The seam: unified IR

Go's compiler already has the seam we need. `noder.unified`
(src/cmd/compile/internal/noder/unified.go) does not build `ir` from
types2 directly. It serialises the checked package to **unified IR**, a
byte string in the `internal/pkgbits` format (`writePkgStub`). Then it
reads that string back into `ir` (`readPackage`, `readBodies`). Export
data is the same format.

So the new front end's output is unified IR:

```
          new, in Gloss                         Go's, later translated
.gl ─▶ lex ─▶ parse ─▶ check ─▶ lower ─▶ unified IR ─▶ read ─▶ ir ─▶ inline/escape/walk ─▶ SSA ─▶ obj
```

- **Testable early.** The new front end can be tested end to end long
  before any back end is translated. v1 gets a flag that takes the
  unified IR from a file instead of from `writePkgStub`. Every run test
  then exercises the new front end with the existing back end.
- **No extra cost.** Go already writes and reads this format in every
  compile, so keeping the seam costs nothing. Later, the bytes can become
  an in-memory structure.
- **One format for exports.** Packages compiled by the two compilers
  interoperate during the transition, because both write the same export
  data.

The lowering targets Go-level constructs, as v1's lowering does now:

- enums become tagged structs;
- patterns become tests and assignments;
- `?` becomes an early return;
- context becomes a parameter.

Once we own the back end, it can learn native operations (Option niches,
match tables) where that pays.

## Milestones

Each milestone has a gate: a check that must pass before the next one
starts. Compile time is measured with misc/gloss/perf at every gate.

### M0: Ground rules (days)

- **Location** (done 2026-11-25). `src/cmd/glossc` started as a copy of
  the standalone `gloss-compiler` project, which stays as it was. It is
  a program built by v1 with `gloss build`; its packages import each
  other by relative path (`"./syntax"`), which in the Gloss tree name
  the tree's packages (`cmd/glossc/syntax`) under both `go` and
  `gloss`.
- **Bootstrap.** v1, the Go fork, is the bootstrap compiler. glossc's
  source may use only what v1 compiles. Later, the rule becomes "what
  the previous glossc release compiles", as Go's is.
- **Targets.** darwin/arm64, linux/arm64 and linux/amd64. Other ports
  come after M4.
- **Speed target.** glossc, built by itself, compiles Gloss by Example
  and gloss/std at least as fast as v1.

### M1: Front end checks code (the largest new piece)

The lossless CST and the AST views already exist (≈ 4.8k lines). Build on
them:

1. **Packages and imports.**
   - Relative imports, the implicit package name and `pub`, with the
     rules in internal/gloss.
   - Reading imported packages' export data. That needs a unified-IR
     *type* reader, a port of the importer half of noder (≈ 2k lines).
2. **Resolver.** Scopes, the prelude, qualified and destructured
   imports, overload sets.
3. **Type checker** with Gloss's semantics native:
   - enums, unions, tuples, Option and Result;
   - patterns and exhaustiveness;
   - lazy Seq, non-nil pointers;
   - generics in `<>`, labeled arguments, implicit context.

   It has no Go-name layer: names keep their case, and `pub` alone
   exports.

**Not in M1:** packages that import Go (`gloss/sys` and below). v1 keeps
compiling them, and glossc reads their export data.

**Gate:**
- glossc checks gloss/std, doc/byexample and test/gloss.
- On every errorcheck test, its diagnostics match v1's, line for line.
  Where they differ, glossc's are better and the test changes.

Fuzz the parser against v1's, as glosstool already does.

### M2: Lowering to unified IR

- Write unified IR for a checked package. Mirror noder/writer.go
  (≈ 3.9k lines), driven by glossc's own types rather than types2's.
- Add a v1 flag, `-glossunit=file`, that skips syntax and types2 and
  reads the package from that file. It is ~20 lines in `unified`.
- `gloss build -compiler=glossc` runs glossc and then v1's back end.
- Decide here:
  - **generics:** Go's shaped generics or monomorphisation;
  - **enum layout:** the overlapping layout in plan.md §1 or v1's.

**Gate:**
- Every test/gloss run test passes with `-compiler=glossc`.
- Every byexample output matches, and so do the gloss/std tests.
- glossc's front end is no slower than syntax + types2 + writer for the
  same packages.

**Status (2026-11-27):** the correctness gates pass; the speed gate
doesn't yet.
- test/gloss: 59 of 59 run programs match (`GLOSS_SURVEY=1 gloss test -run
  UnitSurvey ./unified` in cmd/glossc).
- byexample: 80 of 80 runnable examples match v1's output
  (`GLOSS_BYEXAMPLE=1 gloss test -run ByExample ./unified`).
- gloss/std: 18 of 18 packages' tests pass compiled by glossc's front end
  (`misc/gloss/frontend-test.sh`). It runs glossc with `GLOSSFRONT`, which
  makes glossc check the named packages itself and hand the unit to v1's
  back end with `-glossunit`.
- Speed, over gloss/std (2026-11-27). The gate compares glossc's front
  end with v1's syntax + types2 + writer; v1's `-bench` now splits its old
  fe:parse into parse, typecheck, write and read.
  - glossc's front end takes 103ms against v1's 91ms (1.13×; it was 6.4×).
    By phase: parse 14 vs 10ms, check 46 vs 60ms, write 46 vs 28ms.
  - Reading the units takes 70ms, against v1's 59ms for its own.
  - Most of the gain came from the enum layout (below), which shrank
    ast.Expr from 456 bytes to 24. What's left is spread across the
    writer and the parser.
  - Tools: `GLOSS_FRONT_TIME`, `GLOSS_FRONT_PROF`, TestFrontBench
    (FRONTBENCH=path,path) and TestWriteBench.
- Enum layout (decided 2026-11-27). v1's layout is kept, with one
  change: a payload field of a named struct or array type gets a slot of
  its underlying type. Payloads of different named types with the same
  underlying type then share a slot, and reading or writing one is a
  free conversion. Gloss's enums, unions and tuples keep slots of their
  own types. The overlapping layout in plan.md §1 isn't adopted.
- Decision still open: generics. The writer keeps Go's shaped generics.

### M3: glossc's front end is the only front end (redefined 2026-11-27)

The original M3, translating the back end with `glosstool port`, was
done by the translation-first order (see "Status and order"): the whole
toolchain is translated Gloss under `cmd/glossc/backend/`, and
`selfhost.bash` checks the bootstrap. What remains of the front-end
plan is to make glossc's own front end (`cst`, `ast`, `check`,
`unified`) compile everything, and delete the translated `syntax` and
`types2`.

1. **Survey.** Build the toolchain, the base layer and every test with
   `GLOSSFRONT` naming everything, and sort the failures by package and
   cause, as M2's survey did.
2. **Close the gaps** the survey finds. Known so far: a method called
   through a type parameter (gloss/ui's `parent.newMarker`); the base
   layer's Go forms (`goto`, embedding, nil pointers, `iota`) through
   the writer.

   Status 2026-11-29, after the stdlib rewrite:
   - gloss/ui compiled with `GLOSSFRONT=gloss/ui`, apart from the
     gaps below.
   - Closed: methods through type parameters; `if val Ok(v)` and match
     on a Go `(v, err)`; constants in patterns; `unsafe.Slice`/
     `String`/`SliceData`; unions from another package (the field
     package and v1's unclosed `gloss:"variant` tag); defaults of a
     function named like a type.
   - Open, all from the new stdlib:
     - instances of generic methods: `req.json<T>()`,
       `v.captures<T>()`, `self.spawn<void>`, in html, regex, url, sync
       and test/gloss stdv2;
     - pipelines into a generic function: `xs.iter() |> enumerate`, in
       test/gloss prelude2;
     - `"golang/..."` imports, which gloss/ui/gui's tests use;
     - the importer tests' Go `fmt`, which moved.
   - Survey: 61 of 63. Gloss by Example: 80 of 80.
3. **Make it the default**: glossc runs its front end for every
   package; `GLOSSFRONT` goes.

   Done 2026-11-29: glossc's front end compiles every package, glossc
   included (`selfhost.bash`: stage 1 and stage 2 the same bytes);
   test/gloss 95/95, Gloss by Example, the gloss/... and cmd/glossc/...
   tests, and gloss/... built for Linux all pass, and building gloss/...
   and cmd/glossc takes 10s against v1's 11s. `GLOSSFRONT=v1` (v1's
   front end) and `GLOSSFRONT=prefix,...` stay for bisecting until
   step 4; the go command keys its cache by `GLOSSFRONT`.
4. **Delete** `backend/syntax`, `backend/types2` and the parts of
   `backend/noder` that read syntax trees. The tools that use them
   (gofmt, vet, the LSP) move onto `cst` and `check`.

   Done 2026-11-30: glossc reads only its front end's unit (noder keeps
   the unit and export data readers); `gloss fmt` is cmd/glossc/format
   and the language server cmd/glossc/lsp, both on `cst` and `check`;
   glosstool's Go-porting and migration commands are gone; and
   `backend/syntax`, `backend/types2`, `backend/importer`,
   `backend/midway` and `backend/rangefunc` are deleted. Generics keep
   Go's shapes (the writer's dictionaries).

The decision on generics (shapes or monomorphisation) is taken here.

**Gate:**
- glossc builds itself with only its own front end, and `selfhost.bash`
  still finds stage 1 and stage 2 the same bytes;
- test/gloss, Gloss by Example, gloss/std, gloss/ui, the base layer's
  and the toolchain's tests pass;
- compile time is within 1.15x of the translated front end's;
- `backend/syntax` and `backend/types2` are gone.

Then the translated back end is rewritten idiomatically (`?*T` for nil,
no embedding, no `goto`), package by package.

### M4: Self-hosting

1. v1 builds glossc (stage 1).
2. Stage 1 builds glossc (stage 2), and stage 2 builds glossc (stage 3).
3. Stages 2 and 3 must be byte-identical.
4. Stage 2's compile time is measured against v1's.

`gloss build` uses glossc by default. v1 is frozen at a tag, kept only to
bootstrap, and its Gloss-specific layers are deleted from the Go
compiler:

- types2's gloss_*.go;
- syntax's Gloss grammar;
- the Go-name machinery.

**This is milestone 1 of the goal: self-hosted.**

### M5: Linker and build command

- **Linker.** Translate cmd/link (≈ 25k lines in ld, plus the arch
  packages), or write a smaller Mach-O/ELF linker for the three targets.
  Decide after M3 shows how well translation goes.
- **Build command.** Write a new `gloss` build command in Gloss: packages,
  the build cache, test running and the LSP host. It is much smaller than
  cmd/go, because Gloss has no modules, no GOPATH and no vendoring. The
  LSP (glosstool) moves onto glossc's front end, which was designed to
  serve it. (Done: cmd/glossc/lsp.)

### M6: Runtime

The goal's second milestone, "Go is gone", is reached here.

- **Runtime in Gloss:**
  - the allocator and garbage collector;
  - the scheduler: Tasks and Channels are library code, so the runtime
    only needs threads and parking;
  - maps, strings, slices, panics, stack growth and the system-call
    layer;
  - the assembly the runtime needs, for the three targets.
- **gloss/sys** gets its own implementation instead of importing Go.
- The **Go import path is removed**: `.go` files, Go interop, and the
  translation from `(v, err)` to Result (removed 4 Dec 2026).

This needs the language features that are only planned today:

- unsafe code;
- foreign functions;
- attributes, the equivalent of `//go:nosplit`, `//go:linkname` and
  `//go:noescape`.

## Prerequisites for M3

These are measured on the packages to translate (non-test files,
generated rules excluded):

| | Count | Needed |
|---|---|---|
| `== nil` / `!= nil` | ≈ 2,550 | `Option<*T>` and `Option<interface>` the size of a pointer, with `None` as nil |
| `unsafe.` | ≈ 150 | v1's `unsafe` is enough for M3; M6 needs the planned unsafe code |
| `goto` | ≈ 130 | Rewrite by hand into labeled loops, or support `goto` |
| struct embedding | throughout `ir` (`miniExpr`, `miniNode`) | Composition must translate (glosstool port reports it today) |

- **Pointer-sized Option** (done 2026-11-25). This one decides the
  compiler's speed. The back end's data structures are pointer graphs
  with nil for "absent", and doubling their size would slow the compiler
  and grow its memory. v1 now stores `Option<*T>` as the pointer, with
  nil for `None`. Missing pointers are written `?*T` (planned, short for
  `Option<*T>`), and `?.` and `??` chain and default them, as in
  JavaScript.
- **Port tool update.** `glosstool port` still writes the
  syntax from before v1 (`Ref[T]`). It must emit v1's:
  - `*T`;
  - `Option` where a value is compared with nil;
  - methods in braces;
  - `<>` generics.

  It needs a mode that keeps Go's API names, because the back end is
  internal and doesn't need idiomatic renaming.
- **Concurrency.** The back end compiles functions in parallel.
  `sync.spawn`, `Channel`, `Mutex` and `WaitGroup` cover what it uses.
  Check that they cost no more than goroutines.
- **Performance parity of compiled Gloss.** Check that List and Option
  methods, bounds checks and enum switches compile to what the
  equivalent Go does. Any gap shows up directly as slower compiles, so
  the M3 spike measures it.

## Status: Go is gone (2026-11-25)

Both parts of the goal are reached: Gloss builds itself, and nothing in
the toolchain or in a Gloss binary comes from Go. The tree has no Go
source left, and building it needs no Go toolchain.

- **Base layer.** The runtime and every package that was Go's standard
  library (and its vendored golang.org/x packages) are Gloss files in
  place, translated by `glosstool port -base` for darwin/arm64,
  linux/arm64 and linux/amd64. They keep Go's names, exports, pointers,
  `goto`, `iota`, type switches and composite literals (types2's
  `IsGlossBasePath`; the parser's `GlossBaseMode`), and get no prelude
  and no `gloss/std` shadowing. Methods declared in another file than
  their type's go in `extend T { ... }` blocks. The runtime's machine code
  is Go's but for alignment nops and a few spills. Gloss has no cgo:
  runtime/cgo, runtime/race and plugin are gone. Their tests (Go's) are
  gone too.
- **Toolchain.** glossc, glossasm, glosslink, glosstool and gloss
  (`src/cmd/glossc`) are the sources now; Go's cmd/ tree, port.sh and the
  rest of Go's tooling are deleted. The gloss command runs only the Gloss
  tools, and collects no telemetry.
- **Bootstrap.** `misc/gloss/install.sh` builds the toolchain with a Gloss
  toolchain (the installed one, or `$GLOSS_BOOTSTRAP`), twice;
  `misc/gloss/bootstrap.sh` makes one for a machine without one.
  `misc/gloss/selfhost.bash` checks that stage 1 and stage 2 are the same
  bytes.
- **Tests.** test/gloss runs with `misc/gloss/testgloss`, written in Gloss.

Still to do: glossc's own front end (M1, M2) replacing the translated
`syntax` and `types2`; rewriting the translations idiomatically (`?*T`
for nil, no embedding). (Since 2026-12-02 the toolchain calls itself
gloss0.2-devel, and the gloss command is a new one, written in Gloss:
`cmd/glossc/build`.)

## Status: self-hosted (2026-11-25)

**Gloss builds itself, toolchain and all.** Every program of the
toolchain is written in Gloss:

| Program | Is | Source |
|---|---|---|
| `gloss` (`bin/gloss`) | the build command (Go's go command until 2026-12-02) | `cmd/glossc/gloss`, `cmd/glossc/build` |
| `glossc` | the compiler | `cmd/glossc`, `backend/...` |
| `glossasm` | the assembler | `cmd/glossc/glossasm`, `backend/asm/...`, `backend/asmmain` |
| `glosslink` | the linker | `cmd/glossc/glosslink`, `backend/link/...`, `backend/linkmain` |

with the `cmd/internal` packages they share in `cmd/glossc/internal`.
They are Go's, translated by `glosstool port` (~880k lines, regenerated
by `backend/port.sh` in about three minutes). `misc/gloss/selfhost.bash`
checks the bootstrap:

- stage 1, the four built by the bootstrap toolchain (Go's go command,
  compile, asm and link), and stage 2, the four built by stage 1's gloss
  running its glossc, glossasm and glosslink, are the same bytes;
- programs are the same bytes built by either toolchain: all of Gloss by
  Example, with the runtime (and its assembly) and standard library built
  by the Gloss tools.

`bin/gloss` is the Gloss go command, which runs glossc, glossasm and
glosslink (`GLOSSBOOTSTRAP=1` runs Go's compile, asm and link).
`misc/gloss/install.sh` builds the toolchain with the bootstrap tools and
installs the Gloss ones only if their translation is of the current Go
sources (`backend/SOURCES`, `backend/stamp.sh`); after changing the Go
sources of the compiler, assembler, linker or go command, run `port.sh`.

The translated packages keep Go's nil pointers and struct embedding
(types2's `isLegacyPkg`, `isToolchainPort`), and Go's style. Still Go:
the runtime and the standard library's Go packages that Gloss code and
the toolchain link (M6), and the vendored golang.org/x modules. glossc's
own front end (`syntax`, `cst`, `ast`) is to replace the compiler's (M1,
M2).

## Status and order (revised 2026-11-25)

The port tool turned out to translate compiler code well: v1's `syntax`
package (11k lines) translates with a handful of scripted fix-ups
(`src/cmd/glossc/backend/port.sh`), passes its own tests, and parses as
fast as the Go original (2.9M lines of the standard library in ~0.9s
either way). So the order changes, not the end state:

1. **Self-host by translation first.** Translate all of v1's compiler
   (`types2`, which holds Gloss's rules, `noder`, the middle and back
   ends) into `cmd/glossc/backend/...` and build glossc from it, until
   glossc compiles itself (M4).
2. **Then the native front end** (M1, M2): glossc's own lexer, parser
   and type checker replace the translated `syntax` and `types2`
   package by package, checked against the translated ones.

Translated packages live under `cmd/glossc/backend/` and are exempt from
the no-nil rules, as the ported standard library is, until they are
rewritten with `?*T`.

## Original order of work

M1 and the two M3 prerequisites (the Option niche and the port tool)
are independent. Work on them in parallel: the niche helps every Gloss
program now, and the spike shows the size of M3 before we commit to it.

1. M0.
2. In parallel:
   - M1;
   - the Option niche in v1;
   - the port tool for v1.
3. The M3 spike on `ssa`.
4. M2.
5. M3.
6. M4.
7. M5.
8. M6.
