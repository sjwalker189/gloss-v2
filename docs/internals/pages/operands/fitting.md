title: Fitting a value to a type
tab: Implicit conversions
chapter: 2.10
place: 5
need: Required.
search: S

```pseudo | One.
fit(x, t, at, place):
    bad <- basic(Invalid)
    if x.mode = Invalid
            or x.type = bad or t = bad
            or open(t):
        return none
    p <- opaqueIn(t)
    if x.const /= none
            and untyped(x.type)
            and p /= none:
        error(at, "constant as opaque",
            closed(t, p), at)
        return none
    if x.type is Signature
            and x.type.tparams /= []:
        if under(t) is Signature:
            ofGeneric(x, t, at, place)
            return none
        if shrunk:
            error(at,
                "generic as another", at,
                t, x.type.tparams[0].name)
            return none
    if wholeFraction(x)
            and basicOf(t) /= none
            and basicOf(t).kind
                in integers():
        holds(x, t, at, place)
        return none
    u <- under(t)
    if u is Pointer
            and under(u.elem) is Enum
            and identical(u.elem,
                x.type):
        convert(at, Box, x.type, t)
        return none
    i <- iterated(t)
    if i /= none and not param(x.type)
            and under(x.type) is Slice
            and identical(i,
                under(x.type).elem):
        convert(at, ToSeq, x.type, t)
        return none
    if not identical(x.type, t):
        if p /= none:
            error(at, "becoming opaque",
                closed(t, p), x.type,
                place)
            return none
        q <- opaqueIn(x.type)
        if q /= none
                and u is not Interface:
            error(at, "used as another",
                closed(x.type, q), t,
                place)
            return none
    why <- assignable(x.type, t)
    if why /= ok:
        error(at, unfit(x, t, why), at,
            operand(x), t, place, why)
        return none
    changed(at, x, t)
    holds(x, t, at, place)

closed(t, p):
    if iterated(t) /= none:
        return say("only a generator", t)
    return say("only its package", t, p)

unfit(x, t, why):
    if x.type = basic(UntypedNil)
            and under(t) is Pointer:
        return "nil as a pointer"
    if startsWith(why, "cannot use"):
        return "cannot use"
    return "cannot use, why"
```

```pseudo | Two.
changed(at, x, t):
    if identical(x.type, t): return none
    u <- under(t)
    if untyped(x.type):
        if u is Interface or Union
                or param(t):
            convert(at, FromUntyped,
                x.type, t)
    else if u is Interface and under(
            x.type) is not Interface:
        convert(at, ToInterface, x.type,
            t)
    else if u is Union:
        convert(at, ToUnion, x.type, t)
    else if u is Pointer and identical(
            u.elem, x.type):
        convert(at, Box, x.type, t)
    else if isOption(t)
            and not isOption(x.type):
        convert(at, ToOption, x.type, t)
```

```pseudo | Three.
holds(x, t, at, place):
    if x.const = none
            or not untyped(x.type):
        return none
    own <- default(x.type)
    b <- basicOf(t)
    if b /= none:
        why <- fits(x.const, b)
        if why /= ok:
            error(at, "cannot use", at,
                why, t, place)
        return none
    u <- under(t)
    if u is Union and not param(t):
        if member(u, x.type, x.const)
                /= none:
            return none
        why <- fits(x.const, own)
        if any(identical(m, own)
                for m in u.members)
                and why /= ok:
            error(at, "own type", at, why,
                t, place, own)
            return none
        error(at, "no member holds it", at,
            t, place)
        return none
    why <- fits(x.const, own)
    if why /= ok:
        error(at, "own type", at, why, t,
            place, own)
```
