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
pub type Shape enum {
	Circle(r float)
	Rect(w, h float)
	Empty
}

pub fn area(s Shape) float {
	return switch s {             // switch expression; must be exhaustive
	case Circle(r):           math.Pi * r * r
	case Rect(w, h) if w == h: w * w
	case Rect(w: w, h: h):    w * h
	case Empty:               0
	}
}

// Constructors, object literals, lists, maps and pipelines
u := User(name: "ada", home: Point(1, 2))
v := User(...u, age: 37)          // spread: copy u's fields
fn mk() User { return {name: "ada", home: {x: 1}} }  // type from the context
xs := [1, 2, 3]                   // []int; a List[int] where one is expected
ages := {"ada": 36}               // map[string]int
evens := List(xs).filter(x => x%2 == 0).map(x => x * x)
"hello" |> strings.toUpper |> fmt.println
xs |> List |> _.map(double) |> _.reduce(add, 0)

// Labeled arguments
plus(a: 1, b: 2)
plus(:a, :b)                      // a: a, b: b

// Option, Result and ? (from the prelude, gloss/core)
fn parsePort(s string) Result[int, error] {
	p := strconv.atoi(s)?         // a (v, err) call used as a value is a Result
	if p <= 0 {
		return Err(errors.new("port must be positive"))
	}
	return Ok(p)
}
port := parsePort(s).unwrap(8080) // unwrap always takes a fallback

// Patterns in if and for
if Some(u) := users.get(id) {
	greet(u)
}
for Some(e) := cur {
	cur = e.next
}

// Unions with narrowing
fn show(x int | string | nil) string {
	if x is string {
		return x                  // x is a string here
	}
	return switch x { case int: strconv.itoa(x); case nil: "none" }
}

// Tuples
fn divmod(a, b int) (int, int) { return a / b, a % b }
t := divmod(7, 2)                 // t: (int, int)
q, r := t

// Generators
fn naturals() iter.Seq[int] {
	for i := 0; ; i++ {
		yield i
	}
}

// Goroutines and channels
ch := chan string(2)              // make(chan string, 2)
go { ch <- "ping" }
fn worker(done send chan bool) { done <- true }

// Deep copies and comparisons, generated per type
c := clone team
same := cmp(team, c)

// Explicit overloading, Odin-style casts
fn area = { areaCircle, areaRect }
f := cast(float32) n

// Implicit context: scoped to the function and its callees
fn handle(r Request) {
	context.Deadline = time.now().add(time.Second)
	fetch(r)                      // sees the deadline
}

// Typestate: methods of instantiations and move types
pub type File[S any] move struct{ fd int }
pub fn (f File[Closed]) open() Result[File[Open], error]
pub fn (f Ref[File[Open]]) read(b []byte) Result[int, error]  // borrows f
pub fn (f File[Open]) close() File[Closed]   // f is moved: using it again is an error

// No pointers: shared, mutable state is a Ref; parameters are immutable
type Counter struct{ n int }
fn (c Ref[Counter]) inc() { c.n++ }      // a Ref receiver can change c
c := Ref(Counter())
c.inc()
```

| Feature | Notes |
|---|---|
| Arrow functions | `x => e`, `(a, b int) => { ... }`; parameter types from the expected function type; result types from the body |
| Functions | declared with `fn`; `pub` marks what other packages can use (`pub fn`, `pub type`, `pub var`, `pub const`, methods), and capitalization doesn't decide visibility: functions, methods, variables and constants are lowerCamelCase, and a `pub` declaration's Go name is capitalized (`pub fn words` is Go's `Words`, so `pub fn (s Shape) string()` satisfies `fmt.Stringer`). Go's functions and methods are called in lowerCamelCase too: `fmt.println` is `fmt.Println`, and a leading initialism is lower case (`io.eof` is `io.EOF`, `utf8.utfMax` is `utf8.UTFMax`). Type names start with a capital letter. A struct field marked `pub` (`pub name string`) is visible to other packages (and to Go's reflection, as in `encoding/json`); other fields are private to the package. The methods of a `pub` interface are pub (so `pub` methods and Go's implement it), and a method of another interface can be marked `pub` (`pub flush() error`). A private field and a `pub` method may share a name (`next`): `x.next()` calls the method, and `(x.next)()` a function the field holds. Keywords can follow `.` (`xs.map`, `errors.is`) |
| Labeled arguments | `f(a: 1, b: 2)` in any order, `f(:a)` for `f(a: a)`; a call is all positional or all labeled |
| Constructors | `T(f: v, ...)` or positionally `T(a, b)` constructs a struct value (all fields, in order); `T()` is the zero value; an object literal `{f: v, ...}` or `{a, b}` takes its type from the context (assignment, argument, `append` element, return, field, element, comparison operand). Converting between struct types is `cast(T) x` |
| Spread | `T(...src, f: v)` copies same-named fields; later elements win. A field whose source has the wrong type is an error only if its value is used: not when a later element sets it, nor when its type has size zero (a typestate marker: `Server[Connected](...s)`) |
| Slices and maps | Go's `[]T` and `map[K]V`, without methods: `[a, b, c]` and `{k: v, ...}` (`{}` is empty); with no expected type, a literal is a slice or map whose element type is the first typed element's (`[Shape.Circle(r: 1), Empty]`) or the default type of the constants (`[1, 2.5]` is `[]float`); `[]` and `{}` need an expected type. `[N]T` arrays take list literals too |
| `List[T]`, `Map[K, V]` | prelude types made of a slice and a map, with chainable methods (`map`, `filter`, `reduce`, `find`, `groupBy`, ..., `keys`, `values`, `entries`, `get`): a literal is a List or Map where one is expected, `List(xs)` and `Map(m)` convert (inferring the type arguments), `xs.slice()` hands back the slice; indexing, `len`, `append` and `range` work as for slices and maps |
| Pipelines | `x \|> f` is `f(x)`, `x \|> f(a)` is `f(x, a)`, `x \|> f(a, _)` is `f(a, x)`, `x \|> _.m(a)` is `x.m(a)` (Scala-style); binds tighter than comparisons and looser than `+` (as in Gleam) |
| Overload sets | `fn name = { f, g }`; resolved by argument types at compile time |
| Casts | `cast(T) x`, `transmute(T) x` (same size, no pointers), `auto_cast x` |
| Tuples | `(a, b)`, `t.0`, destructuring, `f(...t)`; multi-valued calls are tuples where a value is expected; `f(...xs)` and `append(xs, ...ys)` also spread slices, like Go's `xs...` |
| Enums | unit `V`, tuple `V(T, U)` and struct `V(f T, g U)` variants, constructed `V(a, b)` or `V(f: a, g: b)`; generic enums; `T.V`, or `V` alone where the type is expected (including arguments and `==` operands; `.V` also works); recursive enums hold `Ref[T]`s (`Add(Ref(l), Ref(r))`); the zero value is the first variant (`None` for `Option`) |
| `Ref[T]` | the only way to share mutable state: `Ref(v)` makes one holding a copy of `v` (its type from `v` or the context: `Ref({x: 1})`), `r.get()` copies the value out, `r.set(v)` replaces it, `r.f` selects (and assigns) a field, methods declared with a `Ref[T]` receiver can change it; refs are compared by identity. `&` makes a Ref to a place in shared storage, a package-level variable, a field of what a Ref refers to or an element of a slice (`&r.count`, `&xs[i]`), never to a local variable or parameter. `cast(Ref[U]) r` views the Ref `r` as a Ref of a type with the same underlying type (Go's `(*U)(p)`), which reaches its value when `T`'s own `get` or `set` method hides the Ref's: `(cast(Ref[string]) r).get()`. `Ref(x)` of a local copies it, so the compiler warns about `f(Ref(x))` when `x` is used afterwards (what `f` writes through the Ref doesn't reach `x`): make the Ref first, `r := Ref(T())`, and use `r`. `Ref[T]` is a prelude alias for Go's `*T`, so a Ref costs what a pointer costs, and pointers returned by Go packages are Refs. In the Odin compiler, `Ref[T]` and move types give way to Go's pointers, `*T` and `&x`, which are never nil; types holding a pointer have no zero value, and an absent one is `Option[*T]` (spec D24, D25; Gloss by Example's Pointers page) |
| Immutable parameters | parameters and receivers can't be assigned or changed in place (`p.x = 1`, `n++`), as in OCaml; local variables can. What a parameter refers to can change: the value of a Ref, and the elements of slices and maps. A method with a `Ref[T]` receiver can be called on a local variable of type `T` (it borrows it) but not on a parameter |
| Shadowing `:=` | when no name on the left of `:=` is new, it declares new variables that shadow the old ones for the rest of the block, possibly of other types: `srv := srv.connect()` moves a typestate value to its next state; when some name is new, the others are assigned, as in Go |
| Patterns in `if` and `for` | `if pattern := x { ... } else ...`: the block runs if the enum, tuple or union value `x` matches the pattern (a pattern rather than plain names on the left of `:=`), with its bindings in scope; need not be exhaustive. `for pattern := x { ... }` loops while `x` matches |
| Constants | `const`, as in Go, without `iota` |
| `float` | the predeclared `float` is `float64` |
| Type match | `switch typeof(x) { case T: ... }` matches the type of an interface value (replacing Go's `x.(type)`, which Gloss rejects; `glosstool typeof` rewrites it), a union, or a type parameter's value; in each case `x` (a variable or a field path like `s.state`) has the case's type. On a type parameter limited to a list of types the cases must cover it, statically: no interface or dispatch is involved in the Odin compiler. Works as a switch expression |
| Union constraints | a union type used as a constraint is the set of its members: `type State = Pending \| Connected`; `type Server[T State] move struct { state T }` |
| Pattern switches | on enums, tuples and unions; `V(a, b)` binds payloads in order, `V(f: p)` by field name, bare `V` matches any payload; nested patterns, guards, exhaustiveness checking; a switch without `default` must be exhaustive, so one whose cases all return (or panic) ends a function like a `return` |
| Switch expressions | `switch x { case p: v ... }` as an expression |
| `?` | on `Result`/`Option` (any enum with `Ok`/`Err` or `Some`/`None`) and on `error` values; works in functions returning `Result`, `Option` or `(..., error)` |
| Unions | `A \| B \| nil`; implicit membership and widening; `x is T`; `u == nil`; narrowing in switches, `if` and `&&` chains; `[T A \| B]` is still a Go type-set constraint |
| Collection methods | `map`, `filter`, `reduce`, `find`, `any`, `all`, `groupBy`, ... on Lists and Maps; `xs.iter()` gives a lazy `Seq` whose `filter`/`map`/`take`/`reduce`/`collect` chains run as one loop without allocating. Calls with arrow-function literals are expanded by the compiler into loops (and lazy chains into a single loop), so they compile like hand-written loops |
| Implicit context | `context`: deadline, done channel, logger, values; stored in the goroutine; inherited by new goroutines |
| Typestate | methods of instantiations (`fn (f File[Open]) ...`), `move struct` types with use-after-move checking |
| Template literals | `` `hello ${name}, ${n + 1}` ``: backtick strings interpolate `${expr}` (strings as they are, other values as `fmt.Sprint` formats them); `\${` is a literal `${`; without `${` they are Go raw strings |
| `echo` | `echo x` (or `echo(x)`) prints `file:line` and `x` in Gloss syntax (`inspect(x)`) to standard error and evaluates to `x`; the compiler warns about each one |
| `todo` | `todo` and `todo("message")`: an expression of any (expected) type, or a statement ending a function, that panics if evaluated; the compiler warns about each one |
| `inspect` | `inspect(v)` returns `v` in Gloss syntax: `Point(X: 1)`, `[1, 2]`, `{"a": 1}`, `Shape.Rect(w: 2, h: 3)`, `Some(3)` |
| `unwrap`, `okOr` | `o.unwrap(fallback)` on `Option` and `Result` always takes the value to use instead; nothing in the prelude panics. `o.okOr(err)` turns an `Option` into a `Result`, for `?`: `k, v := strings.cut(s, "=").okOr(errBad)?` |
| `clone`, `cmp` | `clone x` is a deep copy (slices, maps, Refs, structs, enums, tuples; strings are shared, channels and functions copied as references); `cmp(a, b)` is deep equality (nil and empty slices or maps are equal). For types known at compile time the compiler generates a copy or comparison function per type (`reflectdata/gloss_deep.go`); generic code uses the prelude's reflective versions |
| Generators | a function returning `iter.Seq[T]` (or `iter.Seq2`, `Seq[T]`) with `yield v` statements is an iterator; stopping the loop early stops it |
| Goroutines and channels | `chan T()` and `chan T(n)` make channels; `send chan T`, `recv chan T` are Go's `chan<- T`, `<-chan T`; `go { ... }` and `defer { ... }` run blocks |
| Go interop | import any Go package; calls of functions returning `(..., error)` used as a single value are `Result`s, while `v, err := f()` still works |

### Removed from Go

Gloss code can't use these Go features (they are compile errors in Gloss
packages, except the standard Gloss packages `gloss/...`, which are the
layer between Gloss and Go):

| Removed | Instead |
|---|---|
| Pointer types `*T`, `&x` of a variable, `*p`, `new` | `Ref[T]`, `Ref(v)`, `r.get()`, `r.set(v)`; `&r.f` and `&xs[i]` make Refs into shared storage |
| Changing parameters and receivers | a local copy, a new value returned, or a `Ref` |
| `iota` | enums |
| `goto`, `fallthrough` | labeled `break`/`continue`, several values in one `case` |
| `complex64`, `complex128`, `complex`, `real`, `imag`, `uintptr` | (none) |
| Struct embedding | a named field, and spread (`T(...base, x: 1)`) to copy fields; interface embedding stays |
| Composite literals `T{...}` | `T(...)`, `{f: v}`, `[...]`, `{k: v}` |
| `func` | `fn` |
| Capitalized names for exporting | `pub` |

Test functions are `pub fn testName(t Ref[testing.T])` (or
`Ref[testing.B]`, ...). This is the first step of the smaller Gloss
explored on the `shrink` branch: Gloss still imports Go packages, as a
bridge until it has its own standard library. The `gleam-syntax` branch
added Gleam-style construction and pipelines; the `tour-syntax` branch
implements the syntax of Gloss by Example (`fn`, `pub`, object literals,
slices and maps with `List` and `Map`, labeled arguments, generators,
`clone`/`cmp`).

### The standard library

Gloss's standard library is being rewritten in Gloss, package by package
(`src/gloss/std`, plan and conventions in
[doc/gloss/stdlib.md](doc/gloss/stdlib.md)). In a Gloss package,
`import "P"` imports the Gloss version of the standard package `P` once
it exists, and Go's otherwise; `import "golang/P"` always imports Go's.
`glosstool port` translates a Go package to a first draft.

### Tools

- Modules: `gloss mod init` writes `gloss.mod` (in `go.mod`'s format), and
  the command finds a module by its `gloss.mod`, or by a `go.mod` where there
  is none; the checksum file is `gloss.sum`.
- `gloss fmt` formats Gloss files (`go tool glosstool fmt` reads standard
  input): it normalizes indentation and white space, keeping all tokens,
  comments and line breaks.
- `gloss lsp` is a language server: diagnostics (parse, type and move
  errors), hover, go to definition (also into Go and the standard
  library), completion (scope, fields, methods, package members, enum
  variants), document symbols, formatting, and code actions: add the
  missing cases of a switch, remove an unused import, import a standard
  package for an undefined name, and organize imports.
- `editor/tree-sitter-gloss` is a tree-sitter grammar (Go's, extended)
  with highlight, local, indent and fold queries.
- Debugging: Delve works on Gloss binaries (they are Go binaries; build
  with `gloss build -gcflags=all="-N -l"`). Enums, unions and tuples are
  plain structs in DWARF, so `print` shows their payloads and `_tag`;
  `source $GOROOT/misc/gloss/dlv/gloss.star` adds a `gp` command that
  prints them in Gloss syntax (`Shape.Rect(w: 2, h: 3)`, `Some(5)`,
  `(1, "a")`, `string("x")`). On macOS, Delve needs developer mode
  (`sudo DevToolsSecurity -enable`).
- `go tool glosstool fix -tour [-w] files...` rewrites the `gleam-syntax`
  forms to the current syntax (`func`, `N :: v`, `if let`, `(f: v)`,
  `[k: v]`, `UnwrapOr`); they are compile errors now.
- `go tool glosstool fix [-w] files...` rewrites the Go-style syntax
  (`T{...}`, `{...}`, `[]T{...}`, `map[K]V{...}`, `[]T`, `map[K]V`,
  `V{ f T }` variants, `.V{a, b}` patterns, `const` declarations) to constructors, lists, maps
  and paren variants. Where a literal has no expected type it writes
  `List[T]([...])`; comments between a literal's type and its `{` are
  lost; an elided `{...}` inside an inferred literal becomes a tuple or
  struct value even if it was a list.
- `doc/byexample` is Gloss by Example, a static site of runnable examples
  (`gloss run ./doc/byexample/gen` regenerates it).

### Not yet supported

- Fully overlapping enum payloads. Payload fields share storage by slot
  class (pointers and Refs share `unsafe.Pointer` slots, 8-byte integers
  share `uint64` slots, a string can be split into a data and a length
  slot, other fields share slots of their own type), and each slot keeps a
  Go type so the garbage collector's pointer maps stay static; fields of
  other types (a float and a struct, say) still don't overlap. An enum
  with a split string has generated equality and hash functions, and the
  Delve `gp` command prints its strings as `string(N bytes)`.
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
- The prelude's methods of `List`, `Map` and `Seq`, and of `Option` and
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
- Error messages print `List[T]` and `Map[K, V]` as `[]T` and `map[K]V`
  where the type didn't come from source that names them, and print
  constructions as composite literals in some messages.
- Generic struct types can't infer their type arguments from a
  constructor's fields: `Pair[int, string](a: 1, b: "x")`.
- A list or map literal passed to a generic function takes its type from
  its own elements before inference, so `slices.Contains([1, 2], x)` with
  `x float` fails where Go's `[]float64{1, 2}` would not.
- Spread in list literals (`[...xs, 4]`).
- `Map`'s `keys`, `values` and `entries` return slices, not Lists (a Map
  of Lists returning Lists would be an instantiation cycle); wrap them in
  `List(...)` to chain.
- A non-`pub` type is still visible to other packages (only its fields
  and the other declarations are hidden), and error messages show the Go
  names of `pub` declarations (`Words` for `words`).
- `clone` and `cmp` don't detect cycles (a `Ref` cycle recurses forever),
  and copy or compare values held in interfaces by reflection.

## Building

```sh
cd src
unset GOROOT                                   # see below
GOROOT_BOOTSTRAP=/path/to/go1.27 ./make.bash   # builds bin/go and bin/gloss
```

`bin/gloss` is the same binary as `bin/go`. Run as `gloss`, it speaks of
Gloss (`gloss:` messages, "no Gloss files") and uses `gloss.mod`; run as
`go`, it is Go's command, which `make.bash` and Go's own tests need.

`misc/gloss/gloss-wrapper.sh` runs the toolchain from anywhere: symlink it
onto your `PATH` as `gloss`. It pins `GOROOT` to this tree (see below).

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
