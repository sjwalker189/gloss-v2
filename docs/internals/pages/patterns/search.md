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

```pseudo | Where the search begins. ps are the patterns of the arms without a guard, and t the type of the value. The answer is a hole, or none.
uncovered(t, ps):
    if t = basic(Invalid): return none
    if isUnion(t): return untaken(t, ps)
    return unmatched([t],
        [[p] for p in ps])
```

A **hole** is a value that no arm takes, and is written as a pattern. `texts` has a text for each column. `open` is used only for [variants that may come later](#an-enum-that-may-grow), and is `none` otherwise. [A union](#a-union) has a search of its own.

```pseudo | ts are the types of the columns, and rows the lists of patterns. The answer is a hole that no row takes, or none. In a row, none stands for _.
unmatched(ts, rows):
    if any(all(takesAll(r[i], ts[i])
                for i in upTo(len(ts)))
            for r in rows):
        return none
    if ts = []:
        return Hole(texts: [],
            open: none)
    t <- ts[0]
    flat <- []
    for r in rows:
        qs <- [none]
        if not takesAll(r[0], t):
            qs <- alternatives([r[0]])
        for q in qs:
            append [q] + r[1:] to flat
    tried <- false
    for c in cases(t,
            [r[0] for r in flat]):
        left <- []
        named <- false
        for r in flat:
            ps <- partsFor(r[0], c, t)
            if ps /= none:
                left <- left
                    + [ps + r[1:]]
                if not takesAll(r[0], t):
                    named <- true
        if named or not tried:
            w <- unmatched(
                c.parts + ts[1:], left)
            if w /= none:
                return around(c, w, t)
        if not named: tried <- true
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

An alternative is a row of its own, unless one of them takes everything. Two lines are there for speed, and without them the answers are the same:

- **A row that takes everything ends the search.** This is the first question. A row that is left when there are no columns is such a row too, so the case of no columns needs no other.
- **Of the cases that no row names, only the first is tried.** They are the variants, the constants and the lengths for which every row that is left takes the whole column. For all of them the same rows are left, so what is no hole behind the first is none behind the others.

With an arm `_` at the end the search is over at its first question, whatever the other arms are. [Below](#cost) are numbers.

```pseudo | Whether p takes every value of the type t.
takesAll(p, t):
    if p = none or p is WildcardPat:
        return true
    if p is OrPat:
        return any(takesAll(q, t)
            for q in p.alternatives)
    if p is not BindPat: return false
    if (isUnion(t) or param(t))
            and named(p.name, p)
                is TypeName:
        return false
    return constantOf(p, p.name) = none
```

A name takes everything if it declares, so the question [of the second page](names.md), what a name means here, returns. `(a, b)` takes every pair and yet is no such pattern. It need not be: the case of the tuple takes it apart, and then `a` and `b` are asked. `takesAll` is asked about the same pattern again and again, and its answer never changes. So work it out once for each pattern, before the search.

## The cases of a type

```pseudo | The cases of t, as far as the patterns ps ask for them. parts are the types of a case's parts. rest is for lists: it is none for one length, and for "so many or more" the place of the ... in the text.
cases(t, ps):
    if kindIn(t, truths())
            and not param(t):
        return [Case(kind: Truth,
                name: n, parts: [],
                rest: none)
            for n in ["true", "false"]]
    e <- enumOf(t)
    if e /= none
            and opaqueIn(e) = none:
        cs <- [Case(kind: Variant,
                name: v.name,
                parts: partsAsked(v, ps),
                rest: none)
            for v in under(e).variants]
        if openIn(e):
            append Case(kind: Later,
                name: "_", parts: [],
                rest: none) to cs
        return cs
    if under(t) is Tuple:
        return [Case(kind: Tuple,
            name: "",
            parts: under(t).elems,
            rest: none)]
    if coreOf(t) is Slice and any(
            p is ListPat for p in ps):
        return lengths(coreOf(t).elem,
            ps)
    if translated() and under(t)
            is Interface, Pointer,
            Signature, MapType or Chan:
        return []
    return [Case(kind: Rest, name: "_",
        parts: [], rest: none)]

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
| an enum, or a pointer to one | its variants, in the order of the declaration, and if it is [`@open`](#an-enum-that-may-grow) one more, "a later variant" | the parts of the variant, if a pattern names it |
| a tuple | one | its elements |
| a list, if there is a list pattern | the lengths that matter, see below | the elements |
| all others: numbers, strings, structs, interfaces, pointers, functions, maps, arrays, opaque enums of another package, a part that is a union | one, "anything" | none |

`translated` is for old code. Some packages of the toolchain and the runtime were translated from Go, and there a match on an interface, a pointer, a function or a map needs no `_`. `legacy` is true for a package that has "`nil` pointers" on [the page on paths](../ref/path-rules.md). `current.path` is its path, and those that begin with `gloss/` are held to the rule all the same. If you compile only your own programs, `translated` is always false.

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
    if c.kind = Rest and p is VariantPat
            and enumOf(t) /= none:
        return []
    if c.kind = Rest and p is BindPat
            and param(t)
            and named(p.name, p)
                is TypeName:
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
        for f in p.fields:
            if f.name = fs[i].name:
                q <- f.pattern
        append q to out
    return out
```

The last three questions are for odd cases. `()` is the one value of `void`, as in `Ok(())`. A variant of an opaque enum and a type against a `T` are [errors already](names.md#a-variant). They count as taking everything, so that no hole is reported beside them.

## An enum that may grow

An enum that is `@open` in another package may get more variants there, and programs that match on it should still build then. So "a variant that comes later" is a case like the others. No pattern can name it, and only one that takes everything takes it. `openIn(e)` is true for such a type.

Because it is the last of the cases that no row names, it is a hole only if every variant of today has its arms. Then the hole notes the enum in `open`, and [the message](match.md#the-whole-match) says that it may grow, not that a case is missing. The rule holds at every depth: a `?Colour` needs an arm for `Some(_)`.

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
    cs <- [Case(kind: Length, name: "",
            parts: [elem
                for i in upTo(n)],
            rest: none)
        for n in upTo(most)]
    append Case(kind: Length, name: "",
        parts: [elem
            for i in upTo(most)],
        rest: most - back) to cs
    return cs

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
        if len(es) = n
                and c.rest = none:
            return es
        return none
    if len(es) - 1 > n: return none
    return es[:i]
        + blanks(n - len(es) + 1)
        + es[i + 1:]
```

`most` elements or more are one case, because then no pattern of a fixed length fits, and the elements that are looked at from the front and from the back do not overlap. The case has `most` columns, the ones that are looked at from the back last. What is between the two groups is `_` in every row, and so are the elements that a longer list has more.

A search that tries more lengths than these is still right, and only slower. With `front + back - 1` it accepts matches that leave a list out. With `fixed` in place of `fixed + 1` it finds the same matches wrong, but its text takes too much: for the arms `[]` and `[_]` it says `[true, ...]`, and that takes `[true]`.

## The answer as a text

```pseudo | w is a hole behind the case c of the type t. The texts of the parts of c become one text.
around(c, w, t):
    k <- len(c.parts)
    o <- w.open
    if c.kind = Later: o <- enumOf(t)
    return Hole(
        texts: [caseText(c, w.texts[:k])]
            + w.texts[k:],
        open: o)

caseText(c, ws):
    if c.kind = Tuple:
        return "(" + joined(ws) + ")"
    if c.kind = Length:
        if c.rest /= none:
            ws <- ws[:c.rest] + ["..."]
                + ws[c.rest:]
        return "[" + joined(ws) + "]"
    if ws = []: return c.name
    return c.name + "(" + joined(ws)
        + ")"
```

`joined` puts `, ` between the texts. The text is a pattern again, and no value that it takes has an arm. This is why the `...` of a list stands before the elements that are looked at from the back, and not at the end. With the arms `[]` and `[..., true]` the hole is `[..., false]`. `[false, ...]` would be wrong, for it takes `[false, true]` too. Only a `_` in the place of a number, a text or another type without cases says less: it stands for the values that no pattern names.

The answer is the first that is found, in the order of the cases. It is often not the only one.

## A union

If the value is a union, the arms are types, and a count is enough:

```pseudo | A type of the union t that none of the patterns ps names, as a hole, or none.
untaken(t, ps):
    if any(takesAll(p, t) for p in ps):
        return none
    got <- []
    for p in ps:
        ts <- typesOf(p, t)
        if any(a /= none
                and not has(t, a)
                for a in ts):
            return none
        got <- got + ts
    for m in under(t).members:
        if not any(g /= none
                and identical(g, m)
                for g in got):
            return Hole(
                texts: [text(m)],
                open: none)
    if under(t).hasNil
            and none not in got:
        return Hole(texts: ["nil"],
            open: none)
    return none

typesOf(p, t):
    ts <- []
    for q in alternatives([p]):
        if q is TypePat or namesUnion(q)
                or code(q) = "nil":
            ts <- ts + written(q)
        else:
            a <- memberOf(q, t)
            if a /= none: append a to ts
    return ts
```

`typesOf(p, t)` are the types that the arm `p` names. In them, `none` stands for `nil`. An arm with a type that the union does not have is an error of its own, and perhaps it is meant for the one that would be missing. So nothing more is said then. [`memberOf`](names.md#where-the-value-is-a-union) and [`written`](match.md#a-match-on-the-type) are the procedures of the pages before.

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
| `List<bool>` | `[]`, `[_]`, `[_, _]`, `[_, true, ...]`, `[..., false, _]` | `[true, false, ..., true, true]` |
| `List<bool>` | `[]`, `[true, ...]`, `[_, ..., true]` | `[false]` |
| `List<bool>` | `[]`, `[..., true]` | `[..., false]` |
| `u8` | `0`, `1` | `_` |
| `Value` | `int`, `string` | `List<int>` |
| `Value` | `int \| string`, `List` | `nil` |

Take the arms `[]`, `[true, ...]` and `[_, ..., true]`, and the length 1. `[true, ...]` takes `[true]`, and `[_, ..., true]` needs two elements. The table for this length has one row, `true`, and a column of type `bool`. The case `false` has no row left, and the way back puts `false` between brackets.

## Cost

Each step removes a column or takes a pattern apart, so the depth is that of the patterns. The breadth is the danger. A type with `c` cases asks `c` questions, and with `k` columns this can be `c` to the power `k`. Here is how often `unmatched` is called for some tuples, by the lines above and without the two short cuts:

{{check patterns-calls}}
| The parts of the tuple | The arms | Calls | Without |
| --- | --- | ---: | ---: |
| 4 enums of 8 variants | the first variant in one place and `_` elsewhere, for each place, then `_` | 1 | 4,682 |
| 10 of `bool` | `true` in one place, for each place, then `false` in all | 22 | 2,048 |
| 4 enums of 3 variants | the same variant in two places, for each two places and each variant | 50 | 122 |
| 5 enums of 4 variants | the same | 262 | 1,366 |
| 6 enums of 5 variants | the same | 1,632 | 19,532 |

The last three are hard for a reason. A value without an arm would have a different variant in each place, and there is one variant too few. Nothing in the table says so, and the search tries nearly all combinations. The question is one of those for which nobody knows a method that is quick for every table. So a compiler counts its steps, and gives up at a limit with a message that asks for an arm `_`. It must not accept the match in silence. The limit is a choice: below it the answers are the same whatever it is.

The compiler of this repository searches twice. The first search is the one above, and it ends after 20,000 rows that it has looked at. Then a second one begins, which leaves out a row if another takes all that it takes, never searches the same table twice, and takes the column first on which the shortest row and most others depend. It may name another hole than the first would, since it goes through the columns in another order. After two million rows, which takes a second at most, the message is "match on ... needs a _ arm: its arms combine in too many ways to see whether one is missing". The same variant in two places of nine enums of eight variants is such a match. In real programs the search is over soon: no match in 21 packages of the compiler and the library takes 100 calls.

## If the search is wrong

An error in the search would let a value through for which no arm runs, and a match that is a value would then give the [[zero value => 2.3]] of its type: 0, or a pointer that points to nothing. So the later stage writes one more arm, which stops the program with "no arm of the match takes the value" and the place of the match. It leaves this arm out where there is one that takes everything, and where counting is enough: each variant, each type of the union or both values of a `bool` have an arm without a guard that asks for nothing else. The packages for which `translated` is true get none, since they have such matches on purpose. Counting is enough for nearly all matches, and the others grow by a few instructions that never run.

## Why it is searched and not counted

One could keep a set of names for each arm, and compare it with the names of the variants. This is a page shorter, and the first compilers of Gloss did it. It finds a forgotten variant, which is by far the most frequent mistake. But it does not see that `Rect(0, _)` leaves something out, and for each form of a type that has parts it needs a rule of its own. Each of these rules is a place for a hole. With the table there is one rule.

The table is a well-known method, and there are two others. One can turn the arms into the tests that will run, and look for a way through them that ends nowhere. Then the search costs nothing extra, but the checker has to know what the later stage does. Or one can subtract each arm from the set of all values, and see what is left. This gives all missing cases at once, and needs a way to write sets of values.

## How to test your own

Four oracles are at hand, and each knows something else.

1. **All values.** Take types with few values: `bool`, small enums, pairs, options, lists with up to two elements more than your patterns look at, and `int` with the numbers that your patterns name and one more. Make patterns at random that fit the type. Write a function that says whether a pattern takes a value: it has five lines, and needs nothing of the checker. Then try every value against every arm. If none is left, your search has to find nothing, and otherwise it has to find something. Read its answer as a pattern again: no value that it takes may have an arm, if you leave out the numbers that a pattern names.
2. **The compiler,** for the types of names and for messages. Hold a list of a hundred patterns against forty types: alone, with a guard, in `Some(...)`, in a tuple, in `match typeof`, and in an `if val`. Most do not fit, and each says which rule has refused it. `gloss build` prints all messages of a package, with their places.
3. **A program that runs.** Let each arm give its number, and compare it with the first arm that takes the value.
4. **The tree.** A right search refuses no match in the packages of the library, of the runtime and of the compiler.

Random arms leave a value out nearly always, and then nothing is learnt about complete matches. So go on adding arms for the values that are left, and then take one away again. **Lists need a generator of their own**, with arms like `[_, true, ...]` and `[..., false, _]` that look from both ends, and arms of a fixed length for the short lists. A search with `front + back - 1` has passed thousands of other matches.

The site's check does all four with the pseudocode of these pages: on more than 1,000 matches of the tree, on more than 25,000 made ones against the compiler, and on more than 7,000 with all values, of which more than 800 are complete matches that look at a list from both ends.

These are easily wrong too, and random matches seldom show them:

- parts that are given by name and in another order, and a variant without its parts, `Rect`,
- an alternative inside a pattern, `(true | false, x)`,
- the empty tuple in `Ok(())`,
- a constant with a small letter at any place where a new name could stand,
- a match without any arm that counts, since all have guards.
