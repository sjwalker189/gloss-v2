title: What can be changed
tab: Changing and pointing
chapter: 2.10
place: 6
need: Required.
search: S

```pseudo | One.
target(e):
    x <- expr(e, none)
    if x.mode = Invalid: return x
    why <- none
    if x.mode = Constant
            or x.mode = Variable
            and x.readonly:
        why <- reason(e)
    else if x.mode /= Variable:
        error(e, "no target", e)
        return x
    else:
        why <- noHome(e)
        k <- inConstant(e)
        if why = none and k /= none:
            why <- say("a constant", k)
    if why /= none:
        error(e, "no assignment", e, why)
    return x

reason(e):
    k <- inConstant(e)
    if k /= none:
        return say("a constant", k)
    o <- none
    if root(e) /= none:
        o <- findName(root(e))
    if o is Var and isParam(o):
        if o.name = "self":
            return say("self as it is")
        return say("a parameter", o.name)
    if o is Const or o is Var
            and o.isVal:
        return say("a val")
    return say("no reason")

root(e):
    if e is NameExpr: return e
    if e is ParenExpr:
        return root(e.inner)
    if e is FieldExpr or IndexExpr:
        if e.base = none: return none
        return root(e.base)
    return none
```

```pseudo | Two.
noHome(e):
    if e is ParenExpr:
        return noHome(e.inner)
    if e is FieldExpr:
        if e.isOptional:
            return say("after ?.")
        if e.base = none: return none
        if under(typed(e.base))
                is Pointer:
            return none
        return noHomeIn(e.base)
    if e is IndexExpr:
        u <- coreOf(typed(e.base))
        if u is Array:
            return noHomeIn(e.base)
        if kindIn(u, texts()):
            return say("a byte of a text")
    return none

noHomeIn(b):
    if b is ParenExpr:
        return noHomeIn(b.inner)
    if b is NameExpr: return none
    if b is PrefixExpr and b.op = "*":
        return none
    if b is FieldExpr: return noHome(b)
    if b is IndexExpr:
        if under(typed(b.base))
                is MapType:
            return say("in a map", b)
        return noHome(b)
    return say("a value", b)
```

```pseudo | Three.
inConstant(e):
    if e is ParenExpr:
        return inConstant(e.inner)
    if e is NameExpr:
        if isConstant(findName(e)):
            return code(e)
    if e is IndexExpr:
        return constantAround(e.base)
    if e is not FieldExpr
            or e.base = none:
        return none
    if e.base is NameExpr:
        o <- findName(e.base)
        if o is PkgName:
            m <- exported(o.imported,
                code(e.field))
            if m /= none
                    and isConstant(m):
                return code(e.base) + "."
                    + code(e.field)
            return none
    if modeOf(e) = Constant:
        return code(e)
    return constantAround(e.base)

constantAround(b):
    if under(typed(b)) is Pointer:
        return none
    return inConstant(b)

isConstant(o):
    if o is Var: return o.fixed
    if o is Const:
        return o.pkg /= none
            and not isLocal(o)
    return o is TypeName
        and constParam(o) /= none
```

```pseudo | Four.
address(e, hint):
    v <- e.operand
    h <- none
    if hint /= none and under(hint)
            is Pointer:
        h <- under(hint).elem
    x <- expr(v, h)
    if x.mode = Invalid: return x
    if x.mode = TypeExpr:
        return error(e.op,
            "address of a type")
    if noOperand(x, v) or noNil(x.type,
            v) = basic(Invalid):
        return invalid()
    if x.object is Func
            and x.mode /= Variable:
        return error(v,
            "address of a function", v)
    why <- noHome(v)
    if why /= none:
        return error(v, "no address", v,
            why)
    k <- localConstant(v)
        ?? inConstant(v)
    if k /= none:
        if x.mode = Variable:
            error(v,
                "address in a constant", v,
                k)
        else:
            error(v,
                "address of a constant", v,
                k)
    return value(Pointer(
        elem: default(x.type)))

localConstant(e):
    if e is ParenExpr:
        return localConstant(e.inner)
    if e is not NameExpr: return none
    o <- findName(e)
    if o is Const and isLocal(o):
        return code(e)
    return none
```

```pseudo | Five.
changing(e, x, m):
    if under(x.type) is Pointer:
        return none
    n <- code(e.field)
    if inConstant(e.base) = none:
        if m.sig.results = []
                and unnamed(e.base, x):
            error(e.field,
                "method of a value", n,
                e.base)
            return none
        if not x.inParam: return none
    if m.pkg /= none
            and corePath(m.pkg.path):
        error(e.field,
            "method of the prelude", n,
            e.base, reason(e.base))
    else:
        error(e.field,
            "method that changes", n,
            e.base, reason(e.base))

unnamed(b, x):
    if b is CallExpr: return true
    if b is IndexExpr and under(
            typed(b.base)) is MapType:
        return true
    return x.mode /= Variable
```

```pseudo | Six.
staysConstant(name, t, uses):
    for u in uses:
        if u is PrefixExpr:
            return false
        m <- lookup(default(t),
            code(u.field))
        if m is Method
                and m.method.mut:
            return false
        if m is not Method
                and addedChanges(t,
                    code(u.field)):
            return false
    return true
```
