title: What the compiler does wrong with declarations
tab: Faults with declarations
chapter: R.5
place: 5
need: Reference, for whoever compares a rebuild with the compiler. Without it a difference looks like a mistake of the rebuild.
search: The numbered list of what the Gloss compiler does otherwise than the steps of the chapters on declarations and on recursive types, each with a program, what the compiler says of it, what the steps give, and how it comes about.

The steps of [chapter 2.7](../resolve/order.md) and [chapter 2.8](../resolve/circles.md) say how declarations are worked out. At sixteen places the compiler does otherwise, and is wrong: it refuses a correct program, accepts a wrong one, or does not come back. In the pseudocode these places have a comment such as `-- fault 6`.

No package of the library, of the user interface or of the compiler's front end meets any of the sixteen.

## The programs

The last two columns have a part of what is said, or of what the declarations come to, in the lines of [this figure](../resolve/heads.md). *Accepted* means that nothing is said.

{{check resolvepage-faults}}
| Fault | A package | The compiler | The steps |
| --- | --- | --- | --- |
| 1 | `import std.slices.{max}; import std.math.{max};` | accepted | `max imported twice` |
| 2 | `import std.slices.*; import std.math.*; fn f(x: max) {}` | `max is not a type` | `max is exported by both std.` |
| 3 | `import std.toml.*; import std.toml.{Value}; struct Value {} fn f(a: Value) {}` | `fn f (a: Value)` | `fn f (a: toml.Value)` |
| 4 | `import std.math.*; fn f(a: e) {}` | `e is not a type` | `undefined: e` |
| 5, 8 | `struct A { v: Vec<3> } struct Vec<N const int> { x: Array<int, N> }` | `Vec needs type arguments: Vec<N>` | accepted |
| 6 | `type Z S; struct S { a: ?*Z }` | `internal compiler error` | `type Z struct` |
| 6 | `type A<T> = ?*S<T>; struct S<T> { x: A<T> }` | `field S.x invalid` | `field S.x Option<*S<T>>` |
| 6 | `struct S { x: T } type T S;` | `internal compiler error` | `invalid recursive type T` |
| 6 | `type A<T> = List<A<T>>;` | `alias A<T any> = List<invalid>` | `invalid recursive type A: an alias` |
| 6 | `type A<T> = S<T>; struct S<T I<A<T>>> {} interface I<T> {}` | `type S<T I<invalid>> struct` | `invalid recursive type A: an alias` |
| 7 | `fn f(a: (Map<int, int>)) {}` | `fn f (a: (Map<int, int>,))` | `fn f (a: Map<int, int>)` |
| 8 | `fn f(a: int<3>) {}` | accepted | `3 is not a type` |
| 8 | `struct Box<T> { x: T } fn f(a: Box<int, 3>) {}` | accepted | `3 is not a type` and `Box takes 1 type argument, not 2` |
| 9 | `fn f(a: any<int>, b: void<int>) {}` | accepted | `any is not a generic type` and `void is not a generic type` |
| 10 | `type D<T D> = int;` | accepted | `D needs type arguments: D<T>` |
| 11 | `struct A { pub _: int, _: int }` | `A's fields _ and _ differ only in the case of the first letter` | accepted |
| 12 | `struct Vec<N const int> { x: Array<int, N> } impl Vec<3> { fn d(self) {} }` | `method Vec.d self ()` | `extension d (self: Vec<3>)` |
| 13 | `type P = S; struct S { p: P }` | `internal compiler error: invalid recursive type S` | `invalid recursive type S` |
| 13 | `enum E { A, B(P) } type P = (E, int);` | `internal compiler error: invalid recursive type` | `variant E.B boxed (P)` |
| 14 | `type A = struct { a: A }; fn f(a: A) {}` | `stack overflow` | `invalid recursive type A: an alias` |
| 14 | `struct A<T> { b: ?*A<struct { a: T }> }` | accepted | `instances without end: T is struct { a: T } here` |
| 15 | `struct Link<T> { to: ?*T } struct Node<T> { next: Link<Node<T>>, value: T } enum Graph { Empty, Start(Node<Graph>) }` | `stack overflow` | `variant Graph.Start boxed (Node<Graph>)` |
| 15 | `type A = *S; struct S { f: F } type F = F;` | `stack overflow` | `invalid recursive type F: an alias` |
| 16 | `interface F { F; g(); } type A F; fn f(x: F) { x.g(); }` | `stack overflow` | `invalid recursive type F` |

## How they come about

| Fault | What it is | How it comes about |
| --- | --- | --- |
| 1 | A name of two lists | The first list wins, and nobody says anything. So does a package's name before a list. The steps say `nameTaken` in [`listed`](../resolve/names.md#when-two-imports-have-one-name). |
| 2 | A name of two stars that the prelude or the language has too | The lookup goes on outwards, past the file and the package, and finds the other one. The question to `f.two` comes only when nothing is found. It belongs between the package and the prelude. |
| 3 | A star, then a list | A name that a star has given at some time gives way to the package's own, even if a list has given it since. The compiler goes through all names of stars, and not through those that are still a star's. |
| 4 | Two spellings | What is no type is in the export data twice, as `E` and as `e`. A star enters both, so `e` is found where nobody has declared it, and the `text` of `std.ui.html` clashes with the `Text` of `std.ui.tui`. A name of the prelude in the wrong case is found in the same way: for `fn f(a: some)` the compiler says `write Some, not some` and then `some is not a type`. |
| 5 | Arguments before the type | The compiler asks for the constant parameters of a type first, and has the type worked out afterwards. If it is new at that moment, it has none, and the `3` is dropped, as in fault 8. `need` has to come first, in [`nameType`](../resolve/written.md#names). |
| 6 | All at once | Whoever names a type has it worked out whole, with its fields. If one of these fields comes back to the start, what is not ready yet is `Invalid`, and nobody says so. In the same way an alias for a union that is not ready becomes a member of another union, and is not taken apart. [The page on the order](../resolve/order.md#why-not-all-at-once) has the reason. Of its five programs the fourth is wrong and the compiler silent, and the last is right and the steps refuse it. |
| 7 | A comma inside | A type in parentheses is a tuple if there is a comma anywhere in its text. |
| 8 | An argument that is no type | If no parameter of the type is a constant one, an argument that is an expression is dropped without a word, and not counted. |
| 9 | Names without parameters | Only declared types, basic types and type parameters are asked whether they are generic. `any`, `void` and `comparable` are none of these, and take any arguments. |
| 10 | An alias in its own constraint | `D` is taken without its arguments, because it has no parameters until its constraints are read. Whoever asks what the constraint is made of goes in a circle: with `type A<T, U A> = T;` the compiler ends in a stack overflow. |
| 11 | Two fields `_` | The first letter of `_` in the other case is `_`. |
| 12 | `impl` with a number | The `3` is dropped as in fault 8. What is left is `impl Vec`, and `d` becomes a method of every `Vec`. |
| 13 | An alias hides a circle | `holds` answers no for an alias, in [the walk](../resolve/circles.md#what-a-type-holds). The struct or the variant is not found, and the back end meets a type without a size. |
| 14 | Types in braces | Whoever goes through the types that a type is [written with](../resolve/circles.md#aliases) does not look into a struct or an interface written in place. An alias that is made of itself in this way is not found, nor is an instance that grows. A program that uses the `A` of the second row makes the compiler take memory until there is none. |
| 15 | Instances are looked into | The walk makes [the fields of an instance](../resolve/circles.md#instances) and goes on in them. If an instance leads to itself, or to ever larger ones, the walk has no end: it ends in a stack overflow, takes all memory, or gets slower with each step and is still at work when somebody stops it. With `value` before `next` the first row is accepted. When a struct is finished the compiler also asks whether a field is an array, and this brings the second row, before anybody has looked for aliases. The answer is kept with the instance, too. So an instance can have a field that has been cut from its generic type, and in a program that is wrong anyway another type is reported than by the steps. |
| 16 | A list with two owners | `A` and `F` have one record. While the compiler goes through the embedded types for `A`, it takes `F` out for `F`. Then it writes back the list that it has kept for `A`, and `F` is in it again. |

## A program without an end

Fault 15 can also look like a compiler that has stopped. When this page was written, `glossc` was still at work on the first of these after 20 seconds, with less than 4 GB of memory. Each instance of `H` that it looks into has an argument twice as large as the one before. The steps come to an end, and the message is that of [the search for growing instances](../resolve/growing.md).

{{check resolvepage-ends}}
| A package | The steps |
| --- | --- |
| `struct Link<T> { to: ?*T } struct H<T, U> { b: Link<H<(T, T), U>>, c: U } enum D { A, X(H<int, D>) }` | `variant D.X boxed (H<int, D>)` and `instances without end: T is (T, T) here` |
| `enum G<T, U> { A, B(Link<G<struct { a: T }, U>>), C(U) } struct Link<T> { to: ?*T } enum D { A, X(G<int, D>) }` | `variant D.X boxed (G<int, D>)` and `instances without end: T is struct { a: T } here` |

## What both do

Three things are wrong in the steps too, because the compiler's way has to be known to whoever reads its packages, or because nothing better is said here.

- [The names of two types decide](../resolve/circles.md#a-name-decides-whether-a-program-is-right) whether a struct in an enum in a struct is accepted.
- [Two type parameters of one name](../resolve/heads.md#type-parameters) are accepted, and the second cannot be used.
- [A function that is called like an imported package](../resolve/names.md#an-import-that-hides-a-declaration) cannot be called in that file.

## How this list is held to the compiler

Each program is compiled, and worked out by the steps. Then the steps are taken once more with the fault of the row, or the two, and have to give what the compiler gives, line for line. This is left out where the compiler ends in a stack overflow. With all sixteen faults the steps give what the compiler gives for all [packages that are made at random](../resolve/order.md#how-to-test-your-own).

If one of these is corrected in the compiler, its row fails, and the comment in the pseudocode goes with it.
