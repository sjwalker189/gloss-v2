```pseudo
piping(e, hint):
    x <- valued(e.lhs, none)
    r <- e.rhs
    if x.mode = Invalid:
        expr(r, none)
        return x
    c <- r
    more <- []
    if r is CallExpr:
        c <- r.callee
        more <- r.args
        n <- placeholder(c)
        if n /= none:
            standFor(n, x)
            return expr(r, hint)
    f <- check(c, none,
        c is InstantiateExpr
        or c is FieldExpr
        and c.base /= none)
    if f.mode = TypeExpr:
        return intoType(e, x, c, f.type,
            more)
    s <- under(f.type)
    if f.mode = Invalid:
        return f
    if f.mode = BuiltinMode:
        return error(r, "piped, builtin",
            c)
    if s is not Signature:
        return error(r, "piped, no "
            + "function", f.type)
    if shrunk and isVariant(c):
        return error(c,
            "variant as function", c)
    if not declared(c, f):
        s <- withoutDefaults(s)
    return intoFunction(e, x, s, c, more,
        hint)

placeholder(c):
    if c is InstantiateExpr:
        return placeholder(c.base)
    if c is FieldExpr and c.base
            is NameExpr
            and code(c.base) = "_":
        return c.base
    return none
```

```pseudo
intoFunction(e, x, s, c, more, hint):
    r <- e.rhs
    vs <- []
    hole <- false
    bad <- first(a for a in more
        if a.label /= none
        or spreads(a.value))
    if bad /= none:
        for a in more: look(a)
        return error(bad,
            "piped, in order")
    for a in more:
        if code(a) = "_" and not hole:
            append e.lhs to vs
            hole <- true
        else:
            append a.value to vs
    if not hole: vs <- [e.lhs] + vs
    if s.tparams /= []
            and s.params /= []:
        s <- pipedInstance(e, s, vs, hint)
        if s = none: return invalid()
    n <- len(s.params)
    how <- "enough"
    if len(vs) > n and not s.variadic:
        how <- "too many"
    if len(vs) < leastPiped(s):
        how <- "not enough"
        n <- leastPiped(s)
    if how /= "enough":
        for v in vs:
            if v /= e.lhs: expr(v, none)
        return error(r, "piped, arity",
            how, c, len(vs), n)
    for k from 0 to len(vs) - 1:
        t <- paramAt(s, k)
        if vs[k] = e.lhs:
            fitPiped(x, t, e.lhs)
        else:
            y <- valued(vs[k], t)
            if y.type is Signature
                    and y.type.tparams
                        /= []
                    and under(t)
                    is Signature:
                y <- asInstance(y, t,
                    vs[k])
            fit(y, t, vs[k], "argument")
    return resultOf(s)

leastPiped(s):
    n <- len(s.params)
    if s.variadic: return n - 1
    while n > 0
            and s.params[n - 1].hasDefault:
        n <- n - 1
    return n

fitPiped(x, t, at):
    i <- iterated(t)
    if i /= none
            and under(x.type) is Slice
            and identical(i,
                under(x.type).elem):
        convert(at, ToSeq, x.type, t)
        return none
    why <- assignable(x.type, t)
    if why = ok or wholeFraction(x)
            and kindIn(t, integers()):
        holds(x, t, at, "pipeline")
    else:
        error(at, "in a place", why,
            "pipeline")
```

```pseudo
pipedInstance(e, s, vs, hint):
    m <- []
    ps <- []
    for k from 0 to len(vs) - 1:
        t <- paramAt(s, k)
        if t /= none:
            q <- [vs[k], t, none]
            append q to ps
    learnAll(s, ps, m, hint)
    done <- arrows(s, ps, m)
    p <- first(p for p in s.tparams
        if found(m, p) = none)
    if p /= none:
        for v in vs:
            if v /= e.lhs
                    and v not in done
                    and v is not ArrowFn:
                expr(v, none)
        error(e.rhs,
            "cannot infer, piped", p.name)
        return none
    args <- known(s, m)
    instanceAt(e, args)
    verify(e, s.tparams, args, s.given)
    return instance(s, args)
```

```pseudo
intoType(e, x, c, t, more):
    r <- e.rhs
    if more /= [] and shrunk:
        for a in more: look(a)
        return error(r,
            "piped into a type", c)
    m <- []
    if openArgs(t):
        unify(under(t), under(x.type), m)
        if any(found(m, p) = none
                for p in t.tparams):
            return error(r,
                "piped, type arguments",
                t.name)
        args <- known(t, m)
        verify(r, t.tparams, args, none)
        return value(instance(t, args))
    if t is Alias and t.tparams /= []:
        what <- "list"
        if t.name = "Map": what <- "map"
        if t.name = "Array":
            return error(r,
                "no pipe to an array")
        error(r, "no pipe to it", t.name,
            what)
        unify(t.rhs, under(x.type), m)
        return value(instance(t,
            known(t, m)))
    y <- default(x.type)
    if not shrunk: return value(t)
    if not identical(y, t):
        p <- opaqueIn(y)
        if p /= none:
            return error(r,
                "opaque converted",
                closed(y, p), t)
        p <- opaqueIn(t)
        if p /= none:
            return error(r, "into opaque",
                closed(t, p))
    if not converts(y, t) or raw(y)
            or raw(t):
        return error(r,
            "piped, cannot convert",
            e.lhs, y, t)
    return convertedTo(x, t, r)
```
