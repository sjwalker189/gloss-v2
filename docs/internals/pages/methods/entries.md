title: What each entry says
tab: Form of the entries
chapter: 2.18
place: 3
need: Required, but for the scopes of bodies, which nobody reads.
search: What an object says in the Gloss checker's tables uses and defs, when a val is a constant there, which node has the entry of a test's variable and of a conversion, what is in the scope of a body, how a table is written as text, and which questions belong to other chapters.

{{dump info uses in running/methods.gl :: xs :: xs +3 | glossExt_dropFirst_1_1 | A few entries of `main` in [the program with methods](hidden.md): a variable, and the function that its method is.}}

A table is right if it has the right entries, at the right places, with the right values. [The first page](tables.md) has the places for `types`, and [the second](names.md) those for `uses` and `defs`. This one has them for the other tables, and says what the values are.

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
| `fn f() { if val k = 3 { _ = k; } }` | `defs` | `token k -> val k: int` |
| `fn f(xs: List<int>) { for i, x in xs { _ = i + x; } }` | `defs` | `token xs -> var xs: List<int>`, `token i -> var i: int`, `token x -> var x: int` |

The conditions are three: the value is a constant, the type is basic or made from a basic one, and [nothing takes the address](../operands/changing.md) of the name. In the fifth row `k.grow()` and `&j` do. In `if val k = 3 { ... }` the `k` belongs to a pattern, and is a `val`. Parameters and the variables of a `for` are `var` in the record although a parameter cannot be assigned to.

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
| `fn f(a: any, b: int \| string) { var x = a; match typeof(x) { int => {}, _ => {} } var u = b; if u is int {} match u { int => {}, string => {} } }` | `implicits` | `MatchArm int => {} -> var x: int`, `IfStmt if u is int {} -> var u: int`, `MatchArm int => {} -> val u: int`, `MatchArm string => {} -> val u: string` |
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

`...xs` has the entry of `xs`, with its mode. [The types for type parameters](tables.md#type-arguments) are on the first page.

## The scope of a body

`scopes` has an entry for the block of each `fn` that is declared, and for no other block. An arrow function and an `fn` literal have none. The scope is the one that is made for the function, after the whole body has been checked. In it are the names of the table. `_` is there after a `var _: T` alone.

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
| `types` | the mode and the type, and for a constant ` = ` and its [short text](../consts/messages.md#how-a-value-is-written). `invalid type` is the type of what has none. A string is quoted, with `\"`, `\\`, `\n`, `\t`, and `\x01` for a byte that cannot be printed, and if it then has more than 72 characters, the first 69 and `...` are left of it |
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

The pages of this chapter say where an entry stands and what it is made of. Which *type* it has is worked out by the rules of the whole part. For a program of your own you need this besides, and nothing else:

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
