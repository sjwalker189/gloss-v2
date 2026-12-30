```pseudo
construct(e, t):
    p <- opaqueIn(t)
    if p /= none:
        error(e, "constructed",
            closed(t, p))
        lookAll(e)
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
        if n = 1 and alike(e.args[0], t,
                u):
            return conversion(e, t)
        return inFieldOrder(e, t, u)
    if u is Enum and n /= 1:
        if n = 0 and hasDefault(e, t):
            return value(t)
        if n = 0:
            error(e, "no default variant",
                local(t))
        else:
            error(e, "enum as a call",
                local(t))
            lookAll(e)
        return invalid()
    if u is Chan and t is Named:
        for a in e.args:
            if a.value /= none:
                position(a.value)
        if n > 1:
            error(e, "one size", n)
        return value(t)
    if n = 1: return conversion(e, t)
    if t is Alias and t.tparams /= []:
        error(e, "collection alone",
            t.name, listed(t))
        lookAll(e)
        return invalid()
    if n = 0: return zeroOf(e, t)
    lookAll(e)
    return error(e, "one value", t)

openArgs(t):
    return t is Named
        and t.tparams /= []
        and t.targs = []

listed(t):
    if t.name = "Array": return "T, N"
    if t.name = "Map": return "K, V"
    return "T"
```

```pseudo
byFields(e, t, u):
    ns <- [label(a) for a in e.args]
    for i from 0 to len(ns) - 1:
        a <- e.args[i]
        f <- none
        if a.label /= none:
            f <- fieldNamed(u, ns[i])
        if spreads(a.value)
                and a.label = none:
            spreadFields(a, t, u, ns,
                i)
        else if f /= none:
            if ns[i] in ns[:i]:
                error(a, "field twice",
                    ns[i])
            respelled(a.label, f)
            ours(a, f, t)
            give(a, f.typ, "argument")
        else:
            if a.label = none:
                error(a, "field unnamed",
                    t)
            else:
                error(a, "no field", t,
                    ns[i])
            look(a)
    if not any(spreads(a.value)
            for a in e.args):
        for f in u.fields:
            if not any(n /= "" and
                    fieldNamed(u, n) = f
                    for n in ns):
                leftOut(e, f)
    return value(t)

leftOut(e, f):
    if noZero(f.typ):
        error(e, "missing field",
            f.name, f.typ)
        return none
    q <- holdsOpaque(f.typ)
    if q /= none:
        error(e, "missing, opaque",
            f.name, closed(f.typ, q))

holdsOpaque(t):
    p <- opaqueIn(t)
    if p /= none: return p
    u <- under(t)
    ts <- []
    if u is Struct:
        ts <- [f.typ for f in u.fields]
    if u is Array: ts <- [u.elem]
    if u is Tuple: ts <- u.elems
    for s in ts:
        p <- holdsOpaque(s)
        if p /= none: return p
    return none
```

```pseudo
inFieldOrder(e, t, u):
    n <- len(e.args)
    m <- len(u.fields)
    if n /= m:
        lookAll(e)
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
        ours(e.args[i], u.fields[i], t)
        give(e.args[i], u.fields[i].typ,
            "argument")
    return value(t)

alike(a, t, u):
    x <- peek(a.value, none)
    if x = none
            or not identical(under(x), u):
        return false
    return len(u.fields) /= 1
        or assignable(x,
            u.fields[0].typ) /= ok

zeroOf(e, t):
    if param(t) or measured(e)
            or hasDefault(e, t):
        return value(t)
    u <- under(t)
    if u is Union and not u.hasNil:
        error(e, "no zero, union",
            local(t))
    else if u is Struct and noZero(t):
        error(e, "no zero, struct",
            local(t))
    else if noZero(t):
        error(e, "no zero", local(t))
    else if u is Struct:
        for f in u.fields: leftOut(e, f)
    return value(t)
```

```pseudo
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
        else if a.value /= none:
            append [a.value, f.typ] to ps
        else:
            o <- findName(a.label)
            if o /= none:
                unify(f.typ, meant(o).type,
                    m)
    if whole:
        learnAll(Signature(
            tparams: t.tparams,
            params: [], results: []), ps,
            m, none)
        if all(found(m, p) /= none
                for p in t.tparams):
            args <- [found(m, p)
                for p in t.tparams]
            verify(e, t.tparams, args,
                none)
            return construct(e,
                instance(t, args))
    error(e, "type arguments of", t.name)
    lookAll(e)
    return invalid()
```
