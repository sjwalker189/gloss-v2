title: Fitting a value to a type
tab: Implicit conversions
chapter: 2.10
place: 5
need: Required.
search: What the Gloss checker does where a value meets the type of its place: the cases before and after assignable, the implicit conversions to interfaces, unions, Option, pointers and iterators and the table that records them, how an untyped constant is tested against its place, and opaque types.

```operands-steps | Three values in places with a wider type. Each keeps its own type on record; that it becomes another is noted beside it.
any <- n
int | string <- word
?*Pen <- q
```

`double(n)` gives an `int` to an `int`, and nothing has to happen. `fmt.println(n)` gives it to an `any`. There the value must take its type along, or nobody could print it later. The program does not say so. The checker does: it notes at the node of `n` that this `int` becomes an `any`. Such a note is an **[[implicit conversion]]**.

The question is asked in every place that has a type: a declaration with one, `=`, `return`, an argument, a field, an element, a key. All of them call one procedure with the operand, the type of the place, the node for the message, and the name of the place.

```pseudo | The operand x comes to a place of the type t. place is a few words for the message, such as "declaration".
fit(x, t, at, place):
    bad <- basic(Invalid)
    if x.mode = Invalid
            or x.type = bad or t = bad
            or open(t):
        return none
    p <- opaqueIn(t)
    if x.const /= none
            and untyped(x.type)
            and p /= none:
        error(at, "constant as opaque",
            closed(t, p), at)
        return none
    if x.type is Signature
            and x.type.tparams /= []:
        if under(t) is Signature:
            ofGeneric(x, t, at, place)
            return none
        if shrunk:
            error(at,
                "generic as another", at,
                t, x.type.tparams[0].name)
            return none
    if wholeFraction(x)
            and kindIn(t, numbers())
            and any(b.kind in integers()
                for b in basicsOf(t)):
        holds(x, t, at, place)
        return none
    u <- under(t)
    i <- iterated(t)
    if i /= none and not param(x.type)
            and under(x.type) is Slice
            and identical(i,
                under(x.type).elem):
        convert(at, ToSeq, x.type, t)
        return none
    if not identical(x.type, t):
        if p /= none:
            error(at, "becoming opaque",
                closed(t, p), x.type,
                place)
            return none
        q <- opaqueIn(x.type)
        if q /= none
                and not asItIs(t, x.type):
            error(at, "used as another",
                closed(x.type, q), t,
                place)
            return none
    why <- assignable(x.type, t)
    if why /= ok:
        what <- operand(x)
        if tooMany(at, t):
            what <- ofParameters(at)
            why <- calledWith(t)
        error(at, unfit(x, t, why), at,
            what, t, place, why)
        return none
    if unfitShift(x, t, at): return none
    changed(at, x, t)
    holds(x, t, at, place)
```

`x` has a value: whoever calls `fit` has asked through `valued`, or has dealt with a call that gives nothing. In words:

1. If something is `Invalid`, its message has been given. If `t` holds a type parameter that is [[still to be found => 2.12]], it is compared later.
2. A constant cannot become an [opaque type](#opaque-types).
3. A generic function takes its type arguments from the function type that is expected: `ofGeneric`, in [[2.12]].
4. A constant like `2.0` is a whole number for a place that wants one. `assignable` alone would refuse it. For a type parameter it is enough that one of its types is a whole one, if all are numbers: 2.0 is a value of the others too.
5. A value of an enum fits where a pointer to this enum is expected. The rule was made for enums that [[hold themselves => 2.8]], and holds for all. The later stage puts the value into new memory. No other pointer takes a value.
6. A list fits an `Iterator` of the same elements. `iterated` is the `T` of an `Iterator<T>`.
7. Opaque types do not mix with others.
8. `assignable` decides about all that is left, and gives the reason of a refusal: [[2.3]].
9. It allows every untyped whole number to become a fraction. For [a shift that the program does](operators.md#shifts) this is not possible, and a constant in a shift has to be a value of `t` as well.

The order matters twice. Step 6 has to come before step 7, since `Iterator` is opaque and a list is not one. And step 4 stands before `assignable`, which would say no.

```pseudo | Which of three messages is given, by the name of its row.
unfit(x, t, why):
    if x.type = basic(UntypedNil)
            and under(t) is Pointer:
        return "nil as a pointer"
    if startsWith(why, "cannot use"):
        return "cannot use"
    return "cannot use, why"

tooMany(e, t):
    f <- noParens(e)
    return f is ArrowFn
        and under(t) is Signature
        and len(f.params)
            > len(under(t).params)

ofParameters(e):
    return "a function of " + numbered(
        noParens(e), "parameter")

calledWith(t):
    return "it is called with "
        + numbered(under(t), "argument")

noParens(e):
    if e is ParenExpr:
        return noParens(e.inner)
    return e

numbered(f, what):
    n <- len(f.params)
    if n = 0: return "no " + what + "s"
    if n = 1: return "1 " + what
    return text(n) + " " + what + "s"
```

An arrow function may have fewer parameters than are wanted, and not more. The type of one with too many would be a poor description: the expected type says nothing of the parameters that are too many, so theirs is `Invalid`. `tooMany` gives the two numbers in its place.

{{check operands-says}}
| In `ask` | What the checker says |
| --- | --- |
| `val z: Meters = r; _ = z;` | `cannot use r (variable of type f64) as Meters value in declaration` |
| `val z: error = p; _ = z;` | `cannot use p (variable of type Point) as error value in declaration: Point does not implement error: missing method error` |
| `val z: *Pen = nil; _ = z;` | `nil is not a pointer: a pointer that may be absent is Option<*Pen>` |
| `val z: ?int = n; _ = z;` | `cannot use n (variable of type int) as Option<int> value in declaration` |
| `val z: ?*Pen = q; _ = z;` | accepted |
| `val z: fn(int) int = (a, b) => a; _ = z;` | `cannot use (a, b) => a (a function of 2 parameters) as fn(int) int value in declaration: it is called with 1 argument` |
| `val z: fn() = a => {}; _ = z;` | `cannot use a => {} (a function of 1 parameter) as fn() value in declaration: it is called with no arguments` |
| `val z: any = ask; _ = z;` | `ask is a generic function, and any doesn't say what T is: write its type arguments (ask<...>)` |

## The conversions

```pseudo | The note at the node of x, if the two types are not one.
changed(at, x, t):
    if identical(x.type, t): return none
    u <- under(t)
    if untyped(x.type):
        if u is Union and x.const = none
                and x.type
                    = basic(UntypedInt)
                and not untyped(
                    typed(at)):
            convert(at, ToUnion,
                typed(at), t)
        else if u is Interface or Union
                or param(t):
            convert(at, FromUntyped,
                x.type, t)
    else if u is Interface and under(
            x.type) is not Interface:
        convert(at, ToInterface, x.type,
            t)
    else if u is Union:
        convert(at, ToUnion, x.type, t)
    else if isOption(t)
            and not isOption(x.type):
        convert(at, ToOption, x.type, t)
```

A `3 << n` in a `u8 | string` is untyped when it gets here, but [the member that it becomes](operators.md#shifts) is on record already: its note is that of a `u8`.

`convert` writes the kind and both types into a table, by the node. There are seven kinds:

{{check operands-gives}}
| Expression | Expected | Mode | Type | Conversion |
| --- | --- | --- | --- | --- |
| `1` | `any` | `Constant` | `untyped int` | `FromUntyped` |
| `1` | `int \| string` | `Constant` | `untyped int` | `FromUntyped` |
| `n` | `any` | `Variable` | `int` | `ToInterface` |
| `n` | `int \| string` | `Variable` | `int` | `ToUnion` |
| `3 << n` | `u8 \| string` | `Value` | `u8` | `ToUnion` |
| `q` | `?*Pen` | `Variable` | `*Pen` | `ToOption` |
| `xs` | `Iterator<int>` | `Variable` | `List<int>` | `ToSeq` |
| `1` | `u8` | `Constant` | `untyped int` | |
| `r` | `f64` | `Variable` | `f64` | |

| Kind | When | What the later stage makes |
| --- | --- | --- |
| `FromUntyped` | a constant, or `nil`, where an interface, a union or a type parameter is expected | the value in its default type, or in the member of the union [[that takes it => 2.9]], and then as below |
| `ToInterface` | a value where an interface is expected | the value with the number of its type |
| `ToUnion` | a value where a union is expected. The value may itself be a union with fewer types | the value with its [[tag => 3.2]] |
| `ToOption` | a `*T` where a `?*T` is expected | nothing: the two have the same bits |
| `ToSeq` | a list where an iterator is expected | a call of `iter()` |
| `ToCollection` | the base of `xs.first()`, and a type parameter with one type: [the page before](parts.md#fields-and-methods-of-a-value) | the same value under another type |

A node has one entry at most. An expression that is in parentheses has the note at the node that the place holds, so at the parentheses.

Nothing is noted for a constant that takes a basic type. In `val b: u8 = 1` the node of the 1 keeps the type untyped int, and whoever writes the constant asks the place for its type. Neither is it noted if an interface becomes another one. The later stage compares the types itself there.

`changed` alone is called for the elements of [a tuple](literals.md#tuples). There `fit` has nothing to add, since the tuple as a whole is compared next.

## A constant and its place

`assignable` has compared the kinds of the types only. Whether 300 is a `u8` depends on the number:

```pseudo | Whether the constant in x is a value of t. It is called after the types have been found to fit.
holds(x, t, at, place):
    if x.const = none
            or not untyped(x.type):
        return none
    own <- default(x.type)
    bs <- basicsOf(t)
    for b in bs:
        why <- fits(x.const, b)
        if why /= ok:
            error(at, "cannot use", at,
                why, t, place)
            return none
    if bs /= []: return none
    u <- under(t)
    if u is Union and not param(t):
        if member(u, x.type, x.const)
                /= none:
            return none
        why <- fits(x.const, own)
        if any(identical(m, own)
                for m in u.members)
                and why /= ok:
            error(at, "own type", at, why,
                t, place, own)
            return none
        error(at, "no type for it", at,
            t, place)
        return none
    why <- fits(x.const, own)
    if why /= ok:
        error(at, "own type", at, why, t,
            place, own)
```

A place with an interface gives the constant its default type, which has to hold it. In a union [[the member that takes it => 2.9]] is asked for, and if there is none the message tells why: a type is there and too small, or none is.

{{check operands-says}}
| In `ask` | What the checker says |
| --- | --- |
| `val z: u8 = 300; _ = z;` | `cannot use 300 (300 overflows u8) as u8 value in declaration` |
| `val z: int = 2.0; _ = z;` | accepted |
| `val z: int = 2.5; _ = z;` | `cannot use 2.5 (untyped float constant) as int value in declaration` |
| `val z: any = 1 << 70; _ = z;` | `cannot use 1 << 70 (1180591620717411303424 overflows int) as any value in declaration: the constant has type int there` |
| `val z: u8 \| string = 300; _ = z;` | `cannot use 300 as u8 \| string value in declaration: none of its types can hold it` |
| `val z: int \| string = 1 << 70; _ = z;` | `cannot use 1 << 70 (1180591620717411303424 overflows int) as int \| string value in declaration: the constant has type int there` |

A constant that becomes a `T` has to fit every type that the parameter `T` may be, as [beside an operator](operators.md#one-type-for-two-operands). To look at the first type of the list alone would be wrong: with `T ~u16 | ~u8` it would accept 300 as a `T`, which is 44 where `T` is a `u8`, and it would accept 2.0 for `~int | ~f64` and refuse it for `~f64 | ~int`.

## Opaque types

A type that is declared with `opaque` is an **[[opaque type]]**. It can be used everywhere, but made in its own package only. `Iterator` is one: underneath it is a function, but a program must not call it, nor pass a function of its own for one. Three things could break this, and each is refused outside of the package:

- a value of another type where the opaque one is expected, be it one with the same type underneath,
- an opaque value where another type is expected, except an interface, which hides nothing new, and a union that has the opaque type itself,
- making one: `T(...)`, `T.Variant`, `{...}` or a tuple where a `T` is expected, and a call of a value whose type is an opaque function type. The first and the last belong to [[2.11]].

`opaqueIn(t)` is the package of the declared type `t`, if it is another one than `current` and has marked the type, and `none` otherwise. An alias is looked through. For an instance the mark is that of the generic type. The package's [[export data]] says which of its types are opaque.

```pseudo | How a message about an opaque type begins, p is its package. And whether a t holds a value of the opaque type o as what it is.
closed(t, p):
    if iterated(t) /= none:
        return say("only a generator", t)
    return say("only its package", t, p)

asItIs(t, o):
    u <- under(t)
    return u is Interface or u is Union
        and any(identical(m, o)
            for m in u.members)
```

{{check operands-says}}
| In `ask` | What the checker says |
| --- | --- |
| `val z: Iterator<int> = xs; _ = z;` | accepted |
| `val z: Iterator<string> = xs; _ = z;` | `Iterator<string> is opaque: a generator makes one (a function returning Iterator<string> whose body yields), so a List<int> can't become one in declaration` |
| `val z: Iterator<int> = 3; _ = z;` | `Iterator<int> is opaque: a generator makes one (a function returning Iterator<int> whose body yields), so the constant 3 can't become one here` |
| `val z: any = xs.iter(); _ = z;` | accepted |

## Why the types stay on record

The checker could replace the type of `n` by `any` when it finds the conversion. Then the later stage would see an `any` that is made from nothing, and would have to find out what it was. With the note beside the type, both ends are known. It also keeps the table true to the program: the type of a node is what the expression is, and the conversion belongs to the place.

The conversion could be made without a note, by comparing the two types again. The back end [[does so for ordinary conversions => 3.35]]. But that a list becomes an iterator, or an enum is put into new memory, is a rule of the language, and one place should know it.
