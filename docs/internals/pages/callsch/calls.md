```pseudo
ofCalls(e, hint, called):
    if e is CallExpr:
        return call(e, hint)
    if e is InstantiateExpr or TypeExpr:
        return instantiated(e, called)
    if e is CastExpr: return bits(e)
    return piping(e, hint)
```

```pseudo
call(e, hint):
    c <- e.callee
    if code(c) = "#embed":
        return embedded(e, hint)
    x <- check(c, hint, true)
    f <- x.type
    p <- opaqueIn(f)
    if x.mode in [Variable, Value]
            and p /= none
            and under(f) is Signature:
        error(e, "opaque called",
            closed(f, p))
        for a in e.args:
            if a.value is not ArrowFn:
                look(a)
        return invalid()
    if x.object is Func:
        x <- special(e, x)
    if x.mode = TypeExpr:
        return construct(e, f)
    if x.mode = BuiltinMode:
        return builtin(e, x.object.name,
            hint)
    if x.mode = Invalid
            or noOperand(x, c):
        lookAll(e)
        return invalid()
    s <- under(x.type)
    if s is Signature:
        if not declared(c, x):
            s <- withoutDefaults(s)
        return arguments(e, s, hint)
    s <- none
    if chainedIn(c):
        s <- inOption(x.type)
    if s = none
            or under(s) is not Signature:
        return error(e, "not a function",
            x.type)
    y <- arguments(e, under(s), none)
    if y.mode /= Value
            or isOption(y.type):
        return y
    return value(optionOf(y.type))

look(a):
    if a.value /= none:
        expr(a.value, none)

lookAll(e):
    for a in e.args: look(a)

declared(c, x):
    if c is ParenExpr:
        return declared(c.inner, x)
    return x.mode = Value and c is
        NameExpr, FieldExpr,
        InstantiateExpr or TypeExpr

chainedIn(c):
    if c is InstantiateExpr:
        return chainedIn(c.base)
    return c is FieldExpr
        and c.isOptional
```

```pseudo
special(e, x):
    f <- x.object
    if foreign(f):
        if shrunk and not importsUnsafe:
            error(e, "foreign, no import",
                f.name)
        else:
            unsafely(e, "calling foreign "
                + "function " + f.name)
    if f.name /= "spawn" or f.pkg = none
            or f.pkg.path
                /= "gloss/std/sync"
            or len(e.args) /= 1
            or givesValue(
                e.args[0].value):
        return x
    if e.callee is InstantiateExpr
            or isMethod(f):
        return x
    y <- function(exported(f.pkg,
        "spawnVoid"))
    note(e.callee, y)
    return y

unsafely(at, what):
    if shrunk and importsUnsafe
            and not legacy
            and not inUnsafe(at):
        error(at, "outside of unsafe",
            what)
```

```pseudo
resultOf(s):
    rs <- s.results
    if rs = []:
        return Operand(mode: NoValue,
            type: basic(Invalid))
    if len(rs) = 1:
        return value(rs[0].typ)
    return value(Tuple(
        elems: [r.typ for r in rs]))
```

```pseudo
embedded(e, hint):
    p <- none
    if len(e.args) = 1
            and e.args[0].value is Literal
            and e.args[0].value.kind
                = String:
        p <- valueOf(e.args[0].value)
    if p = none:
        return error(e, "path to embed")
    v, why <- contents(p)
    if v = none:
        return error(e, "embed failed",
            why)
    if hint /= none
            and under(hint) is Slice:
        k <- basicOf(under(hint).elem)
        if k /= none and k.kind = U8:
            return value(hint)
    return constant(basic(UntypedString),
        v)
```
