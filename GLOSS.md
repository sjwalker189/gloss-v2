# Gloss

Gloss is a fork of the Go toolchain (based on go1.27.0) that adds sum
types, unions, tuples, arrow functions, exhaustive pattern matching and
an implicit context, while keeping Go's compile times, runtime
performance and access to every Go package. The design is in
[doc/gloss/plan.md](doc/gloss/plan.md).

**Direction (v1).** This fork is the v1 compiler. Once the language and
its small standard library are settled, the compiler will be rewritten
in Gloss itself. (An earlier plan to rewrite it in Odin is canceled.)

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
import "strings" as { toUpper }  // import names; "fmt" as format renames; "math" as * imports all

// Types are declared keyword first; methods go in the braces, with self
pub struct Counter {
	n int
	pub name string

	pub fn get() int { return self.n }      // self is a copy
	pub mut fn inc() { self.n++ }           // mut fn: self is a *Counter
}

// Enums (sum types) and pattern matching
pub enum Shape {
	Circle(r float)
	Rect(w, h float)
	Empty

	pub fn area() float {
		return match self {               // a match expression; must be exhaustive
			Circle(r) => math.Pi * r * r,
			Rect(w, h) if w == h => w * w,
			Rect(w: w, h: h) => w * h,
			Empty => 0,
		}
	}
}

interface Areaer { area() float }

// Constructors, object literals, lists, maps and pipelines
u := User(name: "ada", home: Point(1, 2))
v := User(...u, age: 37)          // spread: copy u's fields
fn mk() User { return {name: "ada", home: {x: 1}} }  // type from the context
xs := [1, 2, 3]                   // []int; a List<int> where one is expected
ages := {"ada": 36}               // map<string, int>
"hello" |> toUpper |> fmt.println
xs |> List |> _.map(double) |> _.reduce(add, 0)

// Iteration is lazy: steps run as the result is consumed, in one loop
evens := List(xs).filter(x => x%2 == 0).map(x => x * x).collect()

// Labeled arguments
plus(a: 1, b: 2)
plus(:a, :b)                      // a: a, b: b

// Option, Result and ? (from the prelude, gloss/core)
fn parsePort(s string) Result<int, error> {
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
fn naturals() iter.Seq<int> {
	for i := 0; ; i++ {
		yield i
	}
}

// Tasks and channels: library types, no syntax
import "sync"
t := sync.spawn(() => fetch(url))   // a Task<Page>; fetch runs in a new goroutine
page := t.wait()
ch := sync.Channel<Page>(buffer: 8)
ev := sync.select(                  // the first ready case; compiles to Go's select
	ch.onReceive(p => Event.Got(p)),          // p: Option<Page>, None once closed
	sync.after(time.Second).onReceive(_ => Event.Timeout),
)

// Deep copies and comparisons, generated per type
c := clone team
same := matches(team, c)

// Explicit overloading; conversions are T(x)
fn area = { areaCircle, areaRect }
f := float32(n)
bits := transmute(uint32) f

// Implicit context: scoped to the function and its callees
fn handle(r Request) {
	context.Deadline = time.now().add(time.Second)
	fetch(r)                      // sees the deadline
}

// Pointers are Go's, but never nil; parameters are immutable
var next ?*Counter                       // an absent pointer is explicit: ?T is Option<T>
c := &Counter()
c.inc()

// Unfinished code
fn validate(o Order) Result<Order, error> { todo "check stock levels" }
```

| Feature | Notes |
|---|---|
| Arrow functions | `x => e`, `(a, b int) => { ... }`; parameter types from the expected function type; result types from the body |
| Type declarations | keyword first: `struct T { ... }`, `enum T { ... }`, `interface T { ... }`, generic as `struct Box<T any> { ... }`; other defined types and aliases keep `type` (`type Celsius float`, `type ID = int \| string`). Local types too (`struct Seg { ... }` in a function), without methods. `type T struct {...}` is an error |
| Methods | declared in their type's braces, mixed with its fields or variants: `fn m()` has the receiver `self`, a copy of the value (immutable, like a parameter); `mut fn m()` has `self` as a pointer (`*T`), so it can change the value. A result of type `self` has the receiver's type (`*T` in a `mut fn`), so `mut fn set(v int) self { ...; return self }` chains: `x.set(1).set(2)`. A `mut fn` with a result can be called on a value that isn't a variable, `new().set(1).set(2)`: it changes a copy, kept through the result; one without a result is an error there, since its change would be lost. `pub fn`, `pub mut fn`. A type that isn't a struct, enum or interface takes a block of methods after its type: `type Celsius float { fn f() float { ... } }`. Methods with Go's receiver syntax, `fn (r T) m()`, are an error (`glosstool v1` rewrites them) |
| Generics | type parameters and arguments are written in angle brackets: `fn keys<K comparable, V any>(m map<K, V>) List<K>`, `struct Pair<K, V any> { ... }`, `List<List<int>>`. In an expression, `name<` starts type arguments when what follows up to the matching `>` is a list of types and the `>` is followed by a token that can follow an operand (`(`, `.`, `)`, `,`, `{`, `=>`, `|>`, ...), so `List<int>()`, `sync.spawn<int>(f)` and `xs \|> List<string>` are instantiations and `a < b && c > d` is a comparison (like C#'s rule; `f(a < b, c > (d))` reads as a call with type arguments). Square brackets are for indexing, slices and arrays only |
| Imports | `import "fmt" as format` renames a package; `import "strings" as { toUpper, repeat }` declares the named members in the file (written lowerCamel, as they are called) without declaring the package; `import "math" as *` declares everything the package exports. Go's `import f "fmt"` and `import . "fmt"` are errors |
| Functions | declared with `fn`; `pub` marks what other packages can use (`pub fn`, `pub struct`, `pub enum`, `pub interface`, `pub type`, `pub var`, `pub const`, methods), and capitalization doesn't decide visibility: functions, methods and local variables are lowerCamelCase, and a `pub` function's Go name is capitalized (`pub fn words` is Go's `Words`, so a `pub fn string()` method satisfies `fmt.Stringer`). A `pub` function, variable or constant may share its name, but for case, with a type of its package: `pub fn lexer` beside `struct Lexer` is Go's `Lexer_`. Go's functions and methods are called in lowerCamelCase too: `fmt.println` is `fmt.Println`, and a leading initialism is lower case (`utf8.validString`, `http.newRequest`; `URLPath` is `urlPath`). Types, constants and package variables start with a capital letter: `time.Saturday`, `math.Pi`, `io.EOF`. A struct field marked `pub` (`pub name string`) is visible to other packages (and to Go's reflection, as in `encoding/json`); other fields are private to the package. The methods of a `pub` interface are pub (so `pub` methods and Go's implement it), and a method of another interface can be marked `pub` (`pub flush() error`). A private field and a `pub` method may share a name (`next`): `x.next()` calls the method, and `(x.next)()` a function the field holds. Keywords can follow `.` (`xs.map`, `errors.is`) |
| Labeled arguments | `f(a: 1, b: 2)` in any order, `f(:a)` for `f(a: a)`; a call is all positional or all labeled |
| Default values | `fn dial(host string, port int = 80, tls bool = false)`: trailing parameters of a declared function or method can have constant default values; a call leaves them out from the end, or labels the others (`dial(host: "x", tls: true)`). A function value's type has no defaults. Each default is a hidden package constant (`GlossDefault_dial_port`), so callers in other packages see it |
| Constructors | `T(f: v, ...)` or positionally `T(a, b)` constructs a struct value (all fields, in order); `T()` is the zero value; an object literal `{f: v, ...}` or `{a, b}` takes its type from the context (assignment, argument, `append` element, return, field, element, comparison operand). Converting between struct types is `T(x)` |
| Spread | `T(...src, f: v)` copies same-named fields; later elements win. A field whose source has the wrong type is an error only if its value is used: not when a later element sets it, nor when its type has size zero (a marker type: `Server<Connected>(...s)`) |
| Slices and maps | Go's slices and maps, written `[]T` and `map<K, V>`, without methods: `[a, b, c]` and `{k: v, ...}` (`{}` is empty); with no expected type, a literal is a slice or map whose element type is the first typed element's (`[Shape.Circle(r: 1), Empty]`) or the default type of the constants (`[1, 2.5]` is `[]float`); `[]` and `{}` need an expected type. `[N]T` arrays take list literals too |
| `List<T>`, `Map<K, V>` | prelude types made of a slice and a map, with chainable methods (`map`, `filter`, `reduce`, `find`, `groupBy`, ..., `keys`, `values`, `entries`, `get`): a literal is a List or Map where one is expected, `List(xs)` and `Map(m)` convert (inferring the type arguments), `xs.slice()` hands back the slice; indexing, `len`, `append` and `range` work as for slices and maps |
| Pipelines | `x \|> f` is `f(x)`, `x \|> f(a)` is `f(x, a)`, `x \|> f(a, _)` is `f(a, x)`, `x \|> _.m(a)` is `x.m(a)` (Scala-style); binds tighter than comparisons and looser than `+` (as in Gleam) |
| Overload sets | `fn name = { f, g }`; resolved by argument types at compile time |
| Conversions | `T(x)`; `transmute(T) x` reinterprets bits (same size, no pointers). Odin's `cast(T) x` and `auto_cast x` are errors (the ported std still uses them) |
| Tuples | `(a, b)`, `t.0`, destructuring, `f(...t)`; multi-valued calls are tuples where a value is expected; `f(...xs)` and `append(xs, ...ys)` also spread slices, like Go's `xs...`; there is no empty tuple `()` |
| Sized numbers | written as in Odin: `i8` `i16` `i32` `i64`, `u8` `u16` `u32` `u64`, `f32` `f64` (Go's `int32`, `uint8`, `float64`, ...); `int`, `uint`, `uintptr`, `byte` (`u8`), `rune` (`i32`) and `complex64`/`complex128` keep their names. There is no `char`: a string's bytes are `u8`, its code points `rune`. Messages and `%T` use the short names; `reflect`'s kinds are `reflect.i32` and so on. Predeclared in Gloss code only |
| `void` | the unit type, Go's `struct{}` (and printed `void`); its value is `void()`, and a variant whose payload is `void` is constructed and matched without arguments: `Result<void, error>`, `Ok()` and the pattern `Ok()`. A predeclared name in Gloss code only |
| Enums | `enum T { ... }`: unit `V`, tuple `V(T, U)` and struct `V(f T, g U)` variants, constructed `V(a, b)` or `V(f: a, g: b)`; generic enums; methods in the braces; `T.V`, or `V` alone where the type is expected (including arguments and `==` operands; `.V` also works); recursive enums hold pointers (`Add(&l, &r)`); the zero value is the first variant (`None` for `Option`) |
| Pointers | Go's `*T`, `&x` (of any variable, field or element), `*p` and `mut fn` methods; `&T(...)` makes a new value (there is no `new`). A pointer is never nil in Gloss code: `nil` is not a pointer, an absent one is `?*T` (`Option<*T>`, stored as the bare pointer with nil for `None`), and a type holding a pointer has no zero value, so `var x T` needs a value, a constructor must give pointer fields, `make([]*T, n)` must be empty (`make([]*T, 0, n)`), and a map of pointers is read with `Map(m).get(k)`. The standard library (`gloss/...`) is exempt: ported from Go, it still uses nil pointers, so a pointer it returns may be nil, and its types keep Go's zero values. `&` of a value that isn't a variable boxes a copy (`&f(x)`, `&0`, `&int(0)`). There is no `Ref` |
| Immutable parameters | parameters and `self` can't be assigned or changed in place (`p.x = 1`, `n++`); local variables can. What a parameter points to can change: the value of a `*T`, and the elements of slices and maps, so a `mut fn` changes the value through `self`. A `mut fn` can be called on a local variable (it takes its address) |
| Shadowing `:=` | when no name on the left of `:=` is new, it declares new variables that shadow the old ones for the rest of the block, possibly of other types: `srv := connect(srv)`; when some name is new, the others are assigned, as in Go |
| Patterns in `if` and `for` | `if pattern := x { ... } else ...`: the block runs if the enum, tuple or union value `x` matches the pattern (a pattern rather than plain names on the left of `:=`), with its bindings in scope; need not be exhaustive. `for pattern := x { ... }` loops while `x` matches |
| Constants | `const`, as in Go, without `iota` |
| `float` | the predeclared `float` is `float64` |
| Type match | `switch typeof(x) { case T: ... }` or `match typeof(x) { T => ... }` matches the type of an interface value (replacing Go's `x.(type)`, which Gloss rejects; `glosstool typeof` rewrites it), a union, or a type parameter's value; in each case `x` (a variable or a field path like `s.state`) has the case's type. On a type parameter limited to a list of types the cases must cover it, statically: no interface or dispatch is involved in the Odin compiler. Works as a switch expression |
| Union constraints | a union type used as a constraint is the set of its members: `type State = Pending \| Connected`; `type Server<T State> struct { state T }` |
| Match | `match x { p => v, p if guard => v, a \| b => v, _ => v }` takes enums, tuples and unions apart by patterns; `V(a, b)` binds payloads in order, `V(f: p)` by field name, bare `V` matches any payload; nested patterns, guards, exhaustiveness checking. An expression; as a statement an arm is a statement or a block (`Quit => return`, `Move(x, y) => { ... }`), and a statement arm ends at the newline (or a comma ending the line). `default =>` is an error: the catch-all is `_ =>`. `match (a, b)` matches a tuple (`match(a, b)` is a call), and `match` is still an ordinary name elsewhere. A match without `_` must be exhaustive, so one whose arms all return ends a function like a `return`. A `switch` with patterns works the same way |
| Switch expressions | `switch x { case v: e ... }` as an expression, for values and conditions |
| `?T`, `?.`, `??` | `?T` is `Option<T>` (`??T` is `Option<Option<T>>`). `x?.f...` is `None` when the Option `x` is, and otherwise `Some` of the rest of the chain (fields, methods, indexes) applied to its value; a chain whose value is itself an Option doesn't nest, and one whose method has no result is a statement. `x ?? y` is `x`'s value or else `y`, evaluated only when needed; with `y` an Option like `x`, it is the first with a value. `(x?).f` returns early, as `?` does. An enum with an empty first variant and a second holding one pointer (`Option<*T>`) is stored as the pointer |
| `?` | on `Result`/`Option` (any enum with `Ok`/`Err` or `Some`/`None`) and on `error` values; works in functions returning `Result`, `Option` or `(..., error)` |
| Unions | `A \| B \| nil`; implicit membership and widening; `x is T`; `u == nil`; narrowing in switches, `if` and `&&` chains; `[T A \| B]` is still a Go type-set constraint |
| Collection methods | iteration is lazy: a List's `map`, `filter`, `flatMap` and `reverse`, and a Map's `keys`, `values` and `entries`, return a `Seq`, whose `map`, `filter`, `flatMap`, `take` and `skip` add steps; nothing runs until it is consumed by `collect()` (a List), `reduce`, `forEach`, `find`, `any`, `all`, `count`, `first` or a `for` loop. Lists also have `reduce`, `forEach` (with the index), `find`, `findIndex`, `any`, `all`, `count`, `first`, `last`, `get(i)` (an Option), `isEmpty`, `contains(x)` and `indexOf(x)` (an Option; elements compare as `matches` does), `take` and `skip` (a Seq), `concat`, `sorted(cmp)` (a sorted copy), `groupBy` (a plain `map[K, []T]`) and `iter()`, and Maps `get`. `mut fn` methods change a List in place: `push(xs...)`, `pop()` (an Option), `insert(i, xs...)`, `removeAt(i)` (an Option), `remove(x)`, `retain(f)`, `clear()` and `sort(cmp)` (stable). A slice has all of a List's methods: on a slice variable a `mut fn` changes the variable, `xs.push(3)`; on a parameter, a map element or a call's result it is an error. Chains with arrow-function literals are expanded by the compiler into a single loop, so they compile like hand-written loops |
| Implicit context | `context`: deadline, done channel, logger, values; stored in the goroutine; inherited by new goroutines |
| Template literals | `` `hello ${name}, ${n + 1}` ``: backtick strings interpolate `${expr}` (strings as they are, other values as `fmt.sprint` formats them, enums and tuples included); `\${` is a literal `${`; without `${` they are Go raw strings |
| `echo` | `echo x` (or `echo(x)`) prints `file:line` and `x` in Gloss syntax (`inspect(x)`) to standard error and evaluates to `x`; the compiler warns about each one |
| `todo` | `todo` and `todo "message"` (the message is the rest of the expression: `todo "area of " + name`): an expression of any (expected) type, or a statement ending a function, that panics if evaluated; the compiler warns about each one. `todo("message")` is an error |
| `inspect` | `inspect(v)` returns `v` in Gloss syntax: `Point(X: 1)`, `[1, 2]`, `{"a": 1}`, `Shape.Rect(w: 2, h: 3)`, `Some(3)` |
| `unwrap`, `okOr` | `o.unwrap(fallback)` on `Option` and `Result` always takes the value to use instead; nothing in the prelude panics. `o.okOr(err)` turns an `Option` into a `Result`, for `?`: `k, v := strings.cut(s, "=").okOr(errBad)?` |
| `clone`, `matches` | `clone x` is a deep copy (slices, maps, pointers, structs, enums, tuples; strings are shared, channels and functions copied as references); `matches(a, b)` is deep equality (nil and empty slices or maps are equal). For types known at compile time the compiler generates a copy or comparison function per type (`reflectdata/gloss_deep.go`); generic code uses the prelude's reflective versions |
| Generators | a function returning `iter.Seq<T>` (or `iter.Seq2`, `Seq<T>`) with `yield v` statements is an iterator; stopping the loop early stops it |
| Tasks | no syntax: `sync.spawn(() => f(x))` runs a function in a new goroutine and returns a `sync.Task<T>` of its result; `t.wait()` waits and returns it, `t.done()` reports whether it has. An arrow function whose block returns no value, `spawn(() => { work() })`, gives a `Task<void>` (it calls `sync.spawnVoid`). `go`, `spawn f(x)` and `spawn { ... }` are errors in Gloss code |
| Channels | no syntax: `sync.Channel<T>` (a named `chan T` with methods) is made with `Channel<T>()`, `Channel<T>(n)` or `Channel<T>(buffer: n)`; `ch.send(v)`, `ch.receive()` (an `Option<T>`, None once closed and empty), `ch.close()`; `for v := range ch` until closed. `sync.after(d)` is a Channel that receives the time once, after d. Channel types (`chan T`), `<-ch` and `ch <- v` are errors in Gloss code |
| Select | `sync.select(cases...)` waits for the first ready case and returns its function's result: `ch.onReceive(v => ...)` (v an Option), `ch.onSend(x, () => ...)`, `sync.otherwise(() => ...)` (when nothing is ready). A call whose cases are written in it compiles to Go's `select` statement (the parser lowers it, inlining the cases' arrow functions); cases built elsewhere (`select(...cases)`) run through reflection. The `select` statement is an error in Gloss code |
| Go interop | import any Go package; calls of functions returning `(..., error)` used as a single value are `Result`s, while `v, err := f()` still works |

### Removed from Go

Gloss code can't use these Go features (they are compile errors in Gloss
packages, except the standard Gloss packages `gloss/...`, which are the
layer between Gloss and Go):

| Removed | Instead |
|---|---|
| `new` | `&T(...)` |
| `nil` as a pointer | `?*T` (`Option<*T>`); pointers are never nil |
| Changing parameters and receivers | a local copy, a new value returned, a pointer, or a `mut fn` |
| `type T struct {...}`, methods `fn (r T) m()` | `struct T { ... fn m() ... }` with `self` |
| Renamed and dot imports, `import f "fmt"` | `import "fmt" as f`, `import "fmt" as { names }`, `import "fmt" as *` |
| Typestate (methods of instantiations), `move struct`, `Ref[T]` | methods of the generic type, `match typeof`, pointers |
| `go`, `chan T`, `<-`, `select`, and Gloss's `spawn`/`chan[T]` | `sync.spawn`, `sync.Channel<T>`, `sync.select` |
| Type parameters and arguments in `[]`: `fn f[T any]`, `List[int]`, `map[K, V]`, Go's `map[K]V` | `fn f<T any>`, `List<int>`, `map<K, V>` |
| Go's names of the sized numeric types: `int32`, `uint8`, `float64` | `i32`, `u8`, `f64` (`glosstool v1 -types` rewrites them) |
| `iota` | enums |
| `goto`, `fallthrough` | labeled `break`/`continue`, several values in one `case` |
| `complex64`, `complex128`, `complex`, `real`, `imag`, `uintptr` | (none) |
| Struct embedding | a named field, and spread (`T(...base, x: 1)`) to copy fields; interface embedding stays |
| Composite literals `T{...}` | `T(...)`, `{f: v}`, `[...]`, `{k: v}` |
| `func` | `fn` |
| Capitalized names for exporting | `pub` |

Test functions are `pub fn testName(t *testing.T)` (or
`*testing.B`, ...). Gloss still imports Go packages, as a bridge while
its own standard library is small.

### The standard library

Gloss's standard library is written in Gloss (`src/gloss/std`, plan and
conventions in [doc/gloss/stdlib.md](doc/gloss/stdlib.md)). For v1 it is
the smallest core: `fmt`, `strings`, `strconv`, `math`, `errors`, `io`,
`os` and `testing`, with the packages they are built on; a package is
added when something needs it. In a Gloss package, `import "P"` imports
the Gloss version of the standard package `P` if there is one, and Go's
otherwise; `import "golang/P"` always imports Go's. `glosstool port`
translates a Go package to a first draft (in the earlier syntax:
`glosstool v1` then brings it up to date).

### Tools

- Programs and packages: a directory is a package, and there is no module
  file. A program imports its own packages by relative path
  (`import "./syntax"`, `import "../util"`), and standard packages by name.
  A file needs no package clause: a package that declares `fn main` is a
  program, and any other is named after its directory (`my-lexer` is
  `my_lexer`); an explicit `package` line still works. The `gloss` command
  shows a program's packages relative to the current directory
  (`./syntax`). (Run as `go`, the command keeps Go's modules.)
- `gloss fmt` formats Gloss files (`go tool glosstool fmt` reads standard
  input): it normalizes indentation and white space, keeping all tokens,
  comments and line breaks, and aligns struct fields like gofmt.
- `gloss lsp` is a language server: diagnostics (parse and type
  errors), hover (with doc comments and the builtins' documentation), go
  to definition (also into Go and the standard library), references and
  rename (across the module's packages), document highlights, signature
  help, semantic tokens, inlay hints (the types of := variables),
  completion (scope, fields, methods, package members, and the variants
  of the enum a pattern, argument, assignment or returned value expects),
  document and workspace symbols,
  formatting, and code actions: add the missing cases of a switch, remove
  an unused import, import a standard package for an undefined name, and
  organize imports. Columns are UTF-16, as the protocol has them. A panic
  in the checker is reported as a diagnostic, not a crash.
  `GLOSS_FUZZ=N go test -run TestFuzzLSP cmd/compile/glosstool` fuzzes it.
- `fmt` prints Gloss values as Gloss writes them: `Shape.Rect(w: 2, h: 3)`,
  `(1, "a")` as `(1, a)`, a union as the value it holds, `void()`, and
  `Ok()` for `Ok(void())`; `%#v` keeps Go's form. `%T` writes type names
  in Gloss syntax: `main.Stack<int>`, `map<string, int>`, `fn(int) bool`.
- `glosstool port` translates a Go package to Gloss v1, and `glosstool v1`
  migrates Gloss written before v1.
- `editor/tree-sitter-gloss` is a tree-sitter grammar (Go's, extended)
  with highlight, local, indent and fold queries.
- Debugging: Delve works on Gloss binaries (they are Go binaries; build
  with `gloss build -gcflags=all="-N -l"`). Enums, unions and tuples are
  plain structs in DWARF, so `print` shows their payloads and `_tag`;
  `source $GOROOT/misc/gloss/dlv/gloss.star` adds a `gp` command that
  prints them in Gloss syntax (`Shape.Rect(w: 2, h: 3)`, `Some(5)`,
  `(1, "a")`, `string("x")`). On macOS, Delve needs developer mode
  (`sudo DevToolsSecurity -enable`).
- `go tool glosstool v1 [-ref] [-decls] [-lazy] [-generics] dirs...` migrates code to
  the v1 language using its types: `Ref` to pointers, `type T struct`
  and receiver methods to `struct T { ... }` with methods in the braces
  (moving methods across files and renaming receivers to `self`), and
  `.collect()` where an eager collection method's result was used as a
  list, and type parameters and arguments from `[]` to `<>`.
- `go tool glosstool fix -tour [-w] files...` rewrites the `gleam-syntax`
  forms to the current syntax (`func`, `N :: v`, `if let`, `(f: v)`,
  `[k: v]`, `UnwrapOr`); they are compile errors now.
- `go tool glosstool fix [-w] files...` rewrites the Go-style syntax
  (`T{...}`, `{...}`, `[]T{...}`, `map[K]V{...}`, `[]T`, `map[K]V`,
  `V{ f T }` variants, `.V{a, b}` patterns, `const` declarations) to constructors, lists, maps
  and paren variants. Where a literal has no expected type it writes
  `List<T>([...])`; comments between a literal's type and its `{` are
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
- Variant constructors as function values.
- The prelude's methods of `List`, `Map`, `Seq`, `Option` and `Result`,
  and those of `sync`'s `Channel` and `Task`, are called statically only:
  they don't satisfy interfaces (an `Option` is no `fmt.Stringer`). This
  lets the compiler instantiate each one only where it is called, instead
  of every method for every element type a program uses.
- Go's `fmt`, which Go packages use, prints enums, unions and tuples as
  the structs they are made of; Gloss's `fmt` and template literals print
  them as Gloss writes them (`Some(2)`, `Shape.Circle(r: 1)`, `(a, 1)`).
- `gloss fmt` fixes indentation and blank lines but not spacing within a
  line.
- A pointer can't be `nil` in Gloss code, but pointers returned by Go
  packages can be: check them until Gloss has its own standard library.
- Recursive enums box their recursive payloads by hand with pointers; the
  compiler doesn't box them automatically yet. `.Leaf` inside a conversion
  (`Tree(.Leaf)`) still has no expected type; use `Tree.Leaf`.
- Error messages print `List<T>` and `Map<K, V>` as `[]T` and `map<K, V>`
  where the type didn't come from source that names them, and print
  constructions as composite literals in some messages; expressions
  quoted in messages print map types Go's way (`map[K]V`).
- `reflect` and `%#v` name types Go's way, with square brackets:
  `main.Stack[int]`. (`%T` writes `main.Stack<int>`, and `inspect` leaves
  type arguments out.)
- Generic struct types can't infer their type arguments from a
  constructor's fields: `Pair<int, string>(a: 1, b: "x")`.
- A list or map literal passed to a generic function takes its type from
  its own elements before inference, so `slices.Contains([1, 2], x)` with
  `x float` fails where Go's `[]float64{1, 2}` would not.
- Spread in list literals (`[...xs, 4]`).
- `groupBy` returns a plain `map[K, []T]`, not a `Map` of `List`s (that
  would make the collection methods' types an infinite family); wrap it
  in `Map(...)` for its methods.
- The methods of a type must be in the same file as the type (they are
  in its braces), and a test file can't add methods to a type of the
  package.
- A non-`pub` type is still visible to other packages (only its fields
  and the other declarations are hidden), and error messages show the Go
  names of `pub` declarations (`Words` for `words`).
- `clone` and `cmp` don't detect cycles (a pointer cycle recurses forever),
  and copy or compare values held in interfaces by reflection.

## Building

```sh
cd src
unset GOROOT                                   # see below
GOROOT_BOOTSTRAP=/path/to/go1.27 ./make.bash   # builds bin/go and bin/gloss
```

`bin/gloss` is the same binary as `bin/go`. Run as `gloss`, it speaks of
Gloss (`gloss:` messages, "no Gloss files") and has no modules; run as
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
| Keyword type declarations, methods in braces | `syntax/gloss_decls.go` |
| Lowering to Go syntax (patterns, `?`, `?.`, `??`, switch expressions, context) | `types2/gloss_lower.go`, `gloss_flatten.go`, `gloss_chain.go`, `gloss_context.go` |
| Migration to v1 | `glosstool v1` (`src/cmd/compile/glosstool/v1*.go`) |
| Lowering to IR (spread, tuples, enums, unions, casts) | `src/cmd/compile/internal/noder` (`exprGloss*` codes) |
| Implicit context storage | `src/runtime/gloss.go`, `g.glossctx` |
| Tests | `test/gloss`, `types2/testdata/gloss`, `src/cmd/go/testdata/script/gloss_*.txt` |
