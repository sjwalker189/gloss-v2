title: From a written type to its record
tab: Written types
chapter: 2.7
place: 4
need: Required. Constant arguments can wait until you compile a program that has them; the library has none.
search: How the Gloss checker makes the record of a type from the way it is written. The page gives the steps for each kind of type, one procedure for a type's name with its arguments, the collections, lengths of arrays and constant arguments, function types with groups of names, and what is said when something is wrong.

{{dump outline draw Drawing in running/resolve.gl | option, name 208 | Two declarations of a small program, as the steps of these pages see them. A line has the kind of the thing, the offset where it begins, and the names in it with theirs. Behind a type stands its source. What is inside of a thing is deeper.}}

A type is written with names, brackets and signs, and the tree has a node for each. This page goes from such a node to a [[record => 2.1]] of the type model: `List<Shape>` becomes a `Slice` with the address of the record of `Shape`. What comes in is the node and a [scope](names.md). What goes out is a type, always. If something is wrong, that is `Invalid`, and the mistake has been reported.

The site's check works on outlines like the one above. They hold what the parser read and nothing that it did not.

"Say `undefined` at `t`" means the [message of that name](../ref/declaration-messages.md) at the first byte of `t`.

## Every kind but names

```pseudo | The record of the type that is written at t, whose names are looked up in the scope s. T and U are the parts of t.
typeOf(t, s):
    if t is a name: return nameType(t, s)
    if t is *T:
        return a Pointer to typeOf(T, s)
    if t is ?T:
        o <- Option in the prelude
        return instance(o, [typeOf(T, s)])
    if t is (T), without a comma of its
            own:
        return typeOf(T, s)
    if t is ():
        return void
    if t is (T, U, ...):
        return a Tuple of the types of
            its parts, in order
    if t is fn(...):
        return functionType(t, s)
    if t is T | U or ~T:
        return union(the members of t)
    if t is struct { ... }:
        return a Struct with
            fields(t, s): the next page
    if t is interface { ... }:
        i <- interface(t, s)
        make each method of i pub
        return i
    if t is a channel:
        say noChannel at t, but for the
            packages that have them
        return a Chan of typeOf(T, s)
    if t is []T:
        say oldList at t
        return a Slice of typeOf(T, s)
    if t is [N]T or [...]T:
        say oldArray at t
        return an Array of typeOf(T, s),
            with the length N, or -1
    return Invalid  -- the parser said why
```

A part that is missing, as the `T` of `*` in a broken program, is `Invalid`. The parts are worked out from left to right.

`(Map<int, int>)` is a type in parentheses, and `(int,)` a tuple with one part: the comma has to stand between these parentheses and not in the type. `[]T` and the two after it are older forms, which the parser still reads so that the message can say what to write. The [packages with channels](../ref/path-rules.md#kinds-of-packages) are those of the runtime's side and of the library.

`union(members)` is [[in the chapter on the type model => 2.1]], with all that it does to its members: a member that is itself a union gives its own members, one that is there already is not taken again, and with a `~T` among them the result is an `Interface`, the list of a constraint. A channel's direction and a union's `nil` are kept as they are written.

`Option` here is the prelude's own, and not whatever the name `Option` means in the file. In the prelude itself it is the one of the package.

Each type that is worked out is also noted for its node, in [[the table that later stages read => 2.18]], and [looked at once more](#a-constraint-is-no-value-s-type) at the end.

## Names

```pseudo | The type that a name stands for, with its arguments. t has one word, or two with a dot between them. "At t" is the place where t begins, and "at last" that of its last word.
nameType(t, s):
    if t is map<K, V>:
        say oldMap at t
        return a MapType of K and V
    o <- findType(t, s)
    if o is refused: return Invalid
    if o is List, Map or Array of the
            language:
        return collection(t, s)
    if o is nothing:
        typeOf(a, s) for each argument a
            that is a type
        unknown(t)
        return Invalid
    need(o)
    ps <- the type parameters of o
    n <- how many arguments t has
    if one of ps is a constant one, n > 0,
            and n is not len(ps):
        say wrongCount at t
        return Invalid
    args <- arguments(ps, t, s)
    if o is no type:
        say notType at last
        return Invalid
    if o is a constant parameter:
        say isConstant at last
        return Invalid
    if n = 0:
        if o is declared without type
                parameters:
            return its type
        say needsArguments at last
        return Invalid
    if o is declared without type
            parameters:
        say notGeneric at last
        return Invalid
    if o is an alias, and o.state is
            constraints:
        say aliasOfItself at last
        return Invalid
    if n is not len(ps):
        say wrongCount at last
        return Invalid
    if o is an alias, and o.state is
            begun:
        o.endless <- true
        return Invalid
    gives(t, ps, args)
    ask later: does each argument
        satisfy its constraint?
    return instance(o, args)

arguments(ps, t, s):
    for each argument a of t,
            with its number i from 0:
        if ps[i] is a constant parameter:
            append constArgument(a,
                ps[i], s)
        else if a is a type:
            append typeOf(a, s)
        else:
            say notType at a
            append Invalid
    return them
```

`need` is explained on [the page before](order.md#a-type-that-is-needed-early), and so are the states of an alias. `gives` notes something for [the search for growing instances](growing.md). The question for later belongs to the chapter on [[constraints => 2.5]].

A type parameter is a type without parameters of its own, so `T<int>` is `notGeneric`. That a type is *declared* with parameters is seen by the `<` after its name, whether they have been read or not. The names in these messages are the last word of `t` as it is written, also where it is a wrong one: `box<int, int>` for a struct `Box` gives `otherCase`, and then `box takes 1 type argument, not 2`.

What an alias stands for is needed at once, and there are two times when it is not known. While its constraints are read, as in `type A<T Cmp<A<T>>> = ...`, its arguments would be put into nothing. For a struct the same is allowed, because an [[instance]] needs only the record. And while the alias itself is read, as in `type A<T> = List<A<T>>`, it is made of itself. That is said when it has been read, [at the name of the alias](circles.md#aliases), and once.

```pseudo | An instance of the type o.
instance(o, args):
    if o is an alias:
        return replace(o.rhs,
            o's parameters, args)
    return a Named with the origin o
        and the arguments args
```

`replace` is [[substitution => 2.4]]. A generic alias is replaced at once by what it stands for. Nothing in the program will show that it was there.

### Finding the name

This is [[`find` of the chapter on names => 2.2]] for a place where a type is expected, with the names after a dot added.

```pseudo | What the name of a type means: an object, nothing, or refused, which has been said.
findType(t, s):
    if t has one word w:
        (at, o) <- lookupParent(s, w)
        u <- the language's w, if any
        if w is List, Map or Array:
            if t has arguments, and o is
                    not generic: o <- u
            if o is the prelude's: o <- u
            if o = u: return u
        if nothing was found:
            -- also if w is in f.two, and
            -- only the prelude or the
            -- language has it
            o <- the name of the package
                that is w but for the case
                of the first letter
            if there is one:
                say otherCase at w
            return o or nothing
        if at is the language's scope, and
                w is withheld:
            say withheldName at w
            return refused
        if at is the package's scope, and
                universeWins(w, o, true):
            return u
        return o
    -- two words, a.w
    p <- the package that a is in s
    if a is no package: return nothing
    o <- the name w of p, or else the one
        that differs in the case of its
        first letter
    if there is none: return nothing
    if t is written unsafe.Pointer, and
            this package has no nil
            pointers:
        say oldPointer at w
    if o is not pub:
        say notPubIn at w
    else if o's name is not w:
        say spelled at w
    if toolchains(w, p):
        say toolchainName at w
    return o

unknown(t):
    w <- the words of t, with a dot
    if w is rawptr:
        say needsUnsafe at last
    else if w is in two of the file:
        say ofTwo at last
    else if w is Seq or iter.Seq:
        say oldSeq at last
    else if w is nil:
        say notType at last
    else:
        say undefined at last
```

`toolchains` is [a question of the page on imports](names.md#when-two-imports-have-one-name). `universeWins` is [[a procedure of the same chapter => 2.2]]: it says yes for a `pub fn` or an overloaded name of the package that is called like a type of the language, such as `pub fn int`. Which packages have `nil` pointers [follows from their paths](../ref/path-rules.md#kinds-of-packages); no program has. `unsafe` has one type, `Pointer`, and what it gives is the record that `rawptr` has in the file. With `import std.unsafe as u;`, `u.Pointer` is taken without a word, and so is `unsafe.pointer`. "Withheld" are `uintptr`, the names for complex numbers and `new`, but for the prelude and `gloss/sys`, and `uintptr` is not if a file of the package imports `std.unsafe`. "Not generic" asks for the declaration, if `o` has not been worked out: a type with a `<` after its name is generic. After `say notPubIn` the object is used all the same, so there is one message and not two.

The names of the language are [in a table](../ref/predeclared.md), and those that are no types, such as `len`, are found here like any other: `len is not a type`. A type of another package has one spelling only, but a function, a constant and a variable have two in the export data. So `math.pi` is found here, gives `spelled`, and then `pi is not a type`.

{{check resolvepage-gives}}
| A package | What comes of it |
| --- | --- |
| `struct S {} fn f(a: S<int>, b: s) {}` | `S is not a generic type: it takes no type arguments` `write S, not s: a name is written as it is declared` |
| `type Id<T> = T; fn f(a: Id<Id<int>>) {}` | `fn f (a: int)` |
| `type Err = Result; fn f(x: Err<int, string>) {}` | `Result needs type arguments: Result<T, E>` `Err is not a generic type: it takes no type arguments` |
| `fn f(a: f, b: len, c: f<int>) {}` | `f is not a type` `len is not a type` `f is not a type` |
| `struct Box<T> { x: T } fn f(a: box<int, int>) {}` | `write Box, not box: a name is written as it is declared` `box takes 1 type argument, not 2` |
| `import std.math; fn f(a: math.pi) {}` | `write math.Pi, not math.pi` `pi is not a type` |
| `fn List() {} fn f(a: List<int>) {}` | `fn f (a: List<int>)` |
| `fn f(a: (int), b: (int,), c: ()) {}` | `fn f (a: int, b: (int,), c: struct { })` |

A second name for a generic type has to have parameters of its own, as in the prelude's `type Option<T any> = core.Option<T>`. Without them both sides are wrong, as the third row shows.

## Collections

```pseudo | List<T>, Map<K, V> and Array<T, N>.
collection(t, s):
    w <- the name in t
    want <- 1 for List, else 2
    if t has no arguments:
        say needsArguments at t
        return Invalid
    if t has not want arguments:
        say collectionCount at t
        typeOf(a, s) for each argument a
            that is a type
        return Invalid
    for each argument a, but for the
            second of an Array:
        if a is a type: typeOf(a, s)
        else: say notType at a
            and take Invalid
    if w is List:
        return a Slice of the first
    if w is Map:
        ask later: can two values of the
            first be compared?
        return a MapType of the two
    return an Array of the first,
        with length(second argument, s)

length(a, s):       -- gives len and lenOf
    if a is the name of a constant
            parameter p in s:
        if p is a bool:
            say lengthBool at a
        return 0 and p
    if a is "_":
        say lengthOfList at a, unless t is
            what a call converts to
        return -1 and nothing
    v <- constant(a, s)
    if a is wrong in itself:
        return 0 and nothing
    if v is no whole number of 64 bits:
        say lengthNumber at a
        return 0 and nothing
    if v < 0:
        say lengthNegative at a
        return 0 and nothing
    ask later: is the array too large?
    return v and nothing
```

An array is too large if it has 2^50 bytes or more. `Array<int, _>([1, 2])` is the one place where `_` may stand, for [[there the list says the length => 2.11]].

## Constants among the arguments

A `3` in `Vec<3>` is an expression to the parser, and the `Limit` in `Vec<Limit>` is a type, for [it cannot know better](../decls/angles.md). So the checker asks what the parameter wants, and reads the argument as that.

```pseudo | The argument a for the constant parameter p. "Is an int" looks through an alias, and p can be written N const Size.
constArgument(a, p, s):
    if a is the name of a constant
            parameter q in s:
        if q and p are not of one type:
            say argumentOther at a
            return Invalid
        return q
    v <- constant(a, s)
    if p is a bool, and v is a truth
            value:
        return a ConstArg: 1 for true,
            0 for false
    if p is an int, and v is a whole
            number of 64 bits:
        if v < 0:
            say argumentNegative at a
            return Invalid
        return a ConstArg with v
    say argumentKind at a
    return Invalid

constant(a, s):
    if a is an expression:
        return its value, if it has one
    if a is a name with arguments, or no
            name: return nothing
    o <- the object of a's name in s, or
        after a dot in that package
    if o is a Const: return its value
    return nothing
```

The value of an expression, and of a `Const`, is [[the subject of constants => 2.9]]. `2.0` is a whole number there, and so is `1 + 2`. If the expression is wrong in itself, that has been said, and `length` says nothing more. A constant that is worked out when the program starts is a `Var` and has no value here.

The type of a constant parameter is shown in two ways. `argumentOther` has it as it is written, perhaps the name of an alias. `argumentKind` has what is behind it, `int` or `bool`.

{{check resolvepage-gives}}
| A package | What comes of it |
| --- | --- |
| `const K = 2; fn f(a: Array<int, K>, b: Array<int, 2 * K>, c: Array<int, 2.0>) {}` | `fn f (a: Array<int, 2>, b: Array<int, 4>, c: Array<int, 2>)` |
| `struct V<N const int> { a: Array<int, N> } struct W<M const int> { v: V<M>, w: V<7> }` | `field V.a Array<int, N>` `field W.v V<M>` `field W.w V<7>` |
| `struct V<N const int> { a: Array<int, N + 1> }` | `array length N + 1 is not a constant integer` |
| `struct S {} fn f(a: Array<int, S>) {}` | `array length S is not a constant integer` |

A parameter can be a length by itself and nothing more. `N + 1` would be another number for each instance, and the record has no place for a sum.

## Function types

`fn(int, string) bool` has types between the brackets, and `fn(n: int, name: string) bool` has parameters with names. There a type may serve several names, as in `fn(x, y: int)`. In `fn(string, ...int)` the first is a type, and the second a parameter without a name.

```pseudo | A function type. A parameter without a type of its own has that of the next one that has a type.
functionType(t, s):
    g <- a new signature
    for each parameter p of t that has a
            default value:
        say noDefault at p, its first byte
    for each thing p between the brackets,
            in order:
        if p is a type:
            append a parameter without a
                name, of typeOf(p, s)
        else if p, or a parameter after
                it, has a type:
            u <- the first such type
            add(g, p, typeOf(u, s))
            -- read again for each name,
            -- so its mistakes are said
            -- once for each
    noType(the parameters)
    g.results <- results(t, s)
    return g

add(g, p, u):
    if p has "...":
        u <- a Slice of u
        g.variadic <- true
    append a parameter with p's name,
        if any, and the type u

noType(ps):
    p <- the last of ps
    if p has a name and no type:
        say needsType at p's name

results(t, s):
    if nothing stands after the ")":
        return no results
    if a single type u stands there:
        return one, without a name, of
            typeOf(u, s)
    -- a list in parentheses
    if its entries have no names:
        return one for each type
    for each entry p with a default value:
        say noDefault at the value
    noType(the entries)
    return one for each entry, with its
        name, and a type as above, or
        Invalid if none follows
```

A default value belongs to a declared function, because [[the call has to find it => 2.11]]. A function type is only a form that many functions have, and each would have another value.

`(int, string)` after the parameters is a list of two results, and in any other place a tuple. Only results have names. `fn(int) (a: int, b: int) | nil` is a function that returns a union, so its `(a: int, b: int)` is a tuple, and [an error](../ref/diagnostics.md) for the names.

## A constraint is no value's type

`interface Number { ~int | ~f64; }` says what a type parameter may stand for. No value has it as its type. What an interface lists is known when all types have been worked out, so the question is asked last, for every type that has been written.

```pseudo | typeOf notes each node t that it is called with, and its result. mayLimit(t) is called for the constraint of a type parameter, for what an interface embeds, and for the type after the name in type A = T and type A T.
constraintUses():
    for each noted t, with its type u:
        if limits(u), and t may not limit:
            say constraintUsed at t

mayLimit(t):
    note that t may limit
    if t is a union, or a type in
            parentheses:
        mayLimit(m) for each part m of t

limits(u):
    i <- underlying(u)
    if u is a type parameter, or
            i is no interface: return no
    return i lists types,
        or i is comparable,
        or i embeds a type that is no
            interface, or one e with
            limits(e)
```

`~int` as the type of a parameter is an interface with a list too, and gets the same message. A type argument is a use as a type, as in `List<Number>`.

{{check resolvepage-gives}}
| A package | What is said |
| --- | --- |
| `interface Num { ~int; ~f64 } fn f<T Num>(a: T) {} fn g(a: Num) {}` | `Num is a constraint, and no value's type: it says what a type parameter may stand for, <T Num>` |
| `fn f(a: List<comparable>) {}` | `comparable is a constraint, and no value's type: it says what a type parameter may stand for, <T comparable>` |
| `interface Num { ~int } type Other = Num; interface More { Num }` | accepted |

## How to test your own

Write `fn f(a: T) {}` with your type for `T`, and a body that uses `a` wrongly, such as `{ val x: bool = a; _ = x; }`. The message has [[the text of the type => 2.1]] as the compiler understands it.

For whole packages, compare what comes out with the export data of the released compiler. It has every `pub` declaration, and every type that these mention.
