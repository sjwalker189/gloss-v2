title: T comparable
tab: tab comparable
chapter: 2.3
place: 3
need: Required.
search: x.

```pseudo | x
withoutEq(t):
    return part(t, [], true)

comparable(t):
    return part(t, [], false) = none
```

```pseudo | x
part(t, seen, strict):
    p <- unalias(t)
    if p is TypeParam:
        if p in seen: return none
        append p to seen
        if strict:
            if hasEq(p.constraint, seen):
                return none
            return t
        if under(p) is Interface:
            return none
        return part(p.constraint, seen,
            strict)
    u <- under(t)
    if u is Pointer, Chan or Interface:
        return none
    if u is Basic:
        if u.kind = UntypedNil: return t
        return none
    if u is Slice, MapType, Signature
            or ConstArg:
        return t
    if u is Union:
        return firstPart(u.members, seen,
            strict)
    if len(seen) > 400 or t in seen:
        return none
    if u is Array:
        return part(u.elem, seen, strict)
    if u is Enum and any(identical(e, t)
            for e in seen):
        return none
    append t to seen
    if u is Tuple:
        return firstPart(u.elems, seen,
            strict)
    if u is Struct:
        return firstPart(
            typesOf(u.fields), seen,
            strict)
    for w in u.variants:
        q <- firstPart(typesOf(w.fields),
            seen, strict)
        if q /= none: return q
    return none

firstPart(ts, seen, strict):
    for t in ts:
        q <- part(t, seen, strict)
        if q /= none: return q
    return none
```

```pseudo | x
hasEq(c, seen):
    if c = basic(Invalid): return true
    if param(c): return false
    u <- under(c)
    if u is not Interface:
        return part(c, seen, true) = none
    if u.comparable
            or any(hasEq(e, copy(seen))
                for e in u.embeddeds):
        return true
    return len(u.terms) > 0
        and all(part(x.typ, seen, true)
                = none for x in u.terms)
```

```pseudo | x
noZero(t):
    return noZeroIn(t, 0)

noZeroIn(t, depth):
    if depth > 10 or legacy:
        return false
    n <- unalias(t)
    if n is Named and n.pkg /= none
            and (legacyPath(n.pkg.path)
                or not n.pkg.gloss):
        return false
    u <- under(t)
    if u is Pointer: return true
    if u is Struct:
        return any(noZeroIn(f.typ,
            depth + 1) for f in u.fields)
    if u is Array:
        return u.len > 0
            and noZeroIn(u.elem,
                depth + 1)
    if u is Tuple:
        return any(noZeroIn(e, depth + 1)
            for e in u.elems)
    return false
```
