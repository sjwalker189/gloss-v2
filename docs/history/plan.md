# Gloss — a fork of Go with sum types, tuples and implicit context

## v1 (decided 2026-11-24)

This section supersedes the rest of the document where they differ; the
sections below are the original design.

- **Compilers.** v1 is this fork of Go's toolchain. Once v1 is settled,
  the compiler is rewritten in Gloss itself (self-hosting). The Odin
  rewrite is canceled. The Odin design's language changes (`void`,
  64-bit `int`, no Go interop, const generics, foreign functions, unsafe
  code, attributes, modules) carry over as the self-hosted compiler's
  plan: the "Planned" notes in Gloss by Example.
  The self-hosted compiler is a hybrid, a new front end in Gloss with
  Go's back end translated to it: doc/gloss/selfhost.md.
- **Standard library.** The smallest core: `fmt`, `strings`, `strconv`,
  `math`, `errors`, `io`, `os`, `testing` and what they are built on
  (doc/gloss/stdlib.md). Packages are added when the self-hosted
  compiler needs them; until then `import "P"` falls back to Go's.
- **Declarations.** Keyword first: `struct T {}`, `enum T {}`,
  `interface T {}`; `type` stays for aliases and other defined types.
- **Methods** are declared in their type's braces, with the receiver
  `self`: `fn m()` takes a copy, `mut fn m()` a pointer.
  `pub struct T { pub fn get() string { return "" } }`.
- **Imports.** `import "fmt" as format` (alias) and
  `import "fmt" as { printf }` (destructure), `import "fmt" as *` (all).
- **`todo "message"`.**
- **Generics in angle brackets**: `fn f<T any>`, `List<int>`,
  `map<K, V>`. In an expression `name<` is type arguments when a type
  list closed by `>` follows and the `>` is followed by `(`, `.`, `,`,
  `)` and the like (C#'s rule); otherwise `<` is less than.
- **Pointers.** No `Ref[T]`: Go's pointer and reference semantics, with
  Gloss's non-nil guarantee (an absent pointer is `Option[*T]`).
- **Iterators are lazy by default.** The eager List/Map methods are gone:
  transformations return `Seq`s; `collect()` makes a List.
- **No concurrency syntax.** Goroutines and channels are library types
  in `sync`: `spawn(() => f(x))` returns a `Task[T]` (`wait`, `done`),
  `Channel[T](n)` has `send`, `receive` (an Option), `close`, and
  `select(ch.onReceive(v => ...), ch.onSend(x, () => ...),
  otherwise(() => ...))` returns the chosen case's value. The parser
  lowers a select whose cases are written in the call to Go's select
  statement; other calls select by reflection. `go`, `spawn`, `chan`,
  `<-` and the `select` statement are errors in Gloss code.
- **Typestate is removed** (methods of instantiations, move types).

`glosstool v1` migrates code written for the earlier syntax.


## Context

People like Go for its fast compiles, fast runtime and simple tooling, and complain about its weak domain modelling: no sum types, `(T, error)` boilerplate, no tuples, verbose closures, no exhaustiveness checks, and `ctx context.Context` passed through every function. **Gloss** is a true fork of the Go toolchain (go1.27.0, already installed at `$(go env GOROOT)`) that adds:

- Rust-style enums and TS-style unions
- first-class tuples
- arrow functions and functional collection APIs
- exhaustive `switch`/match
- Odin-style explicit overloads and casts
- Rust-style typestate
- struct literals whose type is inferred, and smart spread
- an Odin-style implicit `context`

Compile times and runtime performance must stay at Go's level.

Decisions made with the user:
- **True fork** of `go` (not a transpiler).
- **Gloss code can import any Go package** (the stdlib and Go modules). Go's `(v, err)` returns arrive in Gloss as `Result` (see §14).
- **`Result`/`Option` + `?`** is how errors work.
- The name is **Gloss**: `.gl` files and a `gloss` CLI.

## Core architectural principle: lower before the backend

The Go compiler pipeline is `syntax` (parse) → `types2` (type-check) → `noder` (unified IR writer/reader, export data) → `ir`/`typecheck`/`walk` → `escape`/`inline` → `ssa`.

**Every Gloss feature is parsed in `syntax`, checked in `types2`, and lowered to existing Go constructs in `noder`.** `ir`, `walk`, `escape`, `inline`, `ssa` and the per-arch backends stay unchanged. This gives:
- **Runtime performance:** generated code is ordinary Go IR, so the optimizer and register ABI already handle it.
- **A small fork diff:** rebasing onto new Go releases stays tractable.

New code goes into new packages so conflicts with upstream stay rare:
- `cmd/compile/internal/gloss/lower`: type and expression lowering
- `cmd/compile/internal/gloss/exhaust`: pattern exhaustiveness (Maranget usefulness algorithm)
- `cmd/compile/internal/gloss/movecheck`: flow-sensitive use-after-move for typestate

Existing files get only small hooks.

The one deliberate exception is the runtime, which needs a small change for implicit context (see §12).

### Dual-mode compiler
- `.go` files keep exact Go semantics. The runtime and internal packages are still written in Go and must compile unchanged.
- `.gl` files use Gloss semantics. A per-file flag (`syntax.GlossMode`) and a per-package flag (`types2.Config.Gloss`) control this.
- A package is either all `.go` or all `.gl`.
- Gloss packages import Go packages with ordinary `import "net/http"` syntax. Go packages importing Gloss packages is out of scope for now.

## Language design (syntax sketches)

Go syntax is the baseline. Existing Go stays valid in `.gl` files unless it is noted otherwise below.

### 1. Enums (nominal tagged unions)
```gloss
type Shape enum {
    Circle{ r float64 }
    Rect{ w, h float64 }
    Empty
}
type Option[T any] enum { Some(T); None }
type Result[T, E any] enum { Ok(T); Err(E) }

val s = Shape.Circle{r: 1}
var s2 Shape = .Rect{w: 2, h: 3}      // leading-dot variant, enum inferred from expected type
```

**Lowering:** a struct `{ tag uint8; <per-variant payload fields> }`.
- v1 lays payloads out without overlap. This is simple and keeps the GC safe.
- v2 overlaps payloads into a shared region for pointer words and a shared region for scalar words, so the GC pointer bitmap stays static.
- A niche optimisation stores `Option<*T>` (any enum with an empty first variant and a second holding one pointer) as the pointer, with `None` as nil. Done 2026-11-25. Maps, slices and funcs can be nil in Gloss, so their Options keep the tag.

Methods and generics work as they do for structs.

### 2. Unions (structural, TS-style)
```gloss
type ID = int | string
func show(x int | string | nil) string {
    if x is string { return x }        // flow narrowing
    return switch x { case int: itoa(x); case nil: "none" }
}
```
- Unions are canonicalised, so `A|B` and `B|A` are the same type.
- `T → A|T` is an implicit injection, and `A|B → A|B|C` is implicit widening.
- **Lowering:** an anonymous compiler-generated enum (tag plus payload) with no interface boxing, so small unions don't allocate.
- Go's existing constraint unions (`~int | string`) in type-parameter constraints keep their meaning. Value-position unions are new.

### 3. Tuples
```gloss
func divmod(a, b int) (int, int) { return a / b, a % b }
val t = divmod(7, 2)        // t: (int, int)
val q, r = t                // destructure
print(t.0, t.1)
f(...t)                    // spread into params
val pairs = [](string, int){("a", 1)}
```
- **Lowering:** an anonymous struct `struct{ _0 T0; _1 T1 }`.
- Calls whose results are destructured immediately keep Go's multi-register return ABI, so they cost nothing extra. Results are packed into the struct only when the value is used as a tuple.
- `(x)` is a parenthesised expression, `(x,)` is a 1-tuple and `()` is unit.

### 4. Arrow functions
```gloss
val double = (x int) => x * 2
xs.map(x => x * 2)                       // param type inferred from expected func type
xs.forEach((x, i) => { log(i, x) })
```
- Lowered to `FuncLit`.
- Parameter types come from the target type. Result types come from the body.
- This needs a staged generic inference in `types2/infer.go`: infer `T` from the other args, check the arrow body with `T` bound, then infer `U` from the body.

### 5. Functional patterns
- **Generic methods**, statically dispatched. They cannot satisfy interface methods, which is the reason Go forbids them, so the rule removes that blocker.
- **Methods on builtin types**, declared in the stdlib prelude (`gloss/core`): `xs.map`, `.filter`, `.reduce`, `.find`, `.some`, `.every`, `.flatMap`, `.groupBy`, map `.entries()`, and so on.
- **Lazy chains** over Go 1.23 range-over-func iterators: `xs.iter().filter(p).map(f).collect()`.
- **Perf gate:** after inlining, a closure literal passed to `map`/`filter` must devirtualize to a direct loop. This is verified with `-gcflags=-m` and benchmarks against hand-written loops.

### 6. Exhaustive switch and patterns
```gloss
val area = switch s {
case .Circle{r}:          math.Pi * r * r
case .Rect{w, h} if w == h: w * w
case .Rect{w, h}:         w * h
case .Empty:              0
}
```
- A `switch` over an enum, union or `bool` must be exhaustive unless it has `default`. Missing cases are reported as a compile error.
- In expression position, `switch` is an expression whose arms are single expressions.
- Patterns: variant (named or positional), nested, literal, `_`, a type (for unions), and `if` guards.
- **Lowering:** a tag switch plus bindings.
- Exhaustiveness checking is in `gloss/exhaust`.

### 7. Explicit overloading (Odin `proc{}`)
```gloss
func areaCircle(c Circle) float64 { ... }
func areaRect(r Rect) float64 { ... }
func area = { areaCircle, areaRect }
```
- Overloads are resolved at the call site by argument types. A call that matches none or more than one candidate is a compile error.
- **Lowering:** a direct call to the chosen function. There is no runtime cost.

### 8. Typestate (Rust-style)
```gloss
type Open struct{}; type Closed struct{}
type File[S any] move struct { fd int }          // `move` = affine type

func (f File[Closed]) open(p string) Result[File[Open], IOError]  // value receiver consumes f
func (f *File[Open]) read(b []byte) Result[int, IOError]          // pointer receiver borrows
func (f File[Open]) close() File[Closed]

val f = File[Closed]{}.open("x")?
f.read(buf)?
val g = f.close()
f.read(buf)   // error: use of moved value f
```
Two additions:
- **Methods on specific instantiations** (`File[Open]`). This extends `types2` method-set lookup. They are lowered to mangled free functions and are static-dispatch only.
- **Move checking** in `gloss/movecheck`: a flow-sensitive "definitely moved" dataflow over each function's CFG, run on syntax plus `types2.Info`.

v1 rules for `move` values:
- Copying a `move` value moves it.
- `&x` is allowed only as an immediate method-receiver borrow.
- Closures capture by move.
- A `move` value can be stored only in other `move` types or `Option`/`Result`.

Linear "must consume" types are a later extension.

### 9. Inferred struct literals
```gloss
func mk() User { return { name: "a", age: 3 } }
save({ id: 1, tags: { "x" } })
```
- `types2/literals.go:compositeLit` already takes a `hint` type for elided nested literals. Gloss extends that to every context that has an expected type: return, assignment, argument, field, element, and `switch` arm.
- A bare `{...}` with no expected type is an error.
- In `if`/`for`/`switch` headers, the literal must be parenthesised. This is the same rule Go already has.

### 10. Smart spread
```gloss
val u = User{ ...dto, id: newID }   // copy same-named fields; explicit fields win
val v = { ...a, ...b }              // with an expected type; later spreads win
```
- Target fields are filled by name from the spread sources. Extra source fields are ignored.
- A field with the same name but a different, non-assignable type is a compile error, never a silent skip.
- Assigning a source field to its target follows the same conversion rules as normal assignment.
- **Lowering:** the source is evaluated once into a temp, then turned into a plain composite literal.

### 11. Odin-style casting
Go's untyped-constant rules already match Odin: `var f float32 = 1` is valid. Gloss keeps them and adds Odin's explicit forms:
- `cast(T)x` is a value conversion. `T(x)` remains a synonym.
- `transmute(T)x` reinterprets bits when the sizes are equal, and replaces `math.Float64bits`/`unsafe` tricks.
- `auto_cast x` converts to the expected type.
- Like Odin, there are no implicit conversions between variables of different types.

### 12. Implicit context (Odin)
```gloss
func handle(r Request) Response {
    context.logger.info("start")
    context.deadline = time.now().add(5 * time.second)  // scoped: this call + callees
    return fetch(r)                                      // sees new deadline, no ctx param
}
```
- `context` is a builtin of type `gloss/core.Context`. It holds:
  - `logger`
  - `deadline` and `cancel` (this replaces `context.Context` plumbing)
  - `values`, a typed-key store (`context.get[RequestID]()`)
  - `rand`
  - `allocator`, a hook for future arenas
- **Implementation:** a `*Context` pointer stored in the goroutine struct `g` (`runtime/runtime2.go`). This adds no ABI change and no hidden parameter. Reads are a load through `g`, which is register-resident on amd64 and arm64.
- **Scoping:** a function that assigns to `context.*` copies the context, points `g` at the copy, and restores the old pointer on every exit, including panic unwinding. The restore reuses the open-coded `defer` machinery.
- **Placement:** in v1 the copy is heap-allocated. In v2 it lives on the stack, and `runtime/stack.go:copystack` adjusts `g.glossctx` the way it adjusts defers.
- A `go` statement gives the new goroutine a copy of the parent's context.

### 13. Errors
- `Result[T, E]` and `Option[T]` live in the prelude.
- Postfix `?` propagates `Err`/`None`. It is lowered to a tag check plus an early return.
- `E` is converted to the enclosing function's error type through an `into`-style conversion (an `E → F` overload set). This is a later addition. v1 requires identical types.

### 14. Go interop: `(v, err)` becomes `Result`

*Removed 4 Dec 2026: a `(v, err)` call is an ordinary tuple, whatever package declares it.*

```gloss
import "os"
import "strconv"

val f = os.Open("x")?                      // Go: (*os.File, error) → Result[*os.File, error]
val n = strconv.Atoi(s)?                    // Result[int, error]
os.Remove("tmp")?                          // Go: error → Result[(), error]
val k, v = strings.Cut(s, "=")              // (string, string, bool) stays a tuple
```
**Rule.** When a Gloss call reaches a function or method declared in a **Go** package, and that function's last result is exactly `error`, the call's type changes:

| Go signature | Gloss type |
|---|---|
| `func() error` | `Result[(), error]` |
| `func() (T, error)` | `Result[T, error]` |
| `func() (T1, T2, error)` | `Result[(T1, T2), error]` |

Every other Go signature is unchanged. Comma-ok `(T, bool)` results stay tuples.

**Lowering.** The call becomes `val v, err = f(); if err != nil { Err(err) } else { Ok(v) }`. It is inlined, with no allocation and no wrapper function.

**Function values.** A Go function used as a value (`val g = os.Open`) gets the converted signature through a compiler-generated adapter closure.

**Gloss types implementing Go interfaces.** Suppose a Gloss method is `Read([]byte) Result[int, error]` and its type is assigned to `io.Reader`. When the conversion would make the signatures match, the checker accepts it and generates an adapter method with the Go signature `(int, error)`. The adapter is emitted next to the type, the same way Go emits method wrappers today. Go code can then call Gloss values through interfaces such as `io.Reader`, `http.Handler` and `sort.Interface`.

**Other Go features.** Go generics, interfaces, channels and `defer` are used as-is, because the core of Gloss is Go.

**Context.** Context lives in `g`, so Go code called from Gloss carries it through unchanged. A Gloss callback that Go invokes, for example an `http.Handler`, sees the context of the goroutine it runs on. Go's `context.Context` gets bridge helpers in `gloss/core`: `context.toGo()` and `context.fromGo(ctx)`.

**Implementation.** Each package already records in its export data whether it is Gloss or Go (a new flag). Call checking in `types2/call.go` applies the conversion when the callee's package is a Go package. Interface satisfaction in `types2/lookup.go` applies the adapter rule, and `noder` emits the adapters.

## Implementation map (files to touch)

All paths are under `src/` in the fork.

| Area | Files |
|---|---|
| Lexer/parser/AST | `cmd/compile/internal/syntax/{tokens.go,scanner.go,parser.go,nodes.go,printer.go,walk.go}`: tokens `=>`, `?`, `is`, `enum`, `move`, `cast`, `transmute`, `auto_cast`, `context`; nodes `EnumType`, `ArrowFunc`, `TupleExpr`, `SpreadExpr`, `SwitchExpr`, `Pattern`, `OverloadDecl`, `TryExpr` |
| Type checker | `cmd/compile/internal/types2/`: new `enum.go`, `tuple_value.go`, `overload.go`, `pattern.go`; hooks in `expr.go:exprInternal`, `literals.go:compositeLit`, `stmt.go:stmt` (switch), `assignments.go:assignment`, `conversions.go`, `infer.go` (staged arrow inference), `lookup.go`/`methodset` (generic and instantiation-specific methods), `union.go` (value unions) |
| Lowering | `cmd/compile/internal/noder/writer.go` calls `gloss/lower` to emit ordinary IR. Lowered types are synthesized `types2.Struct`s, cached per source type |
| Export data | `internal/pkgbits` + `noder/{writer,reader}.go` + `cmd/compile/internal/importer/ureader.go`: new codes for enum, union, value-tuple, overload set, `move`, and instantiation-specific methods. Export data keeps **source-level** types so importers type-check against real enums |
| New packages | `cmd/compile/internal/gloss/{lower,exhaust,movecheck}` |
| Runtime | `runtime/runtime2.go` (`g.glossctx`), `runtime/proc.go` (inherit in `newproc`), `runtime/stack.go` (v2 adjust) |
| Build tool | `go/build` and `cmd/go/internal/{load,work}` recognise `.gl` files and Gloss packages. The binary is renamed `gloss` (`gloss build/run/test/fmt`). The import syntax stays Go-identical so `go/build`'s import reader works |
| Stdlib | Go's stdlib is used directly. A new small `src/gloss/core` holds the prelude: `Option`, `Result`, `Context`, collection methods and iterators |
| Go interop | `types2/call.go` (convert `(v, err)` to `Result`), `types2/lookup.go` (adapter rule for interface satisfaction), a Gloss/Go package flag in export data, and adapter-method emission in `noder` |
| Tests | `types2` testdata framework (`/* ERROR */` comments, `check_test.go`) extended to `.gl`; `$GOROOT/test` `run.go` harness with `// run` / `// errorcheck` used for `test/gloss/*.gl` |

## Milestones

Each milestone is independently shippable and gated on the perf checks in Verification.

- **M0 — Fork and plumbing.**
  - Clone `go.googlesource.com/go` at tag `go1.27.0` into `gloss-v2`. Keep an `upstream` remote.
  - Build with `src/make.bash` using the installed Go 1.27 as `GOROOT_BOOTSTRAP`.
  - Add `.gl` recognition, `GlossMode`, the `gloss` CLI and the test harnesses.
  - Exit criterion: hello world in `.gl` compiles with Go semantics.
- **M1 — Checker-only sugar:** arrow functions, inferred struct literals, spread, overload sets, `cast`/`transmute`/`auto_cast`. None of these need new types.
- **M2 — Tuples.**
- **M3 — Enums, exhaustive switch/patterns, `Option`/`Result`, and `?`.** This is the largest milestone.
- **M3b — Go interop:** `(v, err)` → `Result` at call sites, adapter closures, and adapter methods for Go interfaces.
- **M4 — Unions:** lowered to anonymous enums, plus `is` narrowing.
- **M5 — Generic methods and builtin-type methods,** then the functional `gloss/core` APIs and lazy iterators.
- **M6 — Implicit context:** runtime plus compiler, v1 heap copy.
- **M7 — Typestate:** instantiation-specific methods and `movecheck`.
- **M8 — `gloss/core` polish:** idiomatic helpers over the Go stdlib, such as context bridges and `Option`-returning lookups.
- **M9 — Tooling:**
  - `gloss fmt`, built on `syntax/printer.go`.
  - A Gloss LSP built on the fork's `syntax` and `types2`. gopls cannot be used because it depends on `go/types`.
  - Debugger support for enums, unions and tuples: done 5 Dec 2026 (DWARF variant parts, DW_LANG_Gloss, lldb formatters in misc/gloss/lldb; Delve dropped).

Then: overlapped enum layout (v2), stack-allocated context (v2), `into` error conversion, linear types.

## Verification

- **Unit and error tests per feature:**
  - Positive cases are `// run` programs under `test/gloss/`.
  - Negative cases are `.gl` files under `types2` testdata with `/* ERROR "..." */` markers. They cover non-exhaustive switch, use after move, ambiguous overload, a bare `{}` with no expected type, and spread type mismatch.
  - Run with `cd src && go test cmd/compile/internal/types2 cmd/compile/internal/gloss/... && go test cmd/internal/testdir -run=Test/gloss`.
- **No regression for Go:**
  - Run `src/all.bash` on every milestone so the runtime and std (`.go`) still build and pass.
  - Run `toolstash -cmp` to show that `.go` output is bit-identical to upstream.
- **Compile-time gate:** compile a fixed corpus of Gloss programs and the equivalent Go programs with `-bench`/`compilebench`. Gloss must be within 10% of Go.
- **Runtime gate:** benchmarks comparing lowered features with hand-written Go:
  - enum match vs. a struct with a tag switch
  - tuple return
  - `xs.map(...).filter(...)` vs. a loop (expect 0 allocs and inlined closures, checked with `-gcflags=-m`)
  - context read/write
  - union vs. interface

  `benchstat` must show no significant regression against the hand-written baseline.
- **Interop tests:**
  - `os.Open(...)?`, `strconv.Atoi` and error-only functions convert to `Result`.
  - A Gloss type with `Read(...) Result[int, error]` is passed to `io.Copy` and works.
  - A Gloss `http.Handler` is served by `net/http`.
  - The context set in Gloss is visible inside a callback that Go invokes.
  - The interop wrapper adds 0 allocations (checked with a benchmark).
- **End to end:** an example app in `examples/` (an HTTP JSON service using enums, `Result`/`?`, context deadlines and a typestate connection) built with `gloss build` and run.
