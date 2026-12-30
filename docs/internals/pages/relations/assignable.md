title: T assignable
tab: tab assignable
chapter: 2.3
place: 2
need: Required.
search: x.

```pseudo | x
assignable(v, t):
    if identical(v, t): return ok
    if untyped(v): return constant(v, t)
    vu <- under(v)
    tu <- under(t)
    -- 3
    if not (named(v) and named(t))
            and not param(v)
            and not param(t)
            and identical(vu, tu):
        return ok
    -- 4
    if param(v) and not named(t)
            and tu is not Interface
            and allUnder(v, tu):
        return ok
    if param(t) and not named(v)
            and allUnder(t, vu):
        return ok
    -- 5
    if tu is Interface and not param(t):
        return implements(v, t)
    -- 6
    if tu is Union:
        if isMember(v, tu): return ok
        if vu is Union
                and (tu.hasNil
                    or not vu.hasNil)
                and all(isMember(m, tu)
                    for m in vu.members):
            return ok
    -- 7
    p <- optionPointer(t)
    if p /= none and vu is Pointer
            and not param(v)
            and assignable(v, p) = ok:
        return ok
    -- 8
    if vu is Chan and vu.dir = Both
            and tu is Chan
            and identical(vu.elem,
                tu.elem)
            and not (named(v)
                and named(t)):
        return ok
    return "cannot use value of type "
        + text(v) + " as " + text(t)
        + " value"
```

```pseudo | x
named(t):
    return unalias(t)
        is Named, Basic or TypeParam

param(t):
    return unalias(t) is TypeParam

isMember(t, union):
    return any(identical(t, m)
        for m in union.members)

allUnder(p, u):
    ms <- members(unalias(p).constraint)
    return len(ms) > 0
        and all(identical(under(m), u)
            for m in ms)
```

```pseudo | x
optionPointer(t):
    if not core(t, "Option"):
        return none
    u <- under(t)
    if u is not Enum: return none
    s <- first(w for w in u.variants
        if w.name = "Some")
    if s = none or len(s.fields) /= 1:
        return none
    p <- s.fields[0].typ
    if under(p) is not Pointer:
        return none
    return p

core(t, name):
    n <- unalias(t)
    if n is not Named: return false
    n <- n.origin ?? n
    return n.name = name
        and n.pkg /= none
        and n.pkg.path in
            ["gloss/prelude",
            "internal/core"]
```

```pseudo | x
untyped(t):
    return t is Basic and t.kind in
        [UntypedBool, UntypedInt,
        UntypedRune, UntypedFloat,
        UntypedString, UntypedNil]

constant(v, t):
    tu <- under(t)
    no <- "cannot use " + v.name
        + " constant as " + text(t)
        + " value"
    ms <- []
    if param(t):
        ms <- members(
            unalias(t).constraint)
        if ms = [] and not legacy:
            return no + ": " + text(t)
                + " may be any type"
    if v.kind = UntypedNil:
        return nilTo(t)
    if tu is Basic:
        if fits(v.kind, tu.kind):
            return ok
        return no
    if len(ms) > 0:
        if all(assignable(v, m) = ok
                for m in ms):
            return ok
        return no
    if tu is Interface:
        return implements(default(v), t)
    if tu is Union
            and any(assignable(v, m) = ok
                for m in tu.members):
        return ok
    return no
```

```pseudo | x
fits(from, to):
    if from = UntypedBool:
        return to = Bool
    if from = UntypedString:
        return to = String
    float <- to in [F32, F64,
        UntypedFloat,
        Complex64, Complex128]
    if from = UntypedFloat:
        return float
    return float or to in [Int, I8, I16,
        I32, I64, Uint, U8, U16, U32,
        U64, Uintptr,
        UntypedInt, UntypedRune]
```

```pseudo | x
nilTo(t):
    tu <- under(t)
    if tu is Slice, MapType, Signature,
            Interface or Chan:
        return ok
    if tu is Union and tu.hasNil:
        return ok
    if tu is Basic
            and tu.kind = UnsafePointer:
        return ok
    if core(t, "Option"): return ok
    if tu is not Pointer:
        return "nil is not a value of "
            + text(t)
    if legacy: return ok
    return "nil is not a value of "
        + text(t) + ": pointers are "
        + "never nil; an absent one is ?"
        + text(t)
```
