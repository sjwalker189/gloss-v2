title: T instances
tab: tab instances
chapter: 2.4
place: 1
need: Required.
search: x.

```pseudo | x
apply(s, t):
    if t is TypeParam:
        return argument(s, t) ?? t
    if t is Named:
        if t.targs = []: return t
        return instance(t.origin ?? t,
            applyAll(s, t.targs))
    if t is Pointer:
        return Pointer(
            elem: apply(s, t.elem))
    if t is Slice:
        return Slice(
            elem: apply(s, t.elem))
    if t is Array:
        return array(s, t)
    if t is MapType:
        return MapType(
            key: apply(s, t.key),
            elem: apply(s, t.elem))
    if t is Chan:
        return t with
            elem: apply(s, t.elem)
    if t is Tuple:
        return Tuple(
            elems: applyAll(s, t.elems))
    if t is Signature:
        return signature(s, t)
    if t is Struct:
        return Struct(
            fields: vars(s, t.fields))
    if t is Enum:
        return t with variants: [w with
            fields: vars(s, w.fields)
            for w in t.variants]
    if t is Union:
        return t with members: applyAll(
            s, t.members)
    if t is Interface:
        return t with
            methods: funcs(s, t.methods),
            embeddeds: applyAll(s,
                t.embeddeds),
            terms: [x with
                typ: apply(s, x.typ)
                for x in t.terms]
    return t
```

```pseudo | x
argument(s, p):
    n <- min(len(s.params), len(s.args))
    for i from 0 to n - 1:
        if s.params[i] = p:
            return s.args[i]
    return none

applyAll(s, ts):
    return [apply(s, t) for t in ts]

vars(s, vs):
    return [v with typ: apply(s, v.typ)
        for v in vs]

funcs(s, ms):
    return [m with
        sig: signature(s, m.sig)
        for m in ms]
```

```pseudo | x
array(s, t):
    e <- apply(s, t.elem)
    if t.lenOf = none:
        return Array(len: t.len, elem: e,
            lenOf: none)
    a <- argument(s, t.lenOf)
    if a is ConstArg:
        return Array(len: a.value,
            elem: e, lenOf: none)
    if a is not TypeParam:
        a <- t.lenOf
    return Array(len: 0, elem: e,
        lenOf: a)
```

```pseudo | x
signature(s, g):
    return g with
        params: vars(s, g.params),
        results: vars(s, g.results),
        given: after(s, g)

after(s, g):
    n <- min(len(s.params), len(s.args))
    ps <- s.params[:n]
    as <- s.args[:n]
    if g.given /= none:
        return Subst(
            params: g.given.params + ps,
            args: applyAll(s,
                g.given.args) + as)
    if any(p.constraint /= any
            for p in g.tparams):
        return Subst(params: ps,
            args: as)
    return none
```

```pseudo | x
instance(t, args):
    if t is Named:
        return Named(
            origin: t.origin ?? t,
            targs: args, under: none)
    if t is Alias:
        if t.tparams = []:
            return instance(t.rhs, args)
        return apply(Subst(
            params: t.tparams,
            args: args), t.rhs)
    return t
```

```pseudo | x
under(t):
    if t is Alias: return under(t.rhs)
    if t is TypeParam:
        return under(t.constraint)
    if t is not Named: return t
    if t.under /= none: return t.under
    o <- t.origin
    if o = none or o.under = none:
        return basic(Invalid)
    s <- Subst(params: o.tparams,
        args: t.targs)
    t.under <- apply(s, o.under)
    return t.under

methods(n):
    o <- n.origin
    if o = none: return n.methods
    s <- Subst(params: o.tparams,
        args: n.targs)
    return funcs(s, o.methods)
```

```pseudo | x
mentions(t):
    if t is TypeParam: return true
    if t is Alias:
        return mentions(unalias(t))
    if t is Pointer, Slice or Chan:
        return mentions(t.elem)
    if t is Array:
        return t.lenOf /= none
            or mentions(t.elem)
    if t is MapType:
        return mentions(t.key)
            or mentions(t.elem)
    if t is Tuple:
        return anyMentions(t.elems)
    if t is Union:
        return anyMentions(t.members)
    if t is Signature:
        return
            anyMentions(typesOf(t.params))
            or anyMentions(
                typesOf(t.results))
    if t is Named:
        return anyMentions(t.targs)
    return false

anyMentions(ts):
    return any(mentions(t) for t in ts)
```
