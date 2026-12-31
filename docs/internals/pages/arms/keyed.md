title: A match by its key
tab: The keyed match
search: When the Gloss compiler writes a match as a switch over a tag, a number, a string or a bool, how the keys of its arms are collected, when an arm is dropped, and when the last arm loses its test.
need: An optimization. A first version can write every match in the plain form.
chapter: 3.7
place: 3

{{dump unitform Body area :: 0000 :: _tag | stmtSwitch | How the body of `area` begins. The switch has a tag, the field `_tag` of the subject's variable.}}

`area` asks of one value which of two numbers its tag is. As a list of conditions, the back end would compare one after the other. As a switch over the tag, with a constant for each case, it can choose: a binary search, a table of addresses, and for strings a search by length first. So if each arm of a match asks for nothing but constants of one *key*, the match gets this form.

```arms-written | The same as text.
fn f(s: Shape) int { return match s { Circle(_) => 1, Rect(w, h) => w * h, Text(_) | Empty => 2, Pair(_, n) => n }; }
```

The last arm has no test. This is explained below.

{{check arms-elsewhere}}
| Procedures | What they do | Page |
| --- | --- | --- |
| `slotName` | the name of the field for a slot or the tag | [Expressions](../bodies/expressions.md#a-value-in-an-enum) |

## What the key is

```pseudo | x is the subject. The key is an expression with its type, or none.
switchKey(x, pos):
    e <- enumAt(x.type)
    if e /= none:
        return Typed(type: tagType(e),
            x: exprFieldVal(x: reached(x,
                pos).x, pos: pos,
                    name: slotName(e,
                        "tag")))
    u <- x.type.under
    if u is Basic
            and (u.class = "whole"
                or u.name in ["string",
                    "bool"]):
        return x
    return none

enumAt(t):
    while t.under is Pointer:
        t <- t.under.elem
    if t.under is Enum: return t
    return none

reached(x, pos):
    while x.type.under is not Enum:
        x <- Typed(
            type: x.type.under.elem,
            x: exprUnaryOp(op: "ODEREF",
                pos: pos, x: x.x))
    return x
```

1. For an enum, the key is its tag. The enum may be behind pointers: `match *p` and `match p` ask the same, and `reached` follows them.
2. For a whole number, a string or a `bool`, the key is the value itself.
3. For anything else there is none. An `f64` would do, but the back end gains nothing for it. A union has a tag as well, but its arms are [written by type](types.md).

## The keys of the arms

```pseudo | The arms with their keys, or none if the match needs the plain form. Consts is what one pattern asks for: some values, or all.
keyedArms(m, t):
    k <- switchKey(Typed(type: t,
        x: none), none)
    if k = none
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
    if len(out) > 1 and len(seen) > 2:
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

A constant that an earlier arm had is left out, because the back end refuses a switch with the same constant twice. If an arm has no key left, nothing can reach it and it is dropped as a whole. Two constants are the same if their texts are: of a whole number the decimal digits, of a string the text with quotes. All constants of a match have been converted to one type before, so one value has one text.

{{check arms-written}}
| Program | The body of `f` |
| --- | --- |
| `const One = 1; fn f(n: int) int { return match n { 1 => 1, One \| 2 => 2, _ => 3 }; }` | `var .t1: int; switch var .t2 = n; .t2 { case 1: .t1 = 1; case 2: .t1 = 2; default: .t1 = 3; } return .t1;` |
| `fn f(s: string) int { return match s { "a" \| "b" => 1, _ => 0 }; }` | `var .t1: int; switch var .t2 = s; .t2 { case "a", "b": .t1 = 1; default: .t1 = 0; } return .t1;` |
| `fn f(b: bool) int { return match b { true => 1, false => 2 }; }` | `var .t1: int; switch var .t2 = b; .t2 { case true: .t1 = 1; case false: .t1 = 2; } return .t1;` |

### The arm that loses its test

If no arm is `_`, the checker has proved that the arms have all variants. Then the last arm needs no test: whatever is not one of the others is this one. `keyedArms` takes its keys away, and it becomes the default. With this, each value of the tag has a case, and the back end sees that the switch never goes past its end. A variable that every arm sets is then set on every way.

It is only done if there are at least two arms and more than two different keys. For two keys, two comparisons are as good, and the tests stay as written. This is no question of being right: leave the rule out, and all programs run the same.

## The type of the tag

A tag is one byte as long as 256 numbers are enough. An enum with 257 variants has a tag of four bytes, and then the constants must have that type too. The pages of 3.5 wrote `u8` for all. These lines put it right, there and here.

```pseudo | The type of the tag of an enum or a union. A union with nil has one value more.
tagType(t):
    if t.under is Enum:
        n <- len(t.under.variants)
    else: n <- len(t.under.members)
    if t.under is Union
            and t.under.hasNil:
        n <- n + 1
    if n > 256: return basic("u32")
    return basic("u8")
```

```arms-change expressions | In `tagTest` of Expressions.
-         pos: pos, y: small(pos, tag))
+         pos: pos, y: tagOf(t, tag, pos))

- small(pos, n):
+ tagOf(t, n, pos):
      return exprConst(pos: pos,
-         type: basic("u8"), value: text(n))
+         type: tagType(t), value: text(n))
```

```arms-change expressions | In `variantValue`.
-         value: small(pos, i))]
+         value: tagOf(t, i, pos))]
```

```arms-change expressions | In `unionValue`.
-             value: small(pos, f - 1)),
+             value: tagOf(t, f - 1, pos)),
```

`nil` has the number 0 in the unions that have it, so a union of 256 types with `nil` needs the wider tag, and one of 256 without does not.

## area in full

{{dump unitform Body area :: _tag :: $ | useLocal | The rest of `area`: the key and the two cases.}}

Read it with [the table of codes](../ref/unit-codes.md):

1. The subject `s` goes into the variable `.t1`, in the first part of the switch.
2. The tag of the switch is `exprFieldVal` with `_tag` of that variable.
3. The first case has the constant 0. In it `r` is declared, from the slot `_0`, and the function returns `3.14 * r * r`.
4. The second case has the constant 1. There are only two keys, so it keeps its test. `w` and `h` come from the slots `_0` and `_1`, and `Circle` and `Rect` share the first.
5. After the switch nothing follows. The arms return, because the match is the last statement of the function: [`sendTail`](../bodies/hoisting.md#blocks-that-have-a-value) has noted it on the arms.

## Why so

**Why is it the front end that chooses?** The back end could find out that a chain of conditions compares one value with constants, and other compilers do. It would have to look at expressions and prove that nothing between them has an effect. Here one look at the patterns is enough.

**Why not mix the two forms?** A match on six variants of which one has a guard is written plain as a whole. A switch over the tag with conditions inside could be faster, but an arm whose guard fails has to go on to the arms behind it, some of which may have the same tag. That needs jumps between cases, which the unit does not have.

## Cost

Collecting the keys visits each pattern once more, and `seen` is looked through for each key. With a list that is quadratic in the number of arms. For the few matches with hundreds of constants, keep the texts in a set.

## What can wait

All of this page but `reached` and the type of the tag. The plain form gives the same results.

## How to test your own

Compare the two forms with each other: write every match of your test programs once more with `if true` behind an arm, which makes it plain, and print from each arm. Then the limits: an arm twice, all variants with and without `_`, two keys and three, an enum of 256 variants and one of 257.

{{check arms-planted}}
| Mistake |
| --- |
| a constant that is there twice stays |
| the last arm keeps its test |
| the last arm loses its test when there are two keys |
| a variant with a constant inside counts as a key |
