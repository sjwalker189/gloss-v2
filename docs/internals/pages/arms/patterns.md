title: Patterns as tests and names
tab: Writing patterns
search: How the front end of the Gloss compiler turns a pattern into conditions and variables: variants and their slots, tuples, lists with a rest, alternatives, constants and values of a union, and how if val, for val and val P = v are written.
need: Required. A first version can leave out lists, `for val` and boxed variants.
chapter: 3.7
place: 2

```arms-written | A pattern in a pattern in a pattern. Each step inwards is a longer path from the subject.
fn f(p: (Shape, ?int)) int { return match p { (Rect(w, 3), Some(k)) if k > 0 => w, _ => 0 }; }
```

A match needs two flat lists from a pattern: the conditions that all have to hold, and the variables with the part of the value that each is. One walk over the pattern collects both. With each pattern goes its *path*, an expression in the unit for the part of the value that the pattern stands against: first the subject's variable, then `.t2.F0`, then `.t2.F0._1`.

A path is not a variable and is written out every time it is used. That is safe, for it only reads fields and elements of a variable that nobody changes.

{{check arms-elsewhere}}
| Procedures | What they do | Page |
| --- | --- | --- |
| `typesOf`, `memberTag`, `member` | the tests of an arm that names types; the tag of a union's member; the part that holds it | [Types](types.md) |
| `isUnion`, `declareParts` | whether a type is a union; the declarations of an arm's names | [A match](match.md) |
| `typeOf`, `conv`, `default`, `zero`, `tagTest`, `slotName`, `cast`, `as`, `implicit` | an expression, its type and its conversion; a zero value; a comparison of a tag; the name of a slot; conversions of elements | [Expressions](../bodies/expressions.md) |
| `emit`, `begin`, `finish`, `scopeAt`, `localOf`, `stmt`, `elseOf`, `beginIf`, `endIf`, `panics` | the writer; a statement; what stands behind `else`; an `if` of the compiler's own; a call of `panic` | [Function bodies](../bodies/statements.md) |
| `callTo` | a call by symbol | [Calls](../bodies/calls.md) |
| `tupleParts`, `temp`, `define`, `hoist` | the fields of a tuple as elements; variables of the compiler | [Hoisting](../bodies/hoisting.md) |

## What the checker has left

{{check arms-facts}}
| Fields | Of | What they are |
| --- | --- | --- |
| `pattern` | an arm, `if val`, `for val`, `val P = v` | the pattern, or `none` |
| `var` | a pattern | the variable that it declares |
| `variant`, `parts` | a pattern for a variant | the variant, with its `type` and its `index` in it; a `PatternPart` for each value that is written, with its `field` in the variant and its `pattern` |
| `elements`, `alternatives` | a tuple, a list, `val P`; a pattern with `\|` | the patterns in it |
| `const`, `type`, `member` | a pattern for a constant | the constant; its type; the member of the union that it is a value of |
| `fixed` | a pattern for a [computed constant](../patterns/values.md) | that constant, which is a global |
| `isNil` | a pattern | whether it is `nil` |
| `text` | a pattern | as it is written |
| `complex` | a constant | its value as a complex number |

## The walk

```pseudo | Adds to f what p asks of x, and what it names. x is a path with its type.
found(plan, a):
    f <- Found(tests: [], names: [])
    x <- plan.value
    if plan.byType: typesOf(x, a, f)
    else:
        if plan.keyed
                and a.pattern.variant
                    /= none:
            x <- reached(x, plan.pos)
        pattern(a.pattern, x, f)
    return f

pattern(p, x, f):
    if p is WildcardPat: return none
    if p.var /= none:
        append NamedPart(var: p.var,
            part: x) to f.names
        return none
    if p is TuplePat:
        for i in indexes(p.elements):
            xs <- tupleParts(x.type, x.x,
                p.pos)
            pattern(p.elements[i], xs[i],
                f)
        return none
    if p is ListPat:
        return listPattern(p, x, f)
    if p is OrPat:
        append anyOf([alone(q, x)
            for q in p.alternatives],
                p.pos) to f.tests
        return none
    if isUnion(x.type)
            and not isValueOf(p, x.type):
        t <- meant(p)
        c <- tagTest("OEQ", x.type,
            memberTag(x.type, t), x.x,
            p.pos)
        if t /= none:
            c <- allOf([c,
                alone(p,
                    member(x, t, p.pos))],
                        p.pos)
        append c to f.tests
        return none
    if p.variant /= none:
        return variant(p, x, f)
    if p.isNil: y <- zero(x.type, p.pos)
    else if p.fixed /= none:
        y <- as(none, p.pos, p.fixed.type,
            exprGlobal(
                object: p.fixed.symbol),
                    x.type)
    else if p.const /= none:
        y <- constant(p, x.type)
    else:
        append exprBinaryOp(op: "ONE",
            x: x.x, pos: p.pos,
            y: zero(x.type, p.pos))
                to f.tests
        return pattern(p.parts[0].pattern,
            x, f)
    append exprBinaryOp(op: "OEQ", x: x.x,
        pos: p.pos, y: y) to f.tests
    return none

alone(p, x):
    f <- Found(tests: [], names: [])
    pattern(p, x, f)
    return allOf(f.tests, p.pos)
```

`found` starts the walk for an arm. If the arm names [types of a union](types.md), the tests are about the tag. In the keyed form [an enum behind a pointer is reached](#a-variant) first, since the switch has done so too. The elements for that have the place of the match, `plan.pos`, and all others that of their pattern, `p.pos`.

The kinds in the order of the procedure:

{{check arms-written}}
| Program | The body of `f` |
| --- | --- |
| `fn f(p: (int, bool)) int { return match p { (1, true) => 1, (n, _) => n }; }` | `var .t1: int; switch var .t2 = p; { case ((.t2.F0 == 1) && (.t2.F1 == true)): .t1 = 1; case true: var n = .t2.F0; .t1 = n; default: panic(‹any›("no arm of the match takes the value")); } return .t1;` |
| `fn f(p: (int, Shape)) int { return match p { (_, Rect(1 \| 2, h)) => h, _ => 0 }; }` | `var .t1: int; switch var .t2 = p; { case ((.t2.F1._tag == 1) && ((int(.t2.F1._1) == 1) \|\| (int(.t2.F1._1) == 2))): var h = int(.t2.F1._2); .t1 = h; case true: .t1 = 0; } return .t1;` |
| `fn f(p: (int \| string, int)) bool { return match p { ("a", _) => true, _ => false }; }` | `var .t1: bool; switch var .t2 = p; { case ((.t2.F0._tag == 1) && (.t2.F0.V2 == "a")): .t1 = true; case true: .t1 = false; } return .t1;` |

- `_` asks nothing and names nothing. A name asks nothing.
- A tuple hands its fields on. It asks nothing itself. The pattern `()`, as in `Ok(())`, is a tuple without elements: its value is a `void`, which is no tuple, so nothing may ask for its parts.
- An alternative, `1 | 2`, is one test: each side alone, joined by `||`. A name cannot stand in one, [as the checker knows](../patterns/names.md).
- A union that stands in another value, as in a tuple or an `Option`, can have a pattern for a member's value. The arms of a match on the union itself name types, and there the checker refuses a value. The tag is asked first, and then the pattern against the member. The two become one test. Without the first question `"a"` would be compared with the field of the string whatever the union holds, and an `int | string` with a 0 would be equal to `""`.
- A computed constant whose type is the union itself is compared as a whole.
- A constant or `nil` is compared.
- The last case is `Some(x)` for an interface. It asks for "not nil", and `x` stands against the interface itself. The usual one is `if val Some(r) = recover()`: the result of `recover` is an `any`, which is `nil` if there was no panic.

```pseudo | The type that a pattern in a union is for, and a constant as a value.
isValueOf(p, t):
    return p.fixed /= none
        and p.fixed.type = t

meant(p):
    if p.variant /= none:
        return p.variant.type
    if p.fixed /= none:
        return p.fixed.type
    return p.member

constant(p, t):
    u <- t
    if t.under is Interface:
        u <- default(p.type)
    x <- exprConst(pos: p.pos, type: u,
        value: p.const.value)
    if u = t: return x
    return implicit(p.pos, u, t, x)
```

If the value is an interface, `match x { 3 => … }` compares the interface with a 3 that has been [put into one](../bodies/expressions.md#conversions). The 3 is an `int` there, by the rule for an untyped constant without a type to go by.

What "equal" means is the back end's matter: `OEQ` for two values of the type. For a string it is length and bytes, for an `f64` the machine's comparison, so a pattern never fits a NaN.

Two procedures of chapter 3.5 grow here, for complex numbers. Only the [[base layer]] has them, and only in functions with a match.

```arms-change expressions | In `constantIn` of Expressions: the constant 0 as a complex number is `0 + 0i`.
      if u.class = "whole":
          return e.const.whole
+     if u.name in ["complex64",
+             "complex128"]:
+         return e.const.complex
```

```arms-change calls | In `wanted` of Calls in the unit: `complex(x, 0)`.
      if name in ["max", "min"]:
          return result
+     if name = "complex":
+         if result.under.name
+                 = "complex64":
+             return basic("f32")
+         return basic("f64")
      return none
```

## A variant

```pseudo | An enum may be behind pointers: a match on p and one on *p ask the same.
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

```pseudo | The tag, and then the values in the slots.
variant(p, x, f):
    x <- reached(x, p.pos)
    i <- p.variant.index
    append tagTest("OEQ", x.type, i, x.x,
        p.pos) to f.tests
    for q in p.parts:
        pattern(q.pattern,
            payloadPart(x, i, q.field,
                p.pos), f)
    return none

payloadPart(x, i, k, pos):
    v <- x.type.under.variants[i]
    c <- v.fields[k]
    if v.boxed:
        y <- cast(pos, basic("rawptr"),
            pointerTo(v.payload),
            slot(x, v.fields[0].atoms[0],
                pos))
        y <- exprUnaryOp(op: "ODEREF",
            pos: pos, x: y)
        return Typed(type: c.type,
            x: exprFieldVal(x: y,
                pos: pos,
                name: c.selector))
    y <- slot(x, c.atoms[0], pos)
    if len(c.atoms) = 2:
        n <- slot(x, c.atoms[1], pos)
        return Typed(type: c.type,
            x: exprGlossStrHeader(
                pos: pos, data: y,
                length: implicit(pos,
                    basic("u64"),
                    basic("int"), n)))
    t <-
        x.type.under.slots[c.atoms[0] - 1]
    if t /= c.type:
        y <- cast(pos, t, c.type, y)
    return Typed(type: c.type, x: y)

slot(x, atom, pos):
    return exprFieldVal(x: x.x, pos: pos,
        name: slotName(x.type,
            text(atom - 1)))
```

`tagTest` compares the tag with the number of the variant. What follows is [the layout of enums](../unit/enums.md) backwards. A field of a variant has *atoms*, the numbers of the slots that it is in, counted from 1:

1. A *boxed* variant has one slot with an address. The slot is converted to a pointer to the struct with the variant's values, and the field is read there.
2. A field with two atoms is a string in two slots, address and length. `exprGlossStrHeader` makes the string of them. The length is a `u64` in its slot.
3. Any other field has one slot. If the slot has another type, because variants share it, the value is converted. An `int` comes out of an `i64`.

The slot is read wherever the path is written, whether or not the tag is right. So the tests are in this order: `&&` asks the tag, and only then reads what it stands for.

`?` reads what is in a `Result` or an `Option` with `payload`, which takes the slot as it is: there no slot is shared by two types. An enum of your own with the variants `Ok` and `Err` may have such a slot, so `x?` goes this way as well.

```arms-change hoisting | In `partOf` of Hoisting.
-     f <- t.under.variants[i].fields[0]
-     return Typed(type: f.type,
-         x: payload(t, i, 0, x, pos))
+     return payloadPart(
+         Typed(type: t, x: x), i, 0, pos)
```

### The type of the tag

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

## A list

```pseudo | The length, then the elements from the front and, behind a rest, from the end.
listPattern(p, x, f):
    es <- p.elements
    at <- p.pos
    r <- first(i for i in indexes(es)
        if es[i] is RestPat)
    n <- len(es)
    op <- "OEQ"
    if r /= none:
        n <- n - 1
        op <- "OGE"
    append exprBinaryOp(op: op,
        x: lengthOf(x, at), pos: at,
        y: whole(at, n)) to f.tests
    for i in indexes(es):
        if i = r:
            if es[i].var /= none:
                y <- exprSlice(x: x.x,
                    pos: at,
                    from: whole(at, i),
                    to: fromEnd(x, at,
                        len(es) - 1 - i),
                            limit: none)
                append NamedPart(
                    var: es[i].var,
                    part: Typed(
                        type: x.type,
                        x: y)) to f.names
        else:
            k <- whole(at, i)
            if r /= none and i > r:
                k <- fromEnd(x, at,
                    len(es) - i)
            y <- exprIndex(x: x.x,
                pos: at, index: k,
                rtype: none)
            t <- x.type.under.elem
            pattern(es[i],
                Typed(type: t, x: y), f)
    return none

lengthOf(x, pos):
    return callTo("len", pos, [x.x])

whole(pos, n):
    return exprConst(pos: pos,
        type: basic("int"),
        value: text(n))

fromEnd(x, pos, k):
    return exprBinaryOp(op: "OSUB",
        x: lengthOf(x, pos), pos: pos,
        y: whole(pos, k))
```

{{check arms-written}}
| Program | The body of `f` |
| --- | --- |
| `fn f(xs: List<int>) int { return match xs { [] => 0, [a] => a, [a, ...mid, 9] => a + len(mid), _ => 1 }; }` | `var .t1: int; switch var .t2 = xs; { case (len(.t2) == 0): .t1 = 0; case (len(.t2) == 1): var a = .t2[0]; .t1 = a; case ((len(.t2) >= 2) && (.t2[(len(.t2) - 1)] == 9)): var a = .t2[0]; var mid = .t2[1:(len(.t2) - 1)]; .t1 = (a + len(mid)); case true: .t1 = 1; } return .t1;` |

A rest, `...` or `...mid`, stands for any number of elements, also for none, and a list pattern has one at most. Without it the length has to be equal, with it at least the number of the other patterns. The elements before it are counted from 0, and those behind it back from the length. The rest is a slice of the list and copies nothing.

The length is the first test, so no index can be out of range.

## Tests in a row

```pseudo | Several conditions as one, nested to the right.
allOf(ts, pos):
    if ts = []:
        return exprConst(pos: pos,
            type: basic("bool"),
            value: "true")
    return joinedBy("OANDAND", ts, pos)

anyOf(ts, pos):
    return joinedBy("OOROR", ts, pos)

joinedBy(op, ts, pos):
    if len(ts) = 1: return ts[0]
    return exprBinaryOp(op: op, x: ts[0],
        pos: pos,
        y: joinedBy(op, ts[1:], pos))
```

`a && (b && c)` and `(a && b) && c` run alike, but in a unit they are two, and Gloss's nests to the right.

## if val

`if val P = v { … } else { … }` is a match with two arms. It is written as an `if`, whose first part declares the variable.

```pseudo | An if val as an element. open is the place where its scope begins, and n the block for a value that fits. A for val uses it too.
patternIf(b, s, open, n):
    outer <- begin(b)
    t <- default(typeOf(b, s.value))
    x <- keptValue(b, s.value, t)
    first <- finish(b, outer)
    f <- Found(tests: [], names: [])
    pattern(s.pattern, x, f)
    c <- allOf(f.tests, s.pos)
    from <- scopeAt(b, n.pos)
    outer <- begin(b)
    declareParts(b, f.names)
    for y in n.stmts: stmt(b, y)
    stmts <- finish(b, outer)
    then <- Block(open: from,
        stmts: stmts,
        close: scopeAt(b, n.end))
    if s is IfStmt: others <- elseOf(b, s)
    else:
        others <- [stmtBranch(pos: s.pos,
            op: "OBREAK", label: none)]
    return stmtIf(open: open, pos: s.pos,
        init: first, condition: c,
        static: 0, then: then,
        others: others)

keptValue(b, e, t):
    v <- temp(b, t, e)
    hoist(b, e)
    define(b, v, conv(b, e, t))
    return Typed(type: t,
        x: localOf(b, v))
```

{{check arms-written}}
| Program | The body of `f` |
| --- | --- |
| `fn f(n: int) int { if val Some(k) = ask(n) { return k; } else { return 0; } }` | `if var .t1 = ask(n); (.t1._tag == 1) { var k = .t1._0; return k; } else { { return 0; } }` |

```arms-change statements | In `stmt` of Writing a function body.
      else if s is IfStmt:
+         if s.pattern /= none:
+             emit(b,
+                 patternIf(b, s,
+                     scopeAt(b, s.pos),
+                     s.then))
+         else:
-         emit(b, ifStmt(b, s, s.init))
+             emit(b, ifStmt(b, s, s.init))
```

```arms-change hoisting | In `plain` of Hoisting. What the value needs goes to the first part of the `if`, not before it.
+     if s is IfStmt and s.pattern /= none:
+         return written(b, s)
      if s is IfStmt:
          if s.init /= none
```

The difference from `if`: what `v` needs is written into the first part of the `if` and not before the statement. So in `else if val …` it runs only when the tests before it have failed. It also gives another order of the variables: `keptValue` takes its own first, and those that `v` needs come behind it.

## for val

`for val P = v { … }` works out `v` anew before each turn, and ends when it does not fit. A loop's condition is an expression and can declare nothing, so the loop has none. Its body is one `if val`, whose else is a `break`:

```pseudo | The value is made inside of the loop, for each turn.
patternLoop(b, s):
    open <- scopeAt(b, s.pos)
    p <- scopeAt(b, s.body.pos)
    x <- patternIf(b, s, p, s.body)
    body <- Block(open: p, stmts: [x],
        close: scopeAt(b, s.body.end))
    return stmtFor(open: open, pos: s.pos,
        init: [], condition: none,
        post: [], body: body,
        distinct: true)
```

{{check arms-written}}
| Program | The body of `f` |
| --- | --- |
| `fn f() { for val Some(k) = ask(count) { count -= k; } }` | `for { if var .t1 = ask(count); (.t1._tag == 1) { var k = .t1._0; count -= k; } else { break; } }` |

```arms-change statements | In `loop` of Writing a function body.
-     if s.over /= none:
+     if s.pattern /= none:
+         emit(b, patternLoop(b, s))
+     else if s.over /= none:
          emit(b, rangeLoop(b, s))
```

## val P = v

`val [a, b] = xs` declares names in the block where it stands. Only a list can be taken apart so, by a pattern of names, `_` and a rest. It panics if the list has another length. (`val a, b = pair()` is no pattern but a [declaration of two names](../bodies/statements.md#declarations-and-assignments).)

```pseudo | The declaration. The only test there can be is the length, and it is the first.
takeApart(b, s):
    x <- keptValue(b, s.value,
        typeOf(b, s.value))
    f <- Found(tests: [], names: [])
    pattern(s.pattern, x, f)
    es <- s.pattern.elements
    n <- len([e for e in es
        if e is not RestPat])
    if n > 0 or es = []:
        how <- "exactly "
        if n < len(es): how <- "at least "
        i <- beginIf(b, s.pos)
        why <- "val ["
            + join([e.text for e in es],
                ", ")
        why <- why + "] = v: the list "
        why <- why + "doesn't have " + how
            + text(n)
        emit(b,
            panics(s.pos,
                why + " elements"))
        c <- exprUnaryOp(op: "ONOT",
            pos: s.pos, x: f.tests[0])
        endIf(b, i, s.pos, c, s.end)
    declareParts(b, f.names)
    return none
```

{{check arms-written}}
| Program | The body of `f` |
| --- | --- |
| `fn f(xs: List<int>) int { val [_, b] = xs; return b; }` | `var .t1 = xs; if !(len(.t1) == 2) { panic(‹any›("val [_, b] = v: the list doesn't have exactly 2 elements")); } var b = .t1[1]; return b;` |
| `fn f(xs: List<int>) int { val [a, ...rest] = xs; return a + len(rest); }` | `var .t1 = xs; if !(len(.t1) >= 1) { panic(‹any›("val [a, ...rest] = v: the list doesn't have at least 1 elements")); } var a = .t1[0]; var rest = .t1[1:(len(.t1) - 0)]; return (a + len(rest));` |

```arms-change statements | In `declare` of Writing a function body.
  declare(b, s):
+     if s is DeclareStmt
+             and s.pattern /= none:
+         return takeApart(b, s)
```

The message has the patterns by their text, joined by a comma and a blank, however the source is laid out. If the list may have any length, `val [...all] = xs`, there is no test. What the value needs has been written before the statement by `plain`, as for any declaration, so here the variable of the value gets its number after those: `keptValue` finds nothing left to hoist.

## Why so

**Why are the names declared after all tests, and not when they are met?** A test that fails later would leave variables that hold parts of a variant that is not there. With an address in such a slot this would even reach the garbage collector. With all tests in one condition, no name exists before the arm is chosen.

**Why is the value kept, even for `if val Some(k) = opt`?** The path is written several times, once for the tag and once for each name. A call in the value would run as often.

## Cost

One visit for each pattern. A path is written out for each test and each name, and is as long as the pattern is deep.

## What can wait

A first version needs variants, `_`, names and constants, and `if val`. Then tuples and alternatives. Lists, `val P` and `for val` come next. Boxed variants are needed as soon as an enum contains itself.

## How to test your own

Make an enum with a string, two numbers of different sizes, and a variant of itself, and for each field a pattern with a name, one with a constant, and one with both around it. Print what the names have. If a slot is confused, a number looks right as long as it is 0, so use other values. For lists take lengths from none to one more than the pattern has.

{{check arms-planted}}
| Mistake |
| --- |
| a list with a rest needs exactly its length |
| the elements behind a rest are counted from the front |
| the tag of a union's member is not asked before its value |
| a field in two slots is read as one |
| for val works its value out once |
| the values of a boxed variant are looked for in the slots |
