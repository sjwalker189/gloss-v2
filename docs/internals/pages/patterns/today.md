title: How the compiler searches today, and how to test
tab: Today's search for a missing arm
chapter: 2.15
place: 5
need: Optional for a rebuild that uses the exact search. Required to give the same messages as today's compiler.
search: The search that today's Gloss compiler has instead of the exact one, the matches it accepts although some value has no arm, the right matches it refuses, its other faults with patterns, and how to test your own checker of patterns.

```patterns-search now | The same match as on the page before, and today's compiler. It counts the variants of the first column, and does not go into their parts.
(?bool, bool)
(Some(true), _)
(None, _)
```

`(Some(false), true)` has no arm, and the compiler accepts this match. The program that comes out does not stop there. No arm runs, and the match as a value gives [[the zero value => 2.3]] of its type: 0, an empty text, or a pointer that points to nothing. The language promises that [some arm matches every value](../reference.md#the-language), so this is a fault. You need this page only to give the same answers.

## Three searches

Today's search has a procedure for one value, one for a tuple, and one for lists. They call each other, but not everywhere, and what is passed on is less than the whole table.

```pseudo | A value of the type t that no pattern in ps takes, by today's compiler. It stands for uncovered.
seek(t, ps):
    if t = basic(Invalid)
            or any(takesAll(p, t)
                for p in ps):
        return none
    qs <- alternatives(ps)
    u <- coreOf(t)
    ls <- [p for p in qs if p is ListPat]
    if u is Slice and ls /= []:
        return seekList(u.elem, ls)
    u <- under(t)
    if u is Tuple:
        w <- seekRow(u.elems,
            [p.elements for p in qs
                if p is TuplePat and
                len(p.elements)
                    = len(u.elems)])
        if w = none: return none
        return "(" + joined(w) + ")"
    if kindIn(t, truths())
            and not param(t):
        return first(n
            for n in ["true", "false"]
            if not any(isCase(p, n)
                for p in qs))
    if u is Basic: return "_"
    e <- enumOf(t)
    if e /= none:
        return seekVariant(e, qs)
    if isUnion(t):
        return seekType(t, qs)
    if u is Struct, Slice or Array
            or translated():
        return none
    return "_"
```

```pseudo | An enum. Of a variant with one part the part is searched too.
seekVariant(e, qs):
    for v in under(e).variants:
        ps <- [p for p in qs
            if p is VariantPat
            and isCase(p, v.name)]
        if ps = []: return v.name
        if len(v.fields) = 1:
            subs <- []
            for p in ps:
                if len(p.args) = 1:
                    subs <- subs
                        + p.args
                else if all(loose(q)
                        for q in p.args)
                        and all(loose(
                            f.pattern)
                        for f
                        in p.fields):
                    append none to subs
            if subs = []:
                return v.name + "(_)"
            w <- seek(v.fields[0].typ,
                subs)
            if w /= none:
                return v.name + "("
                    + w + ")"
    return none

isCase(p, n):
    if p is LiteralPat:
        return code(p) = n
    if p is BindPat: return p.name = n
    if p is VariantPat:
        return p.path[len(p.path) - 1]
            = n
    if p is OrPat:
        return any(isCase(q, n)
            for q in p.alternatives)
    return false

loose(p):
    if p = none or p is WildcardPat
            or BindPat:
        return true
    return p is TuplePat
        and all(loose(q)
            for q in p.elements)
```

```pseudo | The columns of a tuple. A variant is a case, whatever stands in its parts.
seekRow(ts, rows):
    if ts = []:
        if rows = []: return []
        return none
    t <- ts[0]
    ns <- []
    if kindIn(t, truths())
            and not param(t):
        ns <- ["true", "false"]
    else if enumOf(t) /= none:
        ns <- [v.name for v
            in under(enumOf(t)).variants]
    if ns = []:
        w <- seekRow(ts[1:],
            [r[1:] for r in rows
                if takesAll(r[0], t)])
        if w = none: return none
        return ["_"] + w
    for n in ns:
        w <- seekRow(ts[1:],
            [r[1:] for r in rows
                if takesAll(r[0], t)
                or isCase(r[0], n)])
        if w /= none: return [n] + w
    return none
```

```pseudo | Lists: each length up to the longest pattern, then all longer ones together.
seekList(elem, ls):
    longest <- 0
    for p in ls:
        n <- len([q for q in p.elements
            if q is not RestPat])
        longest <- larger(longest, n)
    for n from 0 to longest + 1:
        c <- Case(kind: Length, name: "",
            parts: [elem
                for i in upTo(n)],
            open: n = longest + 1)
        rows <- [r for r in
            [elementsFor(p, c)
                for p in ls]
            if r /= none]
        if rows = []:
            return caseText(c, ["_"
                for i in upTo(n)])
        asked <- [i for i in upTo(n)
            if any(not loose(r[i])
                for r in rows)]
        if not any(all(loose(q)
                    for q in r)
                    for r in rows)
                and len(asked) = 1:
            i <- asked[0]
            w <- seek(elem,
                [r[i] for r in rows])
            if w /= none:
                return caseText(c,
                    [textAt(j, i, w)
                    for j in upTo(n)])
    return none

textAt(j, i, w):
    if j = i: return w
    return "_"
```

The type of a union is compared as a text:

```pseudo | The types of a union that no arm names.
seekType(t, qs):
    got <- []
    for p in qs:
        if p is LiteralPat:
            if code(p) = "nil":
                append "nil" to got
        else if p is TypePat:
            for a in written(p):
                if a = none:
                    append "nil" to got
                else:
                    got <- got
                        + [text(a)]
        else:
            a <- memberOf(p, t)
            if a /= none:
                append text(a) to got
    w <- first(text(m)
        for m in under(t).members
        if text(m) not in got)
    if w = none and under(t).hasNil
            and "nil" not in got:
        return "nil"
    return w
```
