```pseudo
inferred(e, s, hint):
    m <- []
    ps <- placed(e, s)
    learnAll(s, ps, m, hint)
    done <- arrows(s, ps, m)
    p <- first(p for p in s.tparams
        if found(m, p) = none
        and any(names(q.typ, p)
            for q in s.params))
    why <- "cannot infer, arguments"
    if p = none and not any(q[1]
            = basic(UntypedNil)
            for q in m):
        p <- first(p for p in s.tparams
            if found(m, p) = none)
        why <- "cannot infer"
    if p /= none:
        error(e, why, p.name)
        for a in e.args:
            v <- a.value
            if v /= none and v not in done
                    and v is not ArrowFn:
                expr(v, first(q[1]
                    for q in ps
                    if q[0] = v))
        return none
    args <- known(s, m)
    instanceAt(e, args)
    verify(e, s.tparams, args, s.given)
    if any(t = basic(UntypedNil)
            for t in args):
        return none
    return [instance(s, args), done]

known(s, m):
    return [found(m, p) ?? p
        for p in s.tparams]

found(m, p):
    return first(q[1] for q in m
        if q[0] = p)
```

```pseudo
placed(e, s):
    ps <- []
    k <- 0
    ts <- resultsOf(e, s)
    if ts /= none:
        fromTuple(ts, s, k, ps)
        return ps
    for a in e.args:
        t <- paramOf(e, s, a, k)
        v <- a.value
        k <- k + 1
        if spreads(v):
            u <- peek(v, none)
            if u /= none
                    and under(u) is Tuple:
                ts <- under(u).elems
                fromTuple(ts, s, k - 1,
                    ps)
                k <- k - 1 + len(ts)
            else if u /= none
                    and s.variadic:
                n <- len(s.params)
                q <- [none,
                    s.params[n - 1].typ,
                    u]
                append q to ps
        else if t /= none:
            q <- [v, t, typeOfName(a)]
            append q to ps
    return ps

typeOfName(a):
    if a.value /= none: return none
    o <- findName(a.label)
    if o = none: return none
    return meant(o).type

fromTuple(ts, s, k, ps):
    for t in ts:
        p <- paramAt(s, k)
        if p /= none:
            q <- [none, p, t]
            append q to ps
        k <- k + 1

paramOf(e, s, a, k):
    if a.label /= none:
        i <- placeOf(s, code(a.label))
        if i = none: return none
        return s.params[i].typ
    n <- len(s.params)
    if dots(e) and s.variadic
            and k >= n - 1
            and k = len(e.args) - 1:
        return s.params[n - 1].typ
    return paramAt(s, k)
```

```pseudo
learnAll(s, ps, m, hint):
    late <- []
    wanted <- []
    r <- none
    if hint /= none
            and len(s.results) = 1
            and under(hint)
            is not Interface:
        r <- s.results[0].typ
        unify(r, hint, wanted)
    for q in ps:
        if q[2] /= none:
            unify(q[1], q[2], m)
        else if q[0] /= none
                and q[0] is not ArrowFn:
            learn(q[0], q[1], wanted, m,
                late)
    fromConstraints(s.tparams, s.given, m)
    if r /= none: unify(r, hint, m)
    for q in late:
        unify(q[0], ownType(q[1]), m)
    if late /= []:
        fromConstraints(s.tparams,
            s.given, m)

learn(v, t, wanted, m, late):
    w <- none
    if param(t): w <- found(wanted, t)
    if w /= none
            and under(w) is Interface:
        w <- none
    x <- peek(v, w)
    if x = none or x is Signature
            and x.tparams /= []:
        return none
    if untyped(x) or x is Tuple
            and any(untyped(u)
                for u in x.elems)
            or v is ObjectExpr
            or onlyLiterals(v):
        append [t, x] to late
    else:
        unify(t, x, m)

onlyLiterals(e):
    if e is Literal or ListExpr:
        return true
    if e is ParenExpr:
        return onlyLiterals(e.inner)
    if e is PrefixExpr:
        return onlyLiterals(e.operand)
    if e is TupleExpr:
        return all(onlyLiterals(v)
            for v in e.elements)
    return false

ownType(t):
    if t is not Tuple: return default(t)
    return Tuple(elems: [default(u)
        for u in t.elems])
```

```pseudo
arrows(s, ps, m):
    done <- []
    for q in ps:
        if q[0] is ArrowFn:
            if blind(q[0], q[1], s, m):
                return done
            x <- valued(q[0], apply(Subst(
                params: s.tparams,
                args: known(s, m)), q[1]))
            append q[0] to done
            if x.mode /= Invalid:
                unify(q[1], x.type, m)
    return done

blind(v, t, s, m):
    f <- under(t)
    if f is not Signature: return false
    for i from 0 to len(v.params) - 1:
        if i < len(f.params)
                and not written(v, i)
                and any(found(m, p) = none
                    and names(
                        f.params[i].typ, p)
                    for p in s.tparams):
            return true
    return false

written(v, i):
    return any(p.typ /= none
        for p in v.params[i:])
```

```pseudo
unify(p, a, m):
    if p is TypeParam:
        if found(m, p) = none:
            append [p, a] to m
        return none
    q <- coreOf(a)
    if p is Pointer and q is Pointer
            or p is Slice and q is Slice:
        unify(p.elem, q.elem, m)
    if p is Array and q is Array:
        unify(p.elem, q.elem, m)
        if p.lenOf /= none:
            n <- q.lenOf
            if n = none:
                n <- ConstArg(value: q.len,
                    typ: basic(Int))
            unify(p.lenOf, n, m)
    if p is MapType and q is MapType:
        unify(p.key, q.key, m)
        unify(p.elem, q.elem, m)
    if p is Signature and q is Signature:
        pairs([v.typ for v in p.params],
            [v.typ for v in q.params], m)
        pairs([v.typ for v in p.results],
            [v.typ for v in q.results], m)
        if len(p.results) = 1
                and q.results = []:
            unify(p.results[0].typ, void,
                m)
    if p is Tuple and a is Tuple:
        pairs(p.elems, a.elems, m)
    if p is Named:
        ofNamed(p, a, m)

pairs(ps, as, m):
    for i from 0 to len(ps) - 1:
        if i < len(as):
            unify(ps[i], as[i], m)

ofNamed(p, a, m):
    b <- unalias(a)
    if b is Named and (p.origin ?? p)
            = (b.origin ?? b):
        pairs(p.targs, b.targs, m)
    else if isOption(p)
            and len(p.targs) = 1
            and under(a) is Pointer:
        unify(p.targs[0], a, m)
    else if iterated(p) /= none
            and not param(a)
            and under(a) is Slice:
        unify(iterated(p),
            under(a).elem, m)
    else if p.targs /= []:
        unify(under(p), under(a), m)
```

```pseudo
fromConstraints(ps, g, m):
    if g /= none:
        for i from 0 to len(g.params) - 1:
            c <- g.params[i].constraint
            if any(limits(c, p)
                    for p in ps):
                fromMember(c, g.args[i], m)
    for p in ps:
        t <- found(m, p)
        if t /= none:
            fromMember(p.constraint, t, m)
```

```pseudo
fromMember(c, t, m):
    ms <- members(c)
    if len(ms) /= 1: return none
    if unalias(ms[0]) is Named:
        unify(ms[0], onlyType(t) ?? t, m)
    unify(ms[0], coreOf(t), m)

onlyType(t):
    if not param(t): return none
    c <- unalias(t).constraint
    if c = basic(Invalid) or param(c)
            or under(c)
            is Interface or Union:
        return none
    return c

limits(c, p):
    return names(c, p)
        or any(names(t, p)
            for t in members(c))

names(t, p):
    if t is TypeParam: return t = p
    if t is Pointer, Slice or Chan:
        return names(t.elem, p)
    if t is Array:
        return names(t.elem, p)
            or t.lenOf = p
    if t is MapType:
        return names(t.key, p)
            or names(t.elem, p)
    ts <- []
    if t is Tuple: ts <- t.elems
    if t is Union: ts <- t.members
    if t is Named: ts <- t.targs
    if t is Signature:
        ts <- [v.typ for v
            in t.params + t.results]
    return any(names(u, p) for u in ts)
```
