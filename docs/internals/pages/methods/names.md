title: Which names have an entry
tab: Names in the tables
chapter: 2.18
place: 2
need: Required.
search: Which names of a Gloss program are in the checker's table uses, which in defs and which in neither, with a rule for every kind of declaration, expression, type and pattern, and what a pattern leaves behind in the tables.

{{dump info defs in running/methods.gl :: glossStatic_Point :: glossStatic_Pair +2 | fn glossStatic_Point_origin, fn glossStatic_Pair_of | A part of [the program with methods](hidden.md). It declares the methods `move`, `name` and `label` too, and they are not in the table.}}

A name in the source is in `defs`, in `uses`, or in neither, and never in both. This page has the rule for each. The site's check holds it to every name of the library, the front end and the programs that test the compiler, 265,000 in all. In the tables below each row has all names of its file. A name can be in two columns if it stands at several places.

## In defs

The names of declarations:

{{check info-names}}
| What | A file | In defs | In uses | In neither |
| --- | --- | --- | --- | --- |
| a declaration of the package. `init` has an entry each time. `_` has none, in an `impl` block neither | `struct P {} enum E { A } type T = P; const C = 1; var v = C; var _ = C; fn init() {} fn f() {}` | `P`, `E`, `T`, `C`, `v`, `init`, `f` | `C` | `A`, `P`, `_` |
| a set of functions, but not its members | `fn a(x: int) {} fn b(x: string) {} fn set = { a, b }` | `a`, `b`, `x`, `set` | | `int`, `string`, `a`, `b` |
| a static function and an extension method. Own methods and those of an interface have none, but the parameters of all four have one | `struct P {} impl P { fn s(a: int) {} fn m(self, b: int) {} } impl int { fn e(self, c: int) {} } interface I { fn i(self, d: int); }` | `P`, `s`, `a`, `b`, `e`, `c`, `I`, `d` | | `int`, `P`, `m`, `i` |
| a parameter of a function, also `_` and that of an `fn` literal. **A parameter of an arrow function has none**, and neither has one of a function type, of a variant, or a result with a name | `enum E { A(p: int) } fn f(_: int, g: fn(q: int)) (r: int) { val h = fn(s: int) {}; val k = (t: int) => {}; h(1); k(1); 1 }` | `E`, `f`, `_`, `g`, `h`, `s`, `k` | `h`, `k` | `A`, `p`, `int`, `q`, `r`, `t` |
| a `val`, a `var`, a type in a function, and the names of a `for`. `_` has an entry after `var _: T` or `val _: T` alone | `fn f(xs: List<int>) { type T int; val a = 1; var _: int = a; val _ = a; for i, _ in xs { _ = i; } }` | `f`, `xs`, `T`, `a`, `_`, `i` | `List`, `a`, `xs`, `i` | `int`, `_` |
| a name that a pattern makes, `...rest` too | `fn f(o: ?int, xs: List<int>) { match xs { [a, ...r] => { _ = (a, r); }, _ => {} } if val Some(n) = o { _ = n; } }` | `f`, `o`, `xs`, `a`, `r`, `n` | `List`, `xs`, `a`, `r`, `o`, `n` | `int`, `_`, `Some` |

## In uses

The names that stand for something:

{{check info-names}}
| What | A file | In defs | In uses | In neither |
| --- | --- | --- | --- | --- |
| a name that is an expression, unless it is a variant or `_`. `self` is one. So is a type before a dot or a `(`, if nothing in `<>` follows it | `struct P { x: int } impl P { fn m(self) P { self } } fn f(p: P) { val q: ?P = None; _ = (q, p, P(x: 1)); }` | `P`, `f`, `p`, `q` | `self`, `q`, `p`, `P` | `P`, `x`, `int`, `m`, `_`, `None` |
| after a dot a method, a static function, an extension method, and all that belongs to a package | `import std.fmt; struct P { x: int } impl P { fn m(self) {} fn s() {} } impl int { fn e(self) {} } fn f(p: P) { p.m(); P.s(); p.x.e(); fmt.println(); }` | `P`, `s`, `e`, `f`, `p` | `p`, `m`, `P`, `s`, `e`, `fmt`, `println` | `std`, `fmt`, `P`, `x`, `int`, `m` |
| after a dot none: a field, the number of a part, a variant, a limit of a number, and a method after a type | `enum E { A } struct P { x: (int, int) } impl P { fn m(self) {} } fn f(p: P) { _ = (p.x.0, E.A, int.Max); val g = P.m; g(p); }` | `E`, `P`, `f`, `p`, `g` | `p`, `E`, `int`, `P`, `g` | `A`, `P`, `x`, `int`, `m`, `_`, `Max` |
| in a type: `List`, `Map` and `Array` before `<`. No other type, and no package | `import std.text; struct B<T> { v: T } fn f(a: List<int>, b: B<Map<string, int>>, c: text.Builder) {}` | `B`, `f`, `a`, `b`, `c` | `List`, `Map` | `std`, `text`, `T`, `v`, `B`, `string`, `int`, `Builder` |
| in `<>`: a constant, and a type parameter that is one | `const L = 3; struct V<N const int> { a: Array<int, N> } fn f(v: V<L>) {}` | `L`, `V`, `f`, `v` | `Array`, `N`, `L` | `N`, `a`, `int`, `V` |
| a function of this package or the prelude before `<>`, if the parser took it for a type | `fn Make<T>(x: T) T { x } fn f() { _ = Make<int>(1); _ = Some<int>(2); }` | `Make`, `x`, `f` | `x`, `Make`, `Some` | `T`, `_`, `int` |
| before `:` a constant that is an index of a list or an array. So is a variable that is the key of a map, unless the keys are texts. No field, and no parameter's name | `struct P { x: int } const K = 1; fn f(n: int) { val a: List<int> = {K: 5}; val m: Map<string, int> = {K: 5}; f(n: 1); val k: Map<int, int> = {n: 1}; _ = (a, m, P(x: 1), k); }` | `P`, `K`, `f`, `n`, `a`, `m`, `k` | `List`, `K`, `Map`, `f`, `a`, `m`, `P`, `k`, `n` | `x`, `int`, `string`, `K`, `n`, `_` |
| `:n` for `n: n`, and `n` alone in an object | `struct P { n: int } fn f(n: int) { f(:n); val p: P = {n}; _ = p; }` | `P`, `f`, `n`, `p` | `f`, `n`, `p` | `n`, `int`, `P`, `_` |

`import std.fmt` has no entry in either table, and neither have labels, the word `self` among the parameters, and what follows an `@`. A name in a type of another package leaves no trace in the tables: the node's type says all of it. For a method after a type, `P.m`, the node has its function type `fn(P)`, and whoever writes the unit has to look the method up again.

{{check info-names}}
| What | A file | In defs | In uses | In neither |
| --- | --- | --- | --- | --- |
| in a pattern: a constant, and the enum before a variant. The variant itself is not | `const K = 1; enum E { A(int) } fn f(e: E) { match e { E.A(K) => {}, .A(_) => {} } }` | `K`, `E`, `f`, `e` | `e`, `E`, `K` | `A`, `int`, `E`, `_` |
| but not the enum if the value is of a union | `enum E { A } fn f(v: ?(E \| int)) { match v { Some(E.A) => {}, _ => {} } }` | `E`, `f`, `v` | `v` | `A`, `E`, `int`, `Some`, `_` |
| a type in an arm of a `match` on a union is | `struct P {} fn f(u: int \| P) { match u { int => {}, P => {} } }` | `P`, `f`, `u` | `u`, `int`, `P` | `int`, `P` |
| and so is one in an arm of `match typeof`, with the package before it, but not what stands in `*`, `<>` or a function type | `struct P {} fn f(u: any) { match typeof(u) { int => {}, P => {}, List<P> => {}, *P => {}, _ => {} } }` | `P`, `f`, `u` | `typeof`, `u`, `int`, `P`, `List` | `any`, `P`, `_` |

What a name in a pattern means is a question of [[2.15]].

## Where a function is replaced

In three cases the object in `uses` is not the one that the name was found to be, but the one that is called: for a [set of functions](../types/objects.md#the-records) the member that fits, for a name that is a function of the package and of the language [[the one that is meant => 2.2]], and in `sync.spawn` of a block without a value the function `spawnVoid`. The entry in `types` has the type of that function.

{{check info-gives}}
| A file | Table | Entries |
| --- | --- | --- |
| `fn a(x: int) {} fn b(x: string) {} fn set = { a, b } fn f() { set(1); set("s"); }` | `uses` | `token set -> fn a: fn(x: int)`, `token set -> fn b: fn(x: string)` |
| `import std.sync; fn f() { sync.spawn(() => {}); }` | `uses` | `token spawn -> fn spawnVoid: fn(f: fn()) sync.Task<struct {}> of gloss/std/sync` |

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
| a type that is a name, on a union | `fn f(u: int \| string) { match u { int => {}, string => {} } }` | `int` | `types TypeExpr int`, `uses type int` |
| a type that is written otherwise, on a union | `fn f(u: *int \| string) { match u { *int => {}, string => {} } }` | `*int` | `types TypeExpr *int` |
| several types on a union have one each, with a guard or without | `fn f(u: int \| string, b: bool) { match u { int \| string if b => {}, _ => {} } }` | `int` | `types TypeExpr int`, `uses type int` |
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

## How to test your own

Print the names of your `defs` and `uses` for the files of the tables above, and compare. For a file of your own put each name that is in neither table beside its row. A name that nobody has thought of is found by the fourth of [the nine sentences](tables.md#what-is-always-true): an expression that is a name and has a type is in `uses` or in `variants`.
