# Gloss

Gloss is a fork of the Go toolchain (based on go1.27.0) that adds sum
types, unions, tuples, arrow functions, exhaustive pattern matching,
typestate and an implicit context, while keeping Go's compile times,
runtime performance and access to every Go package. The design is in
[doc/gloss/plan.md](doc/gloss/plan.md).

Gloss source files use the `.gl` extension. `.go` files keep exact Go
semantics (the runtime and standard library are still Go): the Gloss
toolchain compiles Go code to the same machine code as upstream Go
(`misc/gloss/goequiv.bash` checks this). A package is made entirely of
`.go` files or entirely of `.gl` files.

## The language

Gloss is Go, minus some of Go (see [Removed from Go](#removed-from-go)),
plus the following. Every feature is lowered to ordinary Go before code
generation, so the optimizer, the garbage collector and the debugger work
unchanged.

```gloss
// Enums (sum types) and pattern matching
type Shape enum {
	Circle{ r float64 }
	Rect{ w, h float64 }
	Empty
}

func area(s Shape) float64 {
	return switch s {             // switch expression; must be exhaustive
	case .Circle{r}:          math.Pi * r * r
	case .Rect{w, h} if w == h: w * w
	case .Rect{w, h}:         w * h
	case .Empty:              0
	}
}

// Option, Result and ? (from the prelude, gloss/core)
func parsePort(s string) Result[int, error] {
	p := strconv.Atoi(s)?         // a (v, err) call used as a value is a Result
	if p <= 0 {
		return Err(errors.New("port must be positive"))
	}
	return Ok(p)
}

// Unions with narrowing
func show(x int | string | nil) string {
	if x is string {
		return x                  // x is a string here
	}
	return switch x { case int: strconv.Itoa(x); case nil: "none" }
}

// Tuples
func divmod(a, b int) (int, int) { return a / b, a % b }
t := divmod(7, 2)                 // t: (int, int)
q, r := t
sum(...t)

// Arrow functions and collection methods
evens := xs.Filter(x => x%2 == 0).Map(x => x * x)
total := xs.Reduce((acc, x) => acc + x, 0)

// Struct literals with inferred types, and spread
func mk() User { return {Name: "ada", Home: {X: 1}} }
u := User{...dto, ID: 7}

// Explicit overloading, Odin-style casts
func area = { areaCircle, areaRect }
f := cast(float32) n
bits := transmute(uint64) f

// Implicit context: scoped to the function and its callees
func handle(r Request) {
	context.Deadline = time.Now().Add(time.Second)
	fetch(r)                      // sees the deadline
}

// Typestate: methods of instantiations and move types
type File[S any] move struct{ fd int }
func (f File[Closed]) Open() Result[File[Open], error]
func (f Ref[File[Open]]) Read(b []byte) Result[int, error]  // borrows f
func (f File[Open]) Close() File[Closed]   // f is moved: using it again is an error

// No pointers: shared, mutable state is a Ref; parameters are immutable
type Counter struct{ n int }
func (c Ref[Counter]) Inc() { c.n++ }      // a Ref receiver can change c
c := Ref(Counter{})
c.Inc()
n := c.Get().n

// if let
if let Some(u) = users.Get(id) {
	greet(u)
}
```

| Feature | Notes |
|---|---|
| Arrow functions | `x => e`, `(a, b int) => { ... }`; parameter types from the expected function type; result types from the body |
| Inferred struct literals | `{...}` takes its type from the context (assignment, argument, `append` element, return, field, element, comparison operand) |
| Spread | `T{...src, f: v}` copies same-named fields; later elements win |
| Overload sets | `func name = { f, g }`; resolved by argument types at compile time |
| Casts | `cast(T) x`, `transmute(T) x` (same size, no pointers), `auto_cast x` |
| Tuples | `(a, b)`, `t.0`, destructuring, `f(...t)`; multi-valued calls are tuples where a value is expected; `f(...xs)` and `append(xs, ...ys)` also spread slices, like Go's `xs...` |
| Enums | unit, tuple and struct variants; generic enums; `T.V`, `.V` (expected type, including arguments and `==` operands) or `V`; recursive enums hold `Ref[T]`s (`.Add(Ref(l), Ref(r))`); the zero value is the first variant (`None` for `Option`) |
| `Ref[T]` | the only way to share mutable state: `Ref(v)` makes one holding a copy of `v` (its type from `v` or the context: `Ref({x: 1})`), `r.Get()` copies the value out, `r.Set(v)` replaces it, `r.f` selects (and assigns) a field, methods declared with a `Ref[T]` receiver can change it; refs are compared by identity. `Ref[T]` is a prelude alias for Go's `*T`, so a Ref costs what a pointer costs, and pointers returned by Go packages are Refs |
| Immutable parameters | parameters and receivers can't be assigned or changed in place (`p.x = 1`, `n++`), as in OCaml; local variables can. What a parameter refers to can change: the value of a Ref, and the elements of slices and maps. A method with a `Ref[T]` receiver can be called on a local variable of type `T` (it borrows it) but not on a parameter |
| `if let` | `if let pattern = x { ... } else ...`: the block runs if the enum, tuple or union value `x` matches the pattern, with its bindings in scope; need not be exhaustive |
| `float` | the predeclared `float` is `float64` |
| Pattern switches | on enums, tuples and unions; bindings, nested patterns, guards, exhaustiveness checking |
| Switch expressions | `switch x { case p: v ... }` as an expression |
| `?` | on `Result`/`Option` (any enum with `Ok`/`Err` or `Some`/`None`) and on `error` values; works in functions returning `Result`, `Option` or `(..., error)` |
| Unions | `A \| B \| nil`; implicit membership and widening; `x is T`; `u == nil`; narrowing in switches, `if` and `&&` chains; `[T A \| B]` is still a Go type-set constraint |
| Collection methods | `Map`, `Filter`, `Reduce`, `Find`, `Any`, `All`, `GroupBy`, ... on all slices and maps (Go's `map` keyword rules out lowercase `map`); `xs.Iter()` gives a lazy `Seq` whose `Filter`/`Map`/`Take`/`Reduce`/`Collect` chains run as one loop without allocating. Calls with arrow-function literals are expanded by the compiler into loops (and lazy chains into a single loop), so they compile like hand-written loops |
| Implicit context | `context`: deadline, done channel, logger, values; stored in the goroutine; inherited by new goroutines |
| Typestate | methods of instantiations (`func (f File[Open]) ...`), `move struct` types with use-after-move checking |
| Template literals | `` `hello ${name}, ${n + 1}` ``: backtick strings interpolate `${expr}` (strings as they are, other values as `fmt.Sprint` formats them); `\${` is a literal `${`; without `${` they are Go raw strings |
| `echo` | `echo x` (or `echo(x)`) prints `file:line` and `x` in Gloss syntax (`Inspect(x)`) to standard error and evaluates to `x`; the compiler warns about each one |
| `todo` | `todo` and `todo as "message"`: an expression of any (expected) type, or a statement ending a function, that panics if evaluated; the compiler warns about each one |
| Go interop | import any Go package; calls of functions returning `(..., error)` used as a single value are `Result`s, while `v, err := f()` still works |

### Removed from Go

Gloss code can't use these Go features (they are compile errors in Gloss
packages, except the standard Gloss packages `gloss/...`, which are the
layer between Gloss and Go):

| Removed | Instead |
|---|---|
| Pointer types `*T`, `&x`, `*p`, `new` | `Ref[T]`, `Ref(v)`, `r.Get()`, `r.Set(v)` |
| Changing parameters and receivers | a local copy, a new value returned, or a `Ref` |
| `iota` | enums |
| `goto`, `fallthrough` | labeled `break`/`continue`, several values in one `case` |
| `complex64`, `complex128`, `complex`, `real`, `imag`, `uintptr` | (none) |
| Struct embedding | a named field, and spread (`{...base, x: 1}`) to copy fields; interface embedding stays |

Test functions take `Ref[testing.T]` (or `Ref[testing.B]`, ...).
This is the first step of the smaller Gloss explored on the `shrink`
branch: Gloss still imports Go packages, as a bridge until it has its own
standard library.

### Tools

- `gloss fmt` formats Gloss files (`go tool glosstool fmt` reads standard
  input): it normalizes indentation and white space, keeping all tokens,
  comments and line breaks.
- `gloss lsp` is a language server: diagnostics (parse, type and move
  errors), hover, go to definition (also into Go and the standard
  library), completion (scope, fields, methods, package members, enum
  variants), document symbols and formatting.
- `editor/tree-sitter-gloss` is a tree-sitter grammar (Go's, extended)
  with highlight, local, indent and fold queries.
- Debugging: Delve works on Gloss binaries (they are Go binaries; build
  with `gloss build -gcflags=all="-N -l"`). Enums, unions and tuples are
  plain structs in DWARF, so `print` shows their payloads and `_tag`;
  `source $GOROOT/misc/gloss/dlv/gloss.star` adds a `gp` command that
  prints them in Gloss syntax (`Shape.Rect{w: 2, h: 3}`, `Some(5)`,
  `(1, "a")`, `string("x")`). On macOS, Delve needs developer mode
  (`sudo DevToolsSecurity -enable`).
- `doc/byexample` is Gloss by Example, a static site of runnable examples
  (`gloss run ./doc/byexample/gen` regenerates it).

### Not yet supported

- Fully overlapping enum payloads. Payload fields share storage only with
  fields of identical types in other variants (each slot keeps its Go type,
  so the garbage collector's pointer maps stay static), so an enum whose
  variants hold different types is still as large as those types together,
  plus its tag (stored last, in their padding when possible).
- Stack allocation of changed contexts.
- `?` and switch expressions in `for` post statements, `case` expressions
  and `select` cases; `?` in arrow functions whose result type is
  inferred.
- Go packages importing Gloss packages; `go vet` on Gloss packages.
- `echo` and `todo` are predeclared names, not keywords, so they can be
  shadowed; with a shadowed `echo`, `echo x` is an error and `echo(x)`,
  `echo - x` and `echo[i]` keep their Go meaning. The tree-sitter grammar
  treats them as keywords (so `echo.New()` from a package named echo
  highlights oddly).
- Variant constructors and methods of instantiations as function values.
- The prelude's methods of `Slice`, `Map` and `Seq`, and of `Option` and
  `Result` except `String`, are called statically only: they don't
  satisfy interfaces. This lets the compiler instantiate each one only
  where it is called, instead of every prelude method for every element
  type a program uses.
- `fmt` prints enums, unions and tuples as the structs they are made of
  (`Option` and `Result` have `String` methods; give other enums one).
- `gloss fmt` fixes indentation and blank lines but not spacing within a
  line.
- A `Ref` can't be `nil` in Gloss code, but pointers returned by Go
  packages can be, and they are Refs: check them (`r != nil`) until Gloss
  has its own standard library.
- Recursive enums box their recursive payloads by hand with `Ref`; the
  compiler doesn't box them automatically yet. `.Leaf` inside a conversion
  (`Tree(.Leaf)`) still has no expected type; use `Tree.Leaf`.
- Error messages print a `Ref[T]` as `*T` where the type didn't come from
  a `Ref[T]` written in the source.
- `r.Get` and `r.Set` can only be called, not used as function values.

## Building

```sh
cd src
unset GOROOT                                   # see below
GOROOT_BOOTSTRAP=/path/to/go1.27 ./make.bash   # builds bin/go and bin/gloss
```

`bin/gloss` is the same binary as `bin/go`.

**Always point `GOROOT` at this tree** when using the built toolchain.
Version managers such as mise export `GOROOT` for the system Go, and the
fork's `go` command honours it, silently using the system compiler:

```sh
export GOROOT=$PWD
export PATH=$PWD/bin:$PATH
```

There is deliberately no `VERSION` file: the toolchain is a devel build, so
the build cache is keyed by tool build IDs and never shares entries with a
stock Go release.

## Testing

```sh
go test internal/gloss go/build go/types cmd/compile/internal/syntax cmd/compile/internal/types2
go test cmd/internal/testdir -run=Test/gloss     # test/gloss/*.gl (run and errorcheck tests)
go test cmd/go -run=TestScript/gloss_            # go command support for .gl files
STOCK_GOROOT=/path/to/go1.27 misc/gloss/goequiv.bash  # Go code compiles exactly as upstream
./all.bash                                       # full regression
```

## Where Gloss lives

| What | Where |
|---|---|
| `.gl` file facts shared by go/build, cmd/go, cmd/compile | `src/internal/gloss` |
| Prelude (`Option`, `Result`, collections, `Seq`, `Context`) | `src/gloss/core` |
| Formatter and language server | `src/cmd/compile/glosstool`, `syntax/gloss_format.go`; `gloss fmt`, `gloss lsp` |
| Tree-sitter grammar | `editor/tree-sitter-gloss` |
| Parser (`GlossMode`, new nodes) | `src/cmd/compile/internal/syntax` (`gloss_test.go`) |
| Type checking | `src/cmd/compile/internal/types2/gloss*.go`, hooks marked `Gloss` |
| Lowering to Go syntax (patterns, `?`, switch expressions, context, typestate) | `types2/gloss_lower.go`, `gloss_flatten.go`, `gloss_context.go`, `gloss_typestate.go` |
| Lowering to IR (spread, tuples, enums, unions, casts) | `src/cmd/compile/internal/noder` (`exprGloss*` codes) |
| Implicit context storage | `src/runtime/gloss.go`, `g.glossctx` |
| Tests | `test/gloss`, `types2/testdata/gloss`, `src/cmd/go/testdata/script/gloss_*.txt` |
