title: What an expression is
tab: Operands and modes
chapter: 2.10
place: 1
need: Required.
search: S

```pseudo | One.
expr(e, hint):
    return check(e, hint, false)

check(e, hint, called):
    x <- byForm(e, hint, called)
    if x.mode = Invalid: return x
    p <- narrowed(e)
    if p /= none: x <- x with type: p
    note(e, x)
    return x

valued(e, hint):
    x <- expr(e, hint)
    if x.mode = TypeExpr:
        if braceAfter(e):
            return error(e,
                "type before a brace",
                x.type, local(x.type))
        return error(e, "type as value",
            x.type)
    if noOperand(x, e): return invalid()
    s <- x.type
    if s is Signature and s.tparams /= []
            and hint = none and shrunk:
        return error(e, "generic value",
            e, s.tparams[0].name)
    return x

noOperand(x, e):
    if x.mode = PkgMode:
        error(e, "package as value", e)
    if x.mode = BuiltinMode:
        error(e, "not called", e)
    if x.mode = NoValue:
        error(e, "no value", e)
    return x.mode in [PkgMode,
        BuiltinMode, NoValue]
```

```pseudo | Two.
byForm(e, hint, called):
    if e is NameExpr:
        return name(e, hint, called)
    if e is FieldExpr:
        return field(e, hint, called)
    if e is Literal: return literal(e)
    if e is TemplateExpr:
        return template(e)
    if e is ParenExpr:
        return expr(e.inner, hint)
    if e is PrefixExpr:
        return prefix(e, hint)
    if e is BinaryExpr:
        return binary(e, hint)
    if e is IndexExpr: return index(e)
    if e is SliceExpr: return slice(e)
    if e is TupleExpr:
        return tuple(e, hint)
    if e is ListExpr:
        return list(e, hint)
    if e is ObjectExpr:
        return object(e, hint)
    if e is IsExpr: return isTest(e)
    if e is TryExpr: return tried(e)
    if e is AssertExpr:
        return asserted(e)
    if e is SpreadExpr:
        return spread(e, hint)
    if e is TodoExpr:
        return todo(e, hint)
    return elsewhere(e, hint, called)
```

```pseudo | Three.
invalid():
    return Operand(mode: Invalid,
        type: basic(Invalid))

value(t):
    return Operand(mode: Value, type: t)

variable(t, readonly):
    return Operand(mode: Variable,
        type: t, readonly: readonly)

part(t, inParam):
    return Operand(mode: Variable,
        type: t, readonly: inParam,
        inParam: inParam)

constant(t, v):
    if v = none: return value(t)
    return Operand(mode: Constant,
        type: t, const: v)
```

```pseudo | Four.
name(e, hint, called):
    if e.name = "_":
        return piped(e)
            ?? error(e, "blank")
    o <- find(e, called)
    v <- variant(hint, e.name)
    if v /= none and (o = none
            or collection(o)):
        return variantAt(e, hint, v,
            hint, called)
    if o = none:
        return error(e, "undefined", e)
    return meant(o)

variant(t, name):
    if t = none: return none
    u <- under(t)
    if u is not Enum: return none
    return first(v for v in u.variants
        if v.name = name)

meant(o):
    if o is Var:
        p <- isParam(o) and shrunk
            or o.fixed
        x <- part(o.typ, p)
        if o.isVal:
            x <- x with readonly: true
    else if o is Const:
        if o.value = none
                and o.typ
                = basic(Invalid):
            return invalid()
        x <- constant(o.typ, o.value)
    else if o is TypeName:
        c <- constParam(o)
        if c /= none:
            x <- value(c)
        else if collection(o):
            x <- typeOperand(
                builtIn(o.name))
        else:
            x <- typeOperand(o.typ)
    else if o is Func:
        x <- value(o.sig)
    else if o is Builtin:
        x <- Operand(mode: BuiltinMode,
            type: basic(Invalid))
    else if o is PkgName:
        x <- Operand(mode: PkgMode,
            type: basic(Invalid))
    else:
        x <- value(basic(Invalid))
    return x with object: o

typeOperand(t):
    return Operand(mode: TypeExpr,
        type: t)
```

```pseudo | Five.
literal(e):
    if e.kind = Nil:
        return value(basic(UntypedNil))
    v <- valueOf(e)
    if v = none: return invalid()
    return constant(basic(
        untypedOf(e.kind)), v)

untypedOf(kind):
    if kind = Int: return UntypedInt
    if kind = Float: return UntypedFloat
    if kind = Char: return UntypedRune
    if kind = String:
        return UntypedString
    return UntypedBool

template(e):
    for v in e.values:
        settled(valued(v, none), v)
    return value(basic(String))

settled(x, at):
    t <- default(x.type)
    if untyped(x.type):
        settledAs(x, t, at)
    return t

settledAs(x, t, at):
    if x.const /= none
            and basicOf(t) /= none:
        why <- fits(x.const, basicOf(t))
        if why /= ok and contains(why,
                "overflows"):
            error(at, "beyond the default",
                why, at)

noNil(t, at):
    if t = basic(UntypedNil):
        error(at, "nil of no type")
        return basic(Invalid)
    return t
```
