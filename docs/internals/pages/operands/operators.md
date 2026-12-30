title: Operators
tab: Checking operators
chapter: 2.10
place: 2
need: Required.
search: S

```pseudo | One.
binary(e, hint):
    if e.op = "|>":
        return elsewhere(e, hint, false)
    if e.op = "??": return coalesced(e)
    if e.op in ["&&", "||"]:
        return logic(e)
    if compares(e.op):
        if waits(e.lhs):
            y <- valued(e.rhs, none)
            x <- valued(e.lhs, y.type)
        else:
            x <- valued(e.lhs, none)
            y <- valued(e.rhs,
                beside(x, none))
    else:
        x <- valued(e.lhs, hint)
        y <- valued(e.rhs,
            beside(x, hint))
    if x.mode = Invalid
            or y.mode = Invalid:
        return invalid()
    if e.op in ["<<", ">>"]:
        return shift(e, x, y, hint)
    if compares(e.op):
        return comparison(e, x, y)
    return arithmetic(e, x, y)

beside(x, hint):
    if x.mode = Invalid
            or untyped(x.type):
        return hint
    return x.type

compares(o):
    return o in ["==", "!=", "<", "<=",
        ">", ">="]

waits(e):
    return startsWith(code(e), ".")
        or code(e) = "None"
```

```pseudo | Two.
together(x, y, o):
    bad <- basic(Invalid)
    if x.type = bad or y.type = bad:
        return bad
    if untyped(x.type)
            and untyped(y.type):
        if sortOf(x.type)
                /= sortOf(y.type):
            error(o, "mismatched",
                x.type, y.type)
            return bad
        return later(x.type, y.type)
    if untyped(x.type):
        return taken(x, y.type, o,
            x.type, y.type)
    if untyped(y.type):
        return taken(y, x.type, o,
            x.type, y.type)
    if identical(x.type, y.type):
        return x.type
    if not (under(x.type) is Union
            and under(y.type) is Union):
        if assignable(y.type, x.type)
                = ok:
            return x.type
        if assignable(x.type, y.type)
                = ok:
            return y.type
    error(o, "mismatched", x.type,
        y.type)
    return bad

taken(c, t, o, left, right):
    if not (wholeFraction(c)
            and kindIn(t, integers())):
        why <- assignable(c.type, t)
        if why /= ok:
            error(o, "mismatched, why",
                left, right, why)
            return basic(Invalid)
    if fitsBeside(c, t, o): return t
    return basic(Invalid)

fitsBeside(c, t, o):
    if c.const = none: return true
    ms <- [t]
    if param(t):
        ms <- members(
            unalias(t).constraint)
    for m in ms:
        b <- basicOf(m)
        if under(m) is Union:
            i <- member(under(m), c.type,
                c.const)
            if i /= none:
                b <- basicOf(
                    under(m).members[i])
        b <- b
            ?? basicOf(default(c.type))
        why <- ok
        if b /= none:
            why <- fits(c.const, b)
        if why /= ok:
            if o = "&"
                    and kindIn(t, integers())
                    and negative(c.const):
                error(o, "clears bits",
                    c.type, t, why,
                    inverted(c.const))
            else:
                error(o, "mismatched, why",
                    c.type, t, why)
            return false
    return true
```

```pseudo | Three.
kindIn(t, kinds):
    u <- under(t)
    if u is Basic: return u.kind in kinds
    if not param(t): return false
    ms <- members(unalias(t).constraint)
    return len(ms) > 0
        and all(not param(m)
            and kindIn(m, kinds)
            for m in ms)

basicOf(t):
    u <- under(t)
    if u is Basic: return u
    if not param(t): return none
    ms <- members(unalias(t).constraint)
    if len(ms) > 0 and all(under(m)
            is Basic for m in ms):
        return under(ms[0])
    return none

integers():
    return [Int, I8, I16, I32, I64,
        Uint, U8, U16, U32, U64, Uintptr,
        UntypedInt, UntypedRune]

numbers():
    return integers() + [F32, F64,
        UntypedFloat, Complex64,
        Complex128]

texts():
    return [String, UntypedString]

truths():
    return [Bool, UntypedBool]

sortOf(t):
    if t.kind in numbers(): return Number
    if t.kind in texts(): return Text
    if t.kind in truths(): return Truth
    return Nothing

later(a, b):
    if rank(b) > rank(a): return b
    return a

rank(t):
    if t.kind = UntypedInt: return 1
    if t.kind = UntypedRune: return 2
    if t.kind = UntypedFloat: return 3
    return 0

wholeFraction(x):
    return x.const /= none
        and x.type = basic(UntypedFloat)
        and whole(x.const)
```

```pseudo | Four.
arithmetic(e, x, y):
    t <- together(x, y, e.op)
    if t = basic(Invalid):
        return invalid()
    ks <- numbers()
    if e.op = "+": ks <- ks + texts()
    if e.op in ["%", "&", "|", "^",
            "&^"]:
        ks <- integers()
    if not kindIn(t, ks):
        return error(e.op, "not defined",
            e.op, t)
    if x.const = none or y.const = none:
        return value(t)
    if not usable(x.const, t)
            or not usable(y.const, t):
        return value(t)
    if e.op in ["/", "%"]
            and zero(y.const):
        return error(e.op,
            "division by zero")
    v <- calc(e.op, x.const, y.const,
        kindIn(t, integers()))
    return result(t, v, e)

usable(v, t):
    if kindIn(t, texts()):
        return formOf(v) = Text
    return formOf(v) in [Whole, Fraction]

result(t, v, at):
    b <- basicOf(t)
    if b /= none and not untyped(b)
            and (formOf(v) = Whole
                or formOf(v) = Fraction
                and b.kind in [F32, F64])
            and fits(v, b) /= ok:
        error(at, "result overflows", v,
            t)
        return value(t)
    return constant(t, v)
```

```pseudo | Five.
comparison(e, x, y):
    n <- basic(UntypedNil)
    if x.type = n or y.type = n:
        for t in [x.type, y.type]:
            if under(t) is Pointer
                    and not legacy:
                error(e.op, "nil pointer",
                    t)
                return value(
                    basic(UntypedBool))
        if x.type = y.type:
            return error(e.op,
                "nil and nil", e.op)
    t <- together(x, y, e.op)
    if t = basic(Invalid):
        return invalid()
    if e.op in ["==", "!="]:
        if x.type /= n and y.type /= n
                and not untyped(t):
            p <- withoutEq(t)
            if p /= none:
                return noEq(e, t, p)
    else if not kindIn(t, integers()
            + [F32, F64, UntypedFloat]
            + texts()):
        return error(e.op, "not defined",
            e.op, t)
    if x.const = none or y.const = none:
        return value(basic(UntypedBool))
    return constant(basic(UntypedBool),
        calc(e.op, x.const, y.const,
            false))

noEq(e, t, p):
    if not param(p):
        return error(e.op, "not defined",
            e.op, t)
    may <- "a type without =="
    if members(unalias(p).constraint)
            = []:
        may <- "any type"
    if param(t):
        return error(e.op, "T without ==",
            e.op, t, may, p)
    return error(e.op, "part without ==",
        e.op, t, p, may)
```

```pseudo | Six.
logic(e):
    b <- basic(Bool)
    x <- valued(e.lhs, b)
    y <- valued(e.rhs, b)
    if x.mode = Invalid
            or y.mode = Invalid:
        return invalid()
    if not kindIn(x.type, truths())
            or not kindIn(y.type,
                truths()):
        return error(e.op, "needs bools",
            e.op, x.type, y.type)
    if x.const /= none
            and y.const /= none:
        return constant(
            basic(UntypedBool),
            calc(e.op, x.const, y.const,
                false))
    return value(x.type)

shift(e, x, y, hint):
    if not kindIn(x.type, integers())
            or not kindIn(y.type,
                integers()):
        return error(e.op, "shift", x.type,
            y.type)
    if y.const /= none:
        if negative(y.const):
            return error(e.rhs,
                "negative shift", e.rhs)
        if x.const /= none:
            if e.op = "<<"
                    and not zero(x.const)
                    and (count(y.const)
                        ?? 131072)
                        >= 131072:
                return error(e.rhs,
                    "too long a shift",
                    e.rhs)
            return result(x.type,
                calc(e.op, x.const,
                    y.const, true), e)
        if count(y.const) = none:
            return error(e.rhs,
                "shift beyond u64", e.rhs)
    if not untyped(x.type):
        return value(x.type)
    if hint /= none
            and kindIn(hint, integers()):
        return value(hint)
    return value(basic(UntypedInt))
```

```pseudo | Seven.
prefix(e, hint):
    if e.op = "&":
        return address(e, hint)
    if e.op = "*": return pointed(e)
    if e.op = "<-": return received(e)
    if e.op = "!":
        x <- valued(e.operand,
            basic(Bool))
        ks <- truths()
        need <- "needs a bool"
    else:
        x <- valued(e.operand, hint)
        ks <- numbers()
        need <- "needs a number"
    if x.mode = Invalid: return x
    if not kindIn(x.type, ks):
        return error(e.op, need, e.op,
            x.type)
    if e.op in ["^", "~"] and basicOf(
            x.type).kind not in
            integers():
        return error(e.op,
            "needs an integer", e.op,
            x.type)
    if x.const = none:
        return value(x.type)
    return result(x.type, turned(e.op,
        x.const, x.type), e)

pointed(e):
    x <- expr(e.operand, none)
    if x.mode = Invalid: return x
    if x.mode = TypeExpr:
        return typeOperand(
            Pointer(elem: x.type))
    u <- under(x.type)
    if u is Pointer:
        return variable(u.elem, false)
    if noOperand(x, e.operand)
            or x.type = basic(Invalid):
        return invalid()
    return error(e.op, "not a pointer",
        x.type)

received(e):
    if not legacy and not tasks:
        error(e.op, "arrow of a channel")
    x <- valued(e.operand, none)
    if x.mode = Invalid: return x
    u <- coreOf(x.type)
    if u is Chan: return value(u.elem)
    return error(e.op, "not a channel",
        x.type)

isTest(e):
    x <- valued(e.value, none)
    u <- none
    if x.mode /= Invalid
            and x.type /= basic(Invalid):
        u <- under(x.type)
        if u is not Union:
            error(e, "is without a union",
                e.value, x.type)
            u <- none
    if code(e.typ) = "nil":
        if u /= none and not u.hasNil:
            error(e.typ, "no nil in it")
    else:
        t <- typeOf(e.typ)
        if u /= none
                and t /= basic(Invalid)
                and not isMember(t, u):
            error(e.typ, "not in it", t)
    return value(basic(Bool))
```
