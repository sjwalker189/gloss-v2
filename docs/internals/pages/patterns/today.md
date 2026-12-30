title: How the compiler searches today, and how to test
tab: Today's search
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

## Values that fall through

Each of these matches is accepted. The last column is what the program prints for the value, by a run:

{{check patterns-falls}}
| The value's type | The arms | The value | What comes out |
| --- | --- | --- | --- |
| `Shape` | `Circle(_) => 1`, `Rect(0, _) => 2` | `Rect(3, 4)` | `0` |
| `(?bool, bool)` | `(Some(true), _) => 1`, `(None, _) => 2` | `(Some(false), true)` | `0` |
| `List<bool>` | `[] => 1`, `[true, true, ...] => 2`, `[_] => 3` | `[true, false]` | `0` |
| `List<bool>` | `[] => 1`, `[_] => 2`, `[_, _] => 3`, `[_, true, ...] => 4`, `[..., false, _] => 5` | `[true, false, true, true]` | `0` |
| `List<int>` | `[] => 1`, `[low, ...] => 2` | `[7]` | `0` |
| `List<int>` | `xs if len(xs) > 1 => 1` | `[]` | `0` |
| `Point` | `p if p.x > 1 => 1` | `Home` | `0` |

`low` is the constant 3. The reasons, in this order:

1. **A variant with several parts** counts as taken by any arm that names it.
2. **A variant in a tuple** does too, with one part as well.
3. **If more than one element of a list is tested**, the length counts as taken.
4. **The lengths are too few** if the patterns look at more elements from the front and the back together than the longest has: [the example of the page before](search.md#how-many-lengths-a-list-has).
5. **A constant with a small letter** is no question for `loose`, which knows only that it is a `BindPat`.
6. **A list, an array and a struct** without an arm that takes them apart are never missed, for `seek` ends without a word there.

It also refuses matches that are complete, since a tuple inside a tuple is never taken apart: `(_, (a, b))` on an `(int, (bool, bool))` misses `(_, _)`. So does a pattern of a tuple in the first column of `seekRow` in general, and a list pattern there.

## Arms that take the wrong value

Two faults let an arm take a value that is not its own:

{{check patterns-falls arm}}
| The value's type | The arms | The value | What comes out | What is right |
| --- | --- | --- | --- | --- |
| `Box<int> \| Box<string>` | `Box<string> => 1`, `_ => 2` | `Box(v: "a")` | `2` | `1` |
| `Box<int> \| Box<string>` | `Box<string> => 1`, `_ => 2` | `Box(v: 5)` | `1` | `2` |
| `u8` | `top => 1`, `_ => 2` | `44` | `1` | refused |

- **The arguments of a type** in an arm are dropped, unless it is a list, a map or an array. `Box<string>` stands for the first `Box` of the union, and that is the `Box<int>`.
- **`top` is the constant 300.** The checker goes through the declarations of a package in the order of their names, by bytes, and works a constant out when an expression asks for it. A pattern does not ask. If the constant's name comes after that of the function, its type is not known yet, and nothing is compared. The later stage cuts 300 to a byte, which is 44. A text in such a constant against a number stops the compiler.

## The other faults

{{check patterns-faults}}
| Program | What the compiler says | What is right |
| --- | --- | --- |
| `fn f(p: (int, (bool, bool))) { match p { (_, (a, b)) => {} } }` | `match on (int, (bool, bool)) is not exhaustive: missing case (_, _)` | accepted |
| `fn f(x: int \| string, y: bool) { match typeof(x) { int if y => {}, string => {} } }` | accepted | `match typeof(x) is not exhaustive: missing case int` |
| `fn f(x: int \| nil) { match typeof(x) { int => {} } }` | accepted | `match typeof(x) is not exhaustive: missing case nil` |
| `fn f<T ~int \| ~string>(x: T) { match typeof(x) { int => {}, string => {} } }` | accepted | `match typeof(x) needs a _ arm: T has any number of types` |
| `struct Box<T> { v: T } fn f(x: Box<int> \| Box<string>) { match x { Box<string> => {}, Box<int> => {} } }` | `match on Box<int> \| Box<string> is not exhaustive: missing case Box<string>` | accepted |
| `import std.time; fn f(x: time.Duration \| int) { match x { time.Duration => {}, int => {} } }` | `match on time.Duration \| int is not exhaustive: missing case time.Duration` | accepted |
| `import std.post.{Card}; import std.more.post as other; fn f(x: Card \| other.Card) { match x { Card => {} } }` | accepted | `match on post.Card \| post.Card is not exhaustive: missing case post.Card` |
| `type Few = int \| string; fn f(x: int \| string \| nil) { match x { Few => {}, nil => {} } }` | `match on int \| string \| nil is not exhaustive: missing case int` | accepted |
| `fn f(x: int \| string, y: bool) { match x { int \| f64 if y => {}, _ => {} } }` | accepted | `f64 is not one of the types of int \| string` |
| `fn f<T int \| u8>(x: T) { match x { 3 => {}, _ => {} } }` | `a match on T has type arms, and 3 is a value: match the type, and test the value in its arm` | accepted |
| `fn f(xs: List<int>) { match xs { [a, ...b, ...c] => {}, _ => {} } }` | accepted | `a list pattern can have only one ...` |
| `import std.post; fn f(x: int) { match x { post.High => {}, _ => {} } }` | accepted | `High is not pub in package post` |
| `import std.post; const same = post.Colour.Red; fn f(x: post.Colour) { match x { Red => {}, Green => {}, same => {} } }` | accepted | `match on post.Colour needs a _ arm: post.Colour is @open, and may gain variants` |
| `enum E { A, B } fn f(x: E) { match x { E.no.A => {}, _ => {} } }` | accepted | `E.no.A can't match a value of type E: a pattern tests for a literal, a constant or an enum's variant` |

Three more have no place in the table:

- **Four forms stop the compiler** with "internal compiler error", in the stage after the checker: two `...` in one list pattern; `Few` as an arm, for a `type Few = int | string`; an arm with a guard and a type that the union does not have; and a constant with a small letter whose value is a variant, `const same = Light.Red`, as the first arm of a match.
- **The search has no limit.** For a tuple `seekRow` asks for every case of every column, tested or not. A match on six values of an enum with 20 variants took four seconds, and one on seven took a minute, each with two arms that name one variant.
- **A message can come twice** at one place, since the search looks for the types of arms too, and reports what it finds on the way. For the same reason nothing is said of a wrong type where the search does not come by, in an arm with a guard.

When these are mended, this page goes, but for its last part.

## How to test your own

Four oracles are at hand, and each knows something else.

1. **All values.** Take types with few values: `bool`, small enums, pairs, options, lists of up to six elements, and `int` with the numbers that your patterns name and one more. Make patterns at random that fit the type. Write a function that says whether a pattern takes a value: it has five lines, and needs nothing of the checker. Then try every value against every arm. If none is left, your search has to find nothing, and otherwise it has to find something. Read its answer as a pattern again: the values that it takes must be without an arm. Random arms leave a value out nearly always, so go on adding arms for the values that are left, and then take one away again.
2. **The compiler,** for the types of names and for messages. Hold a list of a hundred patterns against forty types: alone, with a guard, in `Some(...)`, in a tuple, in `match typeof`, and in an `if val`. Most do not fit, and each says which rule has refused it. `gloss build` prints all messages of a package, with their places.
3. **A program that runs.** Let each arm give its number, and compare it with the first arm that takes the value.
4. **The tree.** A right search refuses no match in the packages of the library, of the runtime and of the compiler.

The site's check does all four with the pseudocode of these pages: on more than 1,000 matches of the tree, on more than 25,000 made ones against the compiler, and on more than 7,000 with all values. The tree's matches are the same with the exact search and with today's. So none of them leaves a value out, and the compiler could change its search without a change to any program there.

These are easily wrong, and random matches seldom show them:

- a list with patterns that look from both ends, one element longer than the longest pattern,
- parts that are given by name and in another order, and a variant without its parts, `Rect`,
- an alternative inside a pattern, `(true | false, x)`,
- the empty tuple in `Ok(())`,
- a constant with a small letter at any place where a new name could stand,
- a match without any arm that counts, since all have guards.
