title: T typesets
tab: tab typesets
chapter: 2.5
place: 3
need: Required.
search: x.

```pseudo | x
members(c):
    u <- under(c)
    if u is Union: return u.members
    if u is Interface:
        out <- [x.typ for x in u.terms]
        for e in u.embeddeds:
            out <- out + members(e)
        return out
    if c = basic(Invalid) or param(c):
        return []
    return [c]
```

```pseudo | x
implements(v, t):
    i <- under(t)
    if i is not Interface:
        return text(t)
            + " is not an interface"
    if not inSet(v, i, 0):
        return text(v)
            + " does not satisfy "
            + text(t)
    if needsEq(i, 0)
            and withoutEq(v) /= none:
        return text(v)
            + " is not comparable"
    return hasMethods(v, t, i)

inSet(v, i, depth):
    if depth > 16: return true
    if i.terms /= []
            and not any(inTerm(v, x)
                for x in i.terms):
        return false
    for e in i.embeddeds:
        u <- under(e)
        if u is Interface and not
                inSet(v, u, depth + 1):
            return false
        if u is Union
                and not isMember(v, u):
            return false
    return true

inTerm(v, x):
    if x.tilde:
        return identical(under(v),
            under(x.typ))
    return identical(v, x.typ)

needsEq(i, depth):
    if i.comparable: return true
    if depth > 16: return false
    for e in i.embeddeds:
        u <- under(e)
        if u is Interface
                and needsEq(u, depth + 1):
            return true
    return false
```

```pseudo | x
satisfies(v, c):
    p <- unalias(v)
    if p is TypeParam:
        return paramSatisfies(p, c)
    u <- under(c)
    if u is Interface:
        return implements(v, c)
    if u is Union:
        if isMember(v, u): return ok
        return text(v) + " is not one of "
            + text(c)
    if c = basic(Invalid)
            or identical(v, c):
        return ok
    return text(v) + " is not " + text(c)
```

```pseudo | x
paramSatisfies(p, c):
    if identical(p.constraint, c)
            or c = basic(Invalid)
            or p.constraint
                = basic(Invalid)
            or param(c):
        return ok
    set <- terms(p.constraint, 0)
    may <- set ?? []
    if set /= none
            and not any(x.tilde
                for x in may):
        return eachSatisfies(p, may, c)
    i <- under(c)
    if i is not Interface
            or not within(may, i, 0):
        return text(p)
            + " does not satisfy "
            + text(c) + ": it may be "
            + listed(may)
    if needsEq(i, 0) and not
            hasEq(p.constraint, []):
        return text(p)
            + " does not satisfy "
            + text(c) + ": it may be a "
            + "type without =="
    return hasMethods(p, c, i)

eachSatisfies(p, may, c):
    for x in may:
        s <- Subst(params: [p],
            args: [x.typ])
        if satisfies(x.typ,
                apply(s, p.constraint))
                = ok:
            r <- satisfies(x.typ,
                apply(s, c))
            if r /= ok:
                return text(p)
                    + " may be "
                    + text(x.typ) + ": "
                    + r
    return ok

listed(may):
    if may = []: return "any type"
    return join([tilde(x) + text(x.typ)
        for x in may], " | ")

tilde(x):
    if x.tilde: return "~"
    return ""
```

```pseudo | x
terms(c, depth):
    u <- under(c)
    if u is Union:
        return [Term(tilde: false, typ: m)
            for m in u.members]
    if u is not Interface:
        return [Term(tilde: false,
            typ: c)]
    out <- none
    if u.terms /= []: out <- u.terms
    if depth > 16: return out
    for e in u.embeddeds:
        ts <- terms(e, depth + 1)
        if ts /= none:
            if out = none: out <- ts
            else: out <- both(out, ts)
    return out

both(xs, ys):
    out <- []
    for a in xs:
        for b in ys:
            n <- a
            w <- b
            if a.tilde:
                n <- b
                w <- a
            if covered([n], [w])
                    and not listedIn(n,
                        out):
                append n to out
    return out

listedIn(n, ts):
    return any(x.tilde = n.tilde
        and identical(x.typ, n.typ)
        for x in ts)
```

```pseudo | x
within(may, i, depth):
    if depth > 16: return true
    if i.terms /= []
            and not covered(may, i.terms):
        return false
    for e in i.embeddeds:
        u <- under(e)
        if u is Interface and not
                within(may, u, depth + 1):
            return false
        if u is Union and not covered(may,
                terms(u, 0)):
            return false
    return true

covered(may, ts):
    return may /= []
        and all(any(admits(b, a)
            for b in ts) for a in may)

admits(b, a):
    if b.tilde:
        return identical(under(a.typ),
            under(b.typ))
    return not a.tilde
        and identical(a.typ, b.typ)
```
