```pseudo
conversion(e, t):
    a <- e.args[0]
    v <- a.value
    if a.label /= none
            and t /= basic(Invalid):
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
        if t.name = "Array":
            return error(e,
                "collection alone",
                t.name, listed(t))
        what <- "list"
        if t.name = "Map": what <- "map"
        return error(e, "no wrapping",
            t.name, v, what)
    if t is Array and t.len < 0:
        t <- Array(elem: t.elem,
            len: lengthFor(v))
    if openArgs(t):
        x <- valued(v, none)
        m <- []
        unify(under(t), under(x.type), m)
        args <- [found(m, p) ?? p
            for p in t.tparams]
        instanceAt(e, args)
        verify(e, t.tparams, args, none)
        t <- instance(t, args)
    else if v is MatchExpr or StmtExpr:
        x <- valued(v, none)
    else:
        x <- valued(v, t)
    return converted(x, t, e, v)
```

```pseudo
converted(x, t, e, v):
    bad <- basic(Invalid)
    if x.mode = Invalid
            or x.type = bad or t = bad:
        return value(t)
    if not identical(x.type, t):
        p <- opaqueIn(x.type)
        if p /= none:
            error(e, "opaque converted",
                closed(x.type, p), t)
            return value(t)
        p <- opaqueIn(t)
        if p /= none:
            error(e, "into opaque",
                closed(t, p))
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
            and not raw(t)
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

```pseudo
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
    if identical(u, w): return true
    if sameEnum(unalias(f), unalias(t)):
        return sameVariants(u, w)
    if kindIn(f, numbers())
            and kindIn(t, numbers()):
        return true
    if kindIn(t, texts()):
        return kindIn(f, integers())
            or letters(u) or raws(f, t)
    if kindIn(f, texts()):
        return letters(w)
    if u is Pointer and w is Pointer:
        return identical(under(u.elem),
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

```pseudo
convertedTo(x, t, at):
    v <- x.const
    bs <- basicsOf(t)
    if v = none or bs = []
            or kindIn(t, [UnsafePointer]):
        return value(t)
    f <- formOf(v)
    if bs[0].kind = String
            and f = Whole:
        return constant(t, letter(v))
    for b in bs:
        why <- fits(v, b)
        if f in [Whole, Fraction]
                and why /= ok:
            if why /= "truncated":
                why <- "overflows "
                    + text(t)
            error(at, "constant does not "
                + "convert", v, t, why)
            return value(t)
    return constant(t, v)
```

```pseudo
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
