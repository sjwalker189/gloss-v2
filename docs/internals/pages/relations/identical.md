title: T identical
tab: tab identical
chapter: 2.3
place: 1
need: Required.
search: x.

```pseudo | x
unalias(t):
    while t is Alias:
        t <- t.rhs
    return t
```

```pseudo | x
identical(x, y):
    a <- unalias(x)
    b <- unalias(y)
    if a = b: return true
    if a is Basic and b is Basic:
        return a.kind = b.kind
    if a is Pointer and b is Pointer
            or a is Slice and b is Slice:
        return identical(a.elem, b.elem)
    if a is Array and b is Array:
        return a.len = b.len
            and a.lenOf = b.lenOf
            and identical(a.elem, b.elem)
    if a is MapType and b is MapType:
        return identical(a.key, b.key)
            and identical(a.elem, b.elem)
    if a is Chan and b is Chan:
        return a.dir = b.dir
            and identical(a.elem, b.elem)
    if a is Tuple and b is Tuple:
        return same(a.elems, b.elems)
    if a is Union and b is Union:
        return a.hasNil = b.hasNil
            and same(a.members, b.members)
    if a is Signature and b is Signature:
        return a.variadic = b.variadic
            and same(typesOf(a.params),
                typesOf(b.params))
            and same(typesOf(a.results),
                typesOf(b.results))
    if a is Struct and b is Struct:
        return sameFields(a.fields,
            b.fields)
    if a is Interface and b is Interface:
        return sameMethods(a, b)
    if a is ConstArg and b is ConstArg:
        return a.value = b.value
            and identical(a.typ, b.typ)
    if a is Named and b is Named:
        return (a.origin ?? a)
                = (b.origin ?? b)
            and same(a.targs, b.targs)
    return false
```

```pseudo | x
same(as, bs):
    if len(as) /= len(bs):
        return false
    for i from 0 to len(as) - 1:
        if not identical(as[i], bs[i]):
            return false
    return true

typesOf(vars):
    return [v.typ for v in vars]
```

```pseudo | x
sameFields(fs, gs):
    if len(fs) /= len(gs):
        return false
    for i from 0 to len(fs) - 1:
        if norm(fs[i].name)
                /= norm(gs[i].name):
            return false
        if not identical(fs[i].typ,
                gs[i].typ):
            return false
    return true
```

```pseudo | x
norm(name):
    n <- name
    if endsWith(n, "_"):
        n <- n[:len(n) - 1]
    if n = "": return name
    r <- 0
    while r < len(n) and n[r] >= "A"
            and n[r] <= "Z":
        r <- r + 1
    if r = 0: return n
    if r > 1 and r < len(n)
            and n[r] >= "a"
            and n[r] <= "z":
        r <- r - 1
    return lower(n[:r]) + n[r:]
```

```pseudo | x
sameMethods(a, b):
    if a.comparable /= b.comparable
            or len(a.terms)
                /= len(b.terms)
            or len(a.methods)
                /= len(b.methods):
        return false
    for m in a.methods:
        n <- first(x for x in b.methods
            if x.name = m.name)
        if n = none: return false
        if not identical(m.sig, n.sig):
            return false
    return true
```

```pseudo | x
default(t):
    if t is not Basic: return t
    if t.kind = UntypedBool:
        return basic(Bool)
    if t.kind = UntypedInt:
        return basic(Int)
    if t.kind = UntypedRune:
        return basic(I32)
    if t.kind = UntypedFloat:
        return basic(F64)
    if t.kind = UntypedString:
        return basic(String)
    return t
```

{{check relations-answers identical}}
| One type | Another | Answer |
| --- | --- | --- |
| `Meters` | `Length` | yes |
| `Meters` | `f64` | no |
