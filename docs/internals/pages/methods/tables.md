title: What checking leaves behind
tab: The checker's tables
chapter: 2.18
place: 1
need: Required. Nine of the fourteen tables are needed to compile the library, and five are enough for the running program.
search: The fourteen tables of Info, in which the Gloss checker leaves the type of each expression, the object of each name, type arguments, conversions and more for the later stages. Their keys, who reads them, when an entry is made, which nodes have no entry in types, how type arguments are put together, and nine sentences that are always true.

{{dump info types in running/main.gl :: 19:3 :: 19:17 | 19:12 CallExpr area(s) -> Value f64 | What is on record for the line `total += area(s);`. The first column is the place, then come the kind of the node and its text, and after the arrow the mode and the type.}}

{{dump info uses in running/main.gl :: 19:3 :: 19:17 | fn area | The same for the names in this line.}}

The checker has worked out that `s` is the variable of the loop, that `area` is the function on line 9, and that the call gives an `f64`. If it kept this to itself, the stage that writes the [[unit => 3.5]] would have to find it out again, with all rules of this part. So the checker writes down what it finds, and nobody after it decides such a question. The tables for this are together in one record with the name **[[Info]]**.

What goes out of the checker is `Info`, the [[package with its scope => 2.2]], and the messages. If there was a mistake the tables have gaps, and only an editor reads them then.

This page has the tables, their keys, and the nodes that have a type on record. [The next](names.md) says which names are in `uses` and `defs`, [the third](entries.md) what each entry looks like, and [the last](program.md) has all tables of the running program.

## The key

The tree is not changed. An entry is found by the node or the token that it is about:

{{check fields compiler/lib/check/info.gl NodeKey}}
| Field | What it holds |
| --- | --- |
| `file` | the number of the file in the package, in the order in which they were given |
| `start` | the offset of its first byte |
| `end` | the offset after its last byte |
| `kind` | the [kind of the node](../ref/node-kinds.md), or `Error` for a token |
| `index` | the [number of the node or the token](../tree/tree.md#three-lists) in its tree |

`file`, `index` and whether it is a token would be enough. Two different nodes never have the same three. Offsets alone are not enough: in `(a, b).0` the tuple and the whole expression begin at one byte, and in `List<int>()` a `TypeExpr` and the `NameType` in it have all their bytes in common. The offsets and the kind are there for whoever has a key and no tree, such as a message.

`types` and `uses` have an entry for more than half of all nodes and for most names. They are lists: for each file one with a place for each node, and one for each token, and `index` is the place. An empty place says that there is no entry. All other tables have few entries, and are maps from the whole key.

## The tables

{{check info-keys}}
| Table | Has an entry for |
| --- | --- |
| `uses` | `token` |
| `defs` | `token` |
| `instances` | `CallExpr` `Arg` `InstantiateExpr` `FieldExpr` `TypeExpr` `BinaryExpr` `NameExpr` |
| `variants` | `NameExpr` `FieldExpr` `VariantPat` |
| `implicits` | `MatchArm` `IfStmt` `BinaryExpr` |
| `narrowed` | `NameExpr` `FieldExpr` |
| `scopes` | `Block` |
| `extSels` | `FieldExpr` |
| `several` | `CallExpr` |

`types` has one for [nearly every expression and type](#nodes-without-a-type) and for [some patterns](names.md#patterns), and `implicit` for expressions, and constants in patterns, that are converted. For `:n` and for the variable `n` in the map `{n: v}` it has one at the node around the name, which has no type on record. [The next page](names.md) says which names are in `uses` and `defs`. `defaultBodies` and `defaultStubs` have functions as their keys, and `predeclared` has names.

What they say, and who asks:

{{check info-read}}
| Table | Read in | What the entry says |
| --- | --- | --- |
| `types` | `check` `unified` `lsp` `idiom` `switches` | the [[mode and the type => 2.10]] of an expression, and the value of a constant. The mode `TypeExpr` marks a type |
| `uses` | `check` `unified` `lsp` `idiom` | the [[object => 2.2]] that a name stands for |
| `defs` | `check` `unified` `lsp` | the object that is declared at this name |
| `instances` | `check` `unified` | the types for the type parameters of a function: [see below](#type-arguments) |
| `implicit` | `check` `unified` | the [[conversion => 2.10]] of the value to the type of its place: its kind, from, to |
| `variants` | `check` `unified` `lsp` | the enum, and the place of the variant in it, counted from 0 |
| `implicits` | `unified` | the variables that a test makes: in `if v is string` a second `v`, of the type `string`, for the block. [[2.16]] has them |
| `narrowed` | `check` `lsp` `unified` | the `?*T` that a name has, where a test has shown that it is not `None`. `types` has `*T` there. For a path in [[an arm of `match typeof(x.f)` => 2.16]] it is the union, the interface or the type parameter, and `types` has the type of the arm |
| `scopes` | | the [scope of a function's body](entries.md#the-scope-of-a-body), by its block |
| `extSels` | `check` `unified` | the [extension method](extension.md#the-call) that is called, the types for the parameters of its block, and what is done to the receiver |
| `several` | `unified` | that the results of `g` in this call `f(g())` [are the arguments](../callsch/arguments.md#the-results-of-a-call) of `f` |
| `defaultBodies` | `check` `unified` | for a [function with a hidden name](hidden.md#what-is-made) its declaration, and the number of its file |
| `defaultStubs` | `check` `unified` | for a method that [an interface has given](defaults.md#what-impl-i-for-t-adds) the function that it calls, its types, the node of the interface and the file |
| `predeclared` | `lsp` | the `pub` functions of the package that have the name of [[one of the language => 2.2]], where the name means the latter |

`check` is the checker itself: the chapter on [[flow => 2.16]] follows the names through `uses` and `defs` when all bodies have been seen. `unified` writes the unit. `lsp` is the [[language server => X.2]], and `idiom` and `switches` are [[programs that rewrite source => X.3]]. Nobody reads `scopes`. Leave it out.

`Info` has more fields than these. `files` is for the numbers in the keys, and `made`, `given` and `graph` are for [[the order of the package's variables => 2.16]].

### What a name leads to

{{check info-gives}}
| A file | Table | Entries |
| --- | --- | --- |
| `struct P { x: int } impl P { fn get(self) int { self.x } } fn f(p: P) int { p.get() + p.x }` | `uses` | `token self -> var self: P`, `token p -> var p: P`, `token get -> method get: fn() int` |
| `struct P { x: int } impl P { fn get(self) int { self.x } } fn f(p: P) int { p.get() + p.x }` | `defs` | `token P -> type P`, `token f -> fn f: fn(p: P) int`, `token p -> var p: P` |
| `enum E { A, B(int) } fn f() (E, E) { (E.A, E.B(1)) }` | `variants` | `FieldExpr E.A -> E 0`, `FieldExpr E.B -> E 1` |
| `enum E { A, B(int) } fn f() (E, E) { (E.A, E.B(1)) }` | `uses` | `token E -> type E` |
| `fn f(o: ?int) ?int { if o == None { return None; } Some(1) }` | `variants` | `NameExpr None -> Option<int> 0` |
| `fn f(o: ?int) ?int { if o == None { return None; } Some(1) }` | `uses` | `token Some -> fn Some: fn<T>(v: T) Option<T> of gloss/prelude`, `token o -> var o: Option<int>` |
| `enum E { A, B(int) } fn f(e: E) int { match e { A => 0, B(n) => n } }` | `variants` | `VariantPat A -> E 0`, `VariantPat B(n) -> E 1` |

- **A field is in no table.** Its name after a dot has no entry in `uses`. The type of the base is on record, and with the name it gives the field. The same goes for a name before a `:`.
- **A variant is in `variants` and not in `uses`.** `Some`, `Ok` and `Err` are an exception outside of the prelude: they are functions there, and in `Some(1)` the name is in `uses`. `None` is in `variants`, and so is `Some(x)` as a pattern.
- **A type, where one is written**, is in `types` by its node, and its name is in no table but for a few exceptions.

[The next page](names.md) has the rule for every name.

## When entries are made

`check(e, hint)` [[writes the operand down => 2.10]] as its last step, if it is not `Invalid`. So the entry of a part is there before that of the whole. `uses` is written when a name has been found, `defs` when an object is entered in its scope.

Some code is checked more than once. For `apply(x => x + 1)` the checker has to [[look at the function => 2.12]] to find out what `apply` is. For such a look a switch is off, `recording`, and no table is written but `extSels` and `scopes`. Then the code is checked again with the types that were found. If a node is checked twice with the switch on, the second entry takes the place of the first. An entry is never taken away.

A constant keeps the type that it has by itself. In `var total = 0.0` the entry of the `0.0` is `untyped float`, and the variable is an `f64`. Whoever writes the constant asks for the type of its place, or looks in `implicit` if that is an interface, a union or a type parameter.

In an arm of `match typeof(s.v)` for the type `Pen`, `s.v` is a `Pen`. For a *name* there would be a new variable in `implicits`. A path with a dot has none. Where a field or a method of it is read, `s.v.ink`, the node of `s.v` has `Pen` in `types` and the wider type in `narrowed`, and the stage that writes units takes the one out of the other.

## Nodes without a type

A later stage that finds no entry stops with an error of the compiler. So it matters where there is none. This list is complete:

{{check info-skipped}}
| What | A file | The nodes without an entry |
| --- | --- | --- |
| a name that is declared | `fn f() { val a = 1; for i in [2] { _ = i + a; } }` | `a`, `i` but `i + a`, `1` |
| a variant alone after `val`, `if val` and `for val`. A constant there has one, and so has every other form of a variant if it is an expression | `const K = 1; fn f(o: ?int, n: int) { if val None = o {} if val K = n {} _ = o == .None; }` | `None` but `K`, `.None` |
| `_` on the left of `=`, and as an argument in `x \|> f(_)`, where it only marks a place. Before a dot it is the value, and has one | `fn g(a: int, b: int) int { a } fn f() int { 1 \|> g(2, _) }` | `_` but `g`, `2` |
| a call after `\|>`. Its function and its arguments have one. A call with a `_` in front of its first dot has one too | `fn g(x: int, y: int) int { x } fn f() { _ = 1 \|> g(2); }` | `g(2)` but `g`, `2`, `1 \|> g(2)` |
| `...x` in a list or after `yield`. In a call it has one | `fn g(xs: ...int) {} fn f(xs: List<int>) { _ = [...xs, 1]; }` | `...xs` but `[...xs, 1]` |
| the members of a set of functions | `fn a(x: int) {} fn b(x: string) {} fn set = { a, b }` | `a`, `b` |
| the type of an `fn` with a body, but not its parameters | `fn f() { _ = fn(a: int) string { return ""; }; }` | `fn(a: int) string` but `int`, `string` |
| several results. Each has one | `fn f() (int, string) { (1, "") }` | `(int, string)` but `int`, `string` |
| `self` as a result, and `nil` as a type | `struct S {} impl S { fn a(self) self { self } } fn f(x: int \| nil) {}` | `nil` but `int \| nil` |
| `~T` as one of several terms. The whole has one | `interface N { ~int \| ~f64; } fn f<T ~int \| ~f64>(x: T) {}` | `~int`, `~f64` but `~int \| ~f64` |
| a constant in `<>` that is a name alone, or `true` or `false`; and the number of an `Array`. Other numbers and sums have one | `const L = 3; struct V<N const int> {} fn f(a: Array<int, 4>, b: V<L>, c: V<5>, d: V<L + 1>) {}` | `4` but `5`, `L + 1`, `V<L>` |
| the `NameType` directly under a `TypeExpr` that is a function after all. A name with a capital letter and `<` [looks like a type](../exprs/ahead.md) to the parser. The `TypeExpr` has one | `fn Make<T any>(x: T) T { x } fn f() { _ = Make<int>(1); }` | the inner node, but `Make<int>`, `int` |
| type arguments of a function of the language, which nobody looks at | `fn f() { _ = max<int>(1, 2); }` | `int` but `max<int>` |
| all of an attribute but `@default(value)` | `@deprecated("no") fn f() {}` | `"no"` |

The head of a `for` has a node `RangeExpr` around what comes after `in`. It has no entry either, and its child has one.

Patterns are no expressions, and [the next page](names.md#patterns) has them.

## Type arguments

A call of a generic function needs a type for each of its parameters, in order. Some were written, and some were found. They may stand at three nodes:

{{check info-gives}}
| A file | Table | Entries |
| --- | --- | --- |
| `fn two<A, B>(a: A, b: B) {} fn f() { two(1, "x"); }` | `instances` | `CallExpr two(1, "x") -> int, string` |
| `fn two<A any, B any>(a: A, b: B) {} fn f() { two<int>(1, "x"); }` | `instances` | `InstantiateExpr two<int> -> int`, `CallExpr two<int>(1, "x") -> string` |
| `fn one<A>(a: A) A { a } fn f() { val g: fn(int) int = one; _ = g; }` | `instances` | `NameExpr one -> int` |
| `fn one<A>(a: A) A { a } fn f() { _ = 1 \|> one; }` | `instances` | `BinaryExpr 1 \|> one -> int` |
| `fn f(xs: List<int>) { _ = xs.map(x => "a"); }` | `instances` | `CallExpr xs.map(x => "a") -> string` |

```pseudo | The types for the n type parameters of the function that callee names. call is the node of the call or of the |>, or callee again if the function is not called. Parentheses around callee are left out.
arguments(n, callee, call):
    if n = 0: return []
    A <- instances[callee], or []
    if len(A) < n and callee /= call:
        A <- A + (instances[call], or [])
    return A
```

`A` has `n` types then, or the checker has a mistake. For a method the parameters of its type are not among the `n`: they are those of the receiver's type, and `xs.map` has only `U` of its own. For an extension method the types in `extSels` come first, and `n` is the number of the others. A static function has all of them in `instances`, the type's before its own.

A function that is a value and not called has its entry at the name, or at the `x.f` or `f<T>`. If its types come from the type of its place, its entry in `types` is the instance, `fn(int) int`, and no longer the generic function.

## What is always true

A program can test these nine sentences in the tables of any correct package. The site's check does it for the library, the front end and the programs that test the compiler:

1. An entry of `types` has a value if its mode is `Constant`, and none otherwise.
2. Its type is `Invalid` if the mode is `BuiltinMode`, `PkgMode` or `NoValue`, and never otherwise.
3. No mode is `Invalid`.
4. A `NameExpr` that has a type is in `uses` with its token, or in `variants`, and never in both. The one exception is the `_` in `x |> _.f()`.
5. No token is in `uses` and in `defs`.
6. A node with a conversion has a type, and it is the one that the conversion starts from. The argument `:n` has none, for it is no expression: its conversion starts from the type of the `n`.
7. In `variants` the type is an enum, and the number is one of its variants'.
8. For a node in `narrowed` the type is `*T` where the table has `Option<*T>`, and one of the types of a union where it has the union. Where it has an interface or a type parameter, it is the type that an arm names.
9. The name in the node of an `extSels` is in `uses`, and stands for the function.

## Why tables beside the tree

The tree could have a field in each node for its type. Then a node would have room for all tables, though most have an entry in one or two, and the tree could not be shared. The language server keeps the trees of unchanged files, and checks them again beside changed ones. Go's compiler [writes the types into its nodes](../nodes/tree.md), and the back end that comes from it does so with trees of its own.

`types` is asked several times for each expression. That is why it is a list: a place in a list is found without hashing a key of five fields. The writer of units also keeps the answer to its last question, since it often asks for one node several times in a row.

## What to leave out at first

The running program needs `types`, `uses`, `defs`, `implicit` and `variants`. The library needs five more: `instances` for generic functions, `implicits` and `narrowed` for tests of types, `defaultBodies` for static functions, and `several` for `f(g())`. `extSels` and `defaultStubs` are for programs that call [extension methods](extension.md) or use [defaults](defaults.md). `predeclared` and `scopes` are not needed to compile.

If you write the front end alone, you may merge tables as you like: `variants` with `uses`, or `narrowed` with `implicit`. The next stage is yours too, and the first thing that another program reads is [[the unit => 3.1]].

## How to test your own

[The last page](program.md) has all tables of the running program. Print yours in the same form, sort the lines, and compare. Then test the nine sentences on every file that your checker takes, for they find a node that was forgotten faster than any comparison.

What counts in the end is what comes out of the next stage. Two checkers may differ in an entry that nobody reads.
