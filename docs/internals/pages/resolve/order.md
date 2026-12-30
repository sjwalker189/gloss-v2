title: What a package declares, and in which order it is worked out
tab: Order of declarations
chapter: 2.7
place: 3
need: Required.
search: How the Gloss checker enters the names of a package and works out its declarations. The page gives the object for each kind of declaration, when two names clash, the order of types, impl blocks, functions and values, how a type that is needed early is worked out on demand, and what is seen of a type that is not finished.

```resolvepage-order | Below the declarations are the types in the order in which they are worked out. One that stands deeper was needed for the one above it, and was done in between.
struct Drawing { by: Owner, shapes: List<Shape> }
enum Shape { Dot(Point), Line(Point, Point) }
struct Point { x: f64, y: f64 }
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
        if d is a const or var:
            append d to blanks
        return
    if n is "init", and d is a fn:
        append d to inits
        return
    o <- the object for d, see below
    if the package has the name n:
        say declaredTwice at n
        return
    enter o in the package's scope
    twoCases(o)
```

The object that was there first stays, and the second declaration is lost: no later step looks at it. `blanks` and `inits` are for [[the bodies => 2.13]]. There may be many of both.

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

A `pub fn div` is [called `Div` in the export data](../ref/carriers.md#how-a-name-is-spelled) and for the linker, and a second `Div` would be the same symbol. A type has no symbol of this name, so `pub fn point` beside `struct Point` is fine. If your compiler does not change names, you need none of this, here or [for fields and methods](heads.md#fields).

{{check resolvepage-gives}}
| A package | What is said |
| --- | --- |
| `fn a() {} struct a {}` | `a redeclared in this package (other declaration at a.gl:1:4)` |
| `fn a() {} var _ = 1; var _ = 2; fn init() {} fn init() {}` | accepted |
| `pub fn div() {} var Div = 1;` | `Div and div differ only in the case of the first letter, and div is pub: name one of them otherwise (other declaration at a.gl:1:8)` |
| `fn div() {} var Div = 1;` | accepted |
| `pub fn point() {} struct Point {}` | accepted |

## The order

```pseudo | The second round. "By names" means in the order of the bytes of the names. work is on the next pages, and circles in chapter 2.8.
resolve():
    for each file f:
        imports(f)
        collect(f)
    enter the constants
    ownNames()
    for each alias A, by names:
        need(A)
    look for aliases made of themselves
    for each other type T, by names:
        need(T)
    look for types made of themselves
    for each impl block, by files:
        impl(block)
    for each impl I for T, by files:
        conforms(block)
    for each name n, by names:
        value(n)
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

Struct `A` has a field of the type `B`. Is it enough to know that `B` is a type? For the record of `A` it is: the field points to the record of `B`, wherever that stands. But three things about `B` are asked while `A` is being worked out:

- how many type parameters it has, to know whether `B<int>` is right;
- for an alias, what it stands for;
- in `type A B;` what `B` is made of, because [[that is what `A` is made of => 2.1]].

So the checker does not wait for the turn of `B`. It works it out as soon as its name comes up in a type, and goes on with `A` afterwards.

```pseudo | Work out the type T, unless somebody has begun. Every type has a state, which is new at first.
need(T):
    if T is not of this package,
            or T.state is not new: return
    T.state <- begun
    keep the current file, and make that
        of T's declaration current
    work(T, its declaration)
    T.state <- done
    make the kept file current again
```

`begun` is set before `work`, and that ends every circle: when `Owner` asks for `Drawing`, which has begun, `need` returns at once. The types come out in the order of the figure. The walk is one in depth, and the loops over the names in `resolve` only see to it that nobody is forgotten.

Whoever comes back to a type that has begun finds it half done:

| Of the type | What is there while its state is `begun` |
| --- | --- |
| the record itself | always. It can be put in a field, a list or an option |
| type parameters of a `Named` | as soon as their names are read, before their constraints |
| type parameters of an alias | when their constraints are done too |
| `under`, `rhs` | nothing, and `Invalid`, until `work` ends |
| methods | nothing. `impl` blocks come later |

Therefore nothing may ask for the underlying type of a type at this time, except `type A B`, which has asked for `B` before. If `B` had begun, the answer is `Invalid`, and that is right: then the two are [made of each other](circles.md#a-type-defined-as-itself). Questions that need finished types are put on [[a list for later => 2.6]].

{{check resolvepage-gives}}
| A package | Some of its lines |
| --- | --- |
| `type A B; type B C; struct C { x: int }` | `type A struct` `type B struct` |
| `struct A { b: Both<A> } type Both<T> = (?*T, List<T>);` | `field A.b (Option<*A>, List<A>)` |
| `type A = List<B>; struct B { a: A }` | `alias A = List<B>` `field B.a A` |

The type `A` in the field of the third row stays an `A`: an alias is replaced by what it stands for only if it [has arguments](written.md#names).

## What the compiler does wrong

**The arguments are read too early.** Whether `3` in `Vec<3>` is a constant or a type depends on the parameters of `Vec`. The compiler asks for them first and calls `need` afterwards. If `Vec` is new at that moment, it seems to have no constant parameters, and a correct program is refused. It depends on the names of the types:

{{check resolvepage-gives}}
| A package | What is said |
| --- | --- |
| `struct A { v: Vec<3> } struct Vec<N const int> { x: Array<int, N> }` | `Vec needs type arguments: Vec<N>` |
| `struct Z { v: Vec<3> } struct Vec<N const int> { x: Array<int, N> }` | accepted |

A rebuild should call `need` as soon as the object is known. The steps on the next page do so. If you compare your version with the compiler on packages of your own, look out for this difference: of the packages that the site's check makes, about every fourth is refused by the compiler for it.

**Aliases are looked into before the circles are broken.** The compiler asks whether a field is an array, as soon as a struct is finished. If the field's type is an alias that is made of itself and of nothing else, the question never ends:

```text
type A = *S;
struct S { f: F }
type F = F;
```

`A` needs `S`, and `S` needs `F`, long before the step that looks for such aliases. The compiler ends with a stack overflow. `unalias` and `underlying` should give up after as many steps as there are aliases, and return `Invalid`.

## Cost

Each declaration is worked out once. A chain of types that need each other makes the calls nest: with a thousand structs, each with a field of the next type, `need` is a thousand calls deep, and each has those of `work` and `typeOf` in between. Gloss's stacks grow as they are needed. In a language with small fixed stacks, keep a list of the types that have begun, and go on from its end.

## How to test your own

The order itself cannot be seen from outside, but its effects can. Give your types names in the order of the alphabet, and then in the opposite one. All results must stay the same, and where the compiler's do not, this chapter says so. The site's check does it with packages made at random, with eight types that mention one another, over two files.
