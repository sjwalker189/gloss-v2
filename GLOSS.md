# Gloss

Gloss is a language with sum types, unions, tuples, arrow functions,
exhaustive pattern matching and an implicit context, with Go's compile
times and runtime performance. It began as a fork of the Go toolchain
(go1.27.0); it is now written in Gloss: the compiler, assembler, linker,
build command, runtime and libraries (docs/history/selfhost.md). The design is
in [docs/history/plan.md](docs/history/plan.md).

**Direction.** The compiler's back end, the runtime and the base library
are Go's, translated to Gloss and still written in Go's style. glossc's
own front end (`compiler/lib/syntax`, `cst`, `ast`) is to replace the
translated parser and type checker.

## The language

> **The language is defined by [docs/reference.md](docs/reference.md).**
> This section is an older summary: its examples predate the `;` syntax
> and some of what it says has changed. It is kept for its notes on how
> features are implemented, until those move elsewhere.

Gloss is Go, minus some of Go (see [Removed from Go](#removed-from-go)),
plus the following. Every feature is lowered to ordinary Go before code
generation, so the optimizer, the garbage collector and the debugger work
unchanged.

```gloss
import std.text.{toUpper}        // import names; std.fmt as format renames; std.math.* imports all

// Declarations: val can't be assigned, var can; declaring a name again shadows it
fn sum(xs: List<int>) int {
	var total = 0
	for x in xs {                // for x in xs: the elements; for i, x in xs: with the index
		total += x
	}
	val n = 4                    // a val of constant values is a constant
	return total * n
}

// Types are declared keyword first; their functions go in an impl block
pub struct Counter {
	n: int
	pub name: string
}

impl Counter {
	pub fn new(name: string) Self { return Self(n: 0, name: name) }  // static: Counter.new("a")
	pub fn get(self) int { return self.n }      // self is a copy
	pub fn inc(&self) { self.n++ }              // &self: self is a *Counter
}

// Enums (sum types) and pattern matching
pub enum Shape {
	Circle(r: float)
	Rect(w: float, h: float)
	Empty
}

interface Areaer {
	fn area(self) float
	fn describe(self) string { return `area ${self.area()}` }   // a default method
}

impl Areaer for Shape {           // declares Shape implements Areaer; it gets describe
	pub fn area(self) float {
		return match self {               // a match expression; must be exhaustive
			Circle(r) => math.Pi * r * r,
			Rect(w, h) if w == h => w * w,
			Rect(w: w, h: h) => w * h,
			Empty => 0,
		}
	}
}

// Constructors, object literals, lists, maps and pipelines
val u = User(name: "ada", home: Point(1, 2))
val v = User(...u, age: 37)      // spread: copy u's fields
fn mk() User { return {name: "ada", home: {x: 1}} }  // type from the context
val xs = [1, 2, 3]                // List<int>; Array<int, 3> where one is expected
val ages = {"ada": 36}            // Map<string, int>
"hello" |> toUpper |> fmt.println
xs |> _.map(double) |> _.reduce(add, 0)

// Iteration is lazy: steps run as the result is consumed, in one loop
val evens = xs.filter(x => x%2 == 0).map(x => x * x).collect()

// Labeled arguments
plus(a: 1, b: 2)
plus(:a, :b)                      // a: a, b: b

// Option, Result and ? (from the prelude, gloss/prelude)
fn parsePort(s: string) Result<int, error> {
	val p = text.toInt(s)?        // ? returns the error, or gives the value
	if p <= 0 {
		return Err(errors.new("port must be positive"))
	}
	return Ok(p)
}
val port = parsePort(s).unwrap(8080) // unwrap always takes a fallback

// Patterns in if and for
if val Some(u) = users.get(id) {
	greet(u)
}
for val Some(e) = cur {
	cur = e.next
}

// Unions with narrowing
fn show(x: int | string | nil) string {
	if x is string {
		return x                  // x is a string here
	}
	return match x { int => text.fromInt(x), nil => "none" }
}

// Tuples
fn divmod(a: int, b: int) (int, int) { return a / b, a % b }
val t = divmod(7, 2)              // t: (int, int)
val q, r = t

// Generators
fn naturals() Iterator<int> {
	for var i = 0; ; i++ {
		yield i
	}
}
fn framed() Iterator<int> {
	yield 0
	yield ...naturals().take(3)   // each of another's values
}

// Tasks and channels: library types, no syntax
import std.sync
val t = sync.spawn(() => fetch(url)) // a Task<Page>; fetch runs in a new task
val page = t.wait()
val ch = sync.Channel<Page>(buffer: 8)
val ev = sync.select(               // the first ready case; compiles to Go's select
	ch.onReceive(p => Event.Got(p)),          // p: Option<Page>, None once closed
	sync.after(time.Second).onReceive(_ => Event.Timeout),
)

// Deep copies and comparisons, generated per type
val c = clone team
val same = matches(team, c)

// Explicit overloading; conversions are T(x)
fn area = { areaCircle, areaRect }
val f = float32(n)
val bits = transmute(uint32) f

// Implicit context: scoped to the function and its callees
fn handle(r: Request) {
	context.values = context.withValue(UserKey(), r.user)
	sync.withTimeout(time.Second, () => fetch(r)) // fetch sees the user and the deadline
}

// Pointers are Go's, but never nil; parameters are immutable
var next ?*Counter                       // an absent pointer is explicit: ?T is Option<T>
val c = &Counter()
c.inc()                                  // a val can't be assigned; it can change in place

// Unfinished code
fn validate(o: Order) Result<Order, error> { todo "check stock levels" }
```

| Feature | Notes |
|---|---|
| Arrow functions | `x => e`, `(a: int, b: int) => { ... }`; parameter types from the expected function type; result types from the body |
| Type declarations | keyword first: `struct T { ... }`, `enum T { ... }`, `interface T { ... }`, generic as `struct Box<T any> { ... }`; other defined types and aliases keep `type` (`type Celsius float`, `type ID = int \| string`). Local types too (`struct Seg { ... }` in a function), without methods. `type T struct {...}` is an error |
| Methods | declared in `impl T { ... }` blocks after the type, in any file of its package: `fn m(self)` has the receiver `self`, a copy of the value (immutable, like a parameter); `fn m(&self)` has `self` as a pointer (`*T`), so it can change the value. A function of the block without `self` is static, called by the type's name: `impl User { pub fn new(name: string) Self { ... } }`, `User.new("ann")`; a generic type's are called `Stack.of(x)` (arguments inferred) or `Stack<int>.new()`, and `User.new` is a function value. `Self` is the block's type. `impl<T> Box<T> { ... }` names the type's parameters. A result of type `self` has the receiver's type (`*T` with `&self`), so `fn set(&self, v: int) self { ...; return self }` chains: `x.set(1).set(2)`. An `&self` method with a result can be called on a value that isn't a variable, `new().set(1).set(2)`: it changes a copy, kept through the result; one without a result is an error there, since its change would be lost. `impl I for T { ... }` also declares that T implements the interface I: only T's own package can write it, and T must then implement I, or it is an error at the declaration. An `impl` of any other type declares extension methods: of another package's type (`impl string { pub fn shout(self) string { ... } }`), of one instantiation (`impl Door<Closed> { pub fn open(self) Door<Open> { ... } }`, for typestate), or of the types that fit (`impl<T Number> List<T> { pub fn total(self) T { ... } }`); they have no static functions. `x.m()` calls one when x's type has no field or method `m` of its own (own methods win; an extension method that one hides gets a warning) and the extension's type matches x's. A file sees the extension methods of its package and of the packages it imports, not of the packages those import; two that match are an error at the call. Extension methods are only called (`x.m` without a call is an error), and don't make a type implement interfaces. The older forms are errors: methods in a type's braces with an implicit `self` (`fn m()`, `mut fn m()`), `extend T { ... }` and `extend T: I, J { ... }` (`glosstool impl` rewrites them). Methods with Go's receiver syntax, `fn (r T) m()`, are an error (`glosstool v1` rewrites them) |
| Interfaces | `interface I { fn m(self) int }`: a type implements an interface by having its methods, without declaring it (structurally), as in Go; `fn m(&self)` is a method of `*T`. A method that implements a `pub` method of an interface must be `pub`. A method of a declared interface may have a body, its default: `fn describe(self) string { return self.name() }`, where `self` has the type `Self` of the implementing type and can call the interface's methods. A type that declares it implements the interface, `impl I for T { ... }`, gets each default method it doesn't declare itself (a method of `*T` when T's methods of the interface include an `&self` one); a type that implements it structurally gets none and must have every method. An interface type written in place (`interface { ... }`) has no defaults |
| Generics | type parameters and arguments are written in angle brackets: `fn keys<K comparable, V any>(m Map<K, V>) List<K>`, `struct Pair<K, V any> { ... }`, `List<List<int>>`. In an expression, `name<` starts type arguments when what follows up to the matching `>` is a list of types and the `>` is followed by a token that can follow an operand (`(`, `.`, `)`, `,`, `{`, `=>`, `|>`, ...), so `List<int>()`, `sync.spawn<int>(f)` and `xs \|> List<string>` are instantiations and `a < b && c > d` is a comparison (like C#'s rule; `f(a < b, c > (d))` reads as a call with type arguments). Square brackets are for indexing and slicing only |
| Imports | a dotted path: `std.` and a standard package (`import std.fmt`, `import std.ui.html` for gloss/ui/html), a dependency by its owner (`import acme.ui`), or a package of the project by its path from the project's root (`import syntax`; its own `lib/` by its name, `import app.forms`). Every form binds the last segment: `import std.fmt as format` renames it; `import std.text.{toUpper, repeat}` also declares the named members in the file (written as they are declared); `import std.math.*` also declares everything the package exports. A local beats a named import, which beats a `.*` one; two `.*` imports of one name are an error where it is used. The string form, `import "fmt" as { println }`, is deprecated and goes before 1.0: it compiles with a warning, and `glosstool imports -w` rewrites it. Go's `import f "fmt"` and `import . "fmt"` are errors |
| Typed names | a name's type follows a colon: parameters `fn say(word: string) string`, variadic `xs: ...int`, named results `(n: int, err: error)`, struct fields `pub name: string = "x"`, enum payloads `Circle(r: f64)`, `val x: int = 1`, `var buf: List<byte>`, `const Limit: int = 10`; each name has its own type (`a: int, b: int`, not `a, b int`). A function's result type follows its `)` without a colon or arrow. Struct fields written this way aren't aligned by `gloss fmt`. The older `name Type` and Go's grouped `a, b int` are errors (`glosstool colons` rewrites them); `var a, b: int = 1, 2` declares two names of one type |
| Semicolons | statements end with `;`, as in Rust, and line breaks are white space: a method chain can lead its lines (`xs\n    .filter(f)\n    .map(g)`), and so can `&&`, `\|\|` and `??`. A statement ending in a block (`if`, `for`, `match`, a block, a declaration in braces) needs no `;`; struct fields and enum variants are separated by `,`, and an interface's methods end with `;`. A file that ends its statements with line breaks instead is an error, reported once at its first such line (`glosstool semis` adds the `;`s) |
| Blocks as values | a block's last expression without a `;` (its tail) is its value. A function's body returns it (`fn double(n: int) int { n * 2 }`); `if c { a } else { b }`, a block `{ stmts; v }` and `loop { ... break v; }` are expressions, their values those of each branch's tail (an `if` used as a value needs an `else`) or of the `break`s; a match arm's block has its tail's value, and a `match` ending a body is its value. A branch that ends its function (`return`, `panic`) needs none. `loop` is a contextual keyword: `loop { }` loops until `break` or `return` |
| Functions | declared with `fn`; `pub` marks what other packages can use (`pub fn`, `pub struct`, `pub enum`, `pub interface`, `pub type`, `pub var`, `pub const`, methods), and capitalization doesn't decide visibility. By convention functions, methods and local variables are lowerCamelCase, as the standard library's are, but a function or method may be named with a capital letter (`pub fn Div`, `fn Card`, a method `Get`), and each is written as it is declared, in its package and outside it: `shapes.div` for a `pub fn Div`, `fmt.Println`, or `xs.Map(f)` is an error that says to write `shapes.Div`, `fmt.println` or `map`. So is every other name, a type, a constant, a variable and a field of a struct or of a variant (`p.Name` for a field `name` says to write `name`): names that differ in case are different names. (A `pub` function named as a predeclared one, `pub fn max`, doesn't hide it in its own package, which calls its own `Max`.) An interface's method is implemented by the method of that name as declared, when the program is compiled and when it runs (`v.(I)`, `match typeof(v)`): `get` is not an interface's `Get`, and `pub fn String` is not the `string` that `fmt` looks for (a warning where it is declared, since nothing refuses it). In what is linked, and to Go, a `pub` function's name is capitalized (`pub fn words` is Go's `Words`, so a `pub fn string()` method satisfies `fmt.Stringer`), and a method declared with a capital letter is linked as its name and `~` (`Get~`, which is how a running program tells it from `pub fn get`); so two functions of a package, or two methods of a type, that differ only in the case of the first letter are an error if the lower-case one is `pub`, and so are two fields of a struct, or a field and a method. A `pub` function may share its name, but for case, with a type of its package: `pub fn lexer` beside `struct Lexer` is Go's `Lexer_`. Types, constants and package variables start with a capital letter: `time.Saturday`, `math.Pi`, `utf8.RuneError` (a `pub const` or `pub var` named otherwise is an error), and are written so: `math.pi` is an error that says to write `math.Pi`. A struct field marked `pub` (`pub name: string`) is visible to other packages (and to Go's reflection, as in `encoding/json`); other fields are private to the package. The methods of a `pub` interface are pub (so `pub` methods and Go's implement it), and a method of another interface can be marked `pub` (`pub flush() error`). A private field and a `pub` method may share a name (`next`): `x.next()` calls the method, and `(x.next)()` a function the field holds. Keywords can follow `.` (`xs.map`, `errors.is`) |
| Labeled arguments | `f(a: 1, b: 2)` in any order, `f(:a)` for `f(a: a)`; a call is all positional or all labeled |
| Default values | `fn dial(host: string, port: int = 80, tls: bool = false)`: trailing parameters of a declared function or method can have constant default values; a call leaves them out from the end, or labels the others (`dial(host: "x", tls: true)`). A function value's type has no defaults. Each default is a hidden package constant (`GlossDefault_dial_port`), so callers in other packages see it |
| Constructors | `T(f: v, ...)` or positionally `T(a, b)` constructs a struct value (all fields, in order); `T()` is the zero value; an object literal `{f: v, ...}` or `{a, b}` takes its type from the context (assignment, argument, `append` element, return, field, element, comparison operand). Converting between struct types is `T(x)` |
| Spread | `T(...src, f: v)` copies same-named fields; later elements win. A field whose source has the wrong type is an error only if its value is used: not when a later element sets it, nor when its type has size zero (a marker type: `Server<Connected>(...s)`) |
| Lists, arrays and maps | the collection types are named generics: `List<T>` (Go's slice), `Array<T, N>` (Go's array; `N` is a constant expression, and `Array<T, _>` takes the length from the literal) and `Map<K, V>` (Go's map). Literals: `[a, b, c]` and `{k: v, ...}` (`{}` is empty); with no expected type, a literal is a list or map whose element type is the first typed element's (`[Shape.Circle(r: 1), Empty]`) or the default type of the constants (`[1, 2.5]` is `List<float>`); `[]` and `{}` need an expected type, and arrays take list literals too. Every list and map has the chainable methods (`map`, `filter`, `reduce`, `find`, `groupBy`, ..., `keys`, `values`, `entries`, `get`), declared in the prelude; indexing, `len`, `append` and `for ... in` work as for Go's slices and maps. `[]T`, `[N]T`, `[...]T` and `map<K, V>`, and the wrapping conversions `List(xs)` and `Map(m)`, are errors that name the new form (`glosstool collections` rewrites them) |
| Pipelines | `x \|> f` is `f(x)`, `x \|> f(a)` is `f(x, a)`, `x \|> f(a, _)` is `f(a, x)`, `x \|> _.m(a)` is `x.m(a)` (Scala-style); binds tighter than comparisons and looser than `+` (as in Gleam) |
| Overload sets | `fn name = { f, g }`; resolved by argument types at compile time |
| Unsafe code | `*T` is always safe; a file that imports `unsafe` may also use `rawptr`, a pointer to anything that may be nil (Go's `unsafe.Pointer`, which Gloss code writes `rawptr`), and `uintptr`. Turning a `rawptr` into a `*T`, `unsafe.add`, `unsafe.slice`/`string` and foreign calls go in `unsafe { }` blocks (`unsafe` is a keyword only before `{`) |
| Foreign functions | `foreign import libc "system:c"` names a library and `foreign libc { fn strlen(s c.cstring) c.size_t }` declares its functions, called in `unsafe { }` blocks through `gloss/sys/ffi` (no cgo); package `c` has C's types (`c.int`, `c.size_t`, `c.double`, `c.cstring`, a string C gets as a `char*`) and `c.malloc`/`c.free`; `extern struct T { ... }` has C's layout and C-typed fields; `export fn f` is a C function named `f` (exported, so C finds it by name; `c.funcptr(f)` is its address), which C may call from any thread, as with cgo; arguments and results follow the platform's C ABI (stack arguments, structs by value) |
| Conversions | `T(x)`; `transmute(T) x` reinterprets bits (same size, no pointers). Odin's `cast(T) x` and `auto_cast x` are errors (the ported std still uses them) |
| Tuples | `(a, b)`, `t.0`, destructuring, `f(...t)`; multi-valued calls are tuples where a value is expected; `f(...xs)` and `append(xs, ...ys)` also spread lists, like Go's `xs...`; there is no empty tuple `()` |
| Sized numbers | written as in Odin: `i8` `i16` `i32` `i64`, `u8` `u16` `u32` `u64`, `f32` `f64` (Go's `int32`, `uint8`, `float64`, ...); `int`, `uint`, `uintptr`, `byte` (`u8`), `rune` (`i32`) and `complex64`/`complex128` keep their names. There is no `char`: a string's bytes are `u8`, its code points `rune`. An integer type's limits are its constants `Min` and `Max` (`i8.Max`, `u64.Max`), a float type's `Max` and `SmallestNonzero` (`f64.Max`), each of the type (math has no `MaxInt8`). Messages and `%T` use the short names; `reflect`'s kinds are `reflect.i32` and so on. Predeclared in Gloss code only |
| `void` | the unit type, Go's `struct{}` (and printed `void`); its value is `void()`, and a variant whose payload is `void` is constructed and matched without arguments: `Result<void, error>`, `Ok()` and the pattern `Ok()`. A predeclared name in Gloss code only |
| Enums | `enum T { ... }`: unit `V`, tuple `V(T, U)` and struct `V(f: T, g: U)` variants, constructed `V(a, b)` or `V(f: a, g: b)`; generic enums; methods in an `impl` block; `T.V`, or `V` alone where the type is expected (including arguments and `==` operands; `.V` also works); an enum can hold itself (`Add(Expr, Expr)`, `Node(Tree<T>, T, Tree<T>)`, also through structs, tuples, arrays and `?Expr`): such a variant's payload is stored apart, behind a pointer the compiler allocates and copies share (payloads can't be changed in place), and compares, hashes, clones and prints by value; the first variant can't hold one, since it is the zero value; the zero value is the first variant (`None` for `Option`) |
| Pointers | Go's `*T`, `&x` (of any variable, field or element), `*p` and `&self` methods; `&T(...)` makes a new value (there is no `new`). A pointer is never nil in Gloss code: `nil` is not a pointer, an absent one is `?*T` (`Option<*T>`, stored as the bare pointer with nil for `None`), and a type holding a pointer has no zero value, so `var x: T` needs a value, a constructor must give pointer fields, `make(List<*T>, n)` must be empty (`make(List<*T>, 0, n)`), and a map of pointers is read with `m.get(k)`. The standard library (`gloss/...`), the Go-shaped packages beside the runtime (`reflect`, `strconv`, `syscall`, ...) and the toolchain's translated back end are exempt: ported from Go, they still use nil pointers, so a pointer one returns may be nil, and their types keep Go's zero values. The runtime layer (`runtime`, `internal/runtime/...`, and `internal/abi`, `goarch`, `cpu`, `bytealg`, `stringslite` and `core`) was exempt and since 21 Dec 2026 is not: it follows these rules, and of the packages they check only `runtime` and `gloss/std/sync`, which tasks and channels are made of, may write `go`, `chan`, `<-` and `select`. `&` of a value that isn't a variable boxes a copy (`&f(x)`, `&0`, `&int(0)`). There is no `Ref` |
| Directives | compiler directives are written `//gloss:name`, such as `//gloss:noinline` and `//gloss:linkname local pkg.name`; the base layer's `//go:name` spelling means the same |
| Immutable parameters | parameters and `self` can't be assigned or changed in place (`p.x = 1`, `n++`); local variables can. What a parameter points to can change: the value of a `*T`, and the elements of lists and maps, so an `&self` method changes the value through `self`. An `&self` method can be called on a local variable (it takes its address) |
| Declarations | `val x = v` declares a name that can't be assigned (`x = 1`, `x++` are errors; its fields, elements and `&self` methods can still change it), `var x = v` one that can; `val a, b = f()`, `val x: T = v`, `var x: T`. Each declares all its names: a name already declared in the block is shadowed for the rest of it, possibly with another type (`val srv = connect(srv)`), so there is no "no new variables" error. A `val` whose values are all constant is a constant (`val n = 4; var buf [n]byte`). An unused `val` or `var` is an error. They work in statement headers (`if val x = f(); x > 0`, `for var i = 0; i < n; i++`). Go's `x := v` is an error (`glosstool valvar` rewrites it) |
| Range loops | `for x in xs` gives the elements of a list, array or string (its runes), and the keys of a map; `for i, x in xs` and `for k, v in m` give both; `for i in n` counts from 0 to n-1, and `for v in ch` receives until the channel is closed. Iterators (`Iterator<T>`, from generators) work the same way. Go's `for k, v := range x` is an error |
| Patterns in `if` and `for` | `if val pattern = x { ... } else ...`: the block runs if the enum, tuple, union or list value `x` matches the pattern, with its bindings in scope; need not be exhaustive (`if val Some(u) = users.get(id)`, `if val .Rect(w, h) = s`, `if val (a, 0) = t`). `for val pattern = x { ... }` loops while `x` matches |
| Constants | `const`, at package level, as in Go without `iota`; in a function, a `val` of constant values is a constant (`const` there is an error) |
| `float` | the predeclared `float` is `float64` |
| Type match | `match typeof(x) { T => ..., A \| B => ..., _ => ... }` matches the type of an interface value (replacing Go's `x.(type)`, which Gloss rejects), a union, or a type parameter's value; in an arm naming one type, `x` (a variable or a field path like `s.state`) has that type. Each arm must be one of `x`'s types; on a union or a type parameter limited to a list of types the arms must cover them, otherwise there must be a `_` arm. On a type parameter this is static: no interface or dispatch is involved in the Odin compiler. Works as a value |
| Union constraints | a union type used as a constraint is the set of its members: `type State = Pending \| Connected`; `type Server<T State> struct { state T }` |
| Match | `match x { p => v, p if guard => v, a \| b => v, _ => v }` takes enums, tuples, unions and lists apart by patterns; `V(a, b)` binds payloads in order, `V(f: p)` by field name, bare `V` matches any payload; `[]`, `[x, y]` match lists (any `List` type) of that length, and one `...rest` (or bare `...`) matches the elements in between: `[first, ...rest]`, `[...init, last]`, `[a, ..., z]`; nested patterns, guards, exhaustiveness checking. An expression; as a statement an arm is a statement or a block (`Quit => return`, `Move(x, y) => { ... }`), and a statement arm ends at its `,` (in a file of line breaks, at the newline or a comma ending the line). `default =>` is an error: the catch-all is `_ =>`. `match (a, b)` matches a tuple (`match(a, b)` is a call), and `match` is still an ordinary name elsewhere. A match, statement or value, must be exhaustive (a match on a number or a string needs `_`), so one whose arms all return ends a function like a `return`. Literals, constants (`Max`, `pkg.C`, `i8.Max`) and enum variants are compared; any other name binds the value (`n if n < 0 => ...`). Arms don't fall through, and as in Rust a `break` or `continue` in an arm is the loop's around the match; `L: { ... break L; }` leaves a labeled block |
| List destructuring | `val [a, b] = xs`, `val [head, ...tail] = xs`: binds names (or `_`) to a list's elements and the rest; panics if the list is too short (or, without `...`, has a different length). Element patterns other than names are an error: test them with `match` or `if val` |
| No `switch` | Gloss has `match` instead, and `if`/`else if` for conditions: `switch` and `fallthrough` are errors. `glosstool match` rewrites switches: a switch on conditions as an `if` chain, `case a, b:` as `a \| b =>`, a case value that isn't a constant as a guard (`_ if x == f() =>`), `default:` as the last arm, `_` |
| `?T`, `?.`, `??` | `?T` is `Option<T>` (`??T` is `Option<Option<T>>`). `x?.f...` is `None` when the Option `x` is, and otherwise `Some` of the rest of the chain (fields, methods, indexes) applied to its value; a chain whose value is itself an Option doesn't nest, and one whose method has no result is a statement. `x ?? y` is `x`'s value or else `y`, evaluated only when needed; with `y` an Option like `x`, it is the first with a value. `(x?).f` returns early, as `?` does. An enum with an empty first variant and a second holding one pointer (`Option<*T>`), or a second stored apart (`Tree<T>` with `Leaf` and `Node(Tree<T>, T, Tree<T>)`), is stored as the pointer |
| `?` | on `Result`/`Option` (any enum with `Ok`/`Err` or `Some`/`None`) and on `error` values; works in functions returning `Result`, `Option` or `(..., error)` |
| Unions | `A \| B \| nil`; implicit membership and widening; `x is T`; `u == nil`; narrowing in switches, `if` and `&&` chains; `[T A \| B]` is still a Go type-set constraint |
| Collection methods | iteration is lazy: a List's `map`, `filter`, `flatMap` and `reverse`, and a Map's `keys`, `values` and `entries`, return an `Iterator`, whose `map`, `filter`, `flatMap`, `take` and `skip` add steps; nothing runs until it is consumed by `collect()` (a List), `reduce`, `forEach`, `find`, `any`, `all`, `count`, `first` or a `for` loop. Lists also have `reduce`, `forEach` (with the index), `find`, `findIndex` (an Option), `any`, `all`, `count`, `first`, `last`, `get(i)` (an Option), `isEmpty`, `contains(x)` and `indexOf(x)` (an Option; elements compare as `matches` does), `take` and `skip` (an Iterator), `concat`, `sortedBy(cmp)` (a sorted copy), `isSortedBy(cmp)`, `binarySearchBy(target, cmp)` (`Ok(i)` found, `Err(i)` where it would go), `minBy` and `maxBy` (Options), `chunk(n)` (an Iterator of lists), `groupBy` (a `Map<K, List<T>>`) and `iter()`, and Maps `get`. `&self` methods change a List in place: `push(xs...)`, `pop()` (an Option), `insert(i, xs...)`, `removeAt(i)` (an Option), `remove(x)`, `retain(f)`, `clear()`, `removeRange(i, j)`, `compactBy(eq)`, `reverseInPlace()` and `sortBy(cmp)` (stable). Package slices has the same operations as functions on any list type, `slices.sortBy(xs, cmp)` for `xs.sortBy(cmp)`, and adds those needing ordered or comparable elements: `slices.sort(xs)`, `slices.binarySearch(xs, x)`, `slices.min`, `slices.max`, `slices.compact`, `slices.equal`. On a list variable an `&self` method changes the variable, `xs.push(3)`; on a parameter, a map element or a call's result it is an error. A List (or slice) is an `Iterator` where one is expected, `total(xs)` for `fn total(q: Iterator<int>)`: its `iter()`. Chains with arrow-function literals are expanded by the compiler into a single loop, so they compile like hand-written loops |
| Implicit context | `context`: deadline, done channel, logger, values; stored in the task; inherited by new tasks |
| Template literals | `` `hello ${name}, ${n + 1}` ``: backtick strings interpolate `${expr}` (strings as they are, other values as `fmt.sprint` formats them, enums and tuples included); `\${` is a literal `${`; without `${` they are Go raw strings |
| Multiline strings | a `"..."` string may span lines: each line break is a `\n` in its value (a `\r\n` too); escapes work as usual |
| Elements | written as in JSX: `<Div class="x" onClick={f}>text {x}</Div>`, `<Br/>`, fragments `<>...</>`. A tag is a struct type or a function in scope (`<html.Div>`, `<greeting>`, `<widgets.Card>`). For a type, the element constructs it, each attribute setting the field of its name by the field's type: a reactive property (an enum with variants `Static(T)` and `Reactive(fn() T)`, gloss/ui's `Prop`) gets `.Static("text")` or `.Reactive(() => x)`, an `Option` field `Some(x)`, other fields `x`; a bare attribute is `true`; an unknown or dashed name (`data-id`) goes to the `attrs` map; children go to `children` (a list of `Node<I>`), text between tags (trimmed as in JSX) as that package's `text`, and `{x}` as its `child` (nodes, lists of nodes, or text). A function tag is a lazy component: `<F a={x}>c</F>` is `component(() => F(a: x, children: [c]))`, for a function named `F` or `f`, written as it is declared. See [docs/ui.md](docs/ui.md) |
| Keywords as names | a struct field, a label and an object-literal key may be a keyword: `struct Input { type: string; for: string }`, `Input(type: "text")`, `x.type` |
| `echo` | `echo x` (or `echo(x)`) prints `file:line` and `x` in Gloss syntax (`inspect(x)`) to standard error and evaluates to `x`; the compiler warns about each one |
| `todo` | `todo` and `todo "message"` (the message is the rest of the expression: `todo "area of " + name`): an expression of any (expected) type, or a statement ending a function, that panics if evaluated; the compiler warns about each one. `todo("message")` is an error |
| `inspect` | `inspect(v)` returns `v` in Gloss syntax: `Point(X: 1)`, `[1, 2]`, `{"a": 1}`, `Shape.Rect(w: 2, h: 3)`, `Some(3)` |
| `unwrap`, `okOr` | `o.unwrap(fallback)` on `Option` and `Result` always takes the value to use instead; nothing in the prelude panics. `o.okOr(err)` turns an `Option` into a `Result`, for `?`: `val k, v = text.cut(s, "=").okOr(errBad)?` |
| `clone`, `matches` | `clone x` is a deep copy (lists, arrays, maps, pointers, structs, enums, tuples; strings are shared, channels and functions copied as references); `matches(a, b)` is deep equality (nil and empty lists or maps are equal). For types known at compile time the compiler generates a copy or comparison function per type (`reflectdata/gloss_deep.go`); generic code uses the prelude's reflective versions |
| Generators | a function returning `Iterator<T>` with `yield v` statements is a generator; `yield ...xs` gives each value of an Iterator or List, `return` ends it, and stopping the loop early stops it. `Iterator` is opaque: only generators (and the prelude's `iter()` and lazy methods) make one; a `fn(yield)` closure is not an iterator and an iterator is not called. An iterator of pairs is an `Iterator<(K, V)>`: `yield (k, v)`, and `for k, v in it` gives each pair's elements. There is no `Seq`/`Seq2` (`iter.Seq` is a deprecated alias until the next bootstrap) |
| Tasks | no syntax: `sync.spawn(() => f(x))` runs a function as a new task and returns a `sync.Task<T>` of its result; `t.wait()` waits and returns it, `t.done()` reports whether it has. An arrow function whose block returns no value, `spawn(() => { work() })`, gives a `Task<void>` (it calls `sync.spawnVoid`). `go`, `spawn f(x)` and `spawn { ... }` are errors in Gloss code |
| Channels | no syntax: `sync.Channel<T>` (a named `chan T` with methods) is made with `Channel<T>()`, `Channel<T>(n)` or `Channel<T>(buffer: n)`; `ch.send(v)`, `ch.receive()` (an `Option<T>`, None once closed and empty), `ch.close()`; `for v in ch` until closed. `sync.after(d)` is a Channel that receives the time once, after d. Channel types (`chan T`), `<-ch` and `ch <- v` are errors in Gloss code |
| Select | `sync.select(cases...)` waits for the first ready case and returns its function's result: `ch.onReceive(v => ...)` (v an Option), `ch.onSend(x, () => ...)`, `sync.otherwise(() => ...)` (when nothing is ready). A call whose cases are written in it compiles to Go's `select` statement (the parser lowers it, inlining the cases' arrow functions); cases built elsewhere (`select(...cases)`) run through reflection. The `select` statement is an error in Gloss code |
| Go interop | import any Go package; calls of functions returning `(..., error)` used as a single value are `Result`s, while `val v, err = f()` still works |

### Removed from Go

Gloss code can't use these Go features (they are compile errors in Gloss
packages, except the standard Gloss packages `gloss/...`, which are the
layer between Gloss and Go):

| Removed | Instead |
|---|---|
| `new` | `&T(...)` |
| `x := v` | `val x = v`, or `var x = v` to assign `x` later |
| `for k, v := range x` | `for k, v in x` (`for x in xs` for the elements) |
| `const` in a function | `val n = 4` (a val of constant values is a constant) |
| `nil` as a pointer | `?*T` (`Option<*T>`); pointers are never nil (a file that imports `unsafe` has `rawptr`, which may be) |
| Changing parameters and receivers | a local copy, a new value returned, a pointer, or an `&self` method |
| `type T struct {...}`, methods `fn (r T) m()` | `struct T { ... }` and `impl T { fn m(self) ... }` |
| Renamed and dot imports, `import f "fmt"` | `import std.fmt as f`, `import std.fmt.{names}`, `import std.fmt.*` |
| `move struct`, `Ref[T]` | `match typeof`, pointers |
| `go`, `chan T`, `<-`, `select`, and Gloss's `spawn`/`chan[T]` | `sync.spawn`, `sync.Channel<T>`, `sync.select` |
| Type parameters and arguments in `[]`: `fn f[T any]`, `List[int]`, `map[K, V]`, Go's `map[K]V` | `fn f<T any>`, `List<int>`, `Map<K, V>` |
| Go's names of the sized numeric types: `int32`, `uint8`, `float64` | `i32`, `u8`, `f64` (`glosstool v1 -types` rewrites them) |
| `iota` | enums |
| `goto`, `switch`, `fallthrough` | labeled `break`/`continue`, `match`, `\|` between patterns |
| `complex64`, `complex128`, `complex`, `real`, `imag` | (none) |
| `uintptr`, `unsafe.Pointer` | in a file that imports `unsafe`: `uintptr`, and `rawptr` |
| Struct embedding | a named field, and spread (`T(...base, x: 1)`) to copy fields; interface embedding stays |
| Composite literals `T{...}` | `T(...)`, `{f: v}`, `[...]`, `{k: v}` |
| `func` | `fn` |
| `//go:build` constraints | `#build linux && arm64`, before the file's code |
| Capitalized names for exporting | `pub` |

Test functions are `pub fn testName(t *testing.T)` (or
`*testing.B`, ...). Gloss still imports Go packages, as a bridge while
its own standard library is small.

### The standard library

Gloss's standard library is written for Gloss (`std/lib`; design
and status in [docs/history/stdlib-v2.md](docs/history/stdlib-v2.md)): fallible
calls return `Result`s with each package's own error enum, absence is an
`Option`, many values are an `Iterator` or, when the source can fail partway, a
`Stream`, the common case is one call, and the context carries deadlines,
cancellation, the clock, randomness and the logger.

| Tier | Packages |
|---|---|
| Prelude | `Option`, `Result`, `List`, `Map`, `Set`, `Iterator`, `Stream`, `Bytes`, `ParseError`; `enumerate`, `zip`, `chunks`, `sliding`, `rangeOf`, `sum` |
| Foundation | `text`, `fs`, `io`, `os`, `process`, `time`, `sync`, `math`, `random`, `regex`, `log`, `test` |
| Data and network | `codec`, `json`, `toml`, `csv`, `url`, `net`, `http` |
| Application | `cli`, `config`, `sql`, `crypto`, `id` |
| Go-shaped (kept) | `fmt`, `errors`, `cmp`, `slices`, `iter`, `unicode`, `testing` |
| Internal to std | `strings`, `strconv`, `reflect` and the codec engine are `internal/strings`, `internal/strconv`, `internal/reflect` and `internal/codec`, for the standard library and the toolchain; importing one from outside the Gloss tree is an error (for strings and strconv it points at `text`) |

```gloss
val cfg = config.load<Settings>(file: "app.toml", envPrefix: "APP")?
val users = json.decode<List<User>>(fs.readText("users.json")?)?
val counts = fs.lines("access.log").flatMap(l => text.words(l).collect()).countBy(w => w)?
val pages = urls |> sync.mapAll(fetch, 8)?
val head = text.trim((process.run("git", "rev-parse", "HEAD")?).stdout)
http.serve(http.Router().get("/users/:id", getUser), port: os.envInt("PORT")? ?? 8080)
```

The 1.0 compatibility promise covers the packages' pub names, except
those beginning `Gloss_`: they are compiler and toolchain hooks (the calls
foreign blocks, export fns and the test runner compile to), which
`glosstool doc` and the reference leave out and which may change.

`import std.P` imports `gloss/std/P` (`import "P"` in the string form). Below the library is the runtime
layer (`runtime`, `reflect`, `sync`, `syscall`, `strconv`, `math`,
`unicode`, ...), which `import std.runtime.P` names with Go's API (`import std.runtime`
for the runtime; `"golang/P"` and `"runtime/P"` in the string form). No other
Go package is importable: the standard library, gloss/sys, gloss/ui and
the tools are written on `gloss/std`. The translated toolchain kept a copy
of the Go packages it was written against, in `cmd/glossc/internal/golang`,
until 2026-12-21; what it used of them is now packages of its own beside
it (`cmd/glossc/internal/stream`, `osfile`, ...). `glosstool port` translates a Go package to a first draft (in the
earlier syntax: `glosstool v1` then brings it up to date).

### Tools

- Programs and packages: a directory is a package, and there is no module
  file. A program imports its own packages by their path from its root
  (`import syntax`, `import util.text`), and standard packages under `std`.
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
  help, semantic tokens, inlay hints (the types of val and var names),
  completion (scope, fields, methods, package members, and the variants
  of the enum a pattern, argument, assignment or returned value expects),
  document and workspace symbols,
  formatting, and code actions: add the missing arms of a match, remove
  an unused import, import a standard package for an undefined name, and
  organize imports. Columns are UTF-16, as the protocol has them. A panic
  in the checker is reported as a diagnostic, not a crash.
  `gloss test -run=FuzzLSP -fuzz=FuzzLSP ./cmd/glossc/lsp` fuzzes it, and
  `-fuzz=FuzzCompiler` fuzzes `gloss build` against it: the compiler must
  not crash, and must report the errors the language server does, at the
  same places (`TestDiagnosticsAgree` checks that for every program of
  `compiler/tests` and `docs/byexample`).
- `fmt` prints Gloss values as Gloss writes them: `Shape.Rect(w: 2, h: 3)`,
  `(1, "a")` as `(1, a)`, a union as the value it holds, `void()`, and
  `Ok()` for `Ok(void())`; `%#v` writes Gloss literals (`Point(x: 1, y: 2)`,
  `[1, 2]`, `{"a": 1}`, or a `Debug` value's `debugString()`). `%T` writes type names
  in Gloss syntax: `main.Stack<int>`, `Map<string, int>`, `List<u8>`, `fn(int) bool`.
- `glosstool port` translates a Go package to Gloss v1, and `glosstool v1`
  migrates Gloss written before v1.
- `editor/tree-sitter-gloss` is a tree-sitter grammar (Go's, extended)
  with highlight, local, indent and fold queries.
- Debugging: lldb, and gdb on Linux (build with
  `gloss build -gcflags=all="-N -l"`). The debug information names its
  units' language DW_LANG_Gloss (0x8e10, a vendor code), not Go: lldb
  has no Go support and reads nothing from Go units. Enums and unions
  carry DWARF variant parts (DW_TAG_variant_part, chosen by the tag, or
  by the pointer of an `Option<*T>`), and each enum variant `V` of `T`
  has a struct type `T.V` with its payload fields at their slots' offsets.
  gdb reads variant parts itself; lldb reads them only for Rust, so
  `command script import $GLOSS_ROOT/scripts/lldb/gloss.py` adds
  formatters that print `Shape.Rect(w: 2, h: 3)`, `Some(5)`, `(1, "a")`,
  a union as the value it holds, strings and lists, and show a variant's
  payload as its children. Maps print their length only. DWARF is not
  compressed on macOS, where lldb and dsymutil can't read compressed
  sections. Delve is not supported: it treats non-Go units as C. On
  macOS, debugging a running program needs developer mode
  (`sudo DevToolsSecurity -enable`).
- `go tool glosstool v1 [-ref] [-decls] [-lazy] [-generics] dirs...` migrates code to
  the v1 language using its types: `Ref` to pointers, `type T struct`
  and receiver methods to `struct T { ... }` with methods in the braces
  (moving methods across files and renaming receivers to `self`), and
  `.collect()` where an eager collection method's result was used as a
  list, and type parameters and arguments from `[]` to `<>`.
- `glosstool impl`, `colons`, `semis` and `match` move code written in
  the older forms, which are now errors, to the current ones; run them in
  that order.
- `glosstool impl [-w] [paths...]` moves the methods in a type's braces
  to an `impl` block after it, gives every method its receiver (`self`,
  or `&self` for a `mut fn`), and rewrites `extend T` to `impl T` and
  `extend T: I` to `impl I for T`, in `.gl` files and the ```` ```gloss ````
  blocks of `.md` files.
- `glosstool colons [-w] [paths...]` rewrites typed names to `name: Type`
  (parameters, results, payloads, fields, `val`/`var`/`const`), writing
  out groups: `(a, b int)` is `(a: int, b: int)`, and a field or
  declaration of several names becomes one per name.
- `glosstool semis [-w] [-l] [paths...]` ends statements and
  declarations with `;`, fields and variants with `,` and an import group
  with an import per line, for files that end statements with line
  breaks; `-l` lists the files already read with `;`s.
- `glosstool imports [-w] [-exclude file] [-rename old=new]... [-rebase prefix] [paths...]` rewrites string
  imports as dotted ones (`"fmt"` as `std.fmt`, `"./syntax"` as the
  path from the project's root) and orders them in three groups, in
  `.gl` files and the ```` ```gloss ```` blocks of `.md` files. It keeps
  a file as it is when an import has no dotted form (`C`) or a comment
  follows an import on its line: the compiler's warning names the
  spelling to write by hand there. `"golang/P"` becomes
  `std.runtime.P`. For a package that moved, it rewrites dotted imports
  too: `-rename std.core=std.prelude` replaces a path and the paths
  below it, and `-rebase compiler` puts `compiler.` before each import
  of the project's own packages (`import ast;` is
  `import compiler.ast;`). A plain import whose last segment changes
  keeps its name with an `as`.
- `go tool glosstool valvar [-n] packages...` rewrites `:=`, range loops,
  `if P := v` and local constants to `val`, `var`, `for ... in` and
  `if val P = v`, using the code's types: a name becomes `var` where it is
  assigned (or a constant would mean something else: converted, shifted,
  a divisor), and a `:=` that assigned a result, or a captured or
  addressed variable, becomes declarations and an assignment, since a
  `val` would shadow the old variable. It type-checks each package for
  this system, then for the others its files need. The patterns are
  packages (`std`, `cmd`, `./...`) or directories of test programs.
  `glosstool port` runs it on what it writes.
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
- `docs/byexample` is Gloss by Example, a static site of runnable examples
  (`gloss run ./docs/byexample/gen` regenerates it).

### Not yet supported

- Fully overlapping enum payloads. Payload fields share storage by slot
  class (pointers and Refs share `unsafe.Pointer` slots, 8-byte integers
  share `uint64` slots, a string can be split into a data and a length
  slot, other fields share slots of their own type), and each slot keeps a
  Go type so the garbage collector's pointer maps stay static; fields of
  other types (a float and a struct, say) still don't overlap. An enum
  with a split string has generated equality and hash functions; its
  debug information has the string as two fields, `s.ptr` and `s.len`,
  which the lldb formatters join.
- Stack allocation of changed contexts.
- `?` and match expressions in `for` post statements and `select`
  cases; `?` in arrow functions whose result type is
  inferred.
- Go packages importing Gloss packages; `go vet` on Gloss packages.
- `echo` and `todo` are predeclared names, not keywords, so they can be
  shadowed; with a shadowed `echo`, `echo x` is an error and `echo(x)`,
  `echo - x` and `echo[i]` keep their Go meaning. The tree-sitter grammar
  treats them as keywords (so `echo.New()` from a package named echo
  highlights oddly).
- Variant constructors as function values.
- The prelude's methods of `List`, `Map`, `Iterator`, `Option` and `Result`,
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
- `.Leaf` inside a conversion (`Tree(.Leaf)`) still has no expected
  type; use `Tree.Leaf`.
- Error messages print
  constructions as composite literals in some messages; expressions
  quoted in messages print map types Go's way (`map[K]V`).
- Reflection (`internal/reflect`, under fmt and codec) names types Go's way, with square brackets:
  `main.Stack[int]`. (`%T` and `%#v` write `main.Stack<int>`, and
  `inspect` leaves type arguments out.)
- Generic struct types can't infer their type arguments from a
  constructor's fields: `Pair<int, string>(a: 1, b: "x")`.
- A list or map literal passed to a generic function takes its type from
  its own elements before inference, so `slices.Contains([1, 2], x)` with
  `x float` fails where Go's `[]float64{1, 2}` would not.
- Spread in list literals (`[...xs, 4]`).
- A non-`pub` type is still visible to other packages (only its fields
  and the other declarations are hidden), and error messages show the Go
  names of `pub` declarations (`Words` for `words`).
- `clone` and `cmp` don't detect cycles (a pointer cycle recurses forever),
  and copy or compare values held in interfaces by reflection.

## Building

Gloss is built by Gloss: a Gloss toolchain builds the toolchain of this
tree, in two stages, and installs it (`bin/gloss`, and `glossc`,
`glossasm`, `glosslink` and `glosstool` in `pkg/tool/<os>_<arch>`):

```sh
scripts/install.sh                                   # with the toolchain installed here
GLOSS_BOOTSTRAP=/path/to/toolchain scripts/install.sh  # with a toolchain from elsewhere
```

On a fresh checkout, with no toolchain installed and no `GLOSS_BOOTSTRAP`,
`install.sh` downloads a bootstrap toolchain for this machine from the
repository's newest `bootstrap-*` GitHub release
(`scripts/fetch-bootstrap.sh`; it caches the
toolchain in `~/.cache/gloss`). `scripts/release-bootstrap.sh`
publishes a new one from HEAD; do so when the compiler's source starts
using something an older toolchain cannot compile.

`scripts/bootstrap.sh dir [goos/goarch]` makes a bootstrap toolchain
from an installed tree, for darwin/arm64, linux/arm64 or linux/amd64. `scripts/gloss-wrapper.sh` runs the toolchain from
anywhere: symlink it onto your `PATH` as `gloss`. The gloss command
finds its tree from its own location (`GLOSS_ROOT` overrides it), and
`GLOSS_OS`/`GLOSS_ARCH` choose the target:

```sh
export PATH=$PWD/bin:$PATH
```

## Testing

```sh
scripts/selfhost.bash                 # the toolchain builds itself: stage 1 and 2 the same bytes
gloss run ./tools/bin/testgloss         # compiler/tests/*.gl (run and errorcheck tests)
gloss test gloss/... cmd/glossc/...
cd docs/byexample && gloss run ./gen      # every Gloss by Example program
```

A fuzz test, `pub fn fuzzName(f *testing.F)`, runs its seed inputs (and
the saved ones in `testdata/fuzz/FuzzName`) as an ordinary test. With
`-fuzz=Name` it mutates them for `-fuzztime` (a duration, or `Nx` inputs;
10s by default). A run is repeatable: `-fuzzseed=N` (1 by default) picks
the mutations, so the same seed and corpus run the same inputs. A failing
input is made smaller and written to `testdata/fuzz/FuzzName/<hash>`,
where it runs as a test from then on (`-run=FuzzName/<hash>`); so is an
input that hangs for a minute. `f.dict` adds words to insert, and
`f.mutate` a mutator of its own for string arguments (the compiler's
fuzzers edit programs as typing does). The standard library's parsers
have fuzz tests: json, toml, csv, url, regex, image/png, the http request
reader, compress, crypto/x509 and time.

## Where Gloss lives

| What | Where |
|---|---|
| The toolchain's commands | `compiler` (glossc), `glossasm`, `glosslink`, `glosstool`, `gloss` |
| Parser (`GlossMode`, new nodes, keyword declarations, `extend`) | `compiler/lib/backend/syntax` |
| Type checking | `compiler/lib/backend/types2` (`gloss*.gl`) |
| Lowering to IR, middle and back end | `compiler/lib/backend/{noder,ssa,ssagen,...}` |
| Build command (`gloss`) | `compiler/lib/build` |
| Formatter and language server | `compiler/lib/format`, `compiler/lib/lsp`; `gloss fmt`, `gloss lsp` |
| glossc's own front end (replacing the translated one) | `compiler/lib/{syntax,cst,ast}` |
| Prelude (`Option`, `Result`, collections, `Iterator`, `Context`) | `prelude/lib` |
| Standard library | `std/lib`, and `sys/lib` below it |
| Base layer: the runtime (Gloss's rules, Go's names) and the Go-shaped packages beside it (Go's rules) | `runtime/lib`, `runtime/lib/internal/runtime`, `runtime/lib/reflect`, `runtime/lib/strconv`, ... |
| `.gl` file facts shared by the build command and the compiler | `runtime/lib/internal/gloss` |
| Tree-sitter grammar | `editor/tree-sitter-gloss` |
| Tests | `compiler/tests`, `{std,sys,ui}/lib/**/*_test.gl`, `compiler/lib/**/*_test.gl` |
