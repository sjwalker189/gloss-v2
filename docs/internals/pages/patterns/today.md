title: How the compiler searches today
tab: Today's search
chapter: 2.15
place: 5
need: Optional for a rebuild that uses the exact search. Required to give the same messages as today's compiler.
search: The search that today's Gloss compiler has instead of the exact one, the matches it accepts although some value has no arm, the right matches it refuses, and its other faults with patterns.

```patterns-search now | Today's search, for a match on a `(?bool, bool)`. It counts the variants of the first column, and does not go into their parts.
(?bool, bool)
(Some(true), _)
(None, _)
```

`(Some(false), true)` has no arm, and the compiler accepts this match. The program that comes out does not stop there. No arm runs, and the match as a value gives [[the zero value => 2.3]] of its type: 0, an empty text, or a pointer that points to nothing. The language promises that some arm matches every value, so this is a fault. You need this page only to give the same answers.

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
                parts <- p.args
                    + [f.pattern
                        for f in p.fields]
                if len(p.args) = 1:
                    subs <- subs
                        + p.args
                else if all(loose(q)
                        for q in parts):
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
            rest: none)
        if n = longest + 1:
            c <- c with rest: n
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
- **`top` is the constant 300.** The checker goes through the declarations of a package in the order of their names, by bytes, and works a constant out when an expression asks for it. A pattern does not ask. If the constant's name comes after that of the function, its type is not known yet, and nothing is compared. The later stage cuts 300 to a byte, which is 44. If the value is a text and the constant a number, the compiler stops with an internal error.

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
| `type Few = int \| string; fn f(x: int \| string) { match typeof(x) { Few => {} } }` | `match typeof(x) is not exhaustive: missing case int` `Few is not one of the types of int \| string` | accepted |
| `fn f(x: int \| string) { match typeof(x) { nil => {}, _ => {} } }` | accepted | `nil is not one of the types of int \| string` |
| `fn f(x: int \| string) { match x { List => {}, _ => {} } }` | accepted | `int \| string has no type that is a List` |
| `fn f(x: List<int> \| string) { match typeof(x) { List => {}, string => {} } }` | `match typeof(x) is not exhaustive: missing case List<int>` `List<T> is not one of the types of List<int> \| string` | accepted |
| `fn f(x: int \| string) { match x { f64 => {} } }` | `match on int \| string is not exhaustive: missing case int` `f64 is not one of the types of int \| string` | `f64 is not one of the types of int \| string` |
| `fn f<T any>(x: T) { match x { int => {} } }` | accepted | `int can't match a value of type T: int is a type, and a pattern tests the value: to match on its type, write match typeof(v) { int => ... }` |
| `enum E { A(a: bool, b: bool) } fn f(x: E) { match x { A(a: true, a: false) => {}, A(a: false) => {} } }` | accepted | `duplicate argument a` `match on E is not exhaustive: missing case A(true, true)` |
| `fn f(x: int \| string, y: bool) { match x { int \| f64 if y => {}, _ => {} } }` | accepted | `f64 is not one of the types of int \| string` |
| `fn f<T int \| u8>(x: T) { match x { 3 => {}, _ => {} } }` | `a match on T has type arms, and 3 is a value: match the type, and test the value in its arm` | accepted |
| `fn f(xs: List<int>) { match xs { [a, ...b, ...c] => {}, _ => {} } }` | accepted | `a list pattern can have only one ...` |
| `import std.post; fn f(x: int) { match x { post.High => {}, _ => {} } }` | accepted | `High is not pub in package post` |
| `import std.post; fn f(x: ?post.Colour) { match x { Some(Red) => {}, Some(Green) => {}, None => {} } }` | accepted | `match on Option<post.Colour> needs an arm for Some(_): post.Colour is @open, and may gain variants` |
| `import std.post; fn f(x: post.Ticket, y: bool) { match x { z if y => {} } }` | `match on post.Ticket is not exhaustive: missing case Open` | `match on post.Ticket is not exhaustive: missing case _` |
| `import std.post; const same = post.Colour.Red; fn f(x: post.Colour) { match x { Red => {}, Green => {}, same => {} } }` | accepted | `match on post.Colour needs a _ arm: post.Colour is @open, and may gain variants` |
| `enum E { A, B } fn f(x: E) { match x { E.no.A => {}, _ => {} } }` | accepted | `E.no.A can't match a value of type E: a pattern tests for a literal, a constant or an enum's variant` |

Two of these let values go wrong when the program runs. `int => ...` against a `T` takes every value, a text too. And `A(a: true, a: false)` counts as an arm for `a: true`, but takes nothing.

Five more have no place in the table:

- **Four forms stop the compiler** with "internal compiler error", in the stage after the checker: two `...` in one list pattern; `Few` as an arm, for a `type Few = int | string`; an arm with a guard and a type that the union does not have; and a constant with a small letter whose value is a variant, `const same = Light.Red`, as the first arm of a match.
- **The search has no limit.** For a tuple `seekRow` asks for every case of every column, tested or not. A match on six values of an enum with 20 variants took four seconds, and one on seven took a minute, each with two arms that name one variant.
- **A message can come twice** at one place, since the search looks for the types of arms too, and reports what it finds on the way. For the same reason nothing is said of a wrong type where the search does not come by, in an arm with a guard. A type in an alternative of a `match typeof` is reported at the beginning of the arm.
- **After `match typeof(x)` with an `x` that has an error** the compiler takes `x` for an `any`, and asks for a `_` arm as well.
- **A note is missing** for a constant with a small letter inside a pattern whose part is a union, `Some(one)` against a `?(Light | int)`. The checker should note that `one` becomes a value of the union, as it does for `One`. The later stage finds the member without it, and the right arm runs.
