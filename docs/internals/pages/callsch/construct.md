title: Making a value of a type
tab: Making a value
chapter: 2.11
place: 3
need: Required. Spreads and what is said of open and opaque types can come later.
search: What the Gloss checker does with T(...): a struct by its fields in order or by name, a spread of another struct, a generic struct whose type arguments come from the fields, an enum, a channel, a zero value, and when it is a conversion. With the pseudocode and the messages.

```gloss-part
Point(1, 2)          // the fields in order
Point(y: 2)          // some of them by name, the others are 0
Point(...p, x: 1)    // the fields of p, and another x
Point()              // all 0
Place(p)             // a value of the same fields: a conversion
Box(1)               // Box<int>, as the field says
```

If the callee of a call is a type, the call makes a value of it. The parentheses hold the parts of the value or a value to convert, and the type says which. This page has the making, and [the next](converting.md) the conversions.

```pseudo | T(...), where t is the type T.
construct(e, t):
    p <- opaqueIn(t)
    if p /= none:
        error(e, "constructed",
            closed(t, p))
        lookAll(e.args)
        return value(t)
    u <- under(t)
    n <- len(e.args)
    if u is Struct and openArgs(t):
        return structOfArgs(e, t, u)
    if u is Struct:
        if any(a.label /= none
                or spreads(a.value)
                for a in e.args):
            return byFields(e, t, u)
        if n = 0: return zeroOf(e, t)
        if n = 1 and (len(u.fields) /= 1
                or alike(e.args[0], u)):
            return conversion(e, t)
        return inFieldOrder(e, t, u)
    if u is Enum and n /= 1:
        if n = 0 and defaulted(e, t):
            return value(t)
        if n = 0:
            error(e, "no default variant",
                local(t))
        else:
            error(e, "enum as a call",
                local(t))
            lookAll(e.args)
        return invalid()
    if u is Chan and t is Named:
        for a in e.args:
            if a.value is SpreadExpr:
                noDots(a)
            else if a.value /= none:
                position(a.value)
            else:
                give(a, basic(Int),
                    "argument", [])
        if n > 1:
            error(e, "one size", n)
        return value(t)
    if n = 1: return conversion(e, t)
    if t is Alias and t.tparams /= []:
        error(e, "collection alone",
            t.name, listed(t))
        lookAll(e.args)
        return invalid()
    if n = 0: return zeroOf(e, t)
    lookAll(e.args)
    return error(e, "one value", t)

openArgs(t):
    return t is Named
        and t.tparams /= []
        and t.targs = []

listed(t):
    if t = universe("Array").typ:
        return "T, N"
    x <- ""
    for p in t.tparams:
        if x /= "": x <- x + ", "
        x <- x + p.name
    return x
```

A variant of an enum is made by [its own name](calls.md), and `Shape()` can only mean the variant that is marked `@default`. What stands in `sync.Channel<int>(1)` is how many values may wait in the channel. The number may be called anything, as `buffer: 1`.

`List`, `Map` and `Array` alone are no types, and `List()` asks for the type arguments. `defaulted(e, t)` is true for a type that is declared with `@default(value)`, and for an enum with a default variant.

{{check callsch-says}}
| In a function | What the checker says |
| --- | --- |
| `_ = Shape();` | `Shape has no default variant: construct one of its variants, or mark one @default` |
| `_ = Shape(1, 2);` | `cannot construct enum Shape: construct one of its variants` |
| `_ = Shape(1);` | `cannot convert untyped int to Shape` |
| `_ = List();` | `List needs type arguments: List<T>` |
| `_ = int(1, 2);` | `conversion to int takes one value` |
| `_ = int();` | accepted |
| `_ = (*int)();` | `*int has no zero value: a pointer points to something, &x` |

## Fields by name

```pseudo | One argument at least has a name or is a spread.
byFields(e, t, u):
    ns <- [label(a) for a in e.args]
    froms <- []
    for i from 0 to len(ns) - 1:
        a <- e.args[i]
        f <- fieldNamed(u, ns[i])
        s <- none
        if spreads(a.value)
                and a.label = none:
            s <- spreadArg(a, t, u, ns,
                i)
        else if f /= none:
            if ns[i] in ns[:i]:
                error(a, "field twice",
                    ns[i])
            respelled(a.label, f)
            ours(a, f, t)
            give(a, f.typ, "argument", [])
        else:
            if a.label = none:
                error(a, "field unnamed",
                    t)
            else:
                error(a, "no field", t,
                    ns[i])
            look(a, none)
        append s to froms
    places <- []
    for i from 0 to len(ns) - 1:
        append i to places
    for f in u.fields:
        if not any(brings(e.args[k],
                ns[k], froms[k], u, f)
                for k in places):
            leftOut(e, t, f)
    return value(t)

brings(a, name, s, u, f):
    if spreads(a.value)
            and a.label = none:
        return s = none or fieldNamed(s,
            f.name) /= none
    return name /= ""
        and fieldNamed(u, name) = f

spreadArg(a, t, u, ns, i):
    v <- a.value
    x <- peek(v, t)
    if x = none or x = basic(Invalid)
            or fieldsIn(x):
        return spreadFields(a, t, u, ns,
            i)
    error(v, "spread no struct", v.value,
        operand(valued(v, t)), local(t))
    return none

fieldsIn(t):
    u <- under(t)
    if u is Pointer: u <- under(u.elem)
    return u is Struct
```

[`spreadFields`](../operands/literals.md#a-struct), `leftOut`, `ours` and `label` are those of the object literals `{x: 1}`, which follow the same rules. `ours` refuses a private field of another package. `fieldNamed` finds a field in [[another spelling => 2.5]] too, and `respelled` then says how it is written.

A field may be left out. It gets the value of its declaration, `act: fn(int) int = x => x`, or [[its zero value => 2.3]]. `leftOut` looks for a field that has neither, as a pointer has no zero value, and an opaque type of another package none that the package made. The value itself is written by [[a later stage => 3.5]]. A spread brings the fields that its struct has, and `brings` asks for the others: a `Point` spread into a `Held` leaves its pointer out.

{{check callsch-says}}
| In a function | What the checker says |
| --- | --- |
| `_ = Point(x: 1);` | accepted |
| `_ = Point(x: 1, 2);` | `Point's fields are given all in order or all by name: write this one by name` |
| `_ = Point(x: 1, z: 2);` | `Point has no field z` |
| `_ = Point(...spot, x: 1);` | accepted |
| `_ = Held(n: 1);` | `missing field at: *int has no zero value` |

## Fields in order

```pseudo | All fields, or none. And whether one argument is a value to convert.
inFieldOrder(e, t, u):
    n <- len(e.args)
    m <- len(u.fields)
    if n /= m:
        for i from 0 to n - 1:
            h <- none
            if i < m: h <- u.fields[i].typ
            look(e.args[i], h)
        if n > m:
            return error(e,
                "too many values given",
                t, m)
        return error(e,
            "too few values given", t, m)
    if mayGrow(t):
        error(e, "open, in order", t,
            u.fields[0].name)
    for i from 0 to n - 1:
        a <- e.args[i]
        ours(a, u.fields[i], t)
        if a.value is SpreadExpr:
            noDots(a)
        else:
            give(a, u.fields[i].typ,
                "argument", [])
    return value(t)

noDots(a):
    look(a, none)
    error(a, "dots nowhere", a)

alike(a, u):
    x <- peek(a.value, none)
    return x /= none
        and sameButTags(under(x), u)
        and assignable(x,
            u.fields[0].typ) /= ok

zeroOf(e, t):
    if param(t) or measured(e)
            or defaulted(e, t):
        return value(t)
    u <- under(t)
    if u is Union and not u.hasNil:
        error(e, "no zero, union",
            local(t))
    else if u is Struct:
        bare <- first(f for f in u.fields
            if noZero(t)
            and ownLack(t, f))
        if bare /= none:
            error(e, "no zero, struct",
                lacking(t,
                    zeroPart(bare.typ)))
        else:
            for f in u.fields:
                leftOut(e, t, f)
    else if noZero(t):
        how <- "no zero of a type"
        if u is Pointer:
            how <- "no zero of a pointer"
        error(e, how, noValue(t))
    return value(t)

ownLack(t, f):
    return noZero(f.typ)
        and opaqueIn(zeroPart(f.typ))
            = none
        and not hasDefault(t, f)
```

With one argument for several fields the call is a conversion: `Place(p)`. With as many arguments as fields it is a construction. For a struct of one field the two meet. `Single(one)` can mean a `Single` whose field is `one`, or `one` as a `Single`. No field takes a list apart, so `Single(n...)` is refused. `alike` decides for the second if the value has the same fields and does not fit the field itself.

A struct that another package has marked `@open` may get more fields in its next version. In order they would then be too few, so `mayGrow` makes names necessary.

`T()` leaves out all fields. For the first one that has nothing to stand for it the message is about the whole struct, unless what is missing is a value that only another package makes: then each field is named, as by `leftOut`. Both ask `noZero` about the struct first. A struct that std declares may hold a pointer and have a zero value all the same, `text.Builder()`, and asking its fields one by one would refuse it.

`measured(e)` is true inside `unsafe.sizeof` and its like, where a value is asked for its type alone and never made.

{{check callsch-says}}
| In a function | What the checker says |
| --- | --- |
| `_ = Point(1, 2, 3);` | `too many values in Point(...): it has 2 fields` |
| `_ = Pen(1, None);` | `Pen(...) needs all 3 fields in order, or labels` |
| `_ = Point(n);` | `cannot convert int to Point` |
| `_ = Place(p);` | accepted |
| `_ = Held();` | `Held has no zero value (it holds a pointer): construct it with its fields' values` |

## Type arguments from the fields

```pseudo | A generic struct without type arguments: Box(1).
structOfArgs(e, t, u):
    ps <- []
    m <- []
    whole <- true
    for i from 0 to len(e.args) - 1:
        a <- e.args[i]
        f <- none
        if a.label /= none:
            f <- fieldNamed(u,
                code(a.label))
        else if i < len(u.fields):
            f <- u.fields[i]
        if f = none
                or spreads(a.value):
            whole <- false
        else:
            q <- [a.value, f.typ,
                typeOfArg(a)]
            append q to ps
    if whole:
        learnAll(Signature(
            tparams: t.tparams,
            params: [], results: [],
            variadic: false,
            given: none), ps, m, none)
        if all(found(m, p) /= none
                for p in t.tparams):
            args <- [found(m, p)
                for p in t.tparams]
            if any(names(a,
                    basic(Invalid))
                    for a in args):
                lookAll(e.args)
                return invalid()
            verify(e, t.tparams, args,
                none)
            return construct(e,
                instance(t, args))
    error(e, "type arguments of", t.name)
    lookAll(e.args)
    return invalid()
```

The fields are taken for the parameters of a function that has the struct's type parameters. [`learnAll`](inference.md#learning) finds the arguments as it does for a call, and then the call is looked at again with the full type. The type that is expected of the whole plays no part: `val z: Box<f64> = Box(1)` is refused, since `Box(1)` is a `Box<int>`. A spread says nothing of the type, for the struct may be another one with some fields of the same names.

{{check callsch-says}}
| In a function | What the checker says |
| --- | --- |
| `_ = Two(b: 1, a: "a");` | accepted |
| `_ = Two(b: 1);` | `cannot infer the type arguments of Two: write them, Two<...>(...)` |
| `_ = Box(...box);` | `cannot infer the type arguments of Box: write them, Box<...>(...)` |
| `val z: Box<f64> = Box(1); _ = z;` | `cannot use Box(1) (value of type Box<int>) as Box<f64> value in declaration` |

Methods and other fields could be given their types from this step on, but nothing else is noted here: the node of the call gets the type `Two<string, int>`, and that is all that a later stage needs.
