title: A match, arm by arm
tab: Checking a match
chapter: 2.15
place: 1
need: Required.
search: What the Gloss checker does with a match: the type of the value, the questions about all arms together, and for each arm the scope, the pattern, the type that a union has there and the guard. With match typeof, arms that nothing reaches, if val and for val.

```patterns-steps | The checker's way through the patterns of the match in `area`. On the left is a pattern, a dot for each step inwards, then the type of the value it stands against, and what came of it.
match s { Circle(r) => {}, Rect(w, h) => {}, }
```

`area` has a `Shape` in `s` and does not know which. The first arm says two things about it. It is for a circle only, and in it the radius is called `r`. So a [[pattern]] is a question and a declaration at once, and the checker needs the type of `s` for both: to know that `Circle` is one of its variants, and that `r` is an `f64`.

Then there is a question that no single arm can answer. The function returns an `f64`, whatever `s` is. If a third variant is added to `Shape`, no arm runs for it, and there is nothing to return. So the checker looks for a value that no arm takes, and refuses the match if it finds one.

This chapter has both parts. This page goes through a match from the outside. [The next](names.md) says what a pattern means against a type, and [the third](values.md) what a constant does in it. [The fourth](search.md) has the search for a value without an arm, and how to test your own.

What comes in is [the tree of the match](../exprs/match.md) and the scope around it. What goes out are the types of the new names, a note at each pattern that means a variant or a constant, and messages. The later stage that [[writes the tests => 3.5]] reads the notes and asks nothing again. The pseudocode is written like that of [the chapter on expressions](../operands/modes.md#how-to-read-the-pseudocode), and is run beside the compiler in the same way. Its messages stand there as names. Their texts, and all words that no page of the chapter defines, are on [a page for looking up](../ref/patterns-messages.md).

## The whole match

```pseudo | m is a MatchExpr. The body of an arm belongs to other chapters.
match(m):
    s <- m.subject
    t <- settled(valued(s, none), s)
    if insideTypeof(s) /= none:
        typeMatch(m, insideTypeof(s))
        return none
    ps <- [a.pattern for a in m.arms
        if a.guard = none]
    w <- uncovered(t, ps)
    if w /= none:
        n <- w.texts[0]
        if w.open = none:
            error(m, "not exhaustive",
                t, n)
        else if n = "_":
            error(m, "open enum", t,
                w.open)
        else:
            error(m, "open enum within",
                t, n, w.open)
    unreached(t, m.arms)
    for a in m.arms:
        arm(a, s, t)

arm(a, s, t):
    p <- a.pattern
    pattern(p, t)
    if isUnion(t):
        onlyTypes(p, t)
        u <- memberOf(p, t)
        if u /= none and s is NameExpr:
            narrow(a, s.name, u)
    if a.guard /= none:
        guard(a.guard)

isUnion(t):
    return under(t) is Union
        and not param(t)

has(t, a):
    if a = none: return under(t).hasNil
    return any(identical(m, a)
        for m in under(t).members)

guard(g):
    x <- valued(g, basic(Bool))
    if x.mode /= Invalid and
            not kindIn(x.type, truths()):
        error(g, "no condition", g,
            x.type)
```

1. **The subject** is looked at with no expected type. It is a value that is kept, so a constant gets [its default type](../operands/modes.md#literals): in `match 1 { n => ... }` the name `n` is an `int`.
2. **All arms together.** `uncovered` gives a value that no arm takes, or `none`. An arm with a guard is left out, for the guard may be false. `w.texts[0]` is the value, written as a pattern. Everything about it is on [the page about the search](search.md).
3. **An enum that is `@open`** in another package may get more variants there. A match on it needs an arm for all others, even if today no value would come to it. If only this arm is missing, `w.open` is the enum, and the message says why.
4. **Arms that nothing reaches** are reported next.
5. **Each arm** gets a scope of its own, in the scope around the match. The names of its pattern are entered there, and its guard and its body see them. The next arm does not.

`has(t, a)` asks whether the union `t` has the type `a` in it, where `none` stands for `nil`. The type of `s` can be a [[union => 2.1]]. Then an arm names one of its types, and `narrow` enters the name `s` again in the scope of the arm, as a variable of this type that [cannot be changed](../operands/changing.md#a-copy-that-a-test-has-made). [[2.16]] tells more about names whose type changes. It works for a name only: in `match p.x { int => ... }` the field `p.x` keeps its type.

The body is a statement or a value, as [the parser has decided](../exprs/match.md#the-arms). A statement is looked at [[like any other => 2.13]]. If the match is a value, the types of its arms are joined to one, which is told in [[2.14]].

## Arms that nothing reaches

```pseudo | seen are the texts of the patterns so far. whole is the text of one that takes everything.
unreached(t, arms):
    whole <- none
    seen <- []
    for a in arms:
        p <- a.pattern
        if whole /= none:
            error(p, "after all", whole)
        else if code(p) in seen:
            error(p, "again", code(p))
        else if a.guard = none:
            append code(p) to seen
            if t /= basic(Invalid)
                    and takesAll(p, t):
                whole <- code(p)
```

An arm after `_` never runs, and neither does a second `Circle(r)`. Both are errors, since whoever wrote them expected something else. Two patterns are compared by their text, with the spaces and comments inside them. An arm with a guard hides nothing, but it can itself be hidden.

This is no search for all arms that are never reached. The language promises an error only "where the compiler sees it", and these pass without one:

{{check patterns-says}}
| In `ask` | What the checker says |
| --- | --- |
| `match n { _ => {}, 1 => {}, 2 => {} }` | `this arm is never reached: the arm _ before it matches every value` `this arm is never reached: the arm _ before it matches every value` |
| `match n { 1 => {}, 1 => {}, _ => {} }` | `this arm is never reached: an arm before it matches 1` |
| `match n { 1 if yes => {}, 1 => {}, 1 => {}, _ => {} }` | `this arm is never reached: an arm before it matches 1` |
| `match n { 1 => {}, 0x1 => {}, _ => {} }` | accepted |
| `match n { 1 \| 2 => {}, 1 => {}, _ => {} }` | accepted |
| `match yes { true => {}, false => {}, _ => {} }` | accepted |
| `match best { Some(k) => {}, Some(1) => {}, None => {} }` | accepted |
| `match both { (a, b) => {}, (true, _) => {} }` | accepted |

The search of [the fourth page](search.md) could find them all: an arm is reached if there is a value that it takes and no arm before it. Today's programs would then be refused where a careful author has added a `_` for a case that cannot happen.

## A match on the type

`match typeof(x) { int => ..., _ => ... }` asks which type the value in `x` has. `x` is a union, an interface, or a value whose type is a [[type parameter]]. The arms are types and no patterns, though the parser cannot tell and gives the same nodes.

```pseudo | x is the expression in typeof(x). ms are the types that it can have, or none for any number of them.
typeMatch(m, x):
    t <- valued(x, none).type
    ms <- typesIn(m, x, t)
    got <- []
    null <- false
    for a in m.arms:
        p <- a.pattern
        ts <- []
        for q in alternatives([p]):
            b <- builtIn(q, t)
            if b /= none: append b to ts
            else:
                ts <- ts + [meantBy(u,
                        q, ms, t)
                    for u in written(q)]
        if len(ts) = 1 and ts[0] /= none:
            if x is NameExpr:
                narrow(a, x.name, ts[0])
        if a.guard = none:
            got <- got + [u for u in ts
                if u /= none]
            null <- null or none in ts
        else:
            guard(a.guard)
            if t /= basic(Invalid) and
                    (param(t) or under(t)
                    is not Union):
                error(a.guard,
                    "guard of a type")
    if any(a.pattern is WildcardPat
            and a.guard = none
            for a in m.arms):
        return none
    if ms = none or param(t)
            and anyDeclared(
                unalias(t).constraint):
        if t /= basic(Invalid):
            error(m, "any number", code(
                m.subject), local(t))
        return none
    left <- first(u for u in ms
        if not any(identical(g, u)
            for g in got))
    if left /= none:
        error(m, "type missing", code(
            m.subject), local(left))
    else if isUnion(t)
            and has(t, none)
            and not null:
        error(m, "type missing", code(
            m.subject), "nil")
```

```pseudo | The types that x can have, and whether a constraint has a ~T, which stands for every type declared from T.
typesIn(m, x, t):
    if t = basic(Invalid): return none
    if param(t):
        ms <- members(
            unalias(t).constraint)
        if ms = []: return none
        return ms
    if under(t) is Union:
        return under(t).members
    if under(t) is not Interface:
        error(m.subject, "one type",
            x, t)
    return none

anyDeclared(c):
    u <- under(c)
    if u is not Interface: return false
    return any(k.tilde for k in u.terms)
        or any(anyDeclared(e)
            for e in u.embeddeds)
```

```pseudo | The types that an arm names, with none for nil. typeIn(p) is the type that is written at p, or none if it is no type.
written(p):
    if p is WildcardPat: return []
    if code(p) = "nil": return [none]
    a <- none
    if p is not LiteralPat:
        a <- typeIn(p)
    if a = none:
        error(p, "no type", code(p))
        return []
    u <- unalias(a)
    if u is not Union: return [a]
    if u.hasNil:
        return u.members + [none]
    return u.members
```

```pseudo | What a type that is written in the arm p stands for.
meantBy(a, p, ms, t):
    if a = none:
        if isUnion(t)
                and not has(t, none):
            error(p, "not one of them",
                "nil", local(t))
        return none
    if ms /= none:
        u <- first(u for u in ms
            if identical(u, a)
            or unfilled(a) /= []
            and origin(u) = origin(a))
        if u = none:
            error(p, "not one of them",
                local(a), local(t))
        return u ?? a
    qs <- unfilled(a)
    if qs /= []:
        error(p, "needs arguments",
            a.name, joined(
                [q.name for q in qs]))
        return basic(Invalid)
    why <- ok
    if a /= basic(Invalid)
            and not param(a) and
            under(a) is not Interface
            and not param(t)
            and under(t) is Interface:
        why <- assignable(a, t)
    if why /= ok:
        error(p, "holds no such",
            local(t), local(a), why)
    return a
```

- **An interface can hold any number of types**, so an arm `_` has to be there. A constraint with `~int` allows every type that is declared from `int`, and an arm `int` takes the `int` alone.
- **A name is not enough for the rest.** `other => ...` is no type, and only `_` stands for all others.
- **A guard** is allowed on a union. Of an interface or a type parameter the later stage makes one single choice by the type, which cannot go on to the next arm when a guard fails.
- **`nil`** is an arm of its own where the union has it, and an error where it has not.
- **A generic type without arguments**, `Tree`, stands for the first type of the union that is a `Tree`. `unfilled(a)` are the type parameters of a generic type that has got no arguments, and `origin(a)` is the generic type of an instance. `List`, `Map` and `Array` have [their own rule](names.md#where-the-value-is-a-union), `builtIn`.
- **A path** like `p.x` in `typeof(p.x)` gets the arm's type too: [[2.16]].

{{check patterns-says}}
| In `ask` | What the checker says |
| --- | --- |
| `match typeof(value) { int => {}, string => {}, List<int> => {}, nil => {} }` | accepted |
| `match typeof(value) { int \| string => {}, nil => {} }` | `match typeof(value) is not exhaustive: missing case List<int>` |
| `match typeof(value) { int => {}, f64 => {}, _ => {} }` | `f64 is not one of the types of Value` |
| `match typeof(thing) { int => {}, string => {} }` | `match typeof(thing) needs a _ arm: any has any number of types` |
| `match typeof(thing) { int if yes => {}, _ => {} }` | `an arm of match typeof(x) has no guard when x is an interface or of a type parameter: test the condition in the arm` |
| `match typeof(word) { string => {}, _ => {} }` | `typeof(word): string is not a union, interface or type parameter value` |
| `match typeof(thing) { int => {}, other => {}, _ => {} }` | `other is not a type` |
| `match typeof(thing) { Tree => {}, _ => {} }` | `Tree needs type arguments: Tree<T>` |

## The pattern of an if and of a loop

`if val P = v { }` runs its block if `v` fits `P`, and `for val P = v { }` runs it as long as it does. Here nothing has to be covered. The pattern is looked at like one in an arm, but the value is no union whose types are asked for: `v is int` [does that](../operands/operators.md).

```pseudo | p stands after val in the head of an if or a for, and t is the type of the value.
tested(p, t):
    if isUnion(t):
        for q in alternatives([p]):
            if q is VariantPat
                    and alone(q)
                    and namesConstant(q)
                    or q is LiteralPat
                    and code(q) /= "nil":
                error(q, "asks the value",
                    code(q))
                return none
    pattern(p, t)
```

The checker enters the names in a scope for the block. A single name declares, `if val x = f(); x > 0`, unless it is a constant's: then it is compared, by the same rules. How `val (a, b) = pair` takes a value apart without a test is told [[with the declarations of a function => 2.13]].

## Why it is made this way

**A missing arm is an error and no warning.** A match is often the value of a function. What should it be if no arm runs? A language can stop the program there. Gloss asks for the arm, and the message names the case. So a new variant shows every place that has to think of it. For the same reason a `_` is best written only where it is meant.

**Guards count for nothing in the search.** `n if n > 0` and `n if n <= 0` together take every number, but to see it the checker would have to understand arithmetic. A rule that everybody can apply by eye is worth more than one that is right a little more often.

**An alternative binds no names.** In `A(x) | B(x)` both parts would have to give `x` the same type and the later stage a place to put it. Nothing speaks against it but the work.

## What can be left out at first

The running program needs variants with names in them, and a search over enums. `typeof`, unions, `if val` and `unreached` can each come later. Without the search a first compiler accepts wrong programs and no right one is lost, if its later stage stops the program where no arm fits.

The procedures call each other across the pages. In this order each step can be tried before the next:

| Step | Write | From |
| --- | --- | --- |
| 1 | `variantOf`, `enumOf`, `constantOf`, `takesAll` | [names](names.md), [constants](values.md), [the search](search.md) |
| 2 | `pattern` with `single`, `variantIn`, `parts`, `tupleIn`, `listIn`, `literalIn`, for values that are no union | [names](names.md), [constants](values.md) |
| 3 | `match`, `arm` and `unreached`, with an `uncovered` that finds nothing | this page |
| 4 | `uncovered` with `unmatched` and what it calls | [the search](search.md) |
| 5 | `written`, `builtIn`, `memberOf`, `inUnion`, `untaken` | this page, [names](names.md), [the search](search.md) |
| 6 | `typeMatch`, `tested` | this page |
