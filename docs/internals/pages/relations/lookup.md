title: T lookup
tab: tab lookup
chapter: 2.5
place: 1
need: Required.
search: x.

```pseudo | x
lookup(t, name):
    return exact(t, name, 0)
        ?? respelled(t, name, 0)

base(t):
    b <- unalias(t)
    p <- under(b)
    if p is Pointer and b is not Named:
        return unalias(p.elem), true
    return b, false
```

```pseudo | x
exact(t, name, depth):
    if depth > 8: return none
    b, via <- base(t)
    if b is Named:
        s <- exactOf(b, name, via)
        if s /= none: return s
    if b is TypeParam:
        return exact(b.constraint, name,
            depth + 1)
    u <- under(b)
    if u is Interface:
        m <- first(m for m in allOf(u)
            if m.name = name)
        if m = none: return none
        return Method(method: m,
            pointer: via)
    if u is not Struct: return none
    f <- first(f for f in u.fields
        if f.name = name)
    if f /= none:
        return Field(field: f,
            pointer: via)
    for f in u.fields:
        if f.embedded:
            s <- exact(f.typ, name,
                depth + 1)
            if s /= none: return s
    return none
```

```pseudo | x
exactOf(n, name, via):
    ms <- [m for m in methods(n)
        if m.name = name]
    if ms = []: return none
    m <- first(m for m in ms if m.pub)
    if m /= none:
        f <- privateField(under(n), name,
            0)
        if f /= none:
            return Field(field: f,
                pointer: via)
    if m = none:
        m <- ms[0]
        if m.pkg /= current
                and m.pkg /= none
                and (not m.pkg.gloss
                or basePath(m.pkg.path)):
            f <- pubField(under(n), name,
                0)
            if f /= none:
                return Field(field: f,
                    pointer: via)
    return Method(method: m, pointer: via)
```

```pseudo | x
privateField(t, name, depth):
    if depth > 8: return none
    u <- under(t)
    if u is Pointer: u <- under(u.elem)
    if u is not Struct: return none
    f <- first(f for f in u.fields
        if f.name = name and not f.pub)
    if f /= none: return f
    for e in u.fields:
        if e.embedded:
            f <- privateField(e.typ, name,
                depth + 1)
            if f /= none: return f
    return none
```

```pseudo | x
allOf(i):
    out <- copy(i.methods)
    for e in i.embeddeds:
        u <- under(e)
        if u is Interface:
            for m in allOf(u):
                if not any(x.name = m.name
                        for x in out):
                    append m to out
    return out
```

```pseudo | x
fold(a, b):
    return len(a) = len(b) and len(a) > 0
        and lower(a[:1]) = lower(b[:1])
        and a[1:] = b[1:]

respelled(t, name, depth):
    if depth > 8: return none
    b, via <- base(t)
    if b is TypeParam:
        return respelled(b.constraint,
            name, depth + 1)
    ms <- []
    if b is Named: ms <- methods(b)
    ps <- [m for m in ms
        if m.pub and fold(m.name, name)]
    if b is Named and ps = []:
        f <- pubField(under(b), name, 0)
        if f /= none:
            return Field(field: f,
                pointer: via)
    m <- first(m for m in ps + ms
        if fold(m.name, name))
    if m /= none:
        return Method(method: m,
            pointer: via)
    u <- under(b)
    if u is Struct:
        f <- anySpelling(u.fields, name)
        if f /= none:
            return Field(field: f,
                pointer: via)
        for f in u.fields:
            if f.embedded:
                s <- respelled(f.typ,
                    name, depth + 1)
                if s /= none: return s
    if u is Interface:
        m <- first(m for m in allOf(u)
            if fold(m.name, name) or
            norm(m.name) = norm(name))
    m <- m ?? first(m for m in ms if
        norm(m.name) = norm(name))
    if m = none: return none
    return Method(method: m, pointer: via)

anySpelling(fs, name):
    return first(f for f in fs
            if f.name = name)
        ?? first(f for f in fs
            if fold(f.name, name))
        ?? first(f for f in fs if
            norm(f.name) = norm(name))
```

```pseudo | x
pubField(t, name, depth):
    if depth > 8: return none
    u <- under(t)
    if u is Pointer: u <- under(u.elem)
    if u is not Struct: return none
    fs <- [f for f in u.fields if f.pub]
    f <- first(f for f in fs
            if fold(f.name, name))
        ?? first(f for f in fs if
            norm(f.name) = norm(name))
    if f /= none: return f
    for e in u.fields:
        if e.embedded:
            f <- pubField(e.typ, name,
                depth + 1)
            if f /= none: return f
    return none
```
