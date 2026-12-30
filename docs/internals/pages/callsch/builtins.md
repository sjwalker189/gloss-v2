```pseudo
builtin(e, name, hint):
    as <- e.args
    least, most <- arity(name)
    if len(as) < least or most /= none
            and len(as) > most:
        lookAll(e)
        want <- text(least)
        if most = none:
            want <- "at least " + want
        else if most /= least:
            want <- want + " to "
                + text(most)
        how <- "not enough"
        if len(as) >= least:
            how <- "too many"
        return error(e, "arity", how,
            called(name), len(as), want)
    a <- first(a for a in as
        if a.label /= none)
    if a /= none:
        error(a.label, "no names here",
            name)
        operands(as, none)
        return invalid()
    if name in ["append", "make",
            "delete"]:
        return onCollection(e, name, hint)
    if name in unsafeNames():
        return ofUnsafe(e, name)
    if name = "new": return newOf(e)
    if name = "matches":
        return matches(e)
    h <- none
    if name in ["min", "max", "clone",
            "echo"]:
        h <- hint
    xs <- operands(as, h)
    good <- takes(name, as, xs)
    if name in ["panic", "print",
            "println", "clear", "close"]:
        return nothingBack()
    if not good: return invalid()
    if name in ["len", "cap"]:
        return lengthOf(name, xs[0])
    if name in ["min", "max"]:
        return extreme(name, xs)
    if name = "copy":
        return value(basic(Int))
    if name = "inspect":
        return value(basic(String))
    if name = "recover":
        return value(universe("any").typ)
    if name = "typeof":
        if e.parent is not MatchExpr:
            error(e, "typeof as a value")
        return value(universe("any").typ)
    if name in ["complex", "real",
            "imag"]:
        return ofComplex(name, xs[0].type)
    if xs = []: return nothingBack()
    return value(xs[0].type)

operands(as, h):
    return [valued(a.value, h)
        for a in as if a.value /= none]

nothingBack():
    return Operand(mode: NoValue,
        type: basic(Invalid))
```

```pseudo
arity(name):
    if name in ["append", "min", "max"]:
        return 1, none
    if name = "make": return 1, 3
    if name in ["print", "println",
            "echo"]:
        return 0, none
    if name = "recover": return 0, 0
    if name in ["delete", "copy",
            "matches", "complex", "add",
            "slice", "string"]:
        return 2, 2
    return 1, 1

called(name):
    if name in unsafeNames():
        return "unsafe." + name
    return name

unsafeNames():
    return ["sizeof", "alignof",
        "offsetof", "add", "slice",
        "string", "stringData",
        "sliceData"]
```

```pseudo
takes(name, as, xs):
    loose <- not shrunk
        or name in ["print", "println"]
        and goNamedPath(current.path)
    if loose or any(x.mode = Invalid
            or x.type = basic(Invalid)
            for x in xs):
        return true
    for i from 0 to len(xs) - 1:
        t <- xs[i].type
        what <- wanted(name, i)
        fitting <- true
        if name in ["print", "println"]:
            t <- noNil(settled(xs[i],
                as[i]), as[i])
            if t = basic(Invalid):
                return false
            fitting <- printable(xs[i].type)
        else if name in ["min", "max"]:
            fitting <- kindIn(t, ordered())
        else if name = "copy" and i = 1:
            d <- coreOf(xs[0].type)
            fitting <- copies(t, d.elem)
            what <- "a list of "
                + local(d.elem)
                + " to copy from"
        else if what /= none:
            fitting <- all(form(m)
                in forms(name)
                for m in oneOf(t))
                and oneOf(t) /= []
        if not fitting:
            error(as[i], "not taken", name,
                what, as[i], operand(xs[i]
                ))
            return false
    if name in ["min", "max"]:
        return oneType(name, as, xs)
    return true

oneOf(t):
    if not param(t): return [t]
    return members(unalias(t).constraint)

form(t):
    u <- under(t)
    if u is Pointer
            and under(u.elem) is Array:
        u <- under(u.elem)
    if u is Slice: return "list"
    if u is Array: return "array"
    if u is MapType: return "map"
    if u is Chan: return "channel"
    if kindIn(t, texts()): return "text"
    return ""

copies(t, elem):
    return oneOf(t) /= [] and all(
        kindIn(m, texts())
            and identical(elem, basic(U8))
        or under(m) is Slice
            and identical(under(m).elem,
                elem)
        for m in oneOf(t))

printable(t):
    if param(t):
        return oneOf(t) /= [] and all(
            printable(m)
            for m in oneOf(t))
    return under(t) is not Tuple, Array,
        Struct, Enum or Union

ordered():
    return integers() + texts()
        + [F32, F64, UntypedFloat]
```

```pseudo
wanted(name, i):
    if name in ["print", "println"]:
        return "numbers, strings, bools, "
            + "and what is written as a "
            + "pointer (fmt.println "
            + "writes any value)"
    if name in ["min", "max"]:
        return "numbers or strings"
    if i > 0: return none
    if name = "len":
        return "a string, a list, an "
            + "array or a map"
    if name = "cap":
        return "a list or an array"
    if name = "append":
        return "a list to add to"
    if name = "clear":
        return "a list or a map"
    if name = "delete":
        return "a map and a key of it"
    if name = "copy":
        return "a list to copy into"
    if name = "close": return "a channel"
    return none

forms(name):
    if name = "len":
        return ["text", "list", "array",
            "map", "channel"]
    if name = "cap":
        return ["list", "array",
            "channel"]
    if name = "clear":
        return ["list", "map"]
    if name = "delete": return ["map"]
    if name = "close":
        return ["channel"]
    return ["list"]
```

```pseudo
lengthOf(name, x):
    u <- under(x.type)
    if u is Pointer: u <- under(u.elem)
    if u is Array and u.lenOf = none:
        return constant(basic(Int),
            asConst(u.len))
    if name = "len" and x.const /= none
            and kindIn(x.type, texts()):
        return constant(basic(Int),
            asConst(len(textIn(x.const))))
    return value(basic(Int))

oneType(name, as, xs):
    t <- first(x.type for x in xs
        if not untyped(x.type))
    for i from 0 to len(xs) - 1:
        x <- xs[i]
        if t /= none and untyped(x.type):
            fit(x, t, as[i],
                "argument to " + name)
        else if t /= none:
            if not identical(x.type, t):
                error(as[i],
                    "mismatched in a call",
                    local(t),
                    local(x.type), name)
                return false
        else if kindIn(x.type, texts())
                /= kindIn(xs[0].type,
                    texts()):
            error(as[i],
                "mismatched in a call",
                xs[0].type, x.type, name)
            return false
    return true

extreme(name, xs):
    t <- first(x.type for x in xs
        if not untyped(x.type))
    if t /= none: return value(t)
    t <- xs[0].type
    best <- xs[0].const
    for x in xs:
        t <- later(t, x.type)
        if best /= none
                and x.const /= none:
            if name = "min"
                    and less(x.const, best)
                    or name = "max"
                    and less(best,
                        x.const):
                best <- x.const
        else:
            best <- none
    if best = none:
        return value(default(t))
    return constant(t, best)
```

```pseudo
onCollection(e, name, hint):
    as <- e.args
    if name = "make": return made(e)
    h <- none
    if name = "append": h <- hint
    x <- valued(as[0].value, h)
    u <- coreOf(x.type)
    good <- takes(name, as[:1], [x])
    for i from 1 to len(as) - 1:
        v <- as[i].value
        if name = "delete":
            k <- none
            if u is MapType: k <- u.key
            y <- valued(v, k)
            if k /= none and shrunk:
                fit(y, k, v,
                    "argument to delete")
        else:
            elem <- none
            if u is Slice: elem <- u.elem
            appended(e, v, elem)
    if name = "delete":
        return nothingBack()
    if not good: return invalid()
    return value(x.type)

appended(e, v, elem):
    if not spreads(v)
            and not dots(e):
        y <- valued(v, elem)
        if elem /= none:
            fit(y, elem, v,
                "append element")
        return none
    y <- valued(v, none)
    if elem = none: return none
    if y.type = basic(UntypedNil):
        error(v, "nil appended")
    else if not kindIn(y.type, texts())
            and not byteTexts(y.type)
            or not identical(elem,
                basic(U8)):
        fit(y, Slice(elem: elem), v,
            "append")
```

```pseudo
made(e):
    as <- e.args
    x <- expr(as[0].value, none)
    t <- x.type
    u <- coreOf(t)
    for i from 1 to len(as) - 1:
        v <- as[i].value
        position(v)
        c <- constAt(v)
        if c /= none and formOf(c)
                in [Whole, Fraction]
                and negative(c):
            error(v, "below zero", v)
        if i = 1 and u is Slice
                and noZero(u.elem)
                and code(v) /= "0":
            error(e, "elements of nothing",
                e, u.elem, t)
    if not shrunk
            or t = basic(Invalid):
        return value(t)
    if x.mode /= TypeExpr
            or oneOf(t) = []
            or not all(under(m) is Slice,
                MapType or Chan
                for m in oneOf(t)):
        return error(e, "nothing to make",
            as[0])
    lists <- all(under(m) is Slice
        for m in oneOf(t))
    if lists and len(as) = 1:
        return error(e, "no length", e,
            local(t))
    if not lists and len(as) = 3:
        return error(e, "no capacity")
    return value(t)
```

```pseudo
matches(e):
    x <- valued(e.args[0].value, none)
    t <- default(x.type)
    v <- e.args[1].value
    h <- none
    if t /= basic(Invalid): h <- t
    y <- valued(v, h)
    if contains(code(e.callee), "<any>")
            or y.mode = Invalid
            or y.type = basic(Invalid)
            or t = basic(Invalid):
        return value(basic(Bool))
    if assignable(y.type, t) /= ok:
        error(v, "mismatched in a call",
            local(t), local(y.type),
            "matches")
    else:
        holds(y, t, v,
            "argument to matches")
    return value(basic(Bool))
```

```pseudo
ofUnsafe(e, name):
    as <- e.args
    xs <- operands(as, none)
    if name in ["sizeof", "alignof"]:
        n <- sizeOf(xs[0].type)
        if name = "alignof":
            n <- alignOf(xs[0].type)
        if n = none:
            return value(basic(Uintptr))
        return constant(basic(Uintptr),
            asConst(n))
    if name = "offsetof":
        return offsetIn(e, as[0].value)
    what <- "unsafe." + name
    if name = "add":
        what <- "pointer arithmetic, "
            + "unsafe.add,"
    unsafely(e, what)
    if any(x.mode = Invalid
            or x.type = basic(Invalid)
            for x in xs):
        return backFrom(name, xs[0])
    t <- xs[0].type
    u <- coreOf(t)
    wants <- none
    if name = "add" and not raw(t)
            and u is not Pointer:
        wants <- "a rawptr"
    if name = "slice"
            and u is not Pointer:
        wants <- "a pointer to the first "
            + "element, *T"
    if name = "string" and assignable(t,
            Pointer(elem: basic(U8)))
            /= ok:
        wants <- "a pointer to the first "
            + "byte, *u8"
    if name = "stringData"
            and not kindIn(t, texts()):
        wants <- "a string"
    if name = "sliceData"
            and u is not Slice:
        wants <- "a list"
    i <- 0
    if wants = none and len(xs) = 2
            and not kindIn(xs[1].type,
                integers())
            and not wholeFraction(xs[1]):
        i <- 1
        wants <- "a number of elements"
        if name = "add":
            wants <- "a number of bytes"
    if wants /= none:
        return error(as[i], "not taken",
            "unsafe." + name, wants,
            as[i], operand(xs[i]))
    return backFrom(name, xs[0])

backFrom(name, x):
    u <- coreOf(x.type)
    if name = "string":
        return value(basic(String))
    if name = "stringData":
        return value(Pointer(
            elem: basic(U8)))
    if name = "slice" and u is Pointer:
        return value(Slice(elem: u.elem))
    if name = "sliceData" and u is Slice:
        return value(Pointer(
            elem: u.elem))
    return value(basic(UnsafePointer))

offsetIn(e, v):
    if v is FieldExpr and v.base /= none
            and modeOf(v.base) /= Invalid:
        t <- typed(v.base)
        s <- lookup(t, code(v.field))
        if s is Field:
            n <- offsetOf(t, s.field)
            if n = none:
                return value(
                    basic(Uintptr))
            return constant(
                basic(Uintptr),
                asConst(n))
    if not shrunk:
        return value(basic(Uintptr))
    return error(v, "no field to find", v)
```

```pseudo
newOf(e):
    x <- expr(e.args[0].value, none)
    if x.mode = Invalid: return x
    return value(Pointer(
        elem: default(x.type)))

ofComplex(name, t):
    small <- default(t).kind
        in [F32, Complex64]
    if name = "complex":
        if small:
            return value(basic(Complex64))
        return value(basic(Complex128))
    if small: return value(basic(F32))
    return value(basic(F64))
```
