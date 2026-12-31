title: What each declaration makes
tab: Declared types and signatures
chapter: 2.7
place: 5
need: Required. Constant parameters and the clashes of two spellings can wait.
search: How the Gloss checker works out structs, enums, interfaces, aliases, new types, type parameters and constraints, signatures of functions, and impl blocks. Each has its steps as pseudocode, with what is refused and what stands in the record all the same.

{{dump declared Shape Pair Drawing draw Point in running/resolve.gl | boxed | What the declarations of the small program of this chapter come to. After the kind stand the name, the type parameters with their constraints, and what it is. The word `boxed` belongs to chapter 2.8.}}

Each line comes from one object. This page has the steps from a declaration to such an object, for every kind. They use [`typeOf`](written.md) for each type that is written. The steps are called [when the type's turn has come](order.md#the-order).

"Say `sameField` at `n`" means [the message of that name](../ref/declaration-messages.md) at the first byte of `n`. If `n` is a declaration, such as a method `m`, a variant `v` or a parameter with a name, that is the first byte of its *name*, and not of the `pub`, the `fn` or the `@default` before it. If it is a type, it is the first byte of the type. Where a message has two names, the one that is being declared stands first, and the older one second.

```pseudo | What the declared type T is made of, by its declaration d. s is T.scope, the scope of its parameters.
made(T, d, s):
    if d is a struct:
        T.under <- a Struct with
            fields(d, s)
        ask later: is T too large?
    if d is an enum:
        T.under <- an Enum with
            variants(T, d, s)
    if d is an interface:
        T.under <- interface(d, s)
    if d is type T u:
        t <- typeOf(u, s)
        if unalias(t) is a Named:
            O <- its origin, or itself
            T.definedAs <- O
            body(O)
        T.under <- underlying(t)
```

[`body(O)`](order.md#a-type-that-is-needed-early) sees to it that `O` is made of something when `underlying` asks. `definedAs` is for [the search for circles](circles.md#a-type-defined-as-itself), and is needed until that is done. After `type A B;`, `A` and `B` have one record for what they are made of. They are two types for all that, for the name makes the type.

In a function a type is declared in the same way, with the scope of the place in the role of `f`, and the search for circles follows at once. There is no first round there, so [[two such types cannot mention each other => 2.1]].

## Type parameters

```pseudo | The scope for the type parameters of the declaration d in the scope outer. T is the type that d declares, if it is one.
generics(outer, d, T):
    ps <- the parameters between < and >
    if there are none: return outer
    s <- a new scope in outer
    for each p of ps, with its number i:
        o <- a TypeParam with p's name,
            the index i and the
            constraint any
        insert o in s, or say
            sameTypeParameter at p if the
            name is there
        append o to made
    if T is a Named:
        T.tparams <- made
    next <- any
    const <- nothing
    for each p of ps, from the last to
            the first:
        if p has a constraint c:
            next <- typeOf(c, s)
            const <- nothing
            if unalias(next) is a
                    TypeParam:
                say constraintParameter
                    at c
                next <- any
            if p is written with const:
                const <- next
                if unalias(const) is
                        neither int nor
                        bool:
                    say constantType at c,
                        unless const is
                        Invalid
                    const <- int
                next <- any
        p's constraint <- next
        p's constOf <- const
    if T is an Alias:
        T.tparams <- made
    when all types are worked out:
        bounds(made)
    return s

bounds(ps):
    for each p of ps:
        follow p to each parameter that
            its constraint lists, and to
            those that theirs list
        if that comes back to p:
            say listsItself at p
            p's constraint <- any
```

A parameter without a constraint has that of the next one that has one, so the loop goes backwards. All names are there before the first constraint is read, since a constraint may mention any of them, and `T` itself: `struct Tree<K Ordered<K>>` or `struct Node<T Linked<Node<T>>>`. This is why `T.tparams` is set so early. For an alias it is set late, and a mention of it in its own constraint is [refused](written.md#names).

A constraint that is only the name of another parameter would send `underlying` from one to the next, and `<T U, U T>` in a circle. The compiler refuses every such constraint, although `<T U, U any>` would have an end.

"Insert" means that a name which is there already stays. So if two parameters have one name, the second cannot be found by it, and that is an error. An alias, a function and an [`impl`](#methods) then have only the first of the two as a parameter, for they take them from the scope, by their numbers. A struct has both.

What a constraint *lists* are [[its terms and the members of its unions => 2.5]]. A parameter may stand there, `<U int | T, T>`, but not so that it leads back to itself: `<T int | T>` says that a `T` may be whatever a `T` may be. What an interface lists is known when the types have been worked out, so the question has to wait until then. For a function it does not wait.

{{check resolvepage-gives}}
| A package | What comes of it |
| --- | --- |
| `struct A<K, V any, N, M const int> {}` | `type A<K any, V any, N const int, M const int> struct` |
| `struct A<T, U Same<T>> {} interface Same<T> { same(x: T) bool; }` | `type A<T Same<T>, U Same<T>> struct` `type Same<T any> interface { same(x: T) bool }` |
| `struct A<T, N const u8> { x: Array<T, N> }` | `type A<T const int, N const int> struct` `a constant parameter is an int or a bool, not u8` `T is a constant parameter, not a type` |

In the third row `T` has the constraint of `N`, and is a constant as well. It is meant to be a type, and the message is about it and not about the missing `any`.

## Fields

```pseudo | The fields of the struct d, declared or written in place. group and the result are empty at first.
fields(d, s):
    for each line of fields in d:
        if it has a type and no name:
            say noEmbedding at the line
            append a Var of this type, its
                name the last word of it
            go on with the next line
        for each name n in it:
            v <- a Var with n's name, the
                type Invalid, and pub if
                the line is pub
            append v to group
            if n is not "_", and a field
                    has this name:
                say sameField at n
            else if d is declared with a
                    name, n is not "_",
                    and a field g
                    differs from n only in
                    the case of the first
                    letter, and the small
                    one is pub:
                say fieldCase at n
            else: append v to the result
        if the line has a type t:
            u <- typeOf(t, s)
            give each of group the type u
            empty group
    return the result
```

A line without a name, `struct A { Box<int> }`, is an older form, and the field gets the name `Box`. A field that is refused still takes part in its group, and its type is still read. So a mistake in that type is reported too. The default value of a field belongs to [[the bodies => 2.13]].

A tag, the text after a field, is kept as it is. If your export data spells names in another way than the program, [a word is put in front of it](../ref/carriers.md#names-in-tags).

## Variants

```pseudo | The variants of the enum d of the type T.
variants(T, d, s):
    for each variant v of d:
        if there is one of this name:
            say sameVariant at v
            go on with the next
        w <- a Variant with this name
        if v is marked @default:
            if v has a payload:
                say defaultPayload at v
            else if T has a default
                    variant:
                say twoDefaults at v
            else:
                T.defaultVariant <- the
                    number of v from 1
        for each part p of the payload:
            if no type follows p:
                say needsType at its name
            if w has a field of p's name,
                    and that is not "_":
                say sameField at p
                go on with the next part
            append to w a field with p's
                name, or none, and the
                type typeOf(p's type, s)
            it is pub if it has a name,
                and T is pub
        w's kind <- Unit if there is no
            part, StructVariant if the
            last has a name, or else
            TupleVariant
        append w
```

`sameVariant`, `defaultPayload` and `twoDefaults` stand at the variant's name. The number of `v` counts the variants that were taken, so it is the place in the record and not in the text. In `Rect(w, h: f64)` the parts have one type, [as in a list of parameters](written.md#function-types).

## Interfaces

```pseudo | The record of the interface d, declared as T or written in place.
interface(d, s):
    i <- an Interface
    for each method m of d, in order:
        sig <- signature(m, s, no self)
        if d is written in place:
            forget which parameters of
                sig have default values
        if m is named "_":
            go on with the next
        if m has type parameters of its
                own, and d is declared:
            say methodGeneric at m
            sig.tparams <- none
        if d is declared, and i has a
                method of this name:
            say sameMethod at m
            go on with the next
        append to i a Func: m's name, sig,
            pub if m or T is pub
    for each type e written in d:
        t <- typeOf(e, s)
        if unalias(t) is a TypeParam:
            say constraintParameter at e
        else: append t to i.embeddeds
    return i
```

A declared interface keeps the default values of its methods' parameters: [a call through it](../methods/defaults.md#with-default-values) takes them from there. If the interface is written in place, a default value of a parameter is `noDefault`, said at the first byte of the *value*, a method with a body is `noBody`, said at its `{`, and all methods are `pub`. A method of the interface with a body is [[a default method => 2.17]], and its head is read in the same way. In an interface the name `Self` is not known.

Whether an `e` is a constraint such as `int | string` or another interface is not asked here. It is an `embedded` type in both cases, and the chapter on [[type sets => 2.5]] takes it apart.

`methodGeneric` is not asked in the prelude, in `gloss/sys` and in the base layer. None of them has such a method.

## Signatures

```pseudo | The signature of the function d in the scope outer. self is the type of self, if d has one.
signature(d, outer, self):
    s <- generics(outer, d, nothing)
    g <- a signature, with the parameters
        of s in the order of their numbers
    optional <- false
    for each parameter p of d, in order:
        if p has a default value:
            optional <- true
        else if optional, and p has no
                "...":
            say needsDefault at p's name
        v <- a Var with p's name, or none,
            and the mark hasDefault if p
            has a default value
        if the name is not "_", and one
                before has it, or self:
            say sameParameter at p's name
        else if one of g's type
                parameters has it:
            say parameterOfType at p
        append v to group
        if p has a type t:
            u <- typeOf(t, s)
            if g is variadic:
                say afterRest at p
            if p has "...":
                u <- a Slice of u
                g.variadic <- true
            give each of group the type u
            append group to g.params
            empty group
    append group to g.params
    noType(the parameters)
    if the result is the word self, not in
            parentheses, and d has self:
        g.results <- one of the type self
    else:
        g.results <- results(d, s)
        for each result with a name but
                "_" that another result
                before it, a parameter,
                self or a type parameter
                of g has:
            say sameResult at the name
    return g
```

`results` and `noType` are [those of a function type](written.md#function-types). `self` is no parameter in the list. It is kept beside it, in `recv`. The result `self` is for methods that return what they were called on: with `&self` it is a pointer.

After `afterRest` the signature says `variadic`, and its last parameter need not be a list. The program is wrong, but the later steps must not fall over it.

{{check resolvepage-gives}}
| A package | What comes of it |
| --- | --- |
| `fn f(a, b: int, c: ...string) (n: int, err: error) { panic("") }` | `fn f (a: int, b: int, c: ...string) (n: int, err: error)` |
| `fn f<T any>(x: T, y: ?T = None) T { x }` | `fn f <T any>(x: T, y?: Option<T>) T` |
| `fn f(a: int, a: string, b) {}` | `fn f (a: int, a: string, b: invalid)` `duplicate parameter a` `parameter b needs a type: b: T` |
| `struct S {} impl S { fn a(self) self { self } fn b(&self) self { self } }` | `method S.a self () S` `method S.b &self () *S` |

## Methods

`impl` has two uses, and the head of the block decides between them. If it names a type of this package just as it was declared, the functions in it become the type's own methods. Otherwise they are **extension methods**, functions beside the type. `impl Pair<int>` is of the second sort even for a `Pair` of this package, since it is about some pairs only.

```pseudo | An impl block d with the head impl<W> H, or impl<W> I for H. f is the scope of its file.
impl(d):
    A <- the arguments of H
    base <- the declared type that H's
        name has in f, if it is one
    if W has as many parameters as A, each
            without a constraint, and A is
            just their names, in order:
        W <- nothing
        all of A are fresh, see below
    s <- generics(f, W, nothing), or a new
        scope in f if W is empty
    ps <- the parameters in s, by their
        numbers
    fresh <- each argument a of A that is
        one word, and that lookupParent(
        s, a) does not find, or all of A
    if base is of this package,
            and W is empty,
            and A is empty, or has as many
                as base has parameters
                and all are fresh:
        own(base, d, H, A, s)
    else:
        extend(base, d, H, fresh, ps, s)
```

`impl<T> Box<T>` and `impl Box<T>` are the same by the first test. An argument that is an expression, as in `impl Vec<3>`, is not fresh, so that block is about the `Vec` of this one number. An argument is "fresh" if no scope knows it: that tells a new name from a type. If the package has a type `T`, `impl Box<T>` is about the `Box` of this one type. In `impl<T> Box<T>` the block has declared the `T` itself, and it is about every `Box`, whatever else is called `T`.

```pseudo | A block for a type of this package. Self and the parameters go into s.
own(T, d, H, A, s):
    if T is an interface:
        say cannotExtend at H
        return
    enter the parameters of T in s: by the
        names in A, or by their own if A
        is empty
    self <- T, or the instance of T with
        its own parameters as arguments
    insert Self in s, for self
    typeOf(H, s)
    for each function m of d, in order:
        if m has self:
            method(T, m, s, self)
        else:
            static(T, m, s)
    keep s and T, for conforms

method(T, m, s, self):
    t <- self, or a Pointer to it if m
        has &self
    g <- signature(m, s, t)
    if m is named "_": return
    if T has a method of this name:
        say twoMethods at m
        return
    if T has a static function of this
            name:
        say methodAndStatic at m
    if T has a method that differs in the
            case of the first letter, and
            the small one is pub:
        say methodCase at m
        return
    if T is a struct with a field of this
            name, and both are pub or
            neither is:
        say fieldAndMethod at m
        return
    if T is a struct with a field that
            differs in the case of the
            first letter, and the small
            one is pub:
        say memberCase at m
        return
    append to T's methods a Func with m's
        name, g, m's pub, and whether
        it has &self
```

`typeOf(H, s)` is called for what it says and for the note that it leaves for the later stages. For `impl Two {}` and a `struct Two<A, B>` it says `needsArguments`, and the methods are entered all the same. `Self` is inserted, so in `impl Two<Self, U>` the name means the first parameter.

The names in `A` stand for the parameters of `T` themselves. In `impl<P> Box<P>` the `P` is the `T` of `struct Box<T>`, and no second parameter. So the signature of a method fits the fields without any substitution, and an instance has its methods from [[one replacement => 2.4]].

```pseudo | A function without self, and a block for any other type.
static(T, m, s):
    copy the parameters of T, with their
        constraints, in which a parameter
        is replaced by its copy
    s2 <- a new scope in s, with the
        copies by the names that s has
    insert Self in s2: T with the copies
    g <- signature(m, s2, no self)
    if m is named "_": return
    if T has a static function of this
            name:
        say twoStatics at m
        return
    if T has a method of this name:
        say methodAndStatic at m
        return
    declare a hidden function for m: its
        parameters are the copies, then
        those of g

extend(base, d, H, fresh, ps, s):
    for each a of fresh, the argument
            number i of H:
        p <- a TypeParam with this name,
            and with the constraint and
            the constOf that parameter i
            of base has, or any
        insert p in s, append it to ps
    in the constraints of ps, replace the
        parameters of base by those of ps
        at the same place in H
    x <- typeOf(H, s)
    if x is Invalid: return
    if x is an interface or a TypeParam:
        say cannotExtend at H
        return
    if d is an impl I for H:
        say notOurs at the first I
    insert Self in s, for x
    for each function m of d, in order:
        if m has no self:
            say needsSelf at m
            go on with the next
        t <- x, or a Pointer to it if m
            has &self
        g <- signature(m, s, t)
        if m is named "_":
            go on with the next
        declare a hidden function for m:
            ps, then g's own parameters;
            first a parameter self of the
            type t, then those of g
```

A method, a static function or an extension method named `_` declares nothing, as `fn _()` of a package does, and a type may have any number of them. Its signature is worked out here, and [[its body => 2.13]] is checked like any other.

What a hidden function is called and how a call finds it is told in the chapter on [[static and extension methods => 2.17]]. A static function has copies of the parameters because it is a function by itself: `Box.of(1)` has to find out its own `T`, and must not be mistaken for a function of the box that is being looked at.

```pseudo | For impl I for T, after all blocks.
conforms(I, T, s):
    i <- typeOf(I, s)
    if i is Invalid: return
    if i is no interface, or a TypeParam:
        say notInterface at I
        return
    give T the default methods of I that
        it does not have, and test that
        it has all methods of I
```

The last step is [[chapter 2.17's => 2.17]] as well. It can only be done when every block has been read, since the methods of a type may be in several.

{{check resolvepage-gives}}
| A package | What comes of it |
| --- | --- |
| `struct Box<T> { x: T } impl<P> Box<P> { fn get(self) P { self.x } fn of(x: P) Self { Box(x: x) } }` | `method Box.get self () T` `static Box.of <P any>(x: P) Box<P>` |
| `struct Box<T> { x: T } impl Box<int> { fn sum(self) int { self.x } }` | `extension sum (self: Box<int>) int` |
| `struct Two<A, B> { a: A, b: B } impl<X> Two<X, X> { fn first(self) X { self.a } }` | `extension first <X any>(self: Two<X, X>) X` |
| `struct S {} type R = S; impl R { fn f(self) {} }` | `extension f (self: R)` |
| `struct Vec<N const int> { x: Array<int, N> } impl Vec<3> { fn d(self) {} }` | `extension d (self: Vec<3>)` |
| `struct T {} struct Box<U> { x: U } impl<T> Box<T> { fn get(self) T { self.x } }` | `method Box.get self () U` |
| `struct S { pub side: int } impl S { fn Side(self) {} fn side(self) {} }` | `S's field side and method Side differ only in the case of the first letter, and side is pub: name one of them otherwise` `method S.side self ()` |

The fourth row is a trap: an alias is not the type "as it was declared", so `f` is an extension method. It can be called, but it is [[no method of an interface => 2.5]]. In the last row a `pub` field and a private method have the same name, and nobody minds: `s.side` is the field, and [[the method cannot be reached => 2.5]].

## What to leave out at first

Without constant parameters `generics` loses its middle, and [`constArgument`](written.md#constants-among-the-arguments) is not needed. The four messages about the case of a letter are needed only if your linker sees other names than the program has. Extension methods can wait: neither the library nor the compiler declares one.

## How to test your own

Write out what your version has for each name of a package, in lines like those at the top of this page, and compare it with what the released compiler has for the same package. For `pub` names that is in the [[export data]].

The site's check does so with every package of the library, of the user interface and of the compiler's front end: about 5,000 fields, 3,000 functions and 3,000 methods. Correct programs do not test the messages. So it also makes 1,500 packages at random, in which eight types, a few functions and their methods are declared with every mistake of the [table](../ref/declaration-messages.md), and compares the lines and all that is said. A list of small packages has one for each rule.
