title: When two types are the same
tab: Identical types
chapter: 2.3
place: 1
need: Required. Every check of an assignment, a call or a pattern begins with this question.
search: How the Gloss checker decides that two types are identical: aliases are looked through, declared types are compared by their declaration and their arguments, and all others part by part. With the pseudocode that the site's check runs against the compiler, the default types of constants.

{{check relations-answers identical}}
| One type | Another | Answer |
| --- | --- | --- |
| `List<Shape>` | `List<Shape>` | yes |
| `Point` | `Vector` | no |
| `Meters` | `Length` | yes |
| `Meters` | `f64` | no |
| `Grid<int>` | `List<List<int>>` | yes |
| `Pair<int, Shape>` | `Pair<int, Shape>` | yes |
| `Pair<int, f64>` | `Pair<int, Meters>` | no |
| `int \| string` | `string \| int` | no |
| `fn(count: int) f64` | `fn(n: int) f64` | yes |
| `?Shape` | `Option<Shape>` | yes |

In the running program the list `[Shape.Circle(1.0), Shape.Rect(3.0, 4.0)]` has the type `List<Shape>`. If a function takes a `List<Shape>`, that type is written a second time. The [[checker]] makes a record for a type wherever it meets one, so now it has two records, at two addresses, for what the program means as one type. Before it can say whether the list may be given to the function, it has to know that they are the same.

Two types that are the same are called **identical**. This page has the rule. [The next](assignable.md) has the wider question of whether a value fits where another type is expected, and [the third](comparable.md) asks about one type alone: whether its values have `==`, and whether a variable of it may start without a value.

The table is about the declarations of this file. The pages of this chapter and the next two use them all the time:

{{relations-declared Point Vector Meters Length Grid Pair | A part of `running/relations.gl`. The interfaces and the methods [come later](lookup.md).}}

`Shape` is the enum of the running program, and `Vector` is made exactly like `Point`.

## What is known of a type

The records are the subject of [[2.1]]. These are the kinds, with the fields that the pages of this chapter and the next two read:

{{check relations-kinds}}
| Kind | Example | Fields |
| --- | --- | --- |
| `Basic` | `f64`, and the type of a constant such as `1` | `kind`, `name` |
| `Pointer` | `*Point` | `elem` |
| `Slice` | `List<Shape>` | `elem` |
| `Array` | `Array<f64, 3>` | `len`, `elem`, `lenOf` |
| `MapType` | `Map<string, int>` | `key`, `elem` |
| `Chan` | a channel, which only the runtime's packages and older ones write | `dir`, `elem` |
| `Tuple` | `(int, string)` | `elems` |
| `Signature` | `fn(Shape) f64` | `tparams`, `params`, `results`, `variadic`, `given` |
| `Struct` | what `Point` is made of | `fields` |
| `Enum` | what `Shape` is made of | `variants`, `decl` |
| `Union` | `int \| string` | `members`, `hasNil` |
| `Interface` | what `HasArea` is made of, and `any` | `methods`, `embeddeds`, `terms`, `comparable` |
| `Named` | `Shape`, `Pair<int, Shape>` | `name`, `pkg`, `under`, `methods`, `tparams`, `targs`, `origin` |
| `TypeParam` | the `A` of `Pair<A, B>` | `name`, `constraint` |
| `ConstArg` | the 3 of `Buffer<int, 3>` | `value`, `typ` |
| `Alias` | `Length` | `rhs`, `tparams` |

- `lenOf` is the parameter that an array's length is, as in `Array<T, N>`. Then `len` is 0. In all other arrays it is `none`.
- `hasNil` says that `nil` is written among the members of a union. It is no member itself.
- `terms` are the types that a [[constraint]] lists, each with `typ` and `tilde`, which is true for `~int`. `embeddeds` are the interfaces inside the interface, and `comparable` says that the word stands in it.
- A declared type has the kind `Named`. `under` is its [[underlying type]], a type of any other kind. For a generic type `tparams` are its parameters. `Pair<int, Shape>` has a record of its own, with `targs`, the arguments, and `origin`, the record of `Pair`. Its name and package are those of `Pair`. Its `under` is `none` until somebody asks for it.
- A field of a struct, a parameter and a result are records too, with `name` and `typ`. A field also has `pub`, `embedded`, its `pkg` and its `tag`.
- `decl` is `none` in an enum as it is declared. What an instance of a generic enum is made of is another record, and its `decl` is the one of the declaration.
- A variant of an enum has a `name`, and `fields` like those of a struct. If they have no names, as in `Leaf(A)`, the names are empty.
- `dir` of a channel is `Both`, `SendOnly` or `RecvOnly`. A package has its `path`, which is the [compiler's own](../ref/path-rules.md).

Some fields that the compiler has are left out, because no answer depends on them. The name and the package of a declared type are in its [[object]], which these pages skip. `pub` and `mut` are `pub_` and `mut_` in the source, since both are keywords.

## How to read the pseudocode

The pseudocode of these pages is a program, and the site's check runs it: on types made at random and on those of the tree, against the compiler's own functions. So it says a few things in a fixed way.

| Written | Meaning |
| --- | --- |
| `a = b`, for two types | they are one record, at one address. For names, numbers and kinds it is the usual equality |
| `a /= b`, `x <- E` | not `a = b`; the variable `x` gets the value `E` |
| `x in xs` | one item of the list is `x`, in the same sense |
| `t is Slice or Array` | the kind of the record. An alias is of the kind `Alias` here |
| `none` | nothing: a field that is not set, a search without a result |
| `x ?? y` | `x`, or `y` if `x` is `none` |
| `first(m for m in ms if C)` | the first `m` in the order of the list with the condition `C`, or `none` |
| `any(C for ...)`, `all(C for ...)` | whether it holds for one, for all. Without an item `any` is false and `all` is true |
| `[E for m in ms if C]` | the list of the `E`, in the same order |
| `Slice(elem: e)` | a new record |
| `m with sig: s` | a new record, like `m` but for the field `sig` |
| `append x to xs` | changes the list `xs`, also for the caller who passed it on |
| `copy(xs)`, `join(xs, s)` | a new list with the same items; the texts of a list with `s` between two |
| `s[a:b]` | a piece of a list or a text, from `a` up to and without `b`. Without a number it goes to the end. `len` and the places in a text count bytes |
| `lower(s)` | the text with `a` to `z` in place of `A` to `Z`. All other bytes stay as they are, those of `É` too |
| `basic(Int)` | the one record of `int`. `basic(Invalid)` is the type of what is in error. There has to be exactly one record of it, for `c = basic(Invalid)` compares addresses. If your program can have several, ask for the kind |
| `any`, for a type | the one record of the predeclared `any`. Another interface with nothing in it is not that record |
| `text(t)` | the type as messages write it: [[2.1]] |
| `return a, b` | gives two values, and `x, y <- f()` takes them |
| `legacyPath(p)`, `goNamedPath(p)`, `shrunkPath(p)`, `basePath(p)` | the questions about the path of a package that [the page on paths](../ref/path-rules.md#kinds-of-packages) calls `isLegacyPkg`, `isGoNamedPkg`, `isShrunkPkg` and `isBasePkg` |
| `legacy`, `current` | what is true while a package is checked: `legacyPath` of its path, and the package itself |

`and` and `or` stop as soon as the answer is clear, and so do `any`, `all` and `first`. Texts are compared byte by byte.

## The order to write them in

The seven pages follow the questions, and each question needs answers from pages after it: `assignable` cannot be finished without `implements`. A program is written in this order. Each step calls only what it has itself and what the steps before it have. The small procedures beside those that are named belong to the first step that calls them.

{{check relations-order}}
| Step | Procedures | Page |
| --- | --- | --- |
| 1 | `apply`, `instance`, `under`, `methods`, `mentions` | [Substitution and instances](instances.md) |
| 2 | `allOf` | [What a name after a dot means](lookup.md) |
| 3 | `identical`, `default` | this one |
| 4 | `named`, `param`, `isMember`, `optionPointer` | [Whether a value fits](assignable.md#the-rules-in-their-order) |
| 5 | `members` | [Constraints](typesets.md#the-types-a-constraint-lists) |
| 6 | `lookup` | [What a name after a dot means](lookup.md) |
| 7 | `methodFor`, `hasMethods` | [Implementing an interface](implements.md) |
| 8 | `withoutEq`, `hasEq`, `comparable`, `noZero` | [`==` and the zero value](comparable.md) |
| 9 | `implements` | [Constraints](typesets.md#one-type-among-the-listed) |
| 10 | `assignable` | [Whether a value fits](assignable.md) |
| 11 | `satisfies` | [Constraints](typesets.md) |
| 12 | `withTag`, which no other needs | [Names of fields](implements.md#names-of-fields-in-the-running-program) |

## The rule

An [[alias]] is another word for a type, so it is looked through first, as often as one alias stands for another:

```pseudo | The type that a name stands for, if it is an alias.
unalias(t):
    while t is Alias:
        t <- t.rhs
    return t
```

Then two types are identical if they are one record, or if they are of the same kind and agree in what the kind consists of.

```pseudo | Whether x and y are the same type.
identical(x, y):
    a <- unalias(x)
    b <- unalias(y)
    if a = b: return true
    if a is Basic and b is Basic:
        return a.kind = b.kind
    if a is Pointer and b is Pointer
            or a is Slice and b is Slice:
        return identical(a.elem, b.elem)
    if a is Array and b is Array:
        return a.len = b.len
            and a.lenOf = b.lenOf
            and identical(a.elem, b.elem)
    if a is MapType and b is MapType:
        return identical(a.key, b.key)
            and identical(a.elem, b.elem)
    if a is Chan and b is Chan:
        return a.dir = b.dir
            and identical(a.elem, b.elem)
    if a is Tuple and b is Tuple:
        return same(a.elems, b.elems)
    if a is Union and b is Union:
        return a.hasNil = b.hasNil
            and same(a.members, b.members)
    if a is Signature and b is Signature:
        return a.variadic = b.variadic
            and same(typesOf(a.params),
                typesOf(b.params))
            and same(typesOf(a.results),
                typesOf(b.results))
    if a is Struct and b is Struct:
        return sameFields(a.fields,
            b.fields)
    if a is Interface and b is Interface:
        return sameMethods(a, b)
    if a is ConstArg and b is ConstArg:
        return a.value = b.value
            and identical(a.typ, b.typ)
    if a is Named and b is Named:
        return a.origin /= none
            and a.origin = b.origin
            and same(a.targs, b.targs)
    if a is Enum and b is Enum:
        return (a.decl ?? a)
                = (b.decl ?? b)
            and same(payloads(a),
                payloads(b))
    return false
```

```pseudo | Lists of types, and the types of a list of fields or parameters.
same(as, bs):
    if len(as) /= len(bs):
        return false
    for i from 0 to len(as) - 1:
        if not identical(as[i], bs[i]):
            return false
    return true

typesOf(vars):
    return [v.typ for v in vars]

payloads(e):
    out <- []
    for w in e.variants:
        out <- out + typesOf(w.fields)
    return out
```

What each kind consists of has its reason:

- **A declared type is its declaration.** `Point` and `Vector` have the same fields, and somebody gave them different names in order to keep them apart. So nothing is asked about what they are made of. `Meters` and `f64` differ for the same reason.
- **An instance is its generic type and its arguments.** Each time `Pair<int, Shape>` is written, a new record is made. The two have one `origin` and the same `targs`.
- **A [[type parameter]] is itself.** Inside of `fn f<T, U>` nobody knows whether `T` and `U` are one type, so they are two.
- **Names of parameters and results do not count**, in a function's type. They are there for the reader. Whether the last parameter takes any number of values does count, for the call is made another way.
- **The members of a union count in their order.** The [[tag => 3.2]] of a union is the number of the member, so a value of `int | string` says 1 where one of `string | int` says 0. Such a value can still be *assigned* from the one to the other, and is converted then. A `List<int | string>` cannot.

An enum is reached through the name of its declaration, and the names have been compared already. So the question about two records of the kind `Enum` comes up in one place only, for a `~` before an enum in a [constraint](typesets.md#one-type-among-the-listed). Two enums with the same variants are still two enums. What `Option<int>` is made of is made anew each time it is written, though, and there the declaration and the types of the payloads decide. A type that is defined as an instance, `type Maybe Option<int>`, is made of an enum of its own, with the same variants and without a `decl`: its slots are [[laid out => 3.2]] for `int`, and those of an `Option<int>` for any `T`. So neither can be converted to the other.

```relations-steps identical | The calls for two records of one type. Of `Pair` only the address of the declaration is compared.
Map<string, Pair<int, Shape>> ; Map<string, Pair<int, Shape>>
```

Nothing here needs a memory of what has been compared, though types contain themselves: `Node` has a field of the type `?*Node`. The procedure never goes into a declared type, and only a declared type can contain itself. An alias cannot. [[2.8]] finds an alias that is made of itself and reports it, and until then such a type must not get here, for it has no end.

## Fields and methods

```pseudo | Two structs without a name: the same fields in the same order.
sameFields(fs, gs):
    if len(fs) /= len(gs):
        return false
    for i from 0 to len(fs) - 1:
        if fs[i].name /= gs[i].name
                or fs[i].pub /= gs[i].pub
                or fs[i].tag /= gs[i].tag:
            return false
        if not fs[i].pub
                and pathOf(fs[i].pkg)
                /= pathOf(gs[i].pkg):
            return false
        if not identical(fs[i].typ,
                gs[i].typ):
            return false
    return true

pathOf(p):
    if p = none: return ""
    return p.path
```

The names have to be equal letter by letter, and a `pub` field is another than one that is not. A field that is not `pub` belongs to the package that wrote it. Another package cannot name it, so its `struct { x: int }` is another type. The [tag](../decls/members.md) counts too, for a program can read it. A value of the one still [converts](../callsch/converting.md#which-types-convert) to the other if only the tags differ. For whoever [looks up a name](lookup.md#other-spellings) there is besides a normal form. The packages that were translated from Go write a name with a capital letter where Gloss does not, and `urlPath`, `URLPath` and `urlPath_` are three spellings of one name there:

```pseudo | The normal form of a name. upper and lower case are those of ASCII.
norm(name):
    n <- name
    if endsWith(n, "_"):
        n <- n[:len(n) - 1]
    if n = "": return name
    r <- 0
    while r < len(n) and n[r] >= "A"
            and n[r] <= "Z":
        r <- r + 1
    if r > 1 and r < len(n)
            and n[r] >= "a"
            and n[r] <= "z":
        r <- r - 1
    return lower(n[:r]) + n[r:]
```

A `_` at the end goes. Capitals at the start become small ones, but if a small letter follows them, the last capital is the first letter of the next word and stays: `URLPath` is `urlPath`, and `ID` is `id`.

```pseudo | Two interfaces: the same methods in any order, and the same types allowed, both with what the embedded interfaces have.
sameMethods(a, b):
    if needsEq(a, 0) /= needsEq(b, 0):
        return false
    ms <- allOf(a)
    ns <- allOf(b)
    if len(ms) /= len(ns): return false
    for m in ms:
        if not any(n.name = m.name and
                identical(m.sig, n.sig)
                for n in ns):
            return false
    ts <- terms(a, 0)
    us <- terms(b, 0)
    if ts = none or us = none:
        return ts = none and us = none
    return allIn(ts, us)
        and allIn(us, ts)

allIn(ts, us):
    return all(listedIn(x, us)
        for x in ts)
```

The order of methods does not count, since no value depends on it: the [[interface table]] is sorted. Neither does the order of the types that a constraint lists, or in which interface inside the interface something stands. [`allOf`](lookup.md#the-search) gives all methods, [`terms`](typesets.md#lists-that-are-cut-with-one-another) the types that are allowed, and [`needsEq`](typesets.md#one-type-among-the-listed) says whether `==` is asked for.

{{check relations-answers identical}}
| One type | Another | Answer |
| --- | --- | --- |
| `interface { HasArea; }` | `interface { HasName; }` | no |
| `interface { HasArea; }` | `interface { fn area(self) f64; }` | yes |
| `struct { url: int }` | `struct { URL: int }` | no |
| `struct { x: int }` | `struct { pub x: int }` | no |

It is tempting to compare only what stands in the two records themselves, and to count the terms. Then a function whose parameter may be an `int` or an `f64` may call one that wants a string or a bool, since both lists have two entries: for [constraints](typesets.md#what-a-parameter-may-be) nobody looks a second time. The back end has [a rule of its own](../backtypes/identity.md) for types, and refuses the rest with a message about types that the program does not name.

## The type of a constant

The `1` in `val x = 1` has the type `untyped int`: a `Basic` like the others, whose `kind` is one of `UntypedBool`, `UntypedInt`, `UntypedRune`, `UntypedFloat`, `UntypedString` and `UntypedNil`. A constant takes the type that its place asks for. If the place asks for none, it gets its **default type**:

```pseudo | The type of a value that nothing else decides.
default(t):
    if t is not Basic: return t
    if t.kind = UntypedBool:
        return basic(Bool)
    if t.kind = UntypedInt:
        return basic(Int)
    if t.kind = UntypedRune:
        return basic(I32)
    if t.kind = UntypedFloat:
        return basic(F64)
    if t.kind = UntypedString:
        return basic(String)
    return t
```

{{check relations-answers default}}
| The type | Answer |
| --- | --- |
| `untyped int` | int |
| `untyped rune` | i32 |
| `untyped float` | f64 |
| `untyped nil` | untyped nil |
| `Meters` | Meters |

`nil` has no default type, and stays what it is. Who asks has to look for that: `val x = nil` is an error, because nothing says what `x` is. `default` does not look through an alias or into a tuple. No alias stands for the type of a constant, and the checker takes a tuple of constants apart before it asks.

## What it costs, and what can wait

The work is that of going through the smaller of the two types once, down to the declared types in it. Most questions end earlier. If your compiler keeps only one record for each type, as the back end does with its texts, the question is a comparison of two addresses, and the work is done when a record is made. The checker cannot do that easily: it makes records of types whose parts it does not know yet.

A first version needs no `Chan`, no `ConstArg` and no `lenOf`, and can compare the names of fields as they are. `norm` comes with the packages that were translated from Go.

## How to test your own

Take the types of the table, and others that differ in one place each: another length, another order of members, one parameter more. Ask for every pair in both directions. Three things can be checked without an oracle. Each type is identical to a second record of itself. The answer for `x` and `y` is the one for `y` and `x`. If `x` is identical to `y` and `y` to `z`, then `x` is to `z`.

To ask the compiler, let a program decide. This one is accepted if and only if `A` and `B` are identical, for a list does not fit where a list of another type is expected:

```gloss-part
fn same(x: List<A>) List<B> { return x; }
```

The site's check asks the pseudocode of the pages in this chapter and the next two, and the compiler's functions, the same questions. It does so for all pairs of types in some fifty sets that are made at random, in one set where the types differ in one respect each, and in some packages of the library.
