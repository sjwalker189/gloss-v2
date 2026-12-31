title: What a package declares, and in which order it is worked out
tab: Order of declarations
chapter: 2.7
place: 3
need: Required.
search: How the Gloss checker enters the names of a package and works out its declarations. The page gives the object for each kind of declaration, when two names clash, the order of types, impl blocks, functions and values, what is worked out as soon as a type is named, and what has to wait.

```resolvepage-order | Below the declarations are the types in the order in which they are worked out. One that stands deeper was needed for the one above it, and was done in between.
struct Drawing { by: Owner, shapes: List<Shape> }
enum Shape { Dot(Point), Line(Ends) }
type Ends = Two<Point>;
type Centre Point;
struct Point { x: f64, y: f64 }
type Two<T> = (T, T);
struct Owner { name: string, first: ?*Drawing }
```

`Drawing` mentions `Owner`, which is declared last, and `Owner` mentions `Drawing`. In Gloss that is no mistake: the declarations of a package may stand in any order, and in any of its files. So the checker cannot read them once from the top to the bottom.

It goes over them twice. First it only collects the names, and makes an object for each with nearly nothing in it. Then it works out what each one says, and when a name comes up, there is an object for it. The chapter on [[the steps of checking => 2.6]] has the place of both among the others. Here is what happens in them.

## Collecting the names

What comes in is the [tree](../tree/tree.md) of each file. The declarations are the children of its root, and their parts are found by [the views](../ref/node-views.md).

```pseudo | For each file, after its imports.
collect(f):
    for each declaration d of f, in order:
        if d is an impl block:
            append (f, d) to impls
        else if d is a const:
            capitals(d, "constant")
            append (f, d) to consts
        else:
            if d is a var:
                capitals(d, "variable")
            for each name n of d:
                declare(n, d)

capitals(d, what):
    if d is pub:
        for each name n of d that begins
                with a small letter:
            say capitalize at n

declare(n, d):          -- n is a token
    if n is missing: return
    if n is "_":
        append d to blanks
        return
    if n is "init", and d is a fn:
        append d to inits
        return
    o <- the object for d, see below
    if d is a fn, and n is a reserved
            word:
        say reserved at n, unless
            d is pub and this package
            is not main
    if n is "init", and o is a Var:
        say initVariable at n
    if the package has the name n:
        say declaredTwice at n
        return
    enter o in the package's scope
    twoCases(o)
```

The parser takes eight words of the language as the name of a function: `fn`, `if`, `interface`, `mut`, `pub`, `range`, `struct` and `switch`. In another package `gen.if` can be called, but `if` alone never means a function, so only a `pub` one is of use. No package imports `main`, and there the message ends in another way:

{{check resolvepage-gives main}}
| The package `main` | What is said |
| --- | --- |
| `pub fn if() {} fn main() {}` | `if is a reserved word, and names a function only after a dot, in another package, and none imports this one: give it another name` |

A package that keeps [Go's names](../ref/path-rules.md#kinds-of-packages) is not asked about `twoCases`, and those of them that are not of the runtime layer are not asked about `capitals` either. The place in `declaredTwice` and in `twoCases` is that of the *other* name, the one that was there before.

The object that was there first stays, and the second declaration is lost: no later step looks at it. `blanks` and `inits` are for [[the bodies => 2.13]]. There may be many of both. A type or a function named `_` is worked out like any other, only later, for the sake of the mistakes in it.

The functions `init` need no name in the package, but the program does: the linker knows the code that sets a package up by it. So a constant or a type may be named `init`, and a variable may not. A computed constant is a variable here.

The constants are entered after all files have been collected, by the same `declare` in the same order. What object a constant gets [[depends on the other names => 2.9]].

| Declaration | The object, and what is known of it now |
| --- | --- |
| `struct`, `enum`, `interface`, `type A B` | a `TypeName` with a [[`Named` => 2.1]] that has neither `under` nor parameters |
| `type A = B` | a `TypeName` with an `Alias` whose `rhs` is `Invalid` |
| `fn` | a `Func` with an empty signature |
| `fn f = { g, h }` | an `OverloadSet` without functions |
| `var` | a `Var` of the type `Invalid` |
| `const` | a `Const` of the type `Invalid`, or a `Var` with the marks `isVal` and `fixed` |

Each has its name, its package, its position, which is that of the name, and whether `pub` stands before the declaration. Beside the scope the checker keeps, for each name that was entered, the file and the declaration, for the second round.

### Names that differ in their first letter

```pseudo | After o has been entered.
twoCases(o):
    p <- the object of the package whose
        name is that of o with the first
        letter in the other case
    if there is none: return
    small <- the one of o and p that
        begins with a small letter
    big <- the other
    if small is pub,
            and is a function or an
            OverloadSet,
            and big is not a type:
        say twoCases at o's name
```

A `pub fn div` is [called `Div` in the export data](../ref/carriers.md#how-a-name-is-spelled) and for the linker, and a second `Div` would be the same symbol. A type has no symbol of this name, so `pub fn point` beside `struct Point` is fine. But then the function has to have another one, and that is `Point_`. So nothing else may be called that:

```pseudo | When all declarations are entered.
oneSymbol():
    for each name n that begins with a
            small letter, by names:
        big <- n with a capital letter
        if n is no pub function or
                OverloadSet, or big is
                no type: go on
        o <- the object big "_", or the
            pub function n "_"
        if there is one:
            say oneSymbol at o's name
```

If your compiler does not change names, you need none of this, here or [for fields and methods](heads.md#fields).

{{check resolvepage-gives}}
| A package | What is said |
| --- | --- |
| `fn a() {} struct a {}` | `a redeclared in this package (other declaration at a.gl:1:4)` |
| `fn a() {} var _ = 1; var _ = 2; fn init() {} fn init() {}` | accepted |
| `pub fn div() {} var Div = 1;` | `Div and div differ only in the case of the first letter, and div is pub: name one of them otherwise (other declaration at a.gl:1:8)` |
| `fn div() {} var Div = 1;` | accepted |
| `pub fn point() {} struct Point {}` | accepted |
| `struct Size {} pub fn size() {} pub fn size_() {}` | `size_ and size would be linked under one name, Size_: beside the type Size, pub fn size has that one (declared at a.gl:1:23): name one of them otherwise` |

## The order

```pseudo | The second round. "By names" means in the order of the bytes of the names. work is on the next pages, and circles in chapter 2.8.
resolve():
    for each file f:
        imports(f)
        collect(f)
    enter the constants
    ownNames()
    hiding(f) for each file f
    oneSymbol()
    for each alias A, by names:
        need(A)
    for each other type T, by names:
        body(T)
    look for types made of themselves
    for each impl block, by files:
        impl(block)
    for each impl I for T, by files:
        conforms(block)
    for each name n, by names:
        value(n)
    constraintUses()
```

After the first line the scopes are complete, and nothing is added to them but [hidden functions](heads.md#methods). In detail:

- **Aliases first.** `type Pair = (int, int);` is only another way to write a tuple. Whoever meets `Pair` wants to see the tuple.
- **Then the types**, which are records that can be mentioned before they are finished.
- **Then the methods.** What `impl` needs of a type, its parameters and its fields, is there.
- **Then functions, variables and constants.** For a function this is the signature, and for a variable the type that is written, if one is. Values and bodies come later.

```pseudo | What stands behind the name of a function, a variable or a constant. The scope is that of its file.
value(n):
    d <- the declaration of n
    if n is a function:
        its signature <- signature(d,
            the file's scope, no self)
    if n is an OverloadSet:
        for each member m of d:
            if the package has a function
                    with the name m:
                append it to the set
            else: say notOfPackage at m
    if n is a variable or constant,
            and d has a type t:
        its type <- typeOf(t,
            the file's scope)
```

## A type that is needed early

Struct `A` has a field of the type `B`. Is it enough to know that `B` is a type? For the record of `A` it is: the field points to the record of `B`, wherever that stands. But some things about `B` are asked while `A` is being worked out:

- how many type parameters it has, and which of them are [constants](written.md#constants-among-the-arguments), to read `B<int>` or `B<3>`;
- for an alias, what it stands for, because `B<int>` is at once replaced by that;
- in `type A B;` what `B` is made of, because [[that is what `A` is made of => 2.1]].

The first two are asked by whoever names a type, and are worked out as soon as the name comes up. This is `need`. The third is asked by `type A B;` alone. What a struct, an enum or an interface has between its braces is asked by nobody at this time. It waits until the type has its turn in `resolve`, and this is `body`.

```pseudo | What others have to know of the type T. Every type has a state, which is new at first.
need(T):
    if T is not of this package,
            or T.state is not new: return
    d <- the declaration of T
    keep the current file, and make that
        of d current
    T.state <- constraints
    T.scope <- generics(the file's scope,
        d, T)
    T.state <- begun
    if d is type T = u:
        T.rhs <- typeOf(u, T.scope)
        aliasCircle(T)          -- in 2.8
    T.state <- done
    make the kept file current again
```

```pseudo | What the declared type T is made of. An alias has no body.
body(T):
    if T is not of this package,
            or is an alias,
            or its body has been begun:
        return
    note that its body has been begun
    need(T)
    d <- the declaration of T
    keep the current file, and make that
        of d current
    made(T, d, T.scope)
    make the kept file current again
```

`generics` and `made` are on [the page on declarations](heads.md), and `typeOf` is [the next page](written.md). `T.endless` is set there, if an alias comes up in its own text.

`T.state` is set before anything is read, and that ends every circle: when `Two` comes up again while `Two` is being read, `need` returns at once. The same is true of `body`, which `type A B;` calls for `B`. In the figure, `Centre` is a `Point`, so the body of `Point` is done in between, although `Drawing`, `Owner` and `Point` have not had their turns. `Two` was needed for `Ends`.

Whoever comes back to a type that has begun finds it half done:

| Of the type | When it is there |
| --- | --- |
| the record itself | always. It can be put in a field, a list or an option |
| type parameters of a struct, an enum, an interface or a new type | as soon as their names are read, before their constraints |
| type parameters of an alias | when their constraints are done too |
| `rhs` of an alias | when `need` has come to its end. Until then it is `Invalid` |
| `under` | when `body` has come to its end. Until then there is none |
| methods | when the `impl` blocks have been read, after all types |

Therefore nothing may ask for the underlying type of a type at this time, except `type A B`, which has asked for the body of `B` before. If that has begun and not ended, the two are [made of each other](circles.md#a-type-defined-as-itself), and `under` is missing for a reason. Questions that need finished types are put on [[a list for later => 2.6]].

{{check resolvepage-gives}}
| A package | Some of its lines |
| --- | --- |
| `type A B; type B C; struct C { x: int }` | `type A struct` `type B struct` |
| `struct Z { v: Vec<3> } struct Vec<N const int> { x: Array<int, N> }` | `field Z.v Vec<3>` |
| `struct A { b: Both<A> } type Both<T> = (?*T, List<T>);` | `field A.b (Option<*A>, List<A>)` |
| `type A = List<B>; struct B { a: A }` | `alias A = List<B>` `field B.a A` |

The type `A` in the field of the last row stays an `A`: an alias is replaced by what it stands for only if it [has arguments](written.md#names).

### Why not all at once

It looks simpler to have one procedure in the place of the two: whoever names a type has it worked out whole, down to its last field. That goes wrong three times:

- In `struct A { v: Vec<3> } struct Vec<N const int> { x: Array<int, N> }` the 3 can only be read when it is known that `Vec` has a constant parameter. If the arguments are read first, and `Vec` is worked out after them, `A` is refused. With `Z` for `A` it would be right.
- `struct S { a: ?*Z } type Z S;` is a sensible program. The body of `S` would ask for all of `Z`, which asks what `S` is made of, and that is not there yet. So `Z` would be `Invalid`, without a word, until somebody uses it.
- The same happens to a generic alias, with the field `x` of `type A<T> = ?*S<T>; struct S<T> { x: A<T> }`.

All three depend on the names of the types, since the turns go by names. With `need` and `body` apart, they cannot happen. A circle that is left is one in the program. There is one exception, and it is a strange program: `type A<T> = S<T>; struct S<T I<A<T>>> {}`, where the constraint of `S` mentions the alias that is being read. These steps take it for an alias that is made of itself, and refuse it.

{{check resolvepage-gives}}
| A package | Some of its lines |
| --- | --- |
| `struct A { v: Vec<3> } struct Vec<N const int> { x: Array<int, N> }` | `field A.v Vec<3>` |
| `type Z S; struct S { a: ?*Z }` | `type Z struct` `field S.a Option<*Z>` |
| `type A<T> = ?*S<T>; struct S<T> { x: A<T> }` | `field S.x Option<*S<T>>` |
| `type A<T> = S<T>; struct S<T I<A<T>>> {} interface I<T> {}` | `invalid recursive type A: an alias` |

One question does need a type whole, with all that it holds. The length of an array may be `unsafe.sizeof(T())`, and the runtime has such arrays. While the value of a constant is worked out that a type needs, whoever names a type has its body worked out, and those of the types that it holds by value.

## Cost

Each declaration is worked out once. Calls of `need` and `body` nest only along aliases, constraints and `type A B;`, which are short chains in all programs that were looked at. If a type were worked out whole as soon as it is named, they would nest along the fields, too: with a thousand structs, each with a field of the next type, that is a thousand calls, each with those for the types in between. Gloss's stacks grow as they are needed. In a language with small fixed stacks this alone is a reason to keep the two apart.

## How to test your own

The order itself cannot be seen from outside, but its effects can. Exchange the names of your types, so that the turns come in another order. All results must stay the same but for [circles by value](circles.md), where the names decide which of several types is reported or boxed.

The site's check compares the steps with the compiler, for packages made at random with eight types that mention one another, over two files.
