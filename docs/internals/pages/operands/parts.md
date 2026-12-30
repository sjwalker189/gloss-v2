title: Fields, elements and slices
tab: Checking selectors
chapter: 2.10
place: 3
need: Required.
search: S

```pseudo | One.
field(e, hint, called):
    if e.base = none:
        return dotVariant(e, hint, called)
    x <- expr(e.base, none)
    if x.mode = Invalid: return x
    settled(x, e.base)
    t <- armType(e.base)
    if t /= none: x <- part(t, x.inParam)
    if e.isOptional:
        v <- inOption(x.type)
        if v /= none:
            return chained(e, v, called)
        if x.mode not in
                [PkgMode, TypeExpr]:
            return error(e.field,
                "no Option before ?.",
                e.base, operand(x))
    if x.mode = PkgMode:
        return ofPackage(e, x.object)
    if x.mode = TypeExpr:
        return ofType(e, x.type, hint,
            called)
    return selected(e, x, called)
```

```pseudo | Two.
selected(e, x, called):
    n <- code(e.field)
    u <- under(x.type)
    if u is Tuple and digits(n) /= none:
        if digits(n) < len(u.elems):
            return part(
                u.elems[digits(n)],
                x.inParam)
        return error(e.field,
            "no element", x.type, n)
    s <- chosen(x.type, n, called)
    if s = none:
        c <- carrier(x.type)
        if c /= none:
            s <- lookup(c, n)
            if s is Method:
                convert(e.base,
                    ToCollection, x.type,
                    c)
    if s is Field:
        return ofField(e, x, s)
    if s is Method:
        return ofMethod(e, x, s.method)
    return added(e, x, called)
        ?? missing(e, x)

chosen(t, n, called):
    s <- lookup(t, n)
    if called and s is Field:
        m <- findMethod(t, n)
        if m /= none
                and (under(s.field.typ)
                    is not Signature
                or m.method.pub
                and not s.field.pub):
            return m
    if not called and s is Method:
        b <- under(t)
        if b is Pointer:
            b <- under(b.elem)
        f <- none
        if b is Struct:
            f <- fieldNamed(b, n)
        if f /= none and (f.name = n
                or s.method.name /= n):
            return Field(field: f,
                pointer: under(t)
                    is Pointer)
    return s

ofField(e, x, s):
    f <- s.field
    if f.pkg /= none
            and f.pkg /= current
            and not f.pub:
        m <- findMethod(x.type,
            code(e.field))
        if m /= none and m.method.pub:
            return function(m.method)
        if f.pkg.gloss:
            error(e.field,
                "private field", e.field,
                x.type)
    return part(f.typ, x.inParam
        and not s.pointer)

ofMethod(e, x, m):
    if m.pkg /= none
            and m.pkg /= current
            and not m.pub and m.pkg.gloss
            and not goNamedPath(
                m.pkg.path)
            and not goNamedPath(
                current.path):
        error(e.field, "private method",
            e.field, x.type)
    onlyOne(e.base, x.type)
    if m.mut:
        changing(e, x, m)
    return function(m)

function(f):
    x <- value(f.sig)
    return x with object: f
```

```pseudo | Three.
onlyOne(at, t):
    p <- unalias(t)
    if p is Pointer: p <- p.elem
    if not param(p): return none
    c <- unalias(p).constraint
    if c = basic(Invalid) or param(c)
            or under(c)
            is Interface or Union:
        return none
    if unalias(c) is Named:
        if unalias(t) is Pointer:
            c <- Pointer(elem: c)
        convert(at, ToCollection, t, c)

missing(e, x):
    n <- code(e.field)
    v <- inOption(x.type)
    if v /= none and isOption(x.type)
            and under(v) is Pointer
            and path(e.base) /= none
            and lookup(v, n) /= none:
        return error(e.field,
            "no member yet", e, x.type, n,
            path(e.base))
    return error(e.field, "no member", e,
        x.type, n)
```

```pseudo | Four.
ofPackage(e, o):
    n <- code(e.field)
    m <- exported(o.imported, n)
    if m = none:
        return error(e.field,
            "not in package", o.name, n)
    if not m.pub and o.imported.gloss:
        error(e.field, "not pub", n,
            o.imported.name)
    return meant(m)

ofType(e, t, hint, called):
    n <- code(e.field)
    b <- unalias(t)
    if b is Basic:
        v <- limit(b, n)
        if v /= none:
            return constant(t, v)
        s <- static(carrier(b), n)
        if s /= none: return meant(s)
        if b.kind in integers():
            return error(e.field,
                "no limit, whole", b.name,
                n)
        if b.kind in [F32, F64]:
            return error(e.field,
                "no limit, float", b.name,
                n)
        return error(e.field, "no limit",
            b.name, n)
    v <- variant(t, n)
    if v /= none:
        return variantAt(e, t, v, hint,
            called)
    s <- static(t, n)
    if s /= none:
        x <- meant(s)
        if b is Named and b.targs /= []
                and len(b.targs)
                <= len(s.sig.tparams):
            x <- x with type:
                instance(s.sig, b.targs)
        return x
    f <- lookup(t, n)
    if f is Method:
        if f.method.mut and not
                byPointer(t, f.method):
            error(e.field,
                "receiver is a pointer",
                n, e.base)
        return value(
            withReceiver(t, f.method))
    if under(t) is Enum:
        return error(e.field,
            "no variant", t, n)
    return error(e.field,
        "nothing of a type", t, n)
```

```pseudo | Five.
dotVariant(e, hint, called):
    n <- code(e.field)
    if hint = none:
        return error(e.field,
            "no enum expected", n)
    t <- hint
    u <- under(hint)
    if u is Pointer
            and under(u.elem) is Enum:
        t <- u.elem
    if under(t) is not Enum:
        return error(e.field,
            "expected is no enum", n,
            hint)
    v <- variant(t, n)
    if v = none:
        return error(e.field,
            "no variant", t, n)
    return variantAt(e, t, v, hint,
        called)

variantAt(e, t, v, hint, called):
    p <- opaqueIn(t)
    if p /= none:
        error(e, "opaque variant",
            closed(t, p), v.name)
        return value(t)
    n <- unalias(t)
    if n is Named and n.tparams /= []
            and n.targs = []:
        h <- none
        if hint /= none:
            h <- unalias(hint)
        if h is Named and h.targs /= []
                and h.origin = n:
            return variantAt(e, hint,
                variant(hint, v.name),
                none, called)
    if v.unit:
        x <- value(ofParams(t))
    else:
        if shrunk and not called
                and not isOption(t)
                and not isResult(t):
            return error(e,
                "variant as function", e)
        x <- value(constructor(t, v))
    chosenVariant(e, ofParams(t), v)
    return x
```

```pseudo | Six.
chained(e, t, called):
    n <- code(e.field)
    x <- selected(e, variable(t, false),
        called)
    if x.mode = Invalid: return x
    s <- lookup(t, n)
    if s = none:
        if digits(n) /= none:
            return error(e.field,
                "element after ?.", n)
        return error(e.field,
            "added method after ?.", t, n)
    if s is Method and not called:
        return error(e.field,
            "method after ?.", n)
    if isOption(x.type):
        return value(x.type)
    return value(optionOf(x.type))

inOption(t):
    u <- under(t)
    if u is not Enum: return none
    s <- variant(t, "Some")
    if s = none
            or variant(t, "None") = none
            or len(s.fields) /= 1:
        return none
    return s.fields[0].typ

tried(e):
    x <- valued(e.value, none)
    if x.mode = Invalid: return x
    u <- under(x.type)
    v <- inOption(x.type)
    if v /= none:
        failure(e, none)
        return value(v)
    err <- variant(x.type, "Err")
    good <- variant(x.type, "Ok")
    if good /= none and err /= none:
        failure(e, errorOf(x.type))
        if len(good.fields) = 1:
            return value(
                good.fields[0].typ)
        return value(void)
    if u is Tuple and len(u.elems) >= 2
            and identical(
                u.elems[len(u.elems) - 1],
                errorType):
        failure(e, errorType)
        if len(u.elems) = 2:
            return value(u.elems[0])
        return value(Tuple(elems:
            u.elems[:len(u.elems) - 1]))
    if identical(x.type, errorType):
        failure(e, errorType)
        return Operand(mode: NoValue,
            type: basic(Invalid))
    return error(e, "nothing to try",
        x.type)

errorOf(t):
    v <- variant(t, "Err")
    if v = none
            or variant(t, "Ok") = none
            or len(v.fields) /= 1:
        return none
    return v.fields[0].typ

failure(e, t):
    if results = none: return none
    if results = []:
        error(e, "try without a result")
        return none
    r <- results[len(results) - 1].typ
    if r = basic(Invalid): return none
    if t = none:
        if inOption(r) = none:
            error(e, "try an Option", r)
        return none
    want <- errorOf(r)
    if want = none:
        if not identical(r, errorType):
            error(e, "try a Result", t, r)
            return none
        want <- r
    if assignable(t, want) /= ok:
        error(e, "another failure", t, r,
            want)
```

```pseudo | Seven.
coalesced(e):
    x <- valued(e.lhs, none)
    if x.mode = Invalid:
        expr(e.rhs, none)
        return x
    t <- inOption(x.type)
    if t = none:
        error(e.lhs, "no Option before ??",
            e.lhs, operand(x))
        expr(e.rhs, none)
        return invalid()
    y <- valued(e.rhs, t)
    if y.mode = Invalid: return value(t)
    if isOption(y.type):
        return value(x.type)
    if assignable(y.type, t) /= ok:
        error(e.rhs, "no default", e.rhs,
            operand(y), e.lhs, operand(x),
            t, x.type)
        return value(t)
    fit(y, t, e.rhs, "?? operand")
    return value(t)
```

```pseudo | Eight.
index(e):
    x <- expr(e.base, none)
    if x.mode = Invalid: return x
    if x.mode = TypeExpr:
        return error(e,
            "type in brackets")
    u <- coreOf(x.type)
    if u is MapType:
        k <- valued(e.index, u.key)
        fit(k, u.key, e.index, "map key")
        if not stored(e)
                and noZero(u.elem):
            error(e, "no value for a key",
                e, u.elem, e.base,
                e.index)
        return variable(u.elem, false)
    p <- u
    if u is Pointer: p <- under(u.elem)
    if u is not Slice and p is not Array
            and not isText(u)
            and not byteTexts(x.type):
        return error(e, "no elements",
            x.type)
    position(e.index)
    if u is Slice:
        return variable(u.elem, false)
    if u is Array:
        return part(u.elem, x.inParam)
    if p is Array:
        return variable(p.elem, false)
    return value(basic(U8))

position(i):
    k <- valued(i, basic(Int))
    if k.mode = Invalid: return none
    if not kindIn(k.type, integers()):
        error(i, "position", k.type)
    else if k.const /= none
            and untyped(k.type):
        why <- fits(k.const, basic(Int))
        if why /= ok:
            error(i, "position too large",
                why)

isText(u):
    return u is Basic
        and u.kind in texts()

byteTexts(t):
    if not param(t): return false
    ms <- members(unalias(t).constraint)
    return len(ms) > 0
        and all(under(m) is Basic
            and under(m).kind = String
            or under(m) is Slice
            and identical(under(m).elem,
                basic(U8)) for m in ms)

coreOf(t):
    if param(t):
        ms <- members(
            unalias(t).constraint)
        if len(ms) = 1:
            return under(ms[0])
    return under(t)
```

```pseudo | Nine.
slice(e):
    x <- valued(e.base, none)
    for i in [e.low, e.high, e.max]:
        if i /= none: position(i)
    if e.isFull and e.high = none
            and e.max /= none:
        return error(e,
            "slice without an end", e)
    if x.mode = Invalid: return x
    if e.max /= none
            and kindIn(x.type, texts()):
        return error(e.max,
            "capacity of a text")
    if contains(code(e.base), "?."):
        v <- inOption(x.type)
        if v /= none
                and kindIn(v, texts()):
            return value(optionOf(
                basic(String)))
    u <- coreOf(x.type)
    if u is Slice or byteTexts(x.type):
        return value(x.type)
    if u is Array:
        if x.mode /= Variable:
            return error(e,
                "slice of a value",
                e.base)
        k <- inConstant(e.base)
        if k /= none:
            return error(e,
                "slice of a constant",
                e.base, k)
        return value(Slice(elem: u.elem))
    if u is Pointer
            and under(u.elem) is Array:
        return value(Slice(
            elem: under(u.elem).elem))
    if isText(u):
        return value(default(x.type))
    return error(e, "no slice", x.type)

asserted(e):
    x <- valued(e.value, none)
    t <- typeOf(e.typ)
    if x.mode = Invalid: return value(t)
    if x.type = basic(Invalid):
        return value(t)
    if param(x.type)
            or under(x.type)
            is not Interface:
        if under(x.type) is Union:
            return error(e,
                "asks a union", e.value,
                default(x.type))
        return error(e,
            "asks no interface", e.value,
            default(x.type))
    if t /= basic(Invalid)
            and not param(t)
            and under(t)
            is not Interface:
        why <- assignable(t, x.type)
        if why /= ok:
            error(e, "holds no such",
                local(x.type), local(t),
                why)
    return value(t)
```
