title: What a pattern means
tab: Names in patterns
chapter: 2.15
place: 2
need: Required.
search: How the Gloss checker reads a pattern against the type of the value it stands for. What a name can mean in a pattern, tuples and lists, variants with their parts in order and by name, the enum's name before the variant, unions and pointers to enums.

```patterns-steps | One name in three patterns. `Red` is a variant of the `Light`, `Limit` is a constant of the program, and `red` is a new name.
match light { Red => {}, red => {}, }
match n { Limit => {}, red => {}, }
```

A pattern has the form of an expression, and its names go the other way. In `Rect(w, h)` as an expression `w` has to be known. As a pattern it is made here. But `Red` in a pattern is not made here, nor is `Limit`. A name in a pattern can be one of four things, and the type of the value decides together with the scope:

| The name is | Then the pattern | Example |
| --- | --- | --- |
| a variant of the value's enum | takes this variant | `Red`, `Circle(r)` |
| a constant that is known here | takes the value that is equal to it | `Limit`, `u8.Max` |
| a type, and the value is a union | takes the values of this type | `int`, `List<int>` |
| anything else | takes every value and declares the name | `r`, `red` |

The last line is dangerous. In a language where all names look alike, a variant that is misspelled takes everything, and nobody hears of it. In Gloss [the first letter](../exprs/match.md#patterns) has decided before: a name with a capital letter is a `VariantPat` and never declares, one with a small letter is a `BindPat`. So `Rde` is an error. The danger is left for constants with small letters: if somebody deletes `const limit = 3`, the arm `limit => ...` takes everything. Then the arms below it are reported, if there are any.

## One procedure for each form

```pseudo | p is a pattern and t the type of the value that it stands against. bind declares a name with a type.
pattern(p, t):
    if p is BindPat: single(p, t)
    if p is VariantPat: variantIn(p, t)
    if p is LiteralPat: literalIn(p, t)
    if p is TuplePat: tupleIn(p, t)
    if p is ListPat: listIn(p, t)
    if p is TypePat: typeIn2(p, t)
    if p is OrPat:
        for q in p.alternatives:
            pattern(q, t)
        ns <- namesIn(p)
        if ns /= []:
            error(p, "names in an or",
                joined(ns))

tupleIn(p, t):
    u <- under(t)
    if p.named /= []:
        error(p.named[0],
            "names in a tuple")
        for f in p.named:
            pattern(f.pattern,
                basic(Invalid))
    else if u is Tuple and len(u.elems)
            /= len(p.elements):
        error(p, "another length", p,
            len(p.elements), local(t),
            len(u.elems))
    if u is not Tuple
            and t /= basic(Invalid)
            and not (p.elements = []
                and isVoid(t))
            and (not isUnion(t)
                or within(p)):
        error(p, "no tuple", local(t))
    for i from 0 to len(p.elements) - 1:
        e <- basic(Invalid)
        if u is Tuple
                and i < len(u.elems):
            e <- u.elems[i]
        pattern(p.elements[i], e)

isVoid(t):
    s <- unalias(t)
    return s is Struct and s.fields = []

listIn(p, t):
    u <- coreOf(t)
    e <- basic(Invalid)
    if u is Slice: e <- u.elem
    else if t /= basic(Invalid):
        error(p, "no list", t)
    rs <- [q for q in p.elements
        if q is RestPat]
    if len(rs) > 1:
        error(p, "more than one rest")
    for q in p.elements:
        if q is not RestPat:
            pattern(q, e)
        else if q.name /= none:
            newName(q, q.name, t)

newName(p, n, t):
    whole <- p
    while whole.parent is TuplePat,
            VariantPat, FieldPat
            or ListPat:
        whole <- whole.parent
    if code(n) in namesIn(whole):
        error(n, "declared twice", n)
    bind(n, t)
```

`_` and `...` have no line, for there is nothing to ask. Every new name is a `val`: an arm cannot assign to it.

A mistake does not end the work. Its parts are looked at against `Invalid`, against which nothing is wrong, so that their names are declared and the body of the arm does not report each of them. `[a, ...rest]` gives `rest` the type of the whole, so of a `type Row List<int>` the rest is a `Row`. An array has a fixed length and is not matched by a list pattern. One name twice, as in `(b, b)` or `[a, ...a]`, is refused as it is among the parameters of a function: the body could mean one of them only.

`namesIn(p)` are the names that `bind` has got from inside `p`, each once and sorted by their bytes. `within(p)` asks whether `p` is a part of a pattern:

```pseudo | Whether p is inside another pattern, or the pattern of an if val or a for val, and not an arm or an alternative of one.
within(p):
    up <- p.parent
    while up is OrPat:
        up <- up.parent
    return up is TuplePat, VariantPat,
        FieldPat, ListPat or DeclareStmt
```

## A name with a small letter

```pseudo | named(k, p) is the object that the name k has at the place of p, or none. constantNamed is the same for a constant.
single(p, t):
    n <- p.name
    o <- named(n, p)
    if o is TypeName and isUnion(t):
        typeWithin(p)
    else if o is TypeName and param(t)
            and not within(p):
        error(p, "type for a value", n,
            local(t), n)
    else if not constantAt(p, n, t):
        newName(p, n, t)

variantOf(t, n):
    e <- enumOf(t)
    if e = none: return none
    return first(v
        for v in under(e).variants
        if v.name = n)

enumOf(t):
    u <- under(t)
    if u is Enum: return t
    if u is Pointer
            and under(u.elem) is Enum:
        return u.elem
    return none
```

The name of a type can be a new name as well: `int` in `Some(int)` against a `?int` declares an `int`. It would be a trap where the reader expects types, so it is refused in a union, and as an arm where the value has the type of a parameter `T`.

`enumOf` looks through one pointer. A `*Light` is matched like a `Light`, without a mark in the pattern. An enum that [[holds itself => 2.8]] needs no such step here: in `enum Nat { Zero, Next(Nat) }` the part has the type `Nat`, and that it lies elsewhere in memory is the later stage's affair.

A type in a pattern is a whole arm, or one of its alternatives, and nothing else. Deeper inside, the later stage would have to test a tag in the middle of other tests:

```pseudo | errorOnce is error, but silent if the message before it was the same at the same place.
typeWithin(p):
    if within(p):
        errorOnce(p, "type within",
            code(p))

typeIn2(p, t):
    if t = basic(Invalid): return none
    if within(p):
        typeWithin(p)
    else if not isUnion(t):
        error(p, "type for a value",
            code(p), local(t), code(p))
    else:
        outside(p, t)

outside(p, t):
    for a in written(p):
        if a /= basic(Invalid)
                and not has(t, a):
            n <- "nil"
            if a /= none: n <- local(a)
            errorOnce(p,
                "not one of them", n,
                local(t))
            return none

namesUnion(p):
    if p is VariantPat
            and not namesType(p)
            or p is not VariantPat,
                BindPat:
        return false
    a <- typeIn(p)
    return a /= none
        and unalias(a) is Union
```

`outside` reports a type that the union does not have, of those that are [written](match.md#a-match-on-the-type) at `p`. The name of a union, `type Small = int | string`, stands for its types as an arm, as if they had been written there.

## A variant

```pseudo | p is a VariantPat. The last name of its path is the variant's, or that of a constant.
variantIn(p, t):
    n <- p.path[len(p.path) - 1]
    if isUnion(t)
            and not inUnion(p, n, t):
        return none
    e <- enumOf(t)
    if e /= none
            and not ofEnum(p, n, e):
        partsOfNothing(p)
        return none
    if n = "Some" and not p.hasDot
            and len(p.path) = 1
            and under(t) is Interface
            and not param(t):
        if len(p.args) /= 1
                or p.fields /= []:
            error(p, "one part", p, t)
        for q in p.args:
            pattern(q, t)
        return none
    v <- variantOf(t, n)
    if alone(p) and v = none
            and not p.hasDot
            and constantAt(p, n, t):
        return none
    if e /= none:
        o <- opaqueIn(e)
        if o /= none:
            error(p, "variant of opaque",
                closed(e, o), n)
            v <- none
        else if v = none:
            error(n, "no variant", t, n)
        else:
            chosenVariant(p, e, v)
    else if t /= basic(Invalid):
        noVariant(p, n, t)
    parts(p, n, v)

alone(p):
    return p.args = [] and p.fields = []
```

`chosenVariant` notes the variant at the node of the pattern. From this note the later stage knows [[which tag to compare => 3.5]].

`Some(x)` against an interface asks whether there is a value in it. `recover()` gives an `any`, which holds nothing if nobody has panicked. `x` is the same value again.

The parts are given in the order of the declaration, or by name:

```pseudo | The parts of p. v is its variant, or none.
parts(p, n, v):
    fs <- []
    if v /= none: fs <- v.fields
    if v /= none and len(p.args)
            > len(fs):
        error(p.args[len(fs)],
            "too many parts", n,
            howMany(len(fs)),
            len(p.args))
    if p.args /= [] and p.fields /= []:
        error(p, "both ways", n)
    for i from 0 to len(p.args) - 1:
        a <- basic(Invalid)
        if i < len(fs): a <- fs[i].typ
        pattern(p.args[i], a)
    seen <- []
    for q in p.fields:
        if code(q.name) in seen:
            error(q.name, "given twice",
                q.name)
        append code(q.name) to seen
        f <- first(f for f in fs
            if f.name = q.name)
        if f = none and fs /= []:
            f <- first(f for f in fs
                if f.name /= "" and
                sameLetters(f.name,
                    q.name))
            if f /= none:
                error(q.name,
                    "another case",
                    f.name, q.name)
            else:
                error(q.name, "no field",
                    n, q.name)
        else if v /= none and fs = []:
            error(q.name, "no parts", n,
                q.name)
        a <- basic(Invalid)
        if f /= none: a <- f.typ
        pattern(q.pattern, a)

howMany(n):
    if n = 0: return "no value"
    if n = 1: return "one value"
    return text(n) + " values"

partsOfNothing(p):
    for q in p.args:
        pattern(q, basic(Invalid))
    for q in p.fields:
        pattern(q.pattern,
            basic(Invalid))
```

Fewer parts than the variant has are no error: `Rect(w)` takes every rectangle, and `Rect` alone too. What is not named is not asked. But a part that is named twice is refused. `A(a: true, a: false)` would ask for both, and take nothing.

Where the value is of no enum, a variant has nothing to mean. The message says what the writer may have wanted:

```pseudo | t is no enum, and p no constant.
noVariant(p, n, t):
    u <- under(t)
    o <- none
    if len(p.path) = 1: o <- named(n, p)
    if u is Tuple:
        error(p, "variant of a tuple",
            p, t)
    else if u is Struct:
        error(p, "variant of a struct",
            t)
    else if u is Interface and alone(p)
            and o is TypeName:
        error(p, "type for an interface",
            n)
    else if o is Var:
        error(p, "variable", code(p),
            local(t), n)
    else if o is TypeName:
        error(p, "type for a value",
            code(p), local(t), n)
    else:
        error(p, "nothing to test",
            code(p), local(t))
```

{{check patterns-says}}
| In `ask` | What the checker says |
| --- | --- |
| `match s { Circle => {}, Rect(w) => {} }` | accepted |
| `match s { Circle(r, x) => {}, Rect(h: a, w: b) => {} }` | `Circle holds one value, and the pattern has 2` |
| `match s { Circle(r) => {}, Rect(W: a, b) => {} }` | `a payload is matched all in order or all by name: write Rect's other fields by name too` `write w, not W: a field is written as it is declared` |
| `match s { Circle(r) => {}, Square(w) => {}, _ => {} }` | `Shape has no variant Square` |
| `match light { Red(x) => {}, Green(x: y) => {}, _ => {} }` | `Red holds no value, and the pattern has 1` `Green holds no value, and the pattern names x` |
| `match nat { Next(Next(k)) => {}, Next(Zero) => {}, Zero => {} }` | accepted |
| `match best { Some(int) => {}, None => {} }` | accepted |
| `match n { Circle(r) => {}, _ => {} }` | `Circle(r) can't match a value of type int: a pattern tests for a literal, a constant or an enum's variant` |
| `match n { Shape => {}, _ => {} }` | `Shape can't match a value of type int: Shape is a type, and a pattern tests the value: to match on its type, write match typeof(v) { Shape => ... }` |
| `match point { Point(a, b) => {}, _ => {} }` | `a pattern takes apart an enum, a tuple or a list, and this is a struct, Point: name the value and read its fields` |
| `match pair { (a, b, c) => {}, _ => {} }` | `(a, b, c) is a pattern for 3 elements, and the value, of type (int, string), has 2` |
| `match best { Some(k) \| None => {} }` | `the alternatives of \| bind no names, and these bind k: write an arm for each` |
| `match xs { [first, ...rest] => {}, [] => {} }` | accepted |
| `match word { [a] => {}, _ => {} }` | `cannot match string with a list pattern` |

A tuple in a program is matched as easily as a variant. A struct is not: its fields can be read in the arm.

## The enum before its variant

A variant is written alone, since the value's type says which enum is meant. Where that is not clear to a reader the enum can stand before it: `Shape.Circle(r)`, `shapes.Shape.Circle(r)`, `Tree<int>.Leaf`. Then it has to be the right one:

```pseudo | Whether what stands before n in p is the enum e. A message is given if not.
ofEnum(p, n, e):
    path <- p.path
    if p.targs /= none
            and not p.targsFirst:
        error(p, "arguments behind",
            local(e), n, p.targs)
        return false
    if len(path) = 1: return true
    o <- named(path[0], p)
    if o = none:
        error(path[0], "undefined",
            path[0])
        return false
    if o is PkgName:
        q <- o.imported
        if len(path) = 2:
            if namesConstant(p):
                return true
            error(p, "a package",
                code(p), local(e),
                path[0])
            return false
        o <- exported(q, path[1])
        if o = none:
            error(path[1],
                "not in package",
                path[0], path[1])
            return false
        if not o.pub and q.gloss:
            error(path[1], "not pub",
                path[1], q)
            return false
        path <- path[1:]
    if o is not TypeName
            or len(path) > 2:
        error(p, "nothing to test",
            code(p), local(e))
        return false
    d <- filledIn(p, o.typ)
    if d = none: return false
    if d = basic(Invalid)
            or e = basic(Invalid)
            or identical(d, e):
        return true
    if p.targs = none
            and unfilled(d) /= []
            and origin(d) = origin(e):
        return true
    error(p, "another enum", code(p),
        local(e), local(d))
    return false

filledIn(p, d):
    if p.targs = none: return d
    want <- len(unfilled(d))
    have <- len(p.targs.children)
    if want = have:
        return filled(d, p.targs)
    if want = 0:
        error(p, "takes no arguments",
            p.path[len(p.path) - 2])
    else:
        error(p, "count of arguments",
            have, want)
    return none
```

`filled(d, args)` is the [[instance => 2.4]] of the generic type `d` with these arguments. An enum that is generic may be named without them, `Tree.Leaf`, for the value says what they are.

## Where the value is a union

A union has no variants. A name with a capital letter is a type there, or a constant:

```pseudo | t is a union. The answer is true if p is still to be compared with it, as a constant.
inUnion(p, n, t):
    if p.hasDot:
        error(p, "dot in a union", t, n)
        return false
    if within(p) and alone(p):
        e <- memberWith(p, t)
        if e /= none:
            tagOf(p, n, e)
            return false
    if alone(p) and namesConstant(p):
        if within(p): return true
        aValue(p, t)
        return false
    if within(p) and not namesType(p):
        error(p, "nothing to test",
            code(p), local(t))
    else:
        typeWithin(p)
    partsOfNothing(p)
    return false

aValue(p, t):
    errorOnce(p, "value of a union",
        local(t), code(p))

tagOf(p, n, e):
    o <- opaqueIn(e)
    if o /= none:
        error(p, "variant of opaque",
            closed(e, o), n)
    v <- variantOf(e, n)
    if v = none:
        error(n, "no variant", local(e),
            n)
        return none
    if not v.unit:
        error(p, "variant with parts",
            code(p))
    chosenVariant(p, e, v)
```

One form goes further. In `Some(Color.Red)` against a `?(Color | int)` the part is a union, and `Color` is one of its types. Such a variant without parts is a value like any other, so it can be compared:

```pseudo | The enum that p names a variant of, if it is one of the types of the union t.
memberWith(p, t):
    path <- p.path
    o <- named(path[0], p)
    if len(path) = 3 and o is PkgName:
        o <- exported(o.imported,
            path[1])
        if o /= none and not o.pub:
            return none
        path <- path[1:]
    if len(path) /= 2
            or o is not TypeName:
        return none
    ms <- under(t).members
    d <- o.typ
    if p.targs /= none:
        if not p.targsFirst
                or unfilled(d) = []:
            return none
        d <- filledIn(p, d)
        if d = none: return none
    else if unfilled(d) /= []:
        all <- [m for m in ms
            if origin(m) = origin(d)]
        if len(all) /= 1: return none
        d <- all[0]
    if under(d) is not Enum
            or not any(identical(m, d)
                for m in ms):
        return none
    return d
```

A whole arm is a type. What is none is reported, and what is one gives the arm its type:

```pseudo | The first says so of each alternative that is a value. The second is the type of the union t that the arm p names, or none.
onlyTypes(p, t):
    for q in alternatives([p]):
        memberOf(q, t)
        if namesUnion(q): outside(q, t)
        if q is LiteralPat, TuplePat
                or ListPat:
            if code(q) /= "nil":
                aValue(q, t)
        if q is VariantPat and (
                not alone(q)
                or not q.hasDot
                and not namesType(q)):
            aValue(q, t)

memberOf(p, t):
    if p is not BindPat, TypePat
            or VariantPat:
        return none
    if p is BindPat and named(p.name, p)
            is not TypeName:
        errorOnce(p, "name in a union",
            local(t), p.name)
        return none
    if p is VariantPat and (p.hasDot
            or not alone(p)
            or not namesType(p)):
        return none
    b <- builtIn(p, t)
    if b /= none: return b
    ms <- under(t).members
    a <- typeIn(p)
    if a = none or unalias(a) is Union:
        return none
    m <- first(m for m in ms
        if identical(m, a)
        or unfilled(a) /= []
        and origin(m) = origin(a))
    if m = none
            and a /= basic(Invalid):
        errorOnce(p, "not one of them",
            local(a), local(t))
    return m ?? a

builtIn(p, t):
    if not isUnion(t)
            or p is not VariantPat
            or p.targs /= none
            or len(p.path) /= 1
            or not collection(named(
                p.path[0], p)):
        return none
    n <- p.path[0]
    m <- first(m
        for m in under(t).members
        if builtAs(m, n))
    if m = none:
        errorOnce(p, "none built so",
            local(t), article(n))
    return m ?? basic(Invalid)

article(n):
    if n = "Array": return "an Array"
    return "a " + code(n)

builtAs(m, n):
    u <- unalias(m)
    return n = "List" and u is Slice
        or n = "Map" and u is MapType
        or n = "Array" and u is Array

namesType(p):
    path <- p.path
    o <- named(path[0], p)
    if len(path) = 2 and o is PkgName:
        o <- exported(o.imported,
            path[1])
    else if len(path) /= 1:
        return false
    return o is TypeName
```

`typeIn` finds [[the type that is written => 2.7]] at a pattern: `int`, `List<int>`, `time.Duration`. `collection(o)` is true for [the three names](../operands/modes.md#names) `List`, `Map` and `Array` of the language, unless the program has given them another meaning. Alone, without arguments, they stand for the first type of the union that is one, and it is an error if there is none. A generic type without arguments stands for the first of its instances in the union, and `List<int>` for this one alone.

{{check patterns-says}}
| In `ask` | What the checker says |
| --- | --- |
| `match value { int => {}, string => {}, List => {}, nil => {} }` | accepted |
| `match value { int => {}, 3 => {}, _ => {} }` | `a match on Value has type arms, and 3 is a value: match the type, and test the value in its arm` |
| `match value { int => {}, other => {} }` | `a match on Value has type arms, and other is no type: write _ for the others (the value keeps its name)` |
| `match value { int => {}, .string => {}, _ => {} }` | `a match on Value has type arms: write string, not .string` |
| `match value { f64 => {}, _ => {} }` | `f64 is not one of the types of Value` |
| `match part { Some(Light.Red) => {}, Some(1) => {}, _ => {} }` | accepted |
| `match part { Some(int) => {}, _ => {} }` | `int is a type, which only a whole arm tests for: name the value here, and match on it` |

## What it costs

Each node of a pattern is looked at once, and a variant is searched in the list of its enum. That is a step for each variant at most, for each pattern. The search of [the fourth page](search.md) costs more.
