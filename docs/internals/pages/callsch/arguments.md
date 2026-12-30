```pseudo
arguments(e, s, hint):
    named <- any(a.label /= none
        for a in e.args)
    if named and any(a.label = none
            for a in e.args):
        return error(e,
            "by name and in order")
    done <- []
    if s.tparams /= []:
        g <- inferred(e, s, hint)
        if g = none: return invalid()
        s <- g[0]
        done <- g[1]
    if named: return byName(e, s)
    ts <- resultsOf(e, s)
    if ts /= none:
        return ofSeveral(e, s, ts)
    if any(spreads(a.value)
            for a in e.args):
        return spreadOut(e, s)
    return inOrder(e, s, done)
```

```pseudo
spreads(v):
    return v is SpreadExpr
        and not v.isBehind

dots(e):
    if e.args = []: return false
    v <- e.args[len(e.args) - 1].value
    return v is SpreadExpr
        and v.isBehind
```

```pseudo
paramAt(s, k):
    n <- len(s.params)
    if s.variadic and k >= n - 1:
        return under(
            s.params[n - 1].typ).elem
    if k < n: return s.params[k].typ
    return none

inOrder(e, s, done):
    as <- e.args
    n <- len(s.params)
    to <- code(e.callee)
    for k from 0 to len(as) - 1:
        t <- paramAt(s, k)
        if k = len(as) - 1 and dots(e)
                and s.variadic
                and k >= n - 1:
            t <- s.params[n - 1].typ
        if as[k].value in done:
            t <- none
        else if t /= none:
            give(as[k], t,
                "argument to " + to)
        else:
            error(as[k],
                "too many arguments", n)
            look(as[k])
    if len(as) < needed(s):
        error(e, "too few arguments",
            to, len(as), needed(s))
    return resultOf(s)

needed(s):
    n <- len(s.params)
    if s.variadic: n <- n - 1
    while n > 0
            and (s.params[n - 1].hasDefault
            or nothing(
                s.params[n - 1].typ)):
        n <- n - 1
    return n

nothing(t):
    u <- under(t)
    return u is Struct and u.fields = []
```

```pseudo
give(a, t, place):
    v <- a.value
    if v = none:
        o <- findName(a.label)
        if o = none:
            error(a.label, "undefined",
                a.label)
        else:
            fit(meant(o), t, a, place)
        return none
    x <- valued(v, t)
    if x.type is Signature
            and x.type.tparams /= []
            and under(t) is Signature:
        x <- asInstance(x, t, v)
    fit(x, t, v, place)
```

```pseudo
byName(e, s):
    f <- code(e.callee)
    last <- len(s.params) - 1
    if last >= 0 and all(p.name = ""
            for p in s.params)
            and len(s.results) = 1
            and ofEnum(s.results[0].typ):
        error(e, "elements have no names",
            s.results[0].typ)
        lookAll(e)
        return resultOf(s)
    seen <- []
    unknown <- false
    for a in e.args:
        n <- code(a.label)
        i <- placeOf(s, n)
        if n in seen:
            error(a, "given twice", n)
            look(a)
        else if i = none:
            error(a, "no such parameter",
                f, n)
            unknown <- true
            look(a)
        else if s.variadic and i = last:
            error(a, "variadic by name", n)
            look(a)
        else:
            give(a, s.params[i].typ,
                "argument to " + f)
        append n to seen
    for i from 0 to last:
        p <- s.params[i]
        if not unknown
                and p.name not in seen
                and not p.hasDefault
                and p.name /= ""
                and not (s.variadic
                    and i = last):
            error(e, "missing argument",
                p.name, f)
    return resultOf(s)

placeOf(s, n):
    for i from 0 to len(s.params) - 1:
        if s.params[i].name = n: return i
    return none

ofEnum(t):
    u <- under(t)
    if u is Pointer: u <- under(u.elem)
    return u is Enum
```

```pseudo
resultsOf(e, s):
    if len(e.args) /= 1
            or len(s.params) < 2:
        return none
    v <- e.args[0].value
    if v is not CallExpr: return none
    t <- peek(v, none)
    if t is Tuple: return t.elems
    return none

ofSeveral(e, s, ts):
    v <- e.args[0].value
    valued(v, none)
    n <- len(s.params)
    if len(ts) > n and not s.variadic:
        error(e, "too many arguments", n)
        return resultOf(s)
    if len(ts) < n - 1 or len(ts) < n
            and not s.variadic:
        error(e, "too few values",
            len(ts), n)
        return resultOf(s)
    for k from 0 to len(ts) - 1:
        why <- assignable(ts[k],
            paramAt(s, k))
        if why /= ok:
            error(v, "in a place", why,
                "argument")
    return resultOf(s)
```

```pseudo
spreadOut(e, s):
    n <- len(s.params)
    k <- 0
    tuples <- false
    lists <- false
    for a in e.args:
        v <- a.value
        if spreads(v):
            x <- valued(v, none)
            u <- under(x.type)
            if u is Tuple:
                tuples <- true
                for t in u.elems:
                    element(v, t, s, k)
                    k <- k + 1
            else:
                if s.variadic
                        and k >= n - 1:
                    lists <- true
                    last <- s.params[n - 1]
                    fit(x, last.typ, v,
                        "argument")
                else if x.mode /= Invalid:
                    error(v,
                        "spread too early",
                        v)
                k <- k + 1
        else:
            t <- paramAt(s, k)
            x <- valued(v, t)
            if t /= none:
                fit(x, t, v, "argument")
            else:
                error(a,
                    "too many arguments",
                    n)
            k <- k + 1
    if tuples:
        counted(e, s, k, lists)
    return resultOf(s)

element(v, t, s, k):
    p <- paramAt(s, k)
    if p = none:
        error(v, "too many values")
    else if not open(p):
        why <- assignable(t, p)
        if why /= ok:
            error(v, "in a place", why,
                "argument")

counted(e, s, k, lists):
    n <- len(s.params)
    if s.variadic: n <- n - 1
    if lists:
        error(e, "tuple and list")
    else if isAdded(e.callee):
        error(e, "tuple to an added one")
    else if k < n:
        if s.params[k].hasDefault:
            error(e, "default and tuple",
                k, n, s.params[k].name)
        else:
            error(e, "too few values",
                k, n)
```
