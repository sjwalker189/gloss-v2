```pseudo
verify(at, ps, args, given):
    for i from 0 to len(args) - 1:
        if args[i] = basic(UntypedNil):
            error(at, "nil says nothing",
                ps[i].name)
            return none
    all <- Subst(params: ps[:len(args)],
        args: args)
    if given /= none:
        all <- Subst(
            params: given.params
                + all.params,
            args: given.args + all.args)
        ds <- given.params
        for i from 0 to len(ds) - 1:
            p <- ds[i]
            if any(limits(p.constraint, q)
                    for q in ps)
                    and not meets(at, p,
                        given.args[i],
                        ps, all):
                return none
    for i from 0 to len(args) - 1:
        if not meets(at, ps[i], args[i],
                ps, all):
            return none

meets(at, p, a, ps, all):
    if a = basic(Invalid)
            or p.constOf /= none
            or any(q /= p
                and unknown(q, all)
                and limits(p.constraint,
                    q) for q in ps):
        return true
    why <- satisfies(default(a),
        apply(all, p.constraint))
    if why = ok: return true
    error(at, "constraint", why, p.name)
    return false

unknown(q, all):
    a <- apply(all, q)
    return a = q or a = basic(Invalid)
```

```pseudo
ofGeneric(x, t, at, place):
    y <- asInstance(x, t, at)
    why <- assignable(y.type, t)
    if y.mode /= Invalid and why /= ok:
        error(at, "in a place", why,
            place)

asInstance(x, t, at):
    s <- x.type
    m <- []
    unify(s, under(t), m)
    fromConstraints(s.tparams, s.given, m)
    p <- first(p for p in s.tparams
        if found(m, p) = none)
    if p /= none:
        return error(at,
            "cannot infer, type", p.name,
            t)
    args <- known(s, m)
    n <- inner(at)
    instanceAt(n, earlier(n, x) + args)
    verify(at, s.tparams, args, s.given)
    y <- value(instance(s, args))
    note(at, y)
    note(n, y)
    return y with object: x.object

inner(e):
    if e is ParenExpr:
        return inner(e.inner)
    return e

earlier(n, x):
    f <- x.object
    if n is InstantiateExpr or TypeExpr:
        return instanceOf(n)
    if f is Func and len(f.sig.tparams)
            > len(x.type.tparams):
        return instanceOf(n)[
            :len(f.sig.tparams)
            - len(x.type.tparams)]
    return []
```

```pseudo
instantiated(e, called):
    chain <- false
    before <- []
    b <- e
    if e is TypeExpr:
        x <- function(functionAt(e))
    else:
        b <- e.base
        x <- check(b, none, called
            and b is FieldExpr)
        if x.type is Signature:
            before <- earlier(inner(b), x)
        if chainedIn(b):
            t <- inOption(x.type)
            if t /= none:
                x <- value(t)
                chain <- true
    if x.mode = BuiltinMode: return x
    s <- x.type
    args <- argsAt(e)
    if x.mode = TypeExpr:
        return ofNamedType(e, s, args)
    if x.mode = Invalid
            or noOperand(x, b):
        return invalid()
    if s is not Signature
            or s.tparams = []:
        return error(e, "not generic", s)
    if len(args) > len(s.tparams):
        return error(e,
            "too many type arguments",
            len(args), len(s.tparams))
    if args = []:
        return error(e,
            "no type arguments", e)
    instanceAt(e, before + args)
    verify(e, s.tparams, args, s.given)
    r <- instance(s, args)
    p <- first(p for p in r.tparams
        if not reachable(p, s))
    if p /= none:
        return error(e,
            "cannot infer, left out",
            p.name)
    if chain: r <- optionOf(r)
    y <- value(r)
    return y with object: x.object

reachable(p, s):
    return any(names(v.typ, p) for v
            in s.params + s.results)
        or any(q /= p and any(names(t, p)
                for t
                in members(q.constraint))
            for q in s.tparams)

ofNamedType(e, t, args):
    if args = []:
        return error(e,
            "no type arguments", e)
    instanceAt(e, args)
    if shrunk and (t is Basic
            or TypeParam or t is Named
            and t.tparams = []):
        return error(e,
            "not a generic type", e.base)
    n <- len(t.tparams)
    if len(args) /= n:
        return error(e,
            "other type arguments", t.name,
            several(n, "type argument"),
            len(args))
    return typeOperand(instance(t, args))
```
