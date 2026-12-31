title: A match by its key
tab: The keyed match
search: When the Gloss compiler writes a match as a switch over a tag, a number, a string or a bool, how the keys of its arms are collected, when an arm is dropped, and when the last arm loses its test.
need: An optimization. A first version can write every match in the plain form, and leave out this page.
chapter: 3.7
place: 3

```arms-written | A switch over the tag of the enum. The last arm has no test.
fn f(s: Shape) int { return match s { Circle(_) => 1, Rect(w, h) => w * h, Text(_) | Empty => 2, Pair(_, n) => n }; }
```

As a list of conditions, the back end would compare the tag with one number after the other. As a switch over the tag, with a constant for each case, it can choose: a binary search, a table of addresses, and for strings a search by length first. So if each arm of a match asks for nothing but constants of one *key*, the match gets this form.

{{check arms-elsewhere}}
| Procedures | What they do | Page |
| --- | --- | --- |
| `slotName` | the name of the field for a slot or the tag | [Expressions](../bodies/expressions.md#a-value-in-an-enum) |
| `enumAt`, `reached`, `tagType` | the enum that a type is or points to; the value there; the type of its tag | [Patterns](patterns.md#a-variant) |

## What the key is

```pseudo | Whether a match on a value of type t can have a key, and the key of the subject x, an expression with its type.
hasKey(t):
    if enumAt(t) /= none: return true
    u <- t.under
    return u is Basic
        and (u.class = "whole"
            or u.name in ["string",
                "bool"])

switchKey(x, pos):
    e <- enumAt(x.type)
    if e = none: return x
    return Typed(type: tagType(e),
        x: exprFieldVal(x: reached(x,
            pos).x, pos: pos,
                name: slotName(e,
                    "tag")))
```

For an enum, also one behind pointers, the key is its tag. For a whole number, a string or a `bool` it is the value itself. For anything else there is none. An `f64` would do, but the back end gains nothing for it. A union has a tag as well, but its arms are [written by type](types.md).

## The keys of the arms

```pseudo | The arms with their keys, or none if the match needs the plain form. Consts is what one pattern asks for: some values, or all.
keyedArms(m, t):
    if not hasKey(t)
            or any(a.guard /= none
                for a in m.arms):
        return none
    e <- enumAt(t)
    out <- []
    seen <- []
    for a in m.arms:
        ks <- keysOf(a.pattern, e /= none)
        if ks = none: return none
        new <- []
        for v in ks.values:
            if v not in seen:
                append v to seen
                append v to new
        if ks.all or new /= []:
            append a with keys: new to out
    if e /= none and len(out) > 1:
        n <- len(e.under.variants)
        if n > 2 and len(seen) = n:
            a <- last(out)
            a.keys <- []
    return out

keysOf(p, isEnum):
    if p is WildcardPat or p.var /= none:
        return Consts(all: true,
            values: [])
    if p is OrPat:
        vs <- []
        for q in p.alternatives:
            ks <- keysOf(q, isEnum)
            if ks = none or ks.all:
                return none
            vs <- vs + ks.values
        return Consts(all: false,
            values: vs)
    if isEnum:
        if p.variant = none
                or not all(
                    neverFails(q.pattern)
                        for q in p.parts):
            return none
        return Consts(all: false,
            values: [text(
                p.variant.index)])
    if p.const = none: return none
    return Consts(all: false,
        values: [p.const.value])

neverFails(p):
    return p is WildcardPat
        or p.var /= none or p is TuplePat
            and all(neverFails(e)
                for e in p.elements)
```

The match has the form if

- no arm has a guard, and
- each arm is a constant, or a variant whose values are all `_` or names, or several of these with `|`, or `_` or a name alone.

A tuple of names counts as a name: `Pair((a, b))` never fails. A computed constant has no value yet when the unit is written, so an arm with one makes the match plain.

A constant that an earlier arm had is left out. The back end sorts the constants of a switch, and of two that are equal it could not say which came first. If an arm has no key left, nothing can reach it and it is dropped as a whole. The checker refuses `1 => 1, 1 => 2`, where the same text stands twice, but not what the table below has: a constant that comes again under a name, in an alternative, or in another spelling. Two constants are the same here if their values have the same text: of a whole number the decimal digits, of a string the bytes. All constants of a match have been converted to one type before, so one value has one text.

{{check arms-written}}
| Program | The body of `f` |
| --- | --- |
| `const One = 1; fn f(n: int) int { return match n { 1 => 1, One \| 2 => 2, _ => 3 }; }` | `var .t1: int; switch var .t2 = n; .t2 { case 1: .t1 = 1; case 2: .t1 = 2; default: .t1 = 3; } return .t1;` |
| `fn f(s: string) int { return match s { "a" \| "b" => 1, "a" => 2, _ => 0 }; }` | `var .t1: int; switch var .t2 = s; .t2 { case "a", "b": .t1 = 1; default: .t1 = 0; } return .t1;` |
| `fn f(c: i32) int { return match c { 'a' => 1, 97 => 2, _ => 0 }; }` | `var .t1: int; switch var .t2 = c; .t2 { case 97: .t1 = 1; default: .t1 = 0; } return .t1;` |
| `fn f(b: bool) int { return match b { true => 1, false => 2 }; }` | `var .t1: int; switch var .t2 = b; .t2 { case true: .t1 = 1; case false: .t1 = 2; } return .t1;` |

### The arm that loses its test

If no arm is `_` and the arms have all variants of an enum, the last arm needs no test: whatever is not one of the others is this one. `keyedArms` takes its keys away, and it becomes the default. Then the back end sees that the switch never goes past its end, and that a variable which every arm sets is set on every way.

It is only done if there are at least two arms and the enum has more than two variants. `Option` and `Result` have two, and their methods are put in line one behind the other: in `x.map(f).filter(g).unwrap(0)` it is the test of each tag that lets the back end see that the next one is decided. Without this exception the chain would test one tag three times. Leave the whole rule out, and all programs run the same.

## area in full

The running program's `area` has a match with a result, as its last expression. This is the whole body, piece by piece:

{{check arms-read area}}
| In the unit | What it is |
| --- | --- |
| `var .t1: f64;` | the value of the match: [a body whose value is a match](../bodies/hoisting.md#blocks-that-have-a-value) returns it from a variable |
| `switch var .t2 = s;` | the subject, in the first part of the switch |
| `.t2._tag {` | the key: the field `_tag` of that variable |
| `case 0:` | `Circle` has the number 0. `Shape` has only two variants, so both arms keep their tests |
| `var r = .t2._0;` | the first slot of the enum |
| `.t1 = ((157/50 * r) * r);` | the arm's value. A constant is exact in the unit, and 3.14 is 157/50 |
| `case 1:` | `Rect` |
| `var w = .t2._0; var h = .t2._1;` | the same slot, and the second |
| `.t1 = (w * h); }` | the arms do not return. Each sets the variable |
| `return .t1;` | one `return` for all arms, behind the switch |

## Why so

**Why is it the front end that chooses?** The back end would have to look at a chain of conditions and prove that all compare one value with constants, and that nothing between them has an effect. Here one look at the patterns is enough.

**Why not mix the two forms?** A match on six variants of which one has a guard is written plain as a whole. A switch over the tag with conditions inside could be faster, but an arm whose guard fails has to go on to the arms behind it, some of which may have the same tag. That needs jumps between cases, which the unit does not have.

## Cost

Collecting the keys visits each pattern once more, and `seen` is looked through for each key. With a list that is quadratic in the number of arms. For the few matches with hundreds of constants, keep the texts in a set.

## How to test your own

Compare the two forms with each other: write every match of your test programs once more with `if true` behind an arm, which makes it plain, and print from each arm. Then the limits: a constant twice, all variants with and without `_`, two variants and three, an enum of 256 variants and one of 257.

{{check arms-planted}}
| Mistake |
| --- |
| a constant that is there twice stays |
| the last arm keeps its test |
| the last arm loses its test when there are two variants |
| a variant with a constant inside counts as a key |
