title: Functions with hidden names
tab: Static functions
chapter: 2.17
place: 1
need: Required for static functions. Extension methods and defaults of interfaces can wait: no package of the library or of the toolchain declares any.
search: Three things that a Gloss program writes in an impl block or an interface are plain functions for the compiler: static functions, extension methods and default methods. The names they get, their type parameters, where their bodies are checked, and how T.f finds a static function, here and from another package.

{{code docs/internals/running/methods.gl main}}

{{dump info defaultBodies in running/methods.gl | glossStatic_Point_origin, GlossIfaceDefault_Drawn_label, glossExt_ends_0_1 | Five functions of the same program. None of these names stands in its source.}}

`Point.origin()` has no value before the dot, only a type. `xs.ends()` and `xs.dropFirst()` call methods on a list, and the type of lists belongs to the prelude, which has no such methods. `p.label()` is written nowhere for a `Point`: an interface that `Point` implements has a body for it.

The [[checker]]'s [[records => 2.1]] have no place for the three. A declared type has a list of methods, and each is called on a value of that type. `origin` has no value. `ends` and `dropFirst` are for all lists, whatever they hold, and this package may not add to the prelude's list. The body of `label` belongs to an interface, which has no values and only says what a type must have.

So the checker makes a plain function of each. It is put into the scope of the package under a **[[hidden name]]**, one that the program did not write. From then on it is a function like `main`. It can be [[generic]], it stands in the [[export data]], and the later stages compile it without knowing where it came from. Only two things are special: how it is declared, and how a name after a dot leads to it.

The three are the **[[static functions]]**, the **[[extension methods]]** and the **[[default methods]]**. This page is about their names and the first sort. [The next](extension.md) is about the second, and [the last](defaults.md) about the third. The rules in the text and the pseudocode are the right ones.

The pseudocode of the three pages is [read like that of the chapter on expressions](../operands/modes.md#how-to-read-the-pseudocode). It uses these procedures of other chapters, and defines all others itself:

| Word | What it gives | Where |
| --- | --- | --- |
| `unalias(t)`, `under(t)` | `t` without aliases; the type under `t` | [[2.4]] |
| `Subst(params, args)`, `apply(s, t)`, `signature(s, g)` | a replacement of type parameters by types; `t` after it; the signature `g` after it | [[2.4]] |
| `identical(a, b)`, `default(t)` | whether two types are one; the type that an untyped constant gets | [[2.3]] |
| `allOf(i)`, `methodFor(t, m)`, `sameName(h, m)` | all methods of the interface `i`; the method that `t` has for `m`; whether the two names are one | [[2.5]] |
| `satisfies(t, c)`, `implements(t, i)` | `ok`, or the reason why not | [[2.5]] |
| `inConstant(e)`, `reason(e, assigned)`, `unnamed(e, x)` | the constant that `e` is a part of; why `e` cannot change; whether it is a value without a place | [2.10, on changing](../operands/changing.md) |
| `error(at, m, ...)` | a message at the node or token, and the invalid operand | [[2.10]] |
| the head of an `impl` block, and the signature of a function in it | whether the block is for a type of this package, its type parameters, and what `Self` is | [[2.7]] |

## The three sorts

```graph right | From the source on the left to the function, and to the expression that calls it.
a : impl Point { fn origin() }
b : impl List { fn ends(self) }
c : interface { fn label(self) {..} }
f : glossStatic_Point_origin
g : glossExt_ends_0_1
h : GlossIfaceDefault_Drawn_label
x : Point.origin()
y : xs.ends()
z : p.label()
a -> f
b -> g
c -> h
f -> x
g -> y
h -> z
```

What a function of each sort has, in this order, as its [[type parameters]] and its parameters:

| Sort | Its type parameters | Its parameters |
| --- | --- | --- |
| static | copies of the type's, then its own | its own |
| extension | those of the `impl` block, then its own | `self`, then its own |
| default | those of the interface, then one with the name `Self` | `self` of the type `Self`, then its own |

[[The page on impl blocks => 2.7]] has the steps from a block to such a signature. It also says which blocks declare methods of the type itself, and which extension methods.

{{check methods-names}}
| Package | Its hidden functions |
| --- | --- |
| `struct Box<T> { v: T } impl<A> Box<A> { fn of(v: A) Self { Box(v: v) } pub fn pair<U>(v: A, u: U) (A, U) { (v, u) } }` | `glossStatic_Box_of: fn<A>(v: A) Box<A>`, `GlossStatic_Box_pair: fn<A, U>(v: A, u: U) (A, U)` |
| `impl string { fn shout(self) string { self } } impl<T> List<T> { pub fn to<U>(self, f: fn(T) U) {} fn cut(&self) {} }` | `glossExt_shout_0_0: fn(self: string) string`, `GlossExt_to_1_1: fn<T, U>(self: List<T>, f: fn(T) U)`, `glossExt_cut_2_1: fn<T>(self: *List<T>)` |
| `interface Source<T> { fn next(self) T; fn two(self, n: int) (T, T) { (self.next(), self.next()) } }` | `GlossIfaceDefault_Source_two: fn<T, Self>(self: Self, n: int) (T, T)` |
| `struct my_box {} impl my_box { fn new() Self { Self() } }` | `glossStatic_my_box·new: fn() my_box` |

## The names

```pseudo | The hidden names. words are the names in the source that the function belongs to.
hidden(sort, pub, words):
    g <- if pub: "Gloss" else: "gloss"
    dot <- if any word has a "_" in it:
        "·" else: "_"
    return g + sort + "_"
        + (words with dot between them)

staticName(T, m):
    return hidden("Static", m.pub,
        [T's name, m's name])

defaultName(I, m):
    return hidden("IfaceDefault", true,
        [I's name, m's name])

extensionName(m, n, k):
    g <- if m.pub: "Gloss" else: "gloss"
    return g + "Ext_" + m's name
        + "_" + n + "_" + k
```

`n` is the number of extension methods that this package has declared before this one. It starts at 0 and goes up by one for each, over all names and all files, in the order in which [[the blocks are read => 2.6]]. A function without `self` in such a block is an error and does not count. So two methods `a` for two types have two names. `k` is how many of the type parameters are those of the block. The caller needs it to know which of them the value before the dot gives, and which a call may write out: in `xs.to<int>(f)` the `int` is the `U`.

A default is always `pub`, even if its interface is not. The type that uses it may be in another package.

The first letter says whether others may use the function, as it does for [every name in export data](../ref/carriers.md#how-a-name-is-spelled). The middle dot, U+00B7, keeps `a_b` with `c` apart from `a` with `b_c`. The name of an extension method has no such dot, and is taken apart from its end:

```pseudo | The method of an extension's name, and its k. none if it is no such name.
extensionParts(N):
    if N does not begin with "GlossExt_"
            or "glossExt_": return none
    r <- the rest of N
    k <- the number after the last "_"
    m <- r up to the last "_" but one
    return m, k
```

A program can use these names by writing them, for nothing forbids a name that begins with `gloss`. No package of the tree does. In your own compiler choose names that the lexer cannot read, such as one with a `·`, and the question does not arise.

## What is made

A function named `_` gets no hidden function: only point 4 is done for it. The declaration of a hidden function leaves four things:

1. A `Func` in the scope of the package. Its `sig` is the type from the table, with the receiver among the parameters. `pub` is that of the source, and always true for a default. `mut` is true for an extension method with `&self`. Its place is that of the name in the source, and it is kept for messages.
2. For a static function and an extension method, an entry in [`defs`](tables.md#the-tables) at the token of the name. A default has none.
3. An entry in `defaultBodies`, a table from the `Func` to its declaration in the tree and the file. The later stage cannot find the body by the name, as it does for other functions. In spite of the table's name all three sorts are in it.
4. The body on [[a list that is worked through later => 2.6]], with the signature by which it is checked, and the scope.

The signature for the body is not always the one of the function:

| Sort | The body is checked with |
| --- | --- |
| static | the signature of the function |
| extension | its own parameters, and `self` as the receiver, of the type `X`, or `*X` for `&self` |
| default | its own parameters, and `self` as the receiver, of the type `Self` |

A receiver and a parameter are entered in the body's scope alike, so nothing in the body sees a difference. When the function is written out for the back end, `self` is a parameter.

The bodies are checked in the order of the list: the defaults of all interfaces first, by the order in which the interfaces were worked out, and then the functions of the `impl` blocks, by files.

## Static functions

`impl Pair { fn of(...) }` says that `Pair.of` is a function. For the checker, `Pair` is generic, and so `of` is too: it is a `fn<A, B>(a: A, b: B) Pair<A, B>`.

```pseudo | The static function n of the type t, or none. current is the package that is being checked.
static(t, n):
    d <- unalias(t)
    if d is not Named: return none
    d <- d.origin ?? d
    if d.pkg = none: return none
    f <- the object hidden("Static",
        true, [d's name, n]) in the scope
        of d.pkg
    if f = none and d.pkg = current:
        f <- the object
            hidden("Static", false,
                [d's name, n]) there
    if f is Func: return f
    return none
```

`static` asks only the package of the type, since nobody else can declare a static function for it. A private one of another package is not found, and the message is that there is none. `d.pkg` is `none` for `error` and the few other declared types of the language.

[[The order of the questions after a type => 2.10]] is: the limits of numbers, variants, static functions, and last methods. So an enum with a variant `A` and a static function `A` has only the variant. For a number or a text `t` is the type of the prelude that [[carries its methods => 2.2]]: `int.parse` is a static function of `IntType`.

If the type before the dot has arguments, they are given to the function's first parameters:

{{check info-gives}}
| A file | Table | Entries |
| --- | --- | --- |
| `struct Box<T> { v: T } impl<T> Box<T> { fn two<U>(v: T, u: U) (T, U) { (v, u) } } fn f() { _ = Box.two(1, "a"); }` | `instances` | `CallExpr Box.two(1, "a") -> int, string` |
| `struct Box<T> { v: T } impl<T> Box<T> { fn two<U>(v: T, u: U) (T, U) { (v, u) } } fn f() { _ = Box<int>.two(1, "a"); }` | `instances` | `FieldExpr Box<int>.two -> int`, `CallExpr Box<int>.two(1, "a") -> string` |
| `struct Box<T> { v: T } impl<T> Box<T> { fn two<U>(v: T, u: U) (T, U) { (v, u) } } fn f() { _ = Box<int>.two<string>(1, "a"); }` | `instances` | `FieldExpr Box<int>.two -> int`, `InstantiateExpr Box<int>.two<string> -> int, string` |

With `Box` alone all parameters are [[found from the arguments => 2.12]] of the call. With `Box<int>` the operand of the dot is already a function with one parameter less, `fn<U>(v: int, u: U) (int, U)`. The table keeps what was given at the dot and what was found at the call in two entries. [How a later stage puts them together](tables.md#type-arguments) is told with the tables.

An alias with parameters of its own needs its arguments: after `type Pairs<T> = Pair<T, T>;` the program writes `Pairs<int>.of(1, 2)`, and `Pairs.of(1, 2)` is refused. One that only gives the type a second name, `type Same<T> = Box<T>;`, [is the type itself](../operands/modes.md#names), and `Same.of(1)` is right.

### Two things with one name

{{check diagnostics}}
| The program | What the checker says |
| --- | --- |
| `struct S {} impl S { fn a() {} pub fn a() {} }` | `S has two static functions named a` |
| `struct S {} impl S { fn a(self) {} fn a() {} }` | `S has a method and a static function named a` |
| `struct S {} impl S { fn a() {} fn a(self) {} }` | `S has a method and a static function named a` |
| `struct Box<T> { v: T } impl<T> Box<T> { fn of(v: T) Self { Self(v: v) } } type Same<T> = Box<T>; fn f() { _ = Same.of(1); }` | accepted |
| `struct Pair<K, V> { k: K, v: V } impl<K, V> Pair<K, V> { fn of(k: K, v: V) Self { Self(k: k, v: v) } } type Pairs<T> = Pair<T, T>; fn f() { _ = Pairs.of(1, 2); }` | `Pairs needs type arguments: Pairs<T>` |
| `struct S { a: int } impl S { fn a() {} }` | accepted |
| `struct S {} impl S { fn a() {} } fn f(s: S) { s.a(); }` | `has no field or method a` |

The second and the third row are one rule, in either order. Ask when a static function is declared whether the type has such a method, and when a method is declared whether there is such a static function. A field may have the name, since `S.a` never means a field. A method that `S` gets of an interface comes later and is not asked.

A static function that is refused is not declared, and its body is not looked at.

## From another package

A hidden function that is `pub` is in the export data like every function, and `kit.Box.of(1)` finds it by the capital name in the scope of `kit`. Its body is there too, if it is generic or [[small enough to be copied => 3.25]].

The importer turns the first letter of a `pub` function into a small one, since `pub fn div` is `Div` in export data. It does so here as well, so the `Func` that `kit.Box.of` leads to says `glossStatic_Box_of` when it is asked for its name. The scope finds it under both spellings. Whoever tests whether a function is a hidden one must allow both.

## Why plain functions

The type could have a second list, of functions without a receiver. Then export data, the importer, the writer of units and the back end would each need a new kind of thing. The back end was translated from that of Go, which has none of the three, and it knows functions. The price is a name that shows itself in a stack trace and in a profile: `main.glossStatic_Pair_of`.

## What to leave out at first

Without generics a static function is its declaration under another name, and `static` is two lookups in a scope. That is enough for a first compiler. For one package alone the capital letter means nothing.

## How to test your own

For each package list the hidden functions with their types, and compare the list with the names in its export data, which `gloss list -export` has the path of. For a program of your own the linker's list will do:

```text | The names of the finished program.
gloss build -gcflags='-N -l' -o prog main.gl
nm prog | grep -E '[gG]loss(Static|Ext|IfaceDefault)_'
```

Test a name with `_` in each place, two extension methods of one name, a function without `self` between two extension methods, and a private and a `pub` one. The site's check does this with 1,500 packages made at random, and with all packages of the library.
