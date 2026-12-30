title: Blocks as values
tab: Values of blocks
chapter: 2.14
need: Required. The running program returns the value of a match.
search: How the last expression of a block gives its value to the function, the if, the match or the loop around it in the Gloss checker: the record that the value goes to, which branch fixes the type, which branches need no value because they leave, break with a value, and what is wrong when an arm gives nothing.

```stmts-tails | The body of `area`. The value of the `match` is that of the function, and the value of each arm is that of the `match`.
fn area(s: Shape) f64 { match s { Circle(r) => 3.14 * r * r, Rect(w, h) => w * h, } }
```

`area` has no `return`. Its body ends in a `match` without a `;`, so the value of the `match` is the result, and that is the value of the arm that runs. Two expressions deep inside, `3.14 * r * r` and `w * h`, are what the function returns. Both have to be an `f64`, and the checker has to know this when it looks at them, for `3.14` alone is none.

So the type goes down here too, as [with every expression](../operands/modes.md#down-and-up), but now through statements. What has no value on its way, a `save();` or an `if` without an else, has to be found. This chapter says how the value and the type get through blocks, branches, arms and loops. Which statement of a block is its value, the **[[tail]]**, is [known from the tree](../tree/answers.md#the-tail).

## Where a value goes

A tail is looked at with a record that says where its value goes. The record is a `Tail`:

| Field | What it holds |
| --- | --- |
| `ret` | true if the value is returned by the function around |
| `type` | the type that the value has to have, or `none` if nothing is known yet |
| `any` | whether a value was given |
| `bad` | whether one was given that is wrong, and has been reported |
| `need` | whether it is known that every branch has to give a value, or leave |
| `lacks` | if not: the places that gave none, with a message for each |
| `what` | the word for messages: "function", "if", "block", "loop" or "match arm" |

All tails that can give the value of one thing share one record. So the first of them may fill in `type`, and the next is compared with it.

| The value of | The `Tail` | Made by |
| --- | --- | --- |
| the body of a function with a result | `ret`, `need`, "function" | [the function](functions.md#around-the-body) |
| the body of an arrow function | `ret`, "function". `need` if the result is known and no `void` | [the arrow function](arrows.md#the-type-of-an-arrow-function) |
| an `if`, a block, a `loop` in an expression | `type` is the hint, `need` | `ofBlock` below |
| a block or an `if` with an else, in an arm | `type` is that of the arms so far | `matched` below |

The compiler hangs the record on the tail before it walks into the block: a map from the node of the statement to its `Tail`. The walk over the statements then finds it there. In the pseudocode it is a parameter, `t` in `block(b, t)` and `statement(s, t)`, which does the same and needs no map.

## A branch

```pseudo | A new Tail, and what is done about a place that should give a value and does not. closing(b) is the } of a block.
tail(what, type, need):
    return Tail(ret: false, need: need,
        any: false, bad: false,
        type: type, what: what,
        lacks: [])

lack(t, at, why):
    if t.need: error(at, "lack", why)
    else: append [at, why] to t.lacks

report(t):
    for l in t.lacks:
        error(l[0], "lack", l[1])

valueBlock(b, t):
    if t /= none and tailOf(b) = none
            and not leaves(b):
        why <- say("block without",
            t.what)
        if t.ret:
            why <- say("no return")
        lack(t, closing(b), why)
    block(b, t)

lastIf(s, t):
    if t /= none:
        lack(t, s,
            say("if without else"))
```

If `need` is false, nobody knows yet whether a value will be needed. The place is then kept in `lacks`, and reported once the first value is there: [below](#a-match) for the arms of a `match`, and [at the end of an arrow function](arrows.md#the-type-of-an-arrow-function).

A branch need not give a value if [it leaves](ends.md#the-rule): with `return`, `panic`, or a `break` of a loop around. In `val x = if c { 1 } else { return; };` the `x` is an `int`, and nothing has to be invented for the case that no `x` will ever be.

A tail whose statement is a block or an `if` is handed on: `if c { 1 } else { if n > 0 { 2 } else { 3 } }` has three tails and one record. [`branch`](narrowing.md#an-if) calls `valueBlock` for each block of an `if`, and `lastIf` for an `if` at the end of a chain without an else.

## The value of a tail

```pseudo | The expression e is the last of a block, or the value of a break. Its value goes to t.
tailValue(e, t):
    if t.ret: lastValue(e, t)
    else:
        x <- worth(e, t.type)
        if x.mode = NoValue:
            if not leaves(e):
                lack(t, e, say(
                    "gives nothing",
                    e, t.what))
        else if x.mode = Invalid:
            t.bad <- true
        else:
            agrees(x, e, t,
                t.what + " value")

agrees(x, e, t, place):
    t.any <- true
    if t.type = none
            or t.type
                = basic(UntypedNil)
            and x.type /= t.type:
        t.type <- settled(x, e)
    else: fit(x, t.type, e, place)

lastValue(e, t):
    fn <- here.fn
    if len(fn.results) > 1
            and e is not MatchExpr:
        returned([e], e)
        return none
    h <- fn.found
    if fn.results /= []:
        h <- fn.results[0]
        if len(fn.results) > 1:
            h <- Tuple(elems:
                fn.results)
    x <- worth(e, h)
    if x.mode = NoValue:
        if leaves(e): return none
        if e is MatchExpr:
            lack(t, closing(blockOf(e)),
                say("no return"))
        else:
            lack(t, e, say(
                "ends in nothing", e))
    else if x.mode /= Invalid:
        if h /= none:
            fit(x, h, e,
                "return statement")
        else:
            if fn.bare:
                error(e, "value after", e)
            fn.found <- settled(x, e)
```

[`worth`](arrows.md#the-type-of-an-arrow-function) looks at an expression and lets a call without a value pass. `blockOf(e)` is the block that the statement `e` stands in.

**The first tail fixes the type**, if nothing around does. `if c { 1 } else { 2.5 }` is an `int` and an error, and `if c { 2.5 } else { 1 }` is an `f64`. An untyped constant is settled at once: the 1 cannot wait for what the other branch will bring. There is one exception. `nil` alone has no type to settle to, so the next value replaces it.

In a function the type is the result, and every tail is compared with it alone. For several results it is a tuple of them, and only a `match` takes this way: each of its arms may give a tuple, or call a function with these results.

{{check stmts-gives}}
| Expression | Expected | Type |
| --- | --- | --- |
| `if c { 1 } else { 2 }` | nothing | `int` |
| `if c { 2.5 } else { 1 }` | nothing | `f64` |
| `if c { 1 } else { 2 }` | `u8` | `u8` |
| `if c { None } else { near }` | `?*Pen` | `Option<*Pen>` |
| `{ val a = n; a * 2 }` | nothing | `int` |
| `loop { if c { break 1; } }` | nothing | `int` |
| `match n { 1 => "one", _ => "more" }` | nothing | `string` |
| `match n { 1 => { save(); 7 }, _ => { return absent(); } }` | nothing | `int` |
| `match n { 1 => 1, _ => 2 }` | `f64` | `f64` |

{{check stmts-says}}
| In a function, or a program | What the checker says |
| --- | --- |
| `val z = if c { 1 } else { 2.5 }; _ = z;` | `cannot use 2.5 (untyped float constant) as int value in if value` |
| `val z = if c { 1 } else { save(); }; _ = z;` | `this block has no value: the if's value is …` |
| `val z = if c { 1 } else { save() }; _ = z;` | `save() (no value) used as the if's value` |
| `val z = if c { 1 }; _ = z;` | `an if without an else has no value: add an else` |
| `val z = if c { 1 } else { return absent(); }; _ = z;` | accepted |
| `val z = { val a = 1; _ = a; }; _ = z;` | `this block has no value: the block's value is …` `{ val a = 1; _ = a; } has no value` |
| `fn f(c: bool) int { if c { 1 } else { save(); } } fn save() {}` | `missing return` |
| `fn f(c: bool) int { save() } fn save() {}` | `save() (no value) used as the function's result: it …` |
| `fn f() { 1 }` | `1 is not used` |

## Two types to choose from

In `x ?? d` the value of `d` may be of two types: with an `x` of the type `?int` an `int`, or a `?int`. For most `d` [the operator](../operands/parts.md) can wait for the type that comes up. But `if c { None } else { Some(3) }` needs to be told a type, for `None` alone has none.

So the record of such a `d` holds both types, until a value is given. The first tail that gives one is looked at with the type that it is written for: the Option for `None` and `Some(…)`, and otherwise the `int`. If an Option comes up, `type` becomes `?int`. From then on the record is like any other, and the next tail is compared with that one type. A tail that is an `if` or a `match` itself gets both types in turn. No tail is looked at twice, however deep they are.

{{check stmts-gives}}
| Expression | Expected | Type |
| --- | --- | --- |
| `near ?? if c { None } else { near }` | nothing | `Option<*Pen>` |
| `near ?? match n { 1 => near, _ => None }` | nothing | `Option<*Pen>` |
| `Some(1) ?? if c { 1 } else { 2 }` | nothing | `int` |

## An if, a block or a loop in an expression

```pseudo | A StmtExpr, that is a statement where a value belongs.
ofBlock(e, hint):
    before <- here.paths
    t <- tail("block", hint, true)
    s <- e.stmt
    if s is IfStmt: t.what <- "if"
    if s is ForStmt: t.what <- "loop"
    if s is Block: valueBlock(s, t)
    else: statement(s, t)
    here.paths <- common(before,
        here.paths)
    if t.any: return value(t.type)
    if t.bad: return invalid()
    if t.what = "loop":
        return error(e,
            "loop without a value")
    return unvalued()

unvalued():
    return Operand(mode: NoValue,
        type: basic(Invalid))
```

A value that was wrong has been reported. `bad` remembers it, so that the missing value does not get a message of its own.

If all branches leave, nothing was given, and the expression has no value. `val x = if c { return 1; } else { return 2; };` is refused for this reason, though the `x` would never be reached.

Only a `loop` can have a value. A `for` with a condition may run no times, and then nobody has said what its value is.

## break with a value

`break v` gives `v` to the innermost loop, as a tail gives it to its block: [`breaks`](loops.md#break-and-continue) finds the record in `here.loops` and calls `tailValue`. All `break`s of the loop share the record, so the first one fixes the type here too.

A `break` without a value in a loop that needs one is an error. The rule has a case more than one expects, because a loop may be the tail of an arrow function whose result is unknown: `() => { loop { if c { break; } } }`. Then a `break` alone is like a `return` alone, and [the function notes it as one](arrows.md#finding-the-result).

`break L` with a label ends the statement that `L` names. That is never a loop with a value, for `L: loop { … }` is a statement with a label and no expression. So nothing is asked of it.

{{check stmts-says}}
| In a function | What the checker says |
| --- | --- |
| `val z = loop { if c { break 1; } break 2.5; }; _ = z;` | `cannot use 2.5 (untyped float constant) as int value in loop value` |
| `val z = loop { if c { break; } break 2; }; _ = z;` | `break without a value from a loop with one: break value` |
| `val z = loop { save(); }; _ = z;` | `this loop has no value: give it one with break value` |
| `val z = loop { for c { break; } break 2; }; _ = z;` | accepted |

## A match

A `match` gives the value of the arm that runs. What a pattern means, and whether there is an arm for each value, is [[the next chapter => 2.15]]. Here only the bodies of the arms count:

```pseudo | match s { p => body, ... }. asValue is false for one that stands alone, or whose value nobody wants. subject looks at the value after match and at whether the arms are enough; it returns the type. inArm binds the names of the pattern and looks at the guard.
matched(e, hint, asValue):
    st <- subject(e)
    t <- tail("match arm", hint, false)
    from <- here.paths
    before <- from
    out <- none
    for a in e.arms:
        enter()
        here.paths <- adding(from,
            armPath(e.subject, a))
        inArm(e, a, st)
        if a.guard /= none:
            w <- ways(a.guard)
            from <- common(from, w[1])
            here.paths <- w[0]
        if asValue or not
                isStatement(a.body):
            armValue(a.body, t)
        else: statement(a.body, none)
        out <- common(out,
            behind(a.body))
        leave()
    if out /= none: here.paths <- out
    if asValue:
        here.paths <- common(before,
            here.paths)
    if not t.any and t.bad:
        return invalid()
    if not t.any: return unvalued()
    if asValue: report(t)
    return value(t.type)

armValue(b, t):
    if b is ExprStmt:
        armValue(b.expr, t)
    else if b is Block:
        valueBlock(b, t)
    else if b is IfStmt and (b.elseIf
            ?? b.elseBlock) /= none:
        statement(b, t)
    else if isStatement(b):
        statement(b, none)
        if not leaves(b):
            lack(t, b,
                say("gives nothing",
                    b, t.what))
    else:
        x <- worth(b, t.type)
        if x.mode = NoValue:
            if not leaves(b):
                lack(t, b, say(
                    "gives nothing",
                    b, t.what))
        else if x.mode = Invalid:
            t.bad <- true
        else:
            agrees(x, b, t,
                "match arm")
```

The lines with `here.paths` keep [what tests have shown](narrowing.md#arms-blocks-and-labels). `from` is the list with which the next arm begins: it goes along through the guards that were false. `out` is what all arms have in common that come to their end. In an operand nothing may be added, so `before` limits it, as in `ofBlock`.

Whether a `match` has a value is known only at its end. `match n { 1 => save(), _ => stop() }` may stand after `=>` in an arrow function, and gives nothing in any arm, which is right. So `need` is false while the arms are looked at. What gives nothing is put aside by `lack`, and if one arm did give a value, all the others are reported. If they were not, a function could return a pointer that nobody has set. An arm may [leave](ends.md) instead of giving a value.

`isStatement(b)` says that the node is one of [the statements](../ref/node-kinds.md) and no expression. A `match` in an arm is an expression, and gets the type of the arms so far.

{{check stmts-says}}
| In a function, or a program | What the checker says |
| --- | --- |
| `val z = match n { 1 => 1, _ => "a" }; _ = z;` | `cannot use "a" (untyped string constant) as int value in match arm` |
| `val z = match n { 1 => 1, _ => { save(); "a" } }; _ = z;` | `cannot use "a" (untyped string constant) as int value in block value` |
| `val z = match n { 1 => save(), _ => save() }; _ = z;` | `match n { 1 => save(), _ => save() } has no value` |
| `match n { 1 => 1, _ => save() }` | `1 is not used` |
| `val z = match n { 1 => 1, _ => save() }; _ = z;` | `save() (no value) used as the match arm's value` |
| `L: for c { val z = loop { if c { break L; } break 3; }; _ = z; }` | accepted |
| `val f = (c: bool) => { if c { 1 } else { save(); } }; _ = f;` | `missing return` |
| `fn f(n: int) *int { match n { 1 => &n, _ => { save(); } } } fn save() {}` | `this block has no value: the match arm's value is …` |
| `fn f(n: int) *int { match n { 1 => &n, _ => if n > 3 { save(); } } } fn save() {}` | `if n > 3 { save(); } (no value) used as the match arm's value` |
| `for c { val z = match n { 1 => 1, _ => break }; _ = z; }` | accepted |
| `for c { val z = match n { 1 => 1, _ => { if c { break; } else { return absent(); } } }; _ = z; }` | accepted |

## Why so

The other way would be a type for each block, worked out from below, and then a common type for all branches. Most languages do so, and need rules for what is common to an `int` and an `f64`. Here the first branch decides, and everything after it is a comparison that the reader can make as well. The price is that the order of two branches can matter, for untyped constants only.

## Cost

Nothing is looked at twice, but for `leaves`, which is asked once for each branch without a tail.

## What can wait

A first compiler can do with the tail of a function that is an expression or a `match`, as the running program has them. `if`, blocks and loops in expressions can come later. `lack` and `report` only refuse programs, but without them a wrong program runs into the nothing.

## How to test your own

Take each construct in the first table of this chapter, and give each of its branches one of six bodies: a constant, a value of another type, a call without a value, a `return`, a `break`, and nothing. Compare the type and the messages. Then run the accepted ones, and let every branch return something that cannot be the zero value.
