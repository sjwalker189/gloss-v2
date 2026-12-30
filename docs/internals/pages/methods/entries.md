title: What each entry says
tab: Entries, name by name
chapter: 2.18
place: 2
need: Required, but for the scopes of bodies, which nobody reads.
search: Which names of a Gloss program are in the checker's table uses, which in defs and which in neither, what an object says there, what a pattern leaves behind, which node has the entry of a test's variable, of type arguments and of a conversion, what is in the scope of a body, how a table is written as text, and which questions belong to other chapters.

{{dump info defs in running/methods.gl :: glossStatic_Point :: glossStatic_Pair +2 | fn glossStatic_Point_origin, fn glossStatic_Pair_of | A part of [the program with methods](hidden.md). It declares the methods `move`, `name` and `label` too, and they are not in the table.}}

A table is right if it has the right entries, at the right places, with the right values. [The page before](tables.md) has the places for `types`. This one has them for the other tables, and says what the values are. The rules for names and for scopes are held to every name and every body of the library, the front end and the programs that test the compiler: 265,000 names, and 7,200 bodies.

## Names

A name in the source is in `defs`, in `uses`, or in neither, and never in both. In the first table are the names of all this:

{{check info-names}}
| What | A file | In `defs` | In `uses` | In neither |
| --- | --- | --- | --- | --- |
| a declaration of the package. `init` has an entry each time. `_` has none | `struct P {} enum E { A } type T = P; const C = 1; var v = C; var _ = C; fn init() {} fn f() {}` | `P`, `E`, `T`, `C`, `v`, `init`, `f` | `C` | `A`, `P`, `_` |
| a set of functions, but not its members | `fn a(x: int) {} fn b(x: string) {} fn set = { a, b }` | `a`, `b`, `x`, `set` | | `int`, `string`, `a`, `b` |
| a static function and an extension method. Own methods and those of an interface have none, but the parameters of all four have one | `struct P {} impl P { fn s(a: int) {} fn m(self, b: int) {} } impl int { fn e(self, c: int) {} } interface I { fn i(self, d: int); }` | `P`, `s`, `a`, `b`, `e`, `c`, `I`, `d` | | `int`, `P`, `m`, `i` |
| a parameter of a function, also `_` and that of an `fn` literal. **A parameter of an arrow function has none**, and neither has one of a function type, of a variant, or a result with a name | `enum E { A(p: int) } fn f(_: int, g: fn(q: int)) (r: int) { val h = fn(s: int) {}; val k = (t: int) => {}; h(1); k(1); 1 }` | `E`, `f`, `_`, `g`, `h`, `s`, `k` | `h`, `k` | `A`, `p`, `int`, `q`, `r`, `t` |
| a `val`, a `var`, a type in a function, and the names of a `for`. `_` has an entry after `var _: T` or `val _: T` alone | `fn f(xs: List<int>) { type T int; val a = 1; var _: int = a; val _ = a; for i, _ in xs { _ = i; } }` | `f`, `xs`, `T`, `a`, `_`, `i` | `List`, `a`, `xs`, `i` | `int`, `_` |
| a name that a pattern makes, `...rest` too | `fn f(o: ?int, xs: List<int>) { match xs { [a, ...r] => { _ = (a, r); }, _ => {} } if val Some(n) = o { _ = n; } }` | `f`, `o`, `xs`, `a`, `r`, `n` | `List`, `xs`, `a`, `r`, `o`, `n` | `int`, `_`, `Some` |

In `uses` are these:

{{check info-names}}
| What | A file | In `defs` | In `uses` | In neither |
| --- | --- | --- | --- | --- |
| a name that is an expression, unless it is a variant or `_`. `self` is one. So is a type before a dot or a `(`, if nothing in `<>` follows it | `struct P { x: int } impl P { fn m(self) P { self } } fn f(p: P) { val q: ?P = None; _ = (q, p, P(x: 1)); }` | `P`, `f`, `p`, `q` | `self`, `q`, `p`, `P` | `P`, `x`, `int`, `m`, `_`, `None` |
| after a dot a method, a static function, an extension method, and all that belongs to a package | `import std.fmt; struct P { x: int } impl P { fn m(self) {} fn s() {} } impl int { fn e(self) {} } fn f(p: P) { p.m(); P.s(); p.x.e(); fmt.println(); }` | `P`, `s`, `e`, `f`, `p` | `p`, `m`, `P`, `s`, `e`, `fmt`, `println` | `std`, `fmt`, `P`, `x`, `int`, `m` |
| after a dot none: a field, the number of a part, a variant, a limit of a number, and a method after a type | `enum E { A } struct P { x: (int, int) } impl P { fn m(self) {} } fn f(p: P) { _ = (p.x.0, E.A, int.Max); val g = P.m; g(p); }` | `E`, `P`, `f`, `p`, `g` | `p`, `E`, `int`, `P`, `g` | `A`, `P`, `x`, `int`, `m`, `_`, `Max` |
| in a type: `List`, `Map` and `Array` before `<`. No other type, and no package | `import std.text; struct B<T> { v: T } fn f(a: List<int>, b: B<Map<string, int>>, c: text.Builder) {}` | `B`, `f`, `a`, `b`, `c` | `List`, `Map` | `std`, `text`, `T`, `v`, `B`, `string`, `int`, `Builder` |
| in `<>`: a constant, and a type parameter that is one | `const L = 3; struct V<N const int> { a: Array<int, N> } fn f(v: V<L>) {}` | `L`, `V`, `f`, `v` | `Array`, `N`, `L` | `N`, `a`, `int`, `V` |
| a function of this package or the prelude before `<>`, if the parser took it for a type | `fn Make<T>(x: T) T { x } fn f() { _ = Make<int>(1); _ = Some<int>(2); }` | `Make`, `x`, `f` | `x`, `Make`, `Some` | `T`, `_`, `int` |
| before `:` a constant that is an index of a list or an array. No key of a map, no field, and no parameter's name | `struct P { x: int } const K = 1; fn f(n: int) { val a: List<int> = {K: 5}; val m: Map<string, int> = {K: 5}; f(n: 1); _ = (a, m, P(x: 1)); }` | `P`, `K`, `f`, `n`, `a`, `m` | `List`, `K`, `Map`, `f`, `a`, `m`, `P` | `x`, `int`, `string`, `K`, `n`, `_` |
| `:n` for `n: n`, and `n` alone in an object | `struct P { n: int } fn f(n: int) { f(:n); val p: P = {n}; _ = p; }` | `P`, `f`, `n`, `p` | `f`, `n`, `p` | `n`, `int`, `P`, `_` |

`import std.fmt` has no entry in either table, and neither have labels, the word `self` among the parameters, and what follows an `@`. A name in a type of another package leaves no trace in the tables: the node's type says all of it. For a method after a type, `P.m`, the node has its function type `fn(P)`, and whoever writes the unit has to look the method up again.

{{check info-names}}
| What | A file | In `defs` | In `uses` | In neither |
| --- | --- | --- | --- | --- |
| in a pattern: a constant, and the enum before a variant. The variant itself is not | `const K = 1; enum E { A(int) } fn f(e: E) { match e { E.A(K) => {}, .A(_) => {} } }` | `K`, `E`, `f`, `e` | `e`, `E`, `K` | `A`, `int`, `E`, `_` |
| but not the enum if the value is of a union | `enum E { A } fn f(v: ?(E \| int)) { match v { Some(E.A) => {}, _ => {} } }` | `E`, `f`, `v` | `v` | `A`, `E`, `int`, `Some`, `_` |
| a type in an arm of a `match` on a union is not | `struct P {} fn f(u: int \| P) { match u { int => {}, P => {} } }` | `P`, `f`, `u` | `u` | `int`, `P` |
| **a type in an arm of `match typeof` is**, with the package before it, but not what stands in `*`, `<>` or a function type | `struct P {} fn f(u: any) { match typeof(u) { int => {}, P => {}, List<P> => {}, *P => {}, _ => {} } }` | `P`, `f`, `u` | `typeof`, `u`, `int`, `P`, `List` | `any`, `P`, `_` |

What a name in a pattern means is a question of [[2.15]]. In these tables a name can be in two columns if it stands at several places.

### Where a function is replaced

In three cases the object in `uses` is not the one that the name was found to be, but the one that is called: for a [set of functions](../types/objects.md#the-records) the member that fits, for a name that is a function of the package and of the language [[the one that is meant => 2.2]], and in `sync.spawn` of a block without a value the function `spawnVoid`. The entry in `types` has the type of that function.

{{check info-gives}}
| A file | Table | Entries |
| --- | --- | --- |
| `fn a(x: int) {} fn b(x: string) {} fn set = { a, b } fn f() { set(1); set("s"); }` | `uses` | `token set -> fn a: fn(x: int)`, `token set -> fn b: fn(x: string)` |
| `import std.sync; fn f() { sync.spawn(() => {}); }` | `uses` | `token spawn -> fn spawnVoid: fn(f: fn()) sync.Task<struct {}> of gloss/std/sync` |

## What an object says

The entry leads to [the object](../types/objects.md). Of a method the object is not always the declared one. If the type before the dot is an instance, it is [[a new one => 2.4]] with the types put in, and with the place of the declaration:

{{check info-gives}}
| A file | Table | Entries |
| --- | --- | --- |
| `struct Box<T> { v: T } impl<T> Box<T> { fn put<U>(self, v: T, u: U) {} } fn f(b: Box<int>) { b.put(1, ""); }` | `uses` | `token put -> method put: fn<U>(v: int, u: U)` |
| `fn f(xs: List<int>) { _ = xs.first(); }` | `uses` | `token first -> method first: fn() Option<int> of gloss/prelude` |
| `interface I { fn m(self) int } fn f(i: I) int { i.m() }` | `uses` | `token m -> fn m: fn() int` |
| `fn one<A>(a: A) A { a } fn f() { _ = one(1); }` | `uses` | `token one -> fn one: fn<A>(a: A) A` |
| `struct Box<T> { v: T } impl<T> Box<T> { fn of(v: T) Self { Self(v: v) } } fn f() { _ = Box<int>.of(1); }` | `uses` | `token of -> fn glossStatic_Box_of: fn<T>(v: T) Box<T>` |

Only methods are treated so. A function, a static function and an extension method keep their type parameters in `uses`, whatever the call gives them. The method of an interface has no receiver in its signature. That is why the text says `fn` and not `method`.

### val, var and const

`val s = "x"` in a function makes a *constant* and no variable, as [[2.2]] says. So its entry in `defs` is a `Const` with the type `untyped string`, each use of it has the mode `Constant`, and in a place that wants a union it is converted from `untyped string`:

{{check info-gives}}
| A file | Table | Entries |
| --- | --- | --- |
| `fn f() { val s = "x"; val u: int \| string = s; _ = u; }` | `defs` | `token s -> const s: untyped string`, `token u -> val u: int \| string` |
| `fn f() { val s = "x"; val u: int \| string = s; _ = u; }` | `types` | `NameExpr s -> Constant untyped string = "x"` |
| `fn f() { val s = "x"; val u: int \| string = s; _ = u; }` | `implicit` | `NameExpr s -> FromUntyped untyped string to int \| string` |
| `fn f() { val n: i8 = 1; val a: any = 3; val e = -n; _ = (a, e); }` | `defs` | `token n -> const n: i8`, `token a -> val a: any`, `token e -> const e: i8` |
| `impl int { fn grow(&self) {} } fn f() { val k = 5; k.grow(); val j = 5; _ = &j; }` | `defs` | `token k -> val k: int`, `token j -> val j: int` |
| `fn f() { var n = 1; val m = n; val t = (1, 2); if val k = 3; k > n { _ = (m, t); } }` | `defs` | `token n -> var n: int`, `token m -> val m: int`, `token t -> val t: (int, int)`, `token k -> const k: untyped int` |
| `fn f(xs: List<int>) { for i, x in xs { _ = i + x; } }` | `defs` | `token xs -> var xs: List<int>`, `token i -> var i: int`, `token x -> var x: int` |

The conditions are three: the value is a constant, the type is basic or made from a basic one, and [nothing takes the address](../operands/changing.md) of the name. In the fifth row `k.grow()` and `&j` do. In `if val k = 3 { ... }` the `k` belongs to a pattern, and is a `val`. Parameters and the variables of a `for` are `var` in the record although a parameter cannot be assigned to.

## Patterns

{{check info-patterns}}
| What the pattern is | A file | The pattern | Its entries |
| --- | --- | --- | --- |
| a variant, with parts or without | `enum E { A, B(int) } fn f(e: E) { match e { A => {}, E.B(n) => { _ = n; } } }` | `E.B(n)` | `variants E 1`, `uses type E` |
| a name | `enum E { A, B(int) } fn f(e: E) { match e { A => {}, E.B(n) => { _ = n; } } }` | `n` | `defs val n: int` |
| a literal. It has the type of the value that it is compared with | `fn f(n: u8) { match n { 1 => {}, _ => {} } }` | `1` | `types Constant u8 = 1` |
| a literal that is compared with an interface or a type parameter has its default type | `fn f(a: any) { match a { 1 => {}, _ => {} } }` | `1` | `types Constant int = 1` |
| and with a union it keeps its own, and has a conversion. For a constant that has a type itself this is `ToUnion` | `fn f(o: ?(int \| string)) { match o { Some(1) => {}, _ => {} } }` | `1` | `types Constant untyped int = 1`, `implicit FromUntyped untyped int to int \| string` |
| the name of a constant. The same three cases | `const K = 1; fn f(n: u8) { match n { K => {}, _ => {} } }` | `K` | `types Constant u8 = 1`, `uses const K: untyped int` |
| a constant that is [[worked out when the program starts => 2.9]] | `struct P { n: int } const K = P(n: 1); fn f(p: P) { match p { K => {}, _ => {} } }` | `K` | `uses val K: P` |
| a type that is a name, on a union | `fn f(u: int \| string) { match u { int => {}, string => {} } }` | `int` | `types TypeExpr int` |
| a type that is written otherwise, on a union. The type inside the pattern has an entry | `fn f(u: *int \| string) { match u { *int => {}, string => {} } }` | `*int` | |
| several types on a union, with a guard. Without a guard they have one each | `fn f(u: int \| string, b: bool) { match u { int \| string if b => {}, _ => {} } }` | `int` | |
| a type, after `typeof` | `fn f(u: any) { match typeof(u) { *int => {}, _ => {} } }` | `*int` | `types TypeExpr *int` |
| `nil` on a union | `fn f(u: int \| nil) { match u { int => {}, nil => {} } }` | `nil` | `types Value untyped nil`, `implicit FromUntyped untyped nil to int \| nil` |
| `nil` after `typeof` | `fn f(u: int \| nil) { match typeof(u) { int => {}, nil => {} } }` | `nil` | |
| `_`. The same goes for `\|`, tuples, lists, `...` and `name:`, whose parts have their own | `fn f(n: int) { match n { _ => {} } }` | `_` | |

`Some(x)` for the result of [[`recover()` => 2.11]] has no entry either, as that is no `Option` but any value or `nil`.

After `val`, `if val` and `for val` the node of a name alone is a `NameExpr` and no pattern. Then the rule is a little different:

{{check info-gives}}
| A file | Table | Entries |
| --- | --- | --- |
| `const K = 1; fn f(n: int) { if val K = n {} }` | `types` | `NameExpr K -> Constant untyped int = 1` |
| `struct P { n: int } const K = P(n: 1); fn f(p: P) { if val K = p {} }` | `types` | `NameExpr K -> Variable P` |
| `struct P { n: int } const K = P(n: 1); fn f(p: P) { if val K = p {} }` | `uses` | `token K -> val K: P` |
| `enum E { A } fn f(e: E) { if val A = e {} }` | `variants` | |

A constant is an ordinary expression there, and has the entry of one, also if it is worked out at the start. A variant alone leaves nothing at all. The later stage sees that the name is in no table, and finds the variant by the type of the value.

## Tests, conversions, type arguments

What a test shows is a question of [[2.16]]. This is where the answer stands:

{{check info-gives}}
| A file | Table | Entries |
| --- | --- | --- |
| `fn f(u: int \| string) { if u is int { _ = u; } else { _ = u; } }` | `implicits` | `IfStmt if u is int { _ = u; } else { _ = u; } -> val u: int` |
| `fn f(u: int \| string) bool { u is int && u > 1 && u < 5 }` | `implicits` | `BinaryExpr u is int && u > 1 -> val u: int`, `BinaryExpr u is int && u > 1 && u < 5 -> val u: int` |
| `fn f(u: int \| string) { if u is int && u > 1 { _ = u; } }` | `implicits` | `IfStmt if u is int && u > 1 { _ = u; } -> val u: int`, `BinaryExpr u is int && u > 1 -> val u: int` |
| `fn f(u: int \| *int \| bool) { match u { int if true => {}, *int => {}, int \| bool => {} } }` | `implicits` | `MatchArm int if true => {} -> val u: int`, `MatchArm *int => {} -> val u: *int` |
| `fn f(a: any) { match typeof(a) { int => {}, bool \| string => {}, nil => {}, _ => {} } }` | `implicits` | `MatchArm int => {} -> val a: int` |
| `fn f(u: int \| string) { for u is int { break; } if !(u is int) { return; } }` | `implicits` | |
| `struct N { next: ?*N } fn f(n: ?*N) { if n == None { return; } _ = n.next; }` | `narrowed` | `NameExpr n -> Option<*N>` |

- In an `if` the variable is for the block after the condition, and never for the `else`. The right side of an `&&` has a variable of its own, so there are two for one `u`. Each `&&` of a chain has all that its left side shows.
- In an arm it is there if the arm is one type, used or not. For several types and for `nil` there is none.
- The new variable has no place in the source. It is a `val` if the old one is a `val` or a parameter, in an arm on a union always, and a `var` otherwise.
- A loop and a test with `!` make none.
- `narrowed` has every node that is read as a pointer, a name or a path with dots, also after an `if` that has left the function. `uses` has the old variable there, whose type is the `?*T`.

A conversion stands at the node that is converted, by the rules of [`fit`](../operands/fitting.md#the-conversions). `fit` is called once for each value that comes to a place with a type: for an argument with the type of the parameter, after the type parameters are found; for `...xs` not at all, since it is a list of the right type already. `ToCollection` stands at what is before the dot, and there alone the kind is about a method and no place:

{{check info-gives}}
| A file | Table | Entries |
| --- | --- | --- |
| `fn g(xs: ...any) {} fn f(xs: List<any>, n: int) { g(...xs); g(n, 1); }` | `implicit` | `NameExpr n -> ToInterface int to any`, `Literal 1 -> FromUntyped untyped int to any` |
| `fn g(xs: ...any) {} fn f(xs: List<any>, n: int) { g(...xs); g(n, 1); }` | `types` | `SpreadExpr ...xs -> Variable List<any>` |
| `fn f(p: *int) ?*int { p }` | `implicit` | `NameExpr p -> ToOption *int to Option<*int>` |
| `fn f(xs: List<int>) { _ = (xs).first(); }` | `implicit` | `ParenExpr (xs) -> ToCollection List<int> to List<int>` |

`...xs` has the entry of `xs`, with its mode. [The types for type parameters](tables.md#type-arguments) are on the page before.

## The scope of a body

`scopes` has an entry for the block of each `fn` that is declared, and for no other block. An arrow function and an `fn` literal have none. The scope is the one that is made for the function, after the whole body has been checked. In it are, without `_`:

| Of | Names |
| --- | --- |
| every function | its own type parameters, its parameters, its results that have a name |
| a method, an extension method, a default | `self` |
| a static function and an extension method | the type parameters of the `impl` block besides. If a block writes none, `impl Box`, those of the type |
| a default method | `Self`, and not the type parameters of the interface |
| the body itself | what its statements declare. What is declared in a block, an arm, a loop, the head of an `if` or a function inside is not in it |

{{check info-gives}}
| A file | Table | Entries |
| --- | --- | --- |
| `struct P<T> { x: T } impl<T> P<T> { fn m<U>(self, a: U) {} fn s<U>(a: U) {} }` | `scopes` | `Block {} -> U a self`, `Block {} -> T U a` |
| `impl<T> List<T> { fn e(self) {} } interface I<T> { fn d(self, a: T) {} }` | `scopes` | `Block {} -> T self`, `Block {} -> Self a self` |
| `fn f(o: ?int) (n: int) { val b = 1; type Z int; if val Some(x) = o { return x; } b }` | `scopes` | `Block { val b = 1; type Z int; if val Some(... -> Z b n o` |

The names are sorted by their bytes. The parameters of an own method's block are not there, for they are in the scope around it.

## Tables as text

To compare tables they are written as text. On these pages, and in the test, an entry is a line:

1. The line and the column where the node begins, [counted from 1 and in bytes](../types/objects.md#positions), as `9:4`. If the package has several files, the name of the file and a `:` come first.
2. The kind of the node, or `token`.
3. The text of the node, from its first token to its last, without the white space around it. Any white space in it becomes one space. If it has more than 40 bytes then, the first 37 and `...` are left of it.
4. `->`, and the value.

The lines are sorted by the file, the offset where the node begins, the larger node first, and the number of the node. The types are written [as in messages](../types/text.md), without the name of the package that is checked and its dot.

| Table | The value |
| --- | --- |
| `types` | the mode and the type, and for a constant ` = ` and its [short text](../consts/messages.md#how-a-value-is-written). `invalid type` is the type of what has none. The text of a string is quoted as in a program |
| `uses`, `defs` | the object |
| `instances` | the types, with `, ` between them |
| `implicit` | the kind, and `FROM to TO` |
| `variants` | the enum and the number |
| `implicits` | the objects, with `, ` |
| `narrowed` | the type |
| `scopes` | the names, with a space |
| `extSels` | the function, `<` its types `>`, and ` address` or ` pointee` if one of them is needed |

An object is a word, its name, `: ` and its type, and its place:

{{check info-gives}}
| A file | Table | Entries |
| --- | --- | --- |
| `import std.fmt; struct P { n: int } const K = 2; fn f(xs: List<int>) { val b = len(xs); fmt.println(P(n: b), K, xs.first()); }` | `uses` | `token fmt -> package fmt`, `token P -> type P`, `token K -> const K: untyped int`, `token b -> val b: int`, `token xs -> var xs: List<int>`, `token len -> builtin len`, `token println -> fn println: fn(a: ...any) of gloss/std/fmt`, `token first -> method first: fn() Option<int> of gloss/prelude`, `token List -> type List` |
| `struct V<N const int> { a: Array<int, N> } fn a(x: int) {} fn b(x: string) {}` | `uses` | `token N -> type parameter N` |
| `fn a(x: int) {} fn b(x: string) {} fn set = { a, b }` | `defs` | `token set -> set of functions set` |
| `fn f(x: any) { match typeof(x) { List<int> => {}, _ => {} } }` | `uses` | `token List -> type List of gloss/prelude` |
| `fn f(o: ?int) { _ = o.unwrap(1); }` | `uses` | `token unwrap -> method unwrap: fn(fallback: int) int of internal/core` |

- `var` and `val` are the two sorts of `Var`, and `method` is a `Func` with a receiver. A type, a package, a function of the language and a set of functions have no `: ` and type.
- ` at 9:4` is the place of an object of this package, if it has one. A parameter, `self` and the variables of `implicits` have none, and a type parameter has. For a method that a type got of an interface it is the place of the interface in the `impl`.
- ` of PATH` follows an object of another package. An object of the language has neither. The third row from below is an oddity: everywhere else `List` is the type of the language, and in an arm of `match typeof` the one that the prelude declares. The type of the node is the same.
- `Option` and `Result` are declared in the package `internal/core`, so their methods come from there. `Some`, `Ok` and `Err` are functions of the prelude.

## What other chapters decide

These two pages say where an entry stands and what it is made of. Which *type* it has is worked out by the rules of the whole part. For a program of your own you need this besides, and nothing else:

| Entry | What has to be known | Where |
| --- | --- | --- |
| `types` of names, literals, operators, fields, lists, objects, tuples; `implicit` | the operand, and `fit` | [[2.10]] |
| `types` of a type that is written, of a `TypeExpr` and an `InstantiateExpr` | the record of the type | [[2.7]], [[2.4]] |
| `types` of a call, of `x \|> f`, `T(x)`, and of a call of the language's functions | which argument belongs to which parameter, the result, and when `T(x)` is a constant | [[2.11]] |
| `instances`, and the type that is expected of an argument of a generic call | the types for the type parameters | [[2.12]] |
| `types` of `ArrowFn` and `FnLit`; the types of an arrow's parameters and of a `for`'s names, in `uses` and `defs` | what the place expects, and what is gone through | [[2.13]] |
| `types` of a `StmtExpr`, and which last expressions meet a type | the value of a block | [[2.14]] |
| `types` of a `MatchExpr`; which entry a pattern gets; the types of its names | what a name in a pattern means | [[2.15]] |
| `implicits`, `narrowed`, and the type of a tested name | what a test shows, and how long it holds | [[2.16]] |

The names and parameters of `map`, `push` and the others are in the source of the prelude, `std/lib/prelude`. It is a package like any other and has to be read first, by [[3.4]] or from its source.

## A fault

{{check methods-faults}}
| What is right | A program | What the compiler does |
| --- | --- | --- |
| The name of a constant in a pattern has the mode `Constant` and the value, in the body of a method too. The compiler has not worked the constant out yet when it checks the methods. So it does not see that the number is too large either: this `match` gives 1 for the `u8` 44 | `struct S {} impl S { fn m(self, n: u8) int { match n { K => 1, _ => 0 } } } const K = 300;` | `types VariantPat K -> Value u8` |

## How to test your own

Write a line for each entry in the form above, for a program that you have, and compare with these pages. The order of work is: `defs` and `uses` first, since a wrong object makes everything after it wrong; then `types`; then the small tables. For a name that you have in the wrong table, look for its row above.
