title: Tuples, lists and objects
tab: Checking literals
chapter: 2.10
place: 4
need: Required. Objects are needed only for programs that have them.
search: How the Gloss checker types a tuple, a list literal and an object in braces, with an expected type and without one. It has the rules for spreads, for which element decides the type of a list, for structs, maps and indexed lists written in braces, and all messages.

```operands-steps | Two lists. In the first the elements agree on a type among themselves. In the second each is told what is expected of it. The parts of the call belong to another chapter, and follow at the margin.
[1, 2.5]
List<Shape> <- [.Circle(1.0), s]
```

In `for s in [Shape.Circle(1.0), Shape.Rect(3.0, 4.0)]` nothing says what the list is made of. Its elements do: both are a `Shape`, so it is a `List<Shape>`. In `val xs: List<f64> = [1, 2]` it is the other way round. The list is told what it is, and hands `f64` to each element. So a literal with several parts has two procedures, one for each direction.

## Tuples

```pseudo | (a, b). e.elements are its expressions.
tuple(e, hint):
    es <- e.elements
    u <- none
    if hint /= none: u <- under(hint)
    if u is Struct
            and len(u.fields) = len(es):
        if closedHere(e, hint, es):
            return value(hint)
        for i from 0 to len(es) - 1:
            t <- u.fields[i].typ
            ours(es[i], u.fields[i],
                hint)
            fit(valued(es[i], t), t,
                es[i], "struct value")
        return value(hint)
    if len(es) = 0:
        return value(void)
    want <- []
    if u is Tuple: want <- u.elems
    asWanted <- u is Tuple
        and len(want) = len(es)
    ts <- []
    for i from 0 to len(es) - 1:
        w <- none
        if i < len(want): w <- want[i]
        x <- valued(es[i], w)
        if w /= none and (assignable(
                x.type, w) = ok
                or wholeFraction(x)
                and mayBeWhole(w)):
            if not untyped(x.type):
                changed(es[i], x, w)
            holds(x, w, es[i],
                "tuple element")
            append w to ts
        else:
            asWanted <- false
            append noNil(settled(x,
                es[i]), es[i]) to ts
    if asWanted: return value(hint)
    return value(Tuple(elems: ts))
```

Three cases are in it:

- **A struct is expected**, with as many fields as the tuple has elements. Then this makes the struct, with the fields in their order: `val p: Point = (1, 2)`. What another package has closed or keeps private is refused, as for [an object](#a-struct), which has the two procedures `closedHere` and `ours`. A checker easily forgets both here, and then a tuple can write the private fields of a `time.Instant`.
- **A tuple is expected.** Each element gets the type at its place, and takes it if it can. If all do, and none is missing, the whole has the expected type.
- **Nothing helpful is expected.** Each element has its own type, and a constant its default one.

An element that cannot take its type keeps its own, without a message. The tuple then has a type that differs from the expected one, and [`fit`](fitting.md) says so for the whole. `changed` notes a conversion for the element, but not for a constant: the later stage sees an untyped constant in a tuple whose type is known.

{{check operands-gives}}
| Expression | Expected | Mode | Type |
| --- | --- | --- | --- |
| `(1, 'a')` | nothing | `Value` | `(int, i32)` |
| `(1, 'a')` | `(f64, any)` | `Value` | `(f64, any)` |
| `(1, 2)` | `Point` | `Value` | `Point` |

## Lists

```pseudo | [a, b], with the expected type hint or none.
list(e, hint):
    h <- hint
    if h /= none and under(h) is Union:
        h <- first(m for m
            in under(h).members
            if under(m) is Slice) ?? h
    u <- none
    if h /= none: u <- under(h)
    if u is Slice and not open(u.elem):
        return listOf(e, h, u.elem)
    if u is Array:
        n <- len(e.elements)
        if u.lenOf = none and u.len >= 0
                and n > u.len and shrunk:
            error(e.elements[u.len],
                "too many elements",
                several(n, "element"),
                local(h), u.len)
        return listOf(e, h, u.elem)
    if u is Struct, MapType, Basic
            or Enum:
        if h /= basic(Invalid):
            error(e, "list as another",
                local(h))
        for v in e.elements:
            valued(v, none)
        return invalid()
    return freeList(e)
```

An array may get fewer elements than it has, and the others are zero. `u.lenOf` is the parameter that a length is, as in `Array<T, N>`, and `len` is below 0 for `Array<T, _>`: in both cases nothing is counted. `open(t)` is true if a type parameter in `t` is still [[to be found => 2.12]]. Such a hint would tie the elements to a type that nobody knows, so it is dropped.

If a union is expected that has a list among its types, the first such list is.

```pseudo | The type is known: each element has to fit it.
listOf(e, t, elem):
    for v in e.elements:
        if v is SpreadExpr:
            spreadIn(v.value, elem, t)
        else:
            fit(valued(v, elem), elem, v,
                "list element")
    fullArray(e, t)
    return value(t)

fullArray(e, t):
    u <- under(t)
    n <- len(e.elements)
    if u is not Array: return none
    if n = u.len: return none
    if not blank(u.elem): return none
    all <- text(u.len)
    if u.lenOf /= none:
        all <- u.lenOf.name
    has <- "no element"
    if n > 0:
        has <- text(n) + " of " + all
            + " elements"
    error(e, "too few elements", local(t),
        has, noValue(u.elem), all)

blank(t):
    return noZero(t)
        and not runtimePath(current.path)
```

What an array gets no element for is zero, so its elements have to have a zero value then. `blank` leaves out [the runtime](../ref/path-rules.md), whose packages start with arrays of pointers that nothing has set. If the elements are of a type parameter's type, the answer waits for [[the instances => 2.3]].

### Without an expected type

```pseudo | The first element that has a type decides. Constants before it wait in early, as pairs of an operand and its node, and c is the type that they have together.
freeList(e):
    if e.elements = []:
        return error(e, "empty list")
    t <- none
    early <- []
    c <- none
    for v in e.elements:
        s <- none
        if v is SpreadExpr:
            s <- spreadIn(v.value, t,
                none)
        else:
            x <- valued(v, t)
            if x.mode = Invalid: s <- none
            else if t /= none:
                fit(x, t, v,
                    "list element")
            else if not untyped(x.type):
                s <- x.type
            else:
                append [x, v] to early
                if c = none: c <- x.type
                else if agree(c, x.type):
                    c <- later(c, x.type)
                else:
                    error(v, "cannot use",
                        v, operand(x),
                        default(c),
                        "list element")
        if t = none and s /= none:
            t <- s
            for p in early:
                fit(p[0], t, p[1],
                    "list element")
    if t = none:
        t <- noNil(default(
            c ?? basic(Invalid)),
            e.elements[0])
        for p in early:
            settledAs(p[0], t, p[1])
    return value(Slice(elem: t))

agree(a, b):
    return assignable(b, default(a)) = ok
        or assignable(a, default(b)) = ok
```

Take `[1, n, 2.5]`. The 1 waits. `n` is an `int`, so the list is one of `int`: the 1 is compared with it now, and 2.5 later, which is refused. In `[1, 2.5]` no element has a type. The two agree on untyped float, whose default is `f64`.

Every element after the first typed one has to fit it, with a type of its own or without. To compare the untyped ones alone would be a serious fault. `[n, r]` hands `int` to `r`, gets an `f64` back, and would call the whole a `List<int>`. The next stage converts an element to the type of the list, so an `r` of 2.7 would become 2 without a word, and an `n` of 65 in `[word, n]` would become `"A"`.

{{check operands-says}}
| In `ask` | What the checker says |
| --- | --- |
| `_ = [1, n, 2.5];` | `cannot use 2.5 (untyped float constant) as int value in list element` |
| `_ = [n, r];` | `cannot use r (variable of type f64) as int value in list element` |
| `_ = [1, "a"];` | `cannot use "a" (untyped string constant) as int value in list element` |
| `val z: List<int> = [n, r]; _ = z;` | `cannot use r (variable of type f64) as int value in list element` |
| `_ = [];` | `cannot infer type of empty list` |
| `_ = [nil];` | `nothing here says what type this nil is of: write the type` |
| `val z: Array<Point, 1> = [p, p]; _ = z;` | `the list has 2 elements, and Array<Point, 1> has room for 1` |
| `val z: List<int> \| string = [1]; _ = z;` | accepted |
| `val z: Array<*Pen, 3> = [q]; _ = z;` | `the literal of Array<*Pen, 3> gives 1 of 3 elements, and what it leaves out has no value: *Pen has no zero value: write a list of all 3` |
| `val z: Array<*Point, 2> = []; _ = z;` | `the literal of Array<*Point, 2> gives no element, and what it leaves out has no value: *Point has no zero value: write a list of all 2` |
| `val z: Array<Point, 3> = [p]; _ = z;` | accepted |

### Spreads

```pseudo | ...v in a list. The result is the type of the elements, or none. whole is the expected type of the list.
spreadIn(v, elem, whole):
    h <- none
    if elem /= none:
        h <- Slice(elem: elem)
    x <- valued(v, h)
    if x.mode = Invalid: return none
    if whole /= none
            and under(whole) is Array:
        error(v, "spread in an array", v,
            local(whole))
        return none
    u <- under(x.type)
    if u is not Slice:
        error(v, "spread of no list", v,
            local(x.type))
        return none
    if elem /= none and not identical(
            u.elem, elem):
        error(v, "spread of others", v,
            local(x.type), local(elem),
            local(u.elem))
        return none
    return u.elem
```

The elements are copied, so their type has to be the same and not only to fit: `[...ints]` is no `List<any>`. An array cannot take a spread, since nobody knows how many elements it brings.

A spread may also stand in a call, in a `yield` and in a struct. The parser takes it anywhere, so where it means nothing the checker has to say so:

```pseudo | ...v on its own. e.parent is the node around it.
spread(e, hint):
    x <- valued(e.value, hint)
    p <- e.parent
    if p is ListExpr or YieldStmt:
        return x
    if p is Arg:
        if not p.hasColon: return x
        return error(e, "spread, named",
            e.value)
    if p is EmbeddedExpr:
        if p.parent is Element:
            return error(e,
                "spread of children",
                e.value)
        return error(e,
            "spread of an attribute",
            e.value)
    return error(e, "spread nowhere",
        e.value)
```

A list and the arguments of a call look at the spread themselves. They reach this procedure only in the wrong places, `f(x: ...xs)` for example.

## Objects

`{x: 1, y: 2}` can be a struct, a map or a list with places. Only the expected type tells:

```pseudo | {...}. Each of e.entries is name: value, with n.label; key: value, with n.key; a value alone; or ...value, with n.isSpread.
object(e, hint):
    h <- hint
    if h /= none:
        if under(h) is Interface:
            h <- none
        else if under(h) is Union:
            h <- first(m for m
                in under(h).members
                if under(m)
                is MapType or Struct)
    if h = none: return freeMap(e)
    u <- under(h)
    if u is Pointer
            and under(u.elem) is Struct:
        object(e, u.elem)
        return value(h)
    s <- first(n for n in e.entries
        if n.isSpread)
    if u is not Struct and s /= none:
        error(s, "spread in no struct", s,
            local(h))
        for n in e.entries:
            valued(n.value, none)
        return invalid()
    if u is Struct:
        if closedHere(e, h, [n.value
                for n in e.entries]):
            return value(h)
        return structOf(e, h, u)
    if u is MapType:
        return mapOf(e, h, u)
    if u is Array or Slice
            and not any(n.key /= none
                and startsWith(
                    code(n.key), '"')
                for n in e.entries):
        return indexedOf(e, h, u.elem)
    if any(n.key /= none
            for n in e.entries):
        return error(e, "map as another",
            local(h))
    return error(e, "struct as another",
        local(h))
```

An interface that is expected says nothing about the fields, so it counts as no type. If a pointer to a struct is expected, a new struct is made and pointed to.

```pseudo | Whether t is a type that only another package can make. If so, the values es are looked at for their own mistakes.
closedHere(e, t, es):
    p <- opaqueIn(t)
    if p = none: return false
    error(e, "constructed", closed(t, p))
    for v in es:
        valued(v, none)
    return true
```

[Opaque types](fitting.md#opaque-types) have a page of their own, with `opaqueIn` and `closed`. `val z: tls.SessionStore = {};` is refused like `tls.SessionStore()`.

The entry `name: value` is no expression with a colon but a label, since it may name a field. An entry with any other expression before the colon, `"a": 1` or `(n): 1`, has a key.

### A struct

```pseudo | The fields by name, or all in order, or taken over from another struct.
structOf(e, t, u):
    names <- [label(n)
        for n in e.entries]
    named <- any(n.isSpread
        or n.label /= none
        for n in e.entries)
    froms <- []
    for i from 0 to len(names) - 1:
        n <- e.entries[i]
        if n.isSpread:
            s <- spreadFields(n, t, u,
                names, i)
            append s to froms
        else:
            append none to froms
            f <- none
            if n.label /= none:
                f <- fieldNamed(u,
                    names[i])
                if f = none:
                    error(n.label,
                        "no field", t,
                        n.label)
            else:
                if named and shrunk:
                    error(n,
                        "field without a "
                        + "name", n)
                else if i >= len(u.fields)
                        and shrunk:
                    error(n,
                        "too many fields",
                        t, several(len(
                        u.fields),
                        "field"))
                if i < len(u.fields):
                    f <- u.fields[i]
            given(n, f, t)
    if not named and 0 < len(names)
            and len(names)
            < len(u.fields):
        error(e, "too few fields", t,
            len(u.fields), len(names),
            u.fields[0].name)
        return value(t)
    if runtimePath(current.path):
        return value(t)
    places <- []
    for i from 0 to len(names) - 1:
        append i to places
    for i from 0 to len(u.fields) - 1:
        f <- u.fields[i]
        there <- i < len(names)
        if named:
            there <- any(gives(
                e.entries[k], names[k],
                froms[k], u, f)
                for k in places)
        if not there: leftOut(e, t, f)
    return value(t)

leftOut(e, t, f):
    o <- closedIn(f.typ)
    if hasDefault(t, f): return none
    if noZero(t) and noZero(f.typ):
        error(e, "missing field",
            f.name, noValue(f.typ))
    else if o /= none:
        error(e, "missing closed field",
            f.name,
            closed(o, opaqueIn(o)))

-- s is the struct that is taken over, or
-- none if that is in error
gives(n, name, s, u, f):
    if n.isSpread:
        return s = none or fieldNamed(s,
            f.name) /= none
    return name /= ""
        and fieldNamed(u, name) = f

several(n, what):
    if n = 1: return "1 " + what
    return text(n) + " " + what + "s"

label(n):
    if n.label = none: return ""
    return code(n.label)
```

```pseudo | The value of a field. Private fields of other packages cannot be given.
given(n, f, t):
    if f = none:
        valued(n.value, none)
        return none
    ours(n, f, t)
    h <- f.typ
    if h = basic(Invalid): h <- none
    fit(valued(n.value, h), f.typ,
        n.value, "struct value")

ours(at, f, t):
    if f.pkg /= none
            and f.pkg /= current
            and not f.pub
            and not f.embedded
            and f.pkg.gloss
            and not goNamedPath(
                f.pkg.path)
            and not goNamedPath(
                current.path):
        error(at, "field not ours",
            f.name, t, f.pkg.name)
```

Fields that are left out get their default or their zero value. `noZero(t)` is true if a type has none, as a pointer has not, and such a field has to be given, unless `hasDefault(t, f)` says that it is declared with a value of its own, `at: *int = &base`. If nobody asks this, the pointer has the bits of no address, and the program stops where it is used. The same is asked for `P(n: 1)`, [[the other way to write it => 2.11]].

A struct of a package that [may use `nil` for a pointer](../ref/path-rules.md) has a zero value whatever is in it, so its fields are never missing. And nobody but its own package can make the zero value of an opaque type, so a field that is one, or holds one, has to be given too:

```pseudo | The opaque type of another package that t is, or that a value of t has in it, or none.
closedIn(t):
    if opaqueIn(t) /= none: return t
    u <- under(t)
    ts <- []
    if u is Struct:
        ts <- [f.typ for f in u.fields]
    if u is Array: ts <- [u.elem]
    if u is Tuple: ts <- u.elems
    return first(closedIn(p) for p in ts
        if closedIn(p) /= none)
```

The message says what keeps a type from having a zero value:

```pseudo | What a message says of a type t for which noZero is true.
noValue(t):
    return lacking(t, zeroPart(t))

lacking(t, p):
    o <- opaqueIn(p)
    if o /= none:
        return say("no zero elsewhere",
            closed(p, o))
    u <- under(t)
    if identical(p, t):
        if u is Union:
            return say(
                "no zero in a union", t)
        return say("no zero", t)
    what <- "a pointer"
    if preludeKind(p) = "Result":
        what <- "a Result"
    else if under(p) is Chan:
        what <- "a channel"
    else if under(p) is Union:
        what <- text(p)
            + ", a union without nil"
    if u is Enum:
        return say("no zero first", t,
            u.variants[0].name, what)
    return say("no zero inside", t, what)
```

The later stage writes the default values into each struct that leaves such a field out, however the struct is written: `{n: 1}`, `P(n: 1)` or `P(...q)`.

```pseudo | ...v, entry i of a struct value: the fields of v that have a name of the struct. names are the labels of all entries.
spreadFields(n, t, u, names, i):
    x <- valued(n.value, t)
    if x.mode = Invalid
            or x.type = basic(Invalid):
        return none
    from <- under(x.type)
    if from is Pointer:
        from <- under(from.elem)
    if from is not Struct:
        error(n.value, "spread no struct",
            n.value, operand(x), local(t))
        return none
    for f in u.fields:
        g <- fieldNamed(from, f.name)
        if g /= none and not copied(g, f)
                and f.name not in
                    names[i + 1:]:
            how <- "spread, wrong type"
            if f.name in names[:i]:
                how <- "spread over it"
            error(n, how, f.name,
                local(g.typ),
                local(f.typ))
    return from

copied(g, f):
    if identical(g.typ, f.typ)
            or empty(g.typ):
        return true
    return optionPointer(f.typ) = none
        and under(f.typ) is not Union
        and assignable(g.typ, f.typ) = ok
```

A field that `v` has with another type must be given after the spread, where it takes the place of the copied one. Before it, it would be overwritten. A copy converts to an interface at most. `empty` is true for a type whose values have no bytes.

### A map

```pseudo | A map whose type is known, and whether name: value means the text "name".
mapOf(e, t, u):
    for n in e.entries:
        if n.key /= none:
            fit(valued(n.key, u.key),
                u.key, n.key, "map key")
        else if n.label /= none
                and not nameIsText(u.key):
            o <- findName(n.label)
            if o = none:
                error(n.label,
                    "undefined", n.label)
            else:
                fit(meant(o), u.key, n,
                    "map key")
        if n.key /= none
                or n.label /= none:
            fit(valued(n.value, u.elem),
                u.elem, n.value,
                "map value")
        else:
            valued(n.value, none)
            error(n.value, "no key given",
                code(n.value))
    return value(t)

nameIsText(key):
    return kindIn(key, texts())
        and not basePath(current.path)
```

In a `Map<string, int>` the entry `ink: 9` has the key `"ink"`, and in a map with other keys it is the value of the variable `ink`. In the [[base layer]] it is always the variable, as in Go.

```pseudo | A list or an array with places: {0: a, 4: b}.
indexedOf(e, t, elem):
    for n in e.entries:
        if n.key /= none:
            position(n.key)
        else if n.label /= none
                and findName(n.label)
                = none:
            error(n.label, "undefined",
                n.label)
        fit(valued(n.value, elem), elem,
            n.value, "list element")
    at <- [place(n) for n in e.entries]
    n <- len(at)
    if under(t) is Array:
        n <- under(t).len
    left <- n < 0
    for i from 0 to n - 1:
        if i not in at: left <- true
    if left and blank(elem):
        error(e, "elements left out",
            local(t), noValue(elem))
    return value(t)
```

`place(n)` is the number that the key or the label of an entry stands for, or `none` if it is no constant. `{1: a, 0: b}` gives both elements of a list. `{2: a}` leaves two of them without a value, and that is refused if they have no zero value.

Without an expected type every entry must have a key that is written as an expression. Keys and values each get a type like the elements of a list, with one difference: here every entry is compared.

```pseudo | A map whose type nobody has said. ku and vu are the types of the constants so far.
freeMap(e):
    if e.entries = []:
        return error(e, "empty map")
    if any(n.key = none
            for n in e.entries):
        for n in e.entries:
            valued(n.value, none)
        if any(n.key /= none
                for n in e.entries):
            return error(e,
                "map of no type")
        return error(e,
            "struct of no type")
    kt <- none
    vt <- none
    ku <- none
    vu <- none
    ks <- []
    vs <- []
    for n in e.entries:
        k <- valued(n.key, kt)
        append [k, n.key] to ks
        if untyped(k.type):
            ku <- later(ku ?? k.type,
                k.type)
        else: kt <- kt ?? k.type
        v <- valued(n.value, vt)
        append [v, n.value] to vs
        if untyped(v.type):
            vu <- later(vu ?? v.type,
                v.type)
        else: vt <- vt ?? v.type
    key <- kt ?? noNil(default(ku
        ?? basic(Invalid)), e)
    elem <- vt ?? noNil(default(vu
        ?? basic(Invalid)), e)
    for p in ks:
        fit(p[0], key, p[1], "map key")
    for p in vs:
        fit(p[0], elem, p[1],
            "map value")
    mapKey(ks[0][1], key)
    return value(MapType(key: key,
        elem: elem))
```

```pseudo | A key has to have ==.
mapKey(at, key):
    p <- withoutEq(key)
    if key = basic(Invalid)
            or p = none:
        return none
    if not param(p):
        error(at, "no key", key)
        return none
    may <- "a type without =="
    if members(unalias(p).constraint)
            = []:
        may <- "any type"
    if param(key):
        error(at, "T as a key", key, may,
            p)
    else:
        error(at, "part as a key", key, p,
            may)
```

{{check operands-says}}
| In `ask` | What the checker says |
| --- | --- |
| `_ = {"a": 1, "b": 2.5};` | accepted |
| `_ = {"a": n, "b": word};` | `cannot use word (variable of type string) as int value in map value` |
| `val z: Point = {x: 1, y: 2}; _ = z;` | accepted |
| `val z: Point = {1, 2, 3}; _ = z;` | `too many values in struct value: Point has 2 fields` |
| `val z: Point = {x: 1, 2}; _ = z;` | `2 names no field: a struct value's fields are all named (name: value) or all in the struct's order` |
| `val z: Point = {...p, y: 2}; _ = z;` | accepted |
| `val z: Map<string, int> = {n: 1}; _ = z;` | accepted |
| `val z: List<int \| string> = {1: 1}; _ = z;` | `the literal of List<int \| string> leaves out elements, which have no value: int \| string has no zero value (a union without nil): give each index from 0 on, or write a list` |
| `val z: List<*Pen> = {1: q, 0: q}; _ = z;` | accepted |
| `struct P { at: *int, n: int } struct Q { p: P, n: int } fn f() Q { return {n: 1}; }` | `missing field p: P has no zero value (it holds a pointer)` |
| `struct Q { r: (int, Result<int, string>), n: int } fn f() Q { return {n: 1}; }` | `missing field r: (int, Result<int, string>) has no zero value (it holds a Result)` |
| `struct P { u: int \| string } struct Q { p: P, n: int } fn f() Q { return {n: 1}; }` | `missing field p: P has no zero value (it holds int \| string, a union without nil)` |
| `enum E { A(at: *int), B } struct Q { e: E, n: int } fn f() Q { return {n: 1}; }` | `missing field e: E has no zero value (its first variant, A, holds a pointer)` |
| `struct N { n: int } struct Q { n: int, at: *int } fn f(n: N) Q { return {...n}; }` | `missing field at: *int has no zero value` |
| `val z: Map<string, int> = {"a": 1, n}; _ = z;` | `n has no key: an entry of a map is written key: value` |
| `val z: any = {n: 1}; _ = z;` | `cannot infer type of struct value` |
| `_ = {[1]: 1};` | `List<int> cannot be a map's key: a key is compared with ==, which List<int> does not have` |
| `val z: int = {"a": 1}; _ = z;` | `cannot use map literal as int value` |

Two equal keys are no error. The later one counts.

## todo

```pseudo | todo, or todo "message", stands for code that is not written.
todo(e, hint):
    if e.message /= none:
        valued(e.message, none)
    if hint /= none: return value(hint)
    return Operand(mode: NoValue,
        type: basic(Invalid))
```

It takes the type that is expected. So a function that ends in `todo` can be compiled, and `val x = todo` cannot.

## Why two directions

A list could always be typed from its elements and then be converted. For `[.Circle(1.0), s]` there would be nothing to start from, and `[1, 2]` as a `List<any>` would first be a list of `int`, whose elements lie in memory in another way. Handing the type down makes one list of the right kind, and each element is converted by itself, in its place.
