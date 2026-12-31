title: Conversions
tab: Checking conversions
chapter: 2.11
place: 4
need: Required are numbers, names of the same type and strings. The rest can come later.
search: What the Gloss checker does with T(x): which expected type the value gets, which types convert, opaque types, constants that must fit, what needs an unsafe block, and transmute. With the pseudocode, and a link to the matrix of all conversions.

A number does not become another kind of number by itself. `r + n` is refused for an `f64` and an `int`, and the program has to say `r + f64(n)`. The checker's part of it is small: may this be, and is the result still a constant? What the bits become is [[a matter of the back end => 3.35]].

[The matrix of conversions](../ref/conversions.md) shows the answers for all pairs of types, with what the values become. This page has the rules that they come from.

```pseudo | T(x) with one argument, where t is T.
conversion(e, t):
    a <- e.args[0]
    v <- a.value
    if a.label /= none:
        if v = none:
            return error(a.label,
                "conversion of a name",
                local(t), a.label)
        valued(v, none)
        return error(a,
            "conversion with a name",
            a.label)
    if v is SpreadExpr:
        valued(v.value, none)
        return error(v,
            "conversion of a spread",
            v.value, local(t))
    if t is Alias and t.tparams /= []:
        valued(v, none)
        what <- everyOne(t)
        if what = none:
            return error(e,
                "collection alone",
                t.name, listed(t))
        return error(e, "no wrapping",
            t.name, v, what)
    if t is Array and t.len < 0:
        t <- Array(elem: t.elem,
            len: lengthFor(v))
    if openArgs(t):
        x <- valued(v, none)
        if x.mode = Invalid:
            return invalid()
        m <- []
        unify(under(t), under(x.type), m)
        if any(found(m, p) = none
                for p in t.tparams):
            return error(e,
                "type arguments of",
                t.name)
        args <- [found(m, p)
            for p in t.tparams]
        instanceAt(e, args)
        verify(e, t.tparams, args, none)
        t <- instance(t, args)
    else if v is MatchExpr or StmtExpr:
        x <- valued(v, none)
    else:
        x <- valued(v, t)
    return converted(x, t, e, v)

everyOne(t):
    if t = universe("List").typ:
        return "list"
    if t = universe("Map").typ:
        return "map"
    return none
```

The value is looked at with the type `T` expected, so that `List<f64>([1, 2])` and `(?int)(None)` find their types. There is one exception. `i64(match n { 1 => a, _ => b })` gives nothing to its arms, which may all be `int`, and converts what comes out. The same goes for an `if` or a block that gives a value.

`Array<int, _>([1, 2, 3])` takes its length from the literal. [[2.7]] allows the `_` in this place only and gives a length below 0 for it. `lengthFor` counts the elements of a list; for an object with positions, `{0: a, 4: b}`, it is one more than the highest.

For a generic type without its arguments, `Row(xs)` with `type Row<T any> List<T>`, they are found by matching what is under both types with [`unify`](inference.md#matching-two-types). If one is not found, the type has to be written. For a generic alias, `type Pairs<T any> = List<(T, T)>`, they always have to be. `List` and `Map` are such aliases too. To convert a list to a list is of no use, and `everyOne` picks the message that says so.

```pseudo | The value x becomes a t. e is the call, v the argument.
converted(x, t, e, v):
    bad <- basic(Invalid)
    if x.mode = Invalid
            or x.type = bad or t = bad:
        return value(t)
    p <- opaqueIn(x.type)
    if p /= none and not asItIs(t,
            x.type):
        error(e, "opaque converted",
            closed(x.type, p), t)
        return value(t)
    if x.type is Signature
            and x.type.tparams /= []
            and under(t) is Interface:
        fit(x, t, v, "conversion")
        return value(t)
    if not converts(x.type, t):
        error(e, "cannot convert", x.type,
            t)
        return value(t)
    throughRaw(e, x.type, t)
    return convertedTo(x, t, e)

throughRaw(e, f, t):
    if raw(f) and (under(t) is Pointer
            or optionPointer(t) /= none):
        unsafely(e, "converting a rawptr "
            + "to a pointer")
    else if kindIn(f, [Uintptr])
            and raw(t):
        unsafely(e, "converting a "
            + "uintptr to a rawptr")

raw(t):
    return kindIn(t, [UnsafePointer])
```

An opaque `t` does not come here, for [`construct`](construct.md) has refused it. An opaque value converts to an interface, and to a union that has its type, since [`asItIs`](../operands/fitting.md#opaque-types) says that nothing is learnt of it there. It converts to nothing else. A generic function has no single type to convert.

{{check callsch-says}}
| In a function | What the checker says |
| --- | --- |
| `_ = int(x: n);` | `a conversion takes one value, without a name: take out x:` |
| `_ = int(:n);` | `a conversion takes one value, without a name: write int(n)` |
| `_ = int(...n);` | `...n in a conversion to int, which takes one value: take out the ...` |
| `_ = List(xs);` | `write xs, not List(xs): every list has List's methods` |
| `_ = List<int>(xs.iter());` | `Iterator<int> is opaque: a generator makes one (a function returning Iterator<int> whose body yields), so it can't be converted to List<int> here` |
| `_ = bool(n);` | `cannot convert int to bool` |
| `_ = (*int)(rawptr(q));` | `converting a rawptr to a pointer must be inside an unsafe { } block` |
| `_ = int(match n { 1 => 1.5, _ => 2.5 });` | accepted |

## Which types convert

```pseudo | Whether a value of the type f can be made a t.
converts(f, t):
    if assignable(f, t) = ok: return true
    if param(f):
        ms <- members(
            unalias(f).constraint)
        return ms /= [] and all(
            converts(m, t) for m in ms)
    if param(t):
        ms <- members(
            unalias(t).constraint)
        return ms /= [] and all(
            converts(f, m) for m in ms)
    u <- under(f)
    w <- under(t)
    if sameButTags(u, w): return true
    if sameEnum(unalias(f), unalias(t)):
        return sameVariants(u, w)
    if kindIn(f, numbers())
            and kindIn(t, numbers()):
        return true
    if kindIn(t, texts()):
        return kindIn(f, integers())
            or letters(u)
    if kindIn(f, texts()):
        return letters(w)
    if u is Pointer and w is Pointer:
        return sameButTags(under(u.elem),
            under(w.elem))
    if u is Slice:
        if w is Pointer:
            w <- under(w.elem)
        return w is Array and identical(
            w.elem, u.elem)
    return raws(f, t) or raws(t, f)

sameEnum(a, b):
    return a is Named and b is Named
        and (a.origin ?? a)
            = (b.origin ?? b)
        and under(a) is Enum

sameVariants(a, b):
    for i from 0 to len(a.variants) - 1:
        fs <- a.variants[i].fields
        gs <- b.variants[i].fields
        for j from 0 to len(fs) - 1:
            if not identical(fs[j].typ,
                    gs[j].typ):
                return false
    return true

letters(u):
    return u is Slice
        and kindIn(u.elem, [U8, I32])

raws(p, t):
    return raw(p) and (under(t)
            is Pointer
        or kindIn(t, [Uintptr])
        or optionPointer(t) /= none)
```

The order matters for type parameters alone. `assignable` stands before them, so that a `T` converts to a `T` even if it may be anything. Every type that the parameter allows has to convert, and one that allows any type converts to nothing else. That is what `ms /= []` is for: `all` of an empty list would be true.

`sameButTags` is `identical`, but that the fields of two structs without a name may have other [tags](../relations/identical.md#fields-and-methods).

Two instances of one generic enum convert if the type arguments make no difference to what the variants hold. `Phase<Shut>` and `Phase<Open>` can be such, where the argument is only a mark for the checker.

## Constants

```pseudo | The operand of the result, with its constant if there is one.
convertedTo(x, t, at):
    v <- x.const
    bs <- basicsOf(t)
    if v = none or bs = []
            or kindIn(t, [UnsafePointer]):
        return value(t)
    f <- formOf(v)
    if param(t):
        b <- first(b for b in bs
            if f in [Whole, Fraction]
            and kindIn(b, numbers())
            and fits(v, b) /= ok)
        if b = none: return value(t)
        why <- "overflows " + text(b)
        if fits(v, b) = "truncated":
            why <- "is no whole number"
        error(at, "constant for a "
            + "parameter", v, t, b, why)
        return value(t)
    if bs[0].kind = String
            and f = Whole:
        return constant(t, letter(v))
    why <- fits(v, bs[0])
    if f in [Whole, Fraction]
            and kindIn(t, numbers())
            and why /= ok:
        if why /= "truncated":
            why <- "overflows " + text(t)
        error(at, "constant does not "
            + "convert", v, t, why)
        return value(t)
    return constant(t, v)
```

`u8(3)` is a constant again, and may be used where one is needed. It has to be a value of the type: a constant is not cut off or rounded to a whole number, as a variable is. `letter(v)` is the string with the one character of that number. A number that is no character gives the character `\uFFFD`.

For a type parameter the constant has to fit every type that it may be. The result is no constant, for each instance has a value of its own: `T(7) / T(2)` is 3 for an `int` and 3.5 for an `f64`.

{{check callsch-gives}}
| Expression | Expected | Mode | Type | Value |
| --- | --- | --- | --- | --- |
| `u8(3)` | nothing | `Constant` | `u8` | `3` |
| `string(65)` | nothing | `Constant` | `string` | `"A"` |
| `any(1)` | nothing | `Value` | `any` | |
| `N(1)` | nothing | `Value` | `N` | |
| `f64(n)` | nothing | `Value` | `f64` | |
| `List<u8>("ab")` | nothing | `Value` | `List<u8>` | |

{{check callsch-says}}
| In a function | What the checker says |
| --- | --- |
| `_ = u8(300);` | `cannot convert 300 to u8: overflows u8` |
| `_ = int(2.5);` | `cannot convert 2.5 to int: truncated` |
| `_ = int(2.0);` | accepted |
| `_ = N(1.5);` | `cannot convert 1.5 to N: N may be int, and 1.5 is no whole number` |
| `_ = N("a");` | `cannot convert untyped string to N` |

## transmute

```pseudo | transmute(T) x: the same bits, read as a T.
bits(e):
    t <- typeOf(e.typ)
    x <- valued(e.value, none)
    if x.mode = Invalid: return value(t)
    f <- noNil(settled(x, e.value),
        e.value)
    if f = basic(Invalid)
            or t = basic(Invalid):
        return value(t)
    for u in [f, t]:
        if holdsPointer(u):
            how <- "is or holds"
            if param(u):
                how <- "may be a type "
                    + "that holds"
            error(e, "bits of a pointer",
                local(u), how)
            return value(t)
        if bitSize(u) = none:
            error(e, "size not known",
                local(u))
            return value(t)
    if bitSize(f) /= bitSize(t):
        error(e, "two sizes", local(f),
            bitSize(f), local(t),
            bitSize(t))
    return value(t)

bitSize(t):
    if not param(t): return sizeOf(t)
    ns <- [bitSize(m) for m in members(
        unalias(t).constraint)]
    if ns = [] or any(n /= ns[0]
            for n in ns):
        return none
    return ns[0]

holdsPointer(t):
    u <- under(t)
    if param(t):
        ms <- members(
            unalias(t).constraint)
        return ms = [] or any(
            holdsPointer(m) for m in ms)
    if u is Basic:
        return u.kind in [String,
            UnsafePointer]
    if u is Array:
        return holdsPointer(u.elem)
    if u is Struct:
        return any(holdsPointer(f.typ)
            for f in u.fields)
    if u is Tuple:
        return any(holdsPointer(t)
            for t in u.elems)
    if u is Union:
        return any(holdsPointer(t)
            for t in u.members)
    if u is Enum:
        return any(v.boxed or any(
                holdsPointer(f.typ)
                for f in v.fields)
            for v in u.variants)
    return true
```

It is a node of its own, a `CastExpr`. Both types have to have one size, and neither may hold a pointer, since the [[garbage collector => 8.18]] finds pointers by their types. An untyped constant gets its default type first. `sizeOf(t)` is [[the size of a value => 3.14]], and `none` where the checker does not know it: for an enum, a union, and a type parameter. For a parameter whose types all have one size `bitSize` knows better.

{{check callsch-says}}
| In a function | What the checker says |
| --- | --- |
| `_ = transmute(u64) r;` | accepted |
| `_ = transmute(u32) r;` | `transmute needs two types of one size: f64 has 8 bytes, and u32 4` |
| `_ = transmute(u64) q;` | `transmute reads the bits of a value that holds no pointer, and *int is or holds one` |
| `_ = transmute(u64) s;` | `transmute needs two types of one size, and the size of Shape is not known here` |

## Why so

Conversion could have been a part of `assignable`, with a flag for "written by hand". Two relations are clearer. The one says what may happen without a word in the program, and is asked at every assignment; the other is asked in one place. `converts` begins with `assignable`, so nothing that is allowed silently is refused when it is written.
