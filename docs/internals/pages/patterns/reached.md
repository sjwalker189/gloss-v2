title: Arms that no value gets to
tab: Unreached arms
chapter: 2.15
place: 5
need: Required. A first compiler can leave it out: it accepts some programs too many, and none of the right ones is lost.
search: How the Gloss checker finds the arms of a match that never run. The search for a value that an arm takes and none before it does, with equal constants, types that implement an interface, and why a last arm _ is never reported.

An arm after `_` never runs. Neither does a second `Circle(r)`, nor `Some(1)` after `Some(k)`. Whoever wrote them expected something else, so each of them is an error.

[The search](search.md) looks for a value that no arm takes. The question here is nearly the same: is there a value that this arm takes, and none of the arms before it does? If not, the arm is hidden. So the search of the last page is used once more, for each arm, with the arms before it as rows. Three things differ:

- **It goes only where the arm goes.** For `Some(1)` the case `None` is not of interest.
- **Constants count.** For a missing case the value of a constant is not looked up, [so that no change elsewhere makes a match incomplete](values.md#why-a-constant-covers-nothing). Here nothing is lost by looking: `1` and `0x1` are the same, and the second arm is a mistake.
- **An arm with a guard hides nothing**, but it can itself be hidden.

```pseudo | bad are the arms that have a mistake. named are the types that each arm names, if the arms are types, and none for a match on values.
unreached(t, arms, named, bad):
    whole <- none
    seen <- []
    rows <- []
    got <- []
    for i from 0 to len(arms) - 1:
        a <- arms[i]
        p <- a.pattern
        n <- code(p)
        if whole /= none:
            error(p, "after all", whole)
        else if n in seen:
            error(p, "again", n)
        else:
            if a.guard = none:
                append n to seen
            if t /= basic(Invalid)
                    and a not in bad:
                all <- everything(p, t,
                    named)
                if all and
                        a.guard = none:
                    whole <- n
                if i = len(arms) - 1
                        and p is
                        WildcardPat
                        and a.guard
                        = none:
                    return none
                if named /= none:
                    ts <- named[i]
                    if all: ts <-
                        allTypes(t)
                    if not hiddenType(p,
                            t, got, ts)
                            and a.guard
                            = none:
                        got <- got + ts
                else if not hidden(p,
                        t, rows) and
                        a.guard = none:
                    for f in split(p, t):
                        append Row(arm: p,
                            first: f,
                            head: head(f,
                                t))
                            to rows

everything(p, t, named):
    if named = none:
        return takesAll(p, t)
    return any(q is WildcardPat
        for q in alternatives([p]))
```

The first two questions need no search, and have clearer messages. They are asked of every arm, also of one with a mistake. Two patterns are compared by their texts there, with the spaces and comments inside them.

**A `_` at the end is never reported** for what the arms before it take together. `match yes { true => {}, false => {}, _ => {} }` is accepted. A careful author adds such an arm for a case that cannot happen, or for a variant that comes later. Behind an arm that takes everything alone it is an error like any other.

## A match on values

```pseudo | Whether the arms of rows leave the pattern p nothing. If so, it is reported. Two patterns with heads that differ take no value of each other's.
hidden(p, t, rows):
    for a in split(p, t):
        h <- head(a, t)
        near <- [[r.first] for r in rows
            if h = none or r.head = none
            or r.head = h]
        if reached([t], near, [a]):
            return false
    by <- first(r.arm for r in rows
        if not reached([t], [[r.arm]],
            [p]))
    if by /= none:
        error(p, "hidden by", code(by))
    else: error(p, "hidden")
    return true
```

```pseudo | The variant or the constant that p asks for, or none.
head(p, t):
    if truth(t): return none
    if enumOf(t) = none:
        if divided(t): return none
        return constantKey(p, t)
    if p is VariantPat
            and variantOf(t, p.path[
                len(p.path) - 1])
                /= none:
        return p.path[len(p.path) - 1]
    return none
```

If one arm alone hides `p`, the message names it. Often it takes several: `Some(true)` and `Some(false)` hide `Some(b)`.

```pseudo | ts are the types of the columns, rows the patterns of the arms before, and q the patterns of the arm that is asked about, one for each column. The answer is whether a value is left for q.
reached(ts, rows, q):
    if rows = []: return true
    if any(all(takesAll(r[i], ts[i])
                for i in upTo(len(ts)))
            for r in rows):
        return false
    t <- ts[0]
    flat <- []
    for r in rows:
        for f in split(r[0], t):
            append [f] + r[1:] to flat
    for p in split(q[0], t):
        if reachedAt(p, ts, flat,
                q[1:]):
            return true
    return false

split(p, t):
    if takesAll(p, t): return [none]
    return alternatives([p])
```

```pseudo | The same, for a first pattern p that is no alternative. rest are the others.
reachedAt(p, ts, flat, rest):
    t <- ts[0]
    k <- constantKey(p, t)
    if k /= none and not (truth(t)
            and k in ["true", "false"]):
        same <- [r[1:] for r in flat
            if takesAll(r[0], t)
            or constantKey(r[0], t)
                = k]
        return reached(ts[1:], same,
                rest)
            and (not divided(t)
                or reached(ts, flat,
                    [none] + rest))
    cs <- [Case(kind: Rest, name: "_",
        parts: [], rest: none)]
    if truth(t) or divided(t):
        cs <- cases(t, [r[0]
            for r in flat] + [p])
    for c in cs:
        ps <- partsHere(p, c, t)
        if ps /= none:
            left <- []
            for r in flat:
                qs <- partsHere(r[0],
                    c, t)
                if qs /= none:
                    left <- left
                        + [qs + r[1:]]
            if reached(
                    c.parts + ts[1:],
                    left, ps + rest):
                return true
    return false

truth(t):
    return kindIn(t, truths())
        and not param(t)

divided(t):
    return enumOf(t) /= none
        or under(t) is Tuple
        or coreOf(t) is Slice
```

`cases` and `partsFor` are those of [the search](search.md#the-cases-of-a-type). A case is left out if `p` does not take it, and of the cases that `p` takes one has to leave a value. A type that is not divided has the one case "anything", in [old code](search.md#the-cases-of-a-type) too.

## Constants

A constant takes one value. A row takes the same if it takes everything, or if it is an equal constant:

```pseudo | A text that is the same for constants that are equal, or none if p is no constant.
constantKey(p, t):
    x <- none
    if p is LiteralPat:
        if p.kind = Nil: return "nil"
        v <- valueIn(p)
        if v = none: return none
        x <- constant(basic(
            untypedOf(p.kind)), v)
    if p is BindPat:
        x <- constantOf(p, p.name)
    if p is VariantPat:
        n <- p.path[len(p.path) - 1]
        if variantOf(t, n) = none
                or len(p.path) = 2:
            x <- constantOf(p, n)
    if x = none and p is VariantPat
            and enumOf(t) = none:
        return code(p)
    if x = none: return none
    if x is Var: return code(p)
    k <- valueText(x.const)
    if isUnion(t)
            or under(t) is Interface:
        return text(default(x.type))
            + " " + k
    return k

partsHere(p, c, t):
    if c.kind = Truth and p /= none:
        if constantKey(p, t) = c.name:
            return []
        return none
    return partsFor(p, c, t)
```

- **An interface** can hold the `int` 1 and the `f64` 1. So the type belongs to the text.
- **A [computed constant](values.md#constants-with-a-name)** has a value that nobody knows yet. It is equal only to itself, and its name stands for it. So does the text of a variant of an enum in a union, as `Some(Colour.Red)` for a `?(Colour | int)`.
- **A constant of an enum**, `const same = home()`, may be any of the variants. If `Red` and `Green` have arms, and there is no third, `same` is hidden, though no arm has its name. This is what `divided` is for: the arm is reached if no row has the same constant and if a value of any kind is left.
- **`true` and `false`** are the two cases of a `bool`, and a constant with a name is one of them.

## A match on types

```pseudo | got are the types that the arms before name, and ts those of the arm p, with none for nil. Whether they are all taken, which is reported.
hiddenType(p, t, got, ts):
    if ts = [] or any(a /= none and
            a = basic(Invalid)
            for a in ts + got):
        return false
    i <- none
    u <- none
    for a in ts:
        if not any(sameType(g, a)
                for g in got):
            if a = none or isUnion(t):
                return false
            g <- first(g for g in got
                if g /= none
                and holdsAll(g, a))
            if g = none: return false
            i <- g
            u <- a
    if i /= none:
        error(p, "hidden type",
            local(i), local(u))
    else: error(p, "hidden types")
    return true

sameType(a, b):
    if a = none or b = none:
        return a = none and b = none
    return identical(a, b)

holdsAll(i, a):
    return under(i) is Interface
        and not param(i)
        and assignable(a, i) = ok

allTypes(t):
    if not isUnion(t): return []
    if under(t).hasNil:
        return under(t).members
            + [none]
    return under(t).members
```

If `x` is an interface, an arm `error` takes every value whose type has the method `error`. An arm for such a type behind it never runs. A union is asked which of its types it holds, so there only the same type counts. An interface can hold any number of types, and no arms but a `_` take all.

{{check patterns-says}}
| In `ask` | What the checker says |
| --- | --- |
| `match n { _ => {}, 1 => {}, 2 => {} }` | `this arm is never reached: the arm _ before it matches every value` `this arm is never reached: the arm _ before it matches every value` |
| `match n { 1 => {}, 1 => {}, _ => {} }` | `this arm is never reached: an arm before it matches 1` |
| `match n { 1 if yes => {}, 1 => {}, 1 => {}, _ => {} }` | `this arm is never reached: an arm before it matches 1` |
| `match n { 100 => {}, Limit => {}, _ => {} }` | `this arm is never reached: the arm 100 before it matches all that it does` |
| `match n { 1 \| 2 => {}, 1 => {}, 1 \| 3 => {}, _ => {} }` | `this arm is never reached: the arm 1 \| 2 before it matches all that it does` |
| `match yes { true => {}, false => {}, _ => {} }` | accepted |
| `match maybe { Some(true) => {}, None => {}, Some(false) => {}, Some(b) => {} }` | `this arm is never reached: the arms before it match all that it does` |
| `match best { Some(k) => {}, Some(1) => {}, None => {} }` | `this arm is never reached: the arm Some(k) before it matches all that it does` |
| `match both { (a, b) => {}, (true, _) => {} }` | `this arm is never reached: the arm (a, b) before it matches all that it does` |
| `match flags { [_, ...] => {}, [true] => {}, [] => {} }` | `this arm is never reached: the arm [_, ...] before it matches all that it does` |
| `match thing { 1 => {}, 1.0 => {}, u8.Max => {}, 255 => {}, _ => {} }` | accepted |
| `match typeof(thing) { error => {}, int => {}, any => {}, string => {}, _ => {} }` | `this arm is never reached: the arm any before it matches every string` |
| `match value { int \| string => {}, int => {}, _ => {} }` | `this arm is never reached: the arms before it match its types` |

## Cost

Nearly all arms are told apart by their first case: `Red` can be hidden only by arms for `Red`, or by those that take every variant. A match with hundreds of arms, one for each variant or number, would otherwise look at all rows for each arm. So the search gets only the rows whose `head` may matter. The answers are the same without it. The compiler keeps the rows by their heads, and does not even go through them.

The search can be as slow as [the other](search.md#cost), and it stops at the same two million rows. Then nothing is said, for an arm too many does no harm to the program.

## How to test your own

Take the matches with all their values from [the last page](search.md#how-to-test-your-own). An arm is hidden if each value that it takes is taken by an arm without a guard before it. The site's check asks this of every arm of more than 7,000 matches.

These are easily wrong:

- an alternative that is hidden while its neighbour is not, `1 | 3` after `1 | 2`: such an arm is reached,
- a list with `...` after one with a fixed length, and the other way round,
- a hidden arm among the rows: it changes nothing, and need not be there,
- the last arm `_`, if all before it have guards.
