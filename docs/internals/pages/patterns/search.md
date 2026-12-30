title: A value that no arm takes
tab: Exhaustive matches
chapter: 2.15
place: 4
need: Required. A first compiler can accept every match, if its programs stop where no arm fits.
search: The exact search for a value that no arm of a Gloss match takes. A matrix of patterns is taken apart column by column, over bools, enums, tuples, lists and unions. With a worked example, the number of lengths of a list that must be tried, what counts as a case, and the cost.

```patterns-search | The search for a match on a `(Shape, bool)`. Each line is one question: which types are still open, which patterns are left, and the answer, a value that none of them takes.
(Shape, bool)
(Circle(_), true)
(Rect(_, h), _)
```

A match on a `Shape` is complete if each variant has an arm. With two parts it is no longer enough to count. `(Circle(_), true)` and `(Rect(_, h), _)` name both variants and `true` is there too, but `(Circle(1.0), false)` has no arm. The parts of a value have to be looked at together.

Trying all values is out of the question, since there are too many circles. But most of them are the same to the patterns. No arm asks for the radius, so one circle stands for all. The search takes values in such groups. It splits a group only where a pattern asks.

## The table of patterns

The arms are the rows of a table. There is one column at the start, for the whole value. A row is a list of patterns, one for each column, and it takes a list of values if each pattern takes its value. Two questions are easy:

- **There are no columns left.** If a row is left, it takes the value. If none is, nothing does.
- **The first column can be removed**, once it is known which case of its type the value is. The rows that do not take this case go. Of the others the first pattern goes, and the patterns of its parts come in its place, with their types in front of the others.

Everything else is to do this for each case of the type.

```pseudo | ts are the types of the columns, and rows the lists of patterns. The answer is a list of texts, one for each column: a value that no row takes. It is none if there is no such value. In a row, none stands for _.
unmatched(ts, rows):
    if ts = []:
        if rows = []: return []
        return none
    t <- ts[0]
    flat <- []
    for r in rows:
        for q in alternatives([r[0]]):
            append [q] + r[1:] to flat
    cs <- cases(t, [r[0] for r in flat])
    if cs /= [] and all(
            takesAll(r[0], t)
            for r in flat):
        cs <- cs[:1]
    for c in cs:
        left <- []
        for r in flat:
            ps <- partsFor(r[0], c, t)
            if ps /= none:
                left <- left
                    + [ps + r[1:]]
        w <- unmatched(
            c.parts + ts[1:], left)
        if w /= none:
            k <- len(c.parts)
            return [caseText(c, w[:k])]
                + w[k:]
    return none

alternatives(ps):
    out <- []
    for p in ps:
        if p is OrPat:
            out <- out + alternatives(
                p.alternatives)
        else:
            append p to out
    return out
```

An alternative is a row of its own. If every row takes every value of the first column, the cases do not matter, and one of them is enough. Without this line a match on twenty bools would ask a million questions about nothing.

## The cases of a type

```pseudo | The cases of t, as far as the patterns ps ask for them. parts are the types of a case's parts.
cases(t, ps):
    if kindIn(t, truths())
            and not param(t):
        return [Case(kind: Truth,
                name: n, parts: [],
                open: false)
            for n in ["true", "false"]]
    e <- enumOf(t)
    if e /= none:
        return [Case(kind: Variant,
                name: v.name,
                parts: partsAsked(v, ps),
                open: false)
            for v in under(e).variants]
    if under(t) is Tuple:
        return [Case(kind: Tuple,
            name: "",
            parts: under(t).elems,
            open: false)]
    if coreOf(t) is Slice and any(
            p is ListPat for p in ps):
        return lengths(coreOf(t).elem,
            ps)
    if translated() and under(t)
            is Interface, Pointer,
            Signature, MapType or Chan:
        return []
    return [Case(kind: Rest, name: "_",
        parts: [], open: false)]

translated():
    return legacy and not startsWith(
        current.path, "gloss/")

partsAsked(v, ps):
    if any(p is VariantPat
            and p.path[len(p.path) - 1]
                = v.name for p in ps):
        return [f.typ for f in v.fields]
    return []
```

| Type | Cases | Their parts |
| --- | --- | --- |
| `bool`, and what is declared from it | `true`, `false` | none |
| an enum, or a pointer to one | its variants, in the order of the declaration | the parts of the variant, if a pattern names it |
| a tuple | one | its elements |
| a list, if there is a list pattern | the lengths that matter, see below | the elements |
| all others: numbers, strings, structs, interfaces, pointers, functions, maps, arrays, a part that is a union | one, "anything" | none |

`translated` is true for a few packages of the toolchain and the runtime that were translated from Go, whose matches need no `_` on such types. They are those with "`nil` pointers" on [the page on paths](../ref/path-rules.md), but for the ones under `gloss/`.

The parts of a variant are looked at only where a pattern has named it. This keeps the text of the answer short, `Rect` and not `Rect(_, _)`. It is also what makes the search end. A `Nat` has a part that is a `Nat` again. Only a pattern that goes deeper makes the search go deeper, and a pattern ends somewhere.

The last line has the numbers. They have far too many cases, but an `int` that no arm mentions always exists. So only a pattern that takes everything takes this one case. It is so for `u8` as well, though 256 arms could cover it: the language asks for `_` there. A tag of a union inside another pattern is not asked for either, since a pattern [cannot name a type there](names.md#a-name-with-a-small-letter).

```pseudo | The patterns for the parts of the case c if p takes it, or none. The second makes n of them that take everything.
partsFor(p, c, t):
    n <- len(c.parts)
    if takesAll(p, t): return blanks(n)
    if c.kind = Truth and p is LiteralPat
            and code(p) = c.name:
        return []
    if c.kind = Variant
            and p is VariantPat
            and p.path[len(p.path) - 1]
                = c.name:
        return inOrder(p, c, t)
    if c.kind = Tuple and p is TuplePat
            and len(p.elements) = n:
        return p.elements
    if c.kind = Length and p is ListPat:
        return elementsFor(p, c)
    if c.kind = Rest and p is TuplePat
            and p.elements = []
            and isVoid(t):
        return []
    return none

blanks(n):
    return [none for i in upTo(n)]

inOrder(p, c, t):
    fs <- variantOf(t, c.name).fields
    out <- []
    for i from 0 to len(fs) - 1:
        q <- none
        if i < len(p.args):
            q <- p.args[i]
        f <- first(f for f in p.fields
            if f.name = fs[i].name)
        if f /= none: q <- f.pattern
        append q to out
    return out
```

```pseudo | Whether p takes every value of the type t.
takesAll(p, t):
    if p = none or p is WildcardPat:
        return true
    if p is OrPat:
        return any(takesAll(q, t)
            for q in p.alternatives)
    if p is not BindPat: return false
    if isUnion(t)
            and named(p.name, p)
                is TypeName:
        return false
    return constantOf(p, p.name) = none
```

A name takes everything if it declares, so the question [of the second page](names.md), what a name means here, returns. `(a, b)` takes every pair and yet is no such pattern. It need not be: the case of the tuple takes it apart, and then `a` and `b` are asked.

## How many lengths a list has

A list can have any length, so its cases cannot be written down. But patterns tell lengths apart only up to a point. Take these arms, for a list of bools:

```gloss-part
match flags {
	[] => 0,
	[_] => 1,
	[_, _] => 2,
	[_, true, ...] => 3,
	[..., false, _] => 4,
}
```

With three elements, the second from the front is the second from the back. It is `true` or `false`, and one of the last two arms takes it. With four they are two different elements, and `[_, false, true, _]` has no arm. Longer lists add elements that no arm looks at. So 0, 1, 2 and 3 have to be tried, and then "4 or more" as one case.

```pseudo | The cases of a list. restAt is the place of the ... in a pattern, or none.
lengths(elem, ps):
    fixed <- 0
    front <- 0
    back <- 0
    for p in ps:
        if p is ListPat:
            n <- len(p.elements)
            i <- restAt(p)
            if i = none:
                fixed <- larger(fixed, n)
            else:
                front <- larger(front,
                    i)
                back <- larger(back,
                    n - 1 - i)
    most <- larger(fixed + 1,
        front + back)
    return [Case(kind: Length, name: "",
            parts: [elem
                for i in upTo(n)],
            open: n = most)
        for n in upTo(most + 1)]

restAt(p):
    for i from 0 to len(p.elements) - 1:
        if p.elements[i] is RestPat:
            return i
    return none

larger(a, b):
    if a > b: return a
    return b

elementsFor(p, c):
    es <- p.elements
    n <- len(c.parts)
    i <- restAt(p)
    if i = none:
        if len(es) = n and not c.open:
            return es
        return none
    if len(es) - 1 > n: return none
    return es[:i]
        + blanks(n - len(es) + 1)
        + es[i + 1:]
```

`most` elements or more are one case, because then no pattern of a fixed length fits, and the elements that are looked at from the front and from the back do not overlap. The case has `most` columns, and the ones in the middle stand for all others.

A search that tries more lengths than these is still right, and only slower. One length too few is a hole.

## The answer as a text

```pseudo | The case c as a pattern, where ws are the texts of its parts.
caseText(c, ws):
    if c.kind = Tuple:
        return "(" + joined(ws) + ")"
    if c.kind = Length:
        if c.open: ws <- ws + ["..."]
        return "[" + joined(ws) + "]"
    if ws = []: return c.name
    return c.name + "(" + joined(ws)
        + ")"
```

`joined` puts `, ` between the texts. The answer is the first that is found, in the order of the cases. It is often not the only one.

## A union

If the value is a union, the arms are types, and a count is enough:

```pseudo | A value of the type t that none of the patterns ps takes, as a text, or none. ps are those of the arms without a guard.
uncovered(t, ps):
    if t = basic(Invalid): return none
    if not isUnion(t):
        w <- unmatched([t],
            [[p] for p in ps])
        if w = none: return none
        return w[0]
    if any(takesAll(p, t) for p in ps):
        return none
    got <- []
    for p in alternatives(ps):
        a <- none
        if p is TypePat or namesUnion(p):
            got <- got + written(p)
        else if code(p) = "nil":
            append none to got
        else: a <- memberOf(p, t)
        if a /= none: append a to got
    for m in under(t).members:
        if not any(g /= none
                and identical(g, m)
                for g in got):
            return text(m)
    if under(t).hasNil
            and none not in got:
        return "nil"
    return none
```

In `got`, `none` stands for `nil`. [`memberOf`](names.md#where-the-value-is-a-union) and [`written`](match.md#a-match-on-the-type) are the procedures of the pages before.

## By hand

{{check patterns-misses}}
| The value | The arms | No arm takes |
| --- | --- | --- |
| `Shape` | `Circle(_)` | `Rect` |
| `Shape` | `Circle(_)`, `Rect(0, _)` | `Rect(_, _)` |
| `?bool` | `Some(true)`, `None` | `Some(false)` |
| `(Shape, bool)` | `(Circle(_), true)`, `(Rect(_, h), _)` | `(Circle(_), false)` |
| `(int, (bool, bool))` | `(_, (a, true))`, `(0, _)` | `(_, (true, false))` |
| `(bool, bool)` | `(true, _)`, `(_, true)` | `(false, false)` |
| `Nat` | `Zero`, `Next(Zero)`, `Next(Next(Zero))` | `Next(Next(Next))` |
| `Nat` | `Zero`, `Next(Zero)`, `Next(Next(k))` | |
| `List<bool>` | `[]`, `[_]`, `[_, _]`, `[_, true, ...]`, `[..., false, _]` | `[true, false, true, true, ...]` |
| `List<bool>` | `[]`, `[true, ...]`, `[_, ..., true]` | `[false]` |
| `u8` | `0`, `1` | `_` |
| `Value` | `int`, `string` | `List<int>` |
| `Value` | `int \| string`, `List` | `nil` |

Take the last list, and the length 1. `[true, ...]` takes `[true]`, and `[_, ..., true]` needs two elements. The table for this length has one row, `true`, and a column of type `bool`. The case `false` has no row left, and the way back puts `false` between brackets.

## Cost

Each step removes a column or takes a pattern apart, so the depth is that of the patterns. The breadth is the danger. A type with `c` cases asks `c` questions, and with `k` columns this can be `c` to the power `k`. The problem is as hard as any in which all combinations count, and no search does it quickly for every table. Two things keep it small in programs:

- a column that no row asks about costs one question, not `c`,
- the rows become fewer with every case, and without rows the first answer is found at once.

What is left to fear is a match on a tuple of several large enums, with arms that each test another column. A compiler should count its steps and give up with a message after some millions. Today's has no such limit.

## Why it is searched and not counted

One could keep a set of names for each arm, and compare it with the names of the variants. This is a page shorter, and [what the compiler does today](today.md) has grown from it. It finds a forgotten variant, which is by far the most frequent mistake. But it does not see that `Rect(0, _)` leaves something out, and for each form of a type that has parts it needs a rule of its own. Each of these rules is a place for a hole. With the table there is one rule.

The table is a well-known method, and there are two others. One can turn the arms into the tests that will run, and look for a way through them that ends nowhere. Then the search costs nothing extra, but the checker has to know what the later stage does. Or one can subtract each arm from the set of all values, and see what is left. This gives all missing cases at once, and needs a way to write sets of values.
