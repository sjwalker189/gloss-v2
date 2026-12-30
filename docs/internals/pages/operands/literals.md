title: Tuples, lists and objects
tab: Checking literals
chapter: 2.10
place: 4
need: Required.
search: S

```pseudo | One.
tuple(e, hint):
    es <- e.elements
    u <- none
    if hint /= none: u <- under(hint)
    if u is Struct
            and len(u.fields) = len(es):
        for i from 0 to len(es) - 1:
            t <- u.fields[i].typ
            fit(valued(es[i], t), t,
                es[i], "struct value")
        return value(hint)
    want <- []
    if u is Tuple: want <- u.elems
    asWanted <- u is Tuple
        and len(want) = len(es)
    ts <- []
    for i from 0 to len(es) - 1:
        w <- none
        if i < len(want): w <- want[i]
        x <- valued(es[i], w)
        if w /= none and (assignable(
                x.type, w) = ok
                or wholeFraction(x)
                and kindIn(w,
                    integers())):
            if not untyped(x.type):
                changed(es[i], x, w)
            holds(x, w, es[i],
                "tuple element")
            append w to ts
        else:
            asWanted <- false
            append noNil(settled(x,
                es[i]), es[i]) to ts
    if asWanted: return value(hint)
    return value(Tuple(elems: ts))
```

```pseudo | Two.
list(e, hint):
    h <- hint
    if h /= none and under(h) is Union:
        h <- first(m for m
            in under(h).members
            if under(m) is Slice) ?? h
    u <- none
    if h /= none: u <- under(h)
    if u is Slice and not open(u.elem):
        return listOf(e, h, u.elem)
    if u is Array:
        n <- len(e.elements)
        if u.lenOf = none and u.len >= 0
                and n > u.len and shrunk:
            error(e.elements[u.len],
                "too many elements",
                several(n, "element"),
                local(h), u.len)
        return listOf(e, h, u.elem)
    if u is Struct, MapType, Basic
            or Enum:
        if h /= basic(Invalid):
            error(e, "list as another",
                local(h))
        for v in e.elements:
            valued(v, none)
        return invalid()
    return freeList(e)

listOf(e, t, elem):
    for v in e.elements:
        if v is SpreadExpr:
            spreadIn(v.value, elem, t)
        else:
            fit(valued(v, elem), elem, v,
                "list element")
    return value(t)
```

```pseudo | Three.
freeList(e):
    if e.elements = []:
        return error(e, "empty list")
    t <- none
    early <- []
    c <- none
    for v in e.elements:
        s <- none
        if v is SpreadExpr:
            s <- spreadIn(v.value, t,
                none)
        else:
            x <- valued(v, t)
            if x.mode = Invalid: s <- none
            else if t /= none:
                if untyped(x.type):
                    fit(x, t, v,
                        "list element")
            else if not untyped(x.type):
                s <- x.type
            else:
                append [x, v] to early
                if c = none: c <- x.type
                else if agree(c, x.type):
                    c <- later(c, x.type)
                else:
                    error(v, "cannot use",
                        v, operand(x),
                        default(c),
                        "list element")
        if t = none and s /= none:
            t <- s
            for p in early:
                fit(p[0], t, p[1],
                    "list element")
    if t = none:
        t <- noNil(default(
            c ?? basic(Invalid)),
            e.elements[0])
        for p in early:
            settledAs(p[0], t, p[1])
    return value(Slice(elem: t))

agree(a, b):
    return assignable(b, default(a)) = ok
        or assignable(a, default(b)) = ok

spreadIn(v, elem, whole):
    h <- none
    if elem /= none:
        h <- Slice(elem: elem)
    x <- valued(v, h)
    if x.mode = Invalid: return none
    if whole /= none
            and under(whole) is Array:
        error(v, "spread in an array", v,
            local(whole))
        return none
    u <- under(x.type)
    if u is not Slice:
        error(v, "spread of no list", v,
            local(x.type))
        return none
    if elem /= none and not identical(
            u.elem, elem):
        error(v, "spread of others", v,
            local(x.type), local(elem),
            local(u.elem))
        return none
    return u.elem

spread(e, hint):
    x <- valued(e.value, hint)
    p <- e.parent
    if p is ListExpr or YieldStmt:
        return x
    if p is Arg:
        if not p.hasColon: return x
        return error(e, "spread, named",
            e.value)
    if p is EmbeddedExpr:
        if p.parent is Element:
            return error(e,
                "spread of children",
                e.value)
        return error(e,
            "spread of an attribute",
            e.value)
    return error(e, "spread nowhere",
        e.value)
```

```pseudo | Four.
object(e, hint):
    h <- hint
    if h /= none:
        if under(h) is Interface:
            h <- none
        else if under(h) is Union:
            h <- first(m for m
                in under(h).members
                if under(m)
                is MapType or Struct)
    if h = none: return freeMap(e)
    u <- under(h)
    if u is Pointer
            and under(u.elem) is Struct:
        object(e, u.elem)
        return value(h)
    s <- first(n for n in e.entries
        if n.isSpread)
    if u is not Struct and s /= none:
        error(s, "spread in no struct", s,
            local(h))
        for n in e.entries:
            valued(n.value, none)
        return invalid()
    if u is Struct:
        return structOf(e, h, u)
    if u is MapType:
        return mapOf(e, h, u)
    if u is Array or Slice
            and not any(n.key /= none
                and startsWith(
                    code(n.key), '"')
                for n in e.entries):
        return indexedOf(e, h, u.elem)
    if any(n.key /= none
            for n in e.entries):
        return error(e, "map as another",
            local(h))
    return error(e, "struct as another",
        local(h))
```

```pseudo | Five.
structOf(e, t, u):
    names <- [label(n)
        for n in e.entries]
    named <- any(n.isSpread
        or n.label /= none
        for n in e.entries)
    for i from 0 to len(names) - 1:
        n <- e.entries[i]
        if n.isSpread:
            spreadFields(n, t, u, names,
                i)
        else:
            f <- none
            if n.label /= none:
                f <- fieldNamed(u,
                    names[i])
                if f = none:
                    error(n.label,
                        "no such field", t,
                        n.label)
            else:
                if named and shrunk:
                    error(n,
                        "field without a "
                        + "name", n)
                else if i >= len(u.fields)
                        and shrunk:
                    error(n,
                        "too many fields",
                        t, several(len(
                        u.fields),
                        "field"))
                if i < len(u.fields):
                    f <- u.fields[i]
            given(n, f, t)
    return value(t)

several(n, what):
    if n = 1: return "1 " + what
    return text(n) + " " + what + "s"

label(n):
    if n.label = none: return ""
    return code(n.label)

given(n, f, t):
    if f = none:
        valued(n.value, none)
        return none
    ours(n, f, t)
    h <- f.typ
    if h = basic(Invalid): h <- none
    fit(valued(n.value, h), f.typ,
        n.value, "struct value")

ours(at, f, t):
    if f.pkg /= none
            and f.pkg /= current
            and not f.pub
            and not f.embedded
            and f.pkg.gloss
            and not goNamedPath(
                f.pkg.path)
            and not goNamedPath(
                current.path):
        error(at, "private to its package",
            f.name, t, f.pkg.name)

spreadFields(n, t, u, names, i):
    x <- valued(n.value, t)
    if x.mode = Invalid
            or x.type = basic(Invalid):
        return none
    from <- under(x.type)
    if from is Pointer:
        from <- under(from.elem)
    if from is not Struct:
        error(n.value, "spread no struct",
            n.value, operand(x), local(t))
        return none
    for f in u.fields:
        g <- fieldNamed(from, f.name)
        if g /= none and not copied(g, f)
                and f.name not in
                    names[i + 1:]:
            how <- "spread, wrong type"
            if f.name in names[:i]:
                how <- "spread over it"
            error(n, how, f.name,
                local(g.typ),
                local(f.typ))

copied(g, f):
    if identical(g.typ, f.typ)
            or empty(g.typ):
        return true
    return optionPointer(f.typ) = none
        and under(f.typ) is not Union
        and assignable(g.typ, f.typ) = ok
```

```pseudo | Six.
mapOf(e, t, u):
    for n in e.entries:
        if n.key /= none:
            fit(valued(n.key, u.key),
                u.key, n.key, "map key")
        else if n.label /= none
                and not nameIsText(u.key):
            o <- findName(n.label)
            if o = none:
                error(n.label, "undefined",
                    n.label)
            else:
                fit(meant(o), u.key, n,
                    "map key")
        fit(valued(n.value, u.elem),
            u.elem, n.value, "map value")
    return value(t)

nameIsText(key):
    return kindIn(key, texts())
        and not basePath(current.path)

indexedOf(e, t, elem):
    for n in e.entries:
        if n.key /= none:
            position(n.key)
        else if n.label /= none
                and findName(n.label)
                = none:
            error(n.label, "undefined",
                n.label)
        fit(valued(n.value, elem), elem,
            n.value, "list element")
    return value(t)
```

```pseudo | Seven.
freeMap(e):
    if e.entries = []:
        return error(e, "empty map")
    if any(n.key = none
            for n in e.entries):
        for n in e.entries:
            valued(n.value, none)
        if any(n.key /= none
                for n in e.entries):
            return error(e,
                "map of no type")
        return error(e,
            "struct of no type")
    kt <- none
    vt <- none
    ku <- none
    vu <- none
    ks <- []
    vs <- []
    for n in e.entries:
        k <- valued(n.key, kt)
        append [k, n.key] to ks
        if untyped(k.type):
            ku <- later(ku ?? k.type,
                k.type)
        else: kt <- kt ?? k.type
        v <- valued(n.value, vt)
        append [v, n.value] to vs
        if untyped(v.type):
            vu <- later(vu ?? v.type,
                v.type)
        else: vt <- vt ?? v.type
    key <- kt ?? noNil(default(ku
        ?? basic(Invalid)), e)
    elem <- vt ?? noNil(default(vu
        ?? basic(Invalid)), e)
    for p in ks:
        fit(p[0], key, p[1], "map key")
    for p in vs:
        fit(p[0], elem, p[1],
            "map value")
    mapKey(ks[0][1], key)
    return value(MapType(key: key,
        elem: elem))

mapKey(at, key):
    p <- withoutEq(key)
    if key = basic(Invalid)
            or p = none:
        return none
    if not param(p):
        error(at, "no key", key)
        return none
    may <- "a type without =="
    if members(unalias(p).constraint)
            = []:
        may <- "any type"
    if param(key):
        error(at, "T as a key", key, may,
            p)
    else:
        error(at, "part as a key", key, p,
            may)

todo(e, hint):
    if e.message /= none:
        valued(e.message, none)
    if hint /= none: return value(hint)
    return Operand(mode: NoValue,
        type: basic(Invalid))
```
