title: T implements
tab: tab implements
chapter: 2.5
place: 2
need: Required.
search: x.

```pseudo | x
hasMethods(v, t, i):
    for m in allOf(i):
        r <- hasMethod(v, t, m)
        if r /= ok: return r
    return ok

hasMethod(v, t, m):
    no <- text(v) + " does not implement "
        + text(t) + ": "
    r <- methodFor(v, m)
    if r = none or static(v):
        return no + "missing method "
            + shown(m)
    h <- r.method
    if not sameName(h, m):
        return no + "missing method "
            + shown(m) + " (it has "
            + shown(h) + ": a method is "
            + "named as it is declared)"
    if not same(typesOf(h.sig.params),
            typesOf(m.sig.params))
            or not same(
                typesOf(h.sig.results),
                typesOf(m.sig.results)):
        return no + "method " + m.name
            + " has type " + text(h.sig)
            + ", not " + text(m.sig)
    if own(h) and upper(m)
            and not upper(h):
        return no + "method " + h.name
            + " must be pub, as "
            + text(t) + "'s is"
    if own(h) and own(m) and upper(h)
            and not upper(m):
        return no + "method " + h.name
            + " is pub and " + text(t)
            + "'s is not: make both pub, "
            + "or neither"
    vu <- under(v)
    if h.mut and not r.pointer
            and vu is not Pointer
            and vu is not Interface:
        return no + m.name + " takes "
            + "&self, so it is a method "
            + "of *" + text(v)
    return ok
```

```pseudo | x
static(v):
    n <- unalias(v)
    if n is Pointer: n <- unalias(n.elem)
    return n is Named and n.targs /= []
        and n.pkg /= none
        and n.pkg.path in
            ["gloss/prelude",
            "internal/core",
            "gloss/std/sync"]
```

```pseudo | x
exactMethod(v, name, depth):
    if depth > 8: return none
    b, via <- base(v)
    if b is TypeParam:
        return exactMethod(b.constraint,
            name, depth + 1)
    ms <- ownMethods(b)
    m <- first(m for m in ms
            if m.name = name and m.pub)
        ?? first(m for m in ms
            if m.goName = name
            and name /= "")
        ?? first(m for m in ms
            if m.name = name)
    if m /= none:
        return Found(method: m,
            pointer: via)
    u <- under(b)
    if u is not Struct: return none
    for f in u.fields:
        if f.embedded:
            r <- exactMethod(f.typ, name,
                depth + 1)
            if r /= none:
                return Found(
                    method: r.method,
                    pointer: r.pointer
                        or via)
    return none

ownMethods(b):
    u <- under(b)
    if u is Interface: return allOf(u)
    if b is Named: return methods(b)
    return []
```

```pseudo | x
methodFor(v, m):
    if m.goName /= ""
            and m.goName /= m.name:
        r <- method(v, m.goName)
        if r /= none
                and sameName(r.method, m):
            return r
    return method(v, m.name)

method(v, name):
    return exactMethod(v, name, 0)
        ?? otherMethod(v, name, 0)

otherMethod(v, name, depth):
    if depth > 8: return none
    b, via <- base(v)
    if b is TypeParam:
        return otherMethod(b.constraint,
            name, depth + 1)
    ms <- ownMethods(b)
    m <- first(m for m in ms if m.pub
            and m.name = name)
        ?? first(m for m in ms if m.pub
            and fold(m.name, name))
        ?? first(m for m in ms
            if m.name = name)
        ?? first(m for m in ms
            if fold(m.name, name) or
            norm(m.name) = norm(name))
    if m /= none:
        return Found(method: m,
            pointer: via)
    u <- under(b)
    if u is not Struct: return none
    for f in u.fields:
        if f.embedded:
            r <- otherMethod(f.typ, name,
                depth + 1)
            if r /= none:
                return Found(
                    method: r.method,
                    pointer: r.pointer
                        or via)
    return none
```

```pseudo | x
sameName(h, m):
    if h.name /= m.name and asDeclared(h)
            and asDeclared(m):
        return false
    return marked(h) = marked(m)

asDeclared(m):
    return m.pkg /= none and m.pkg.gloss
        and not goNamedPath(m.pkg.path)
        and not startsWith(m.name,
            "Gloss_")
        and not startsWith(m.name,
            "gloss_")

marked(m):
    if m.goName /= "":
        return endsWith(m.goName, "~")
    return ascii(m.name)
        and asDeclared(m)

ascii(name):
    return name /= "" and name[0] >= "A"
        and name[0] <= "Z"

upper(m):
    if m.goName /= "":
        return ascii(m.goName)
    return m.pub or ascii(m.name)

own(m):
    return m.pkg /= none
        and shrunkPath(m.pkg.path)
        and not basePath(m.pkg.path)

shown(m):
    if m.name = "" or asDeclared(m):
        return m.name
    return lower(m.name[:1]) + m.name[1:]
```

```pseudo | x
withTag(name, pub, tag):
    if name = "" or name = "_"
            or name[0] >= "a"
            and name[0] <= "z":
        return tag
    mark <- ""
    if pub and ascii(name):
        mark <- 'gloss:"cap"'
    else if pub:
        mark <- 'gloss:"pub"'
    else if capital(name):
        mark <- 'gloss:"private"'
    if mark = "" or tag = "":
        return mark + tag
    return mark + " " + tag
```
