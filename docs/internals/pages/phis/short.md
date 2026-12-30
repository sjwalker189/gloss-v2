title: A branch whose answer is known
tab: Short circuit
chapter: 4.12
place: 5
need: Optional. Without it each `&&` and `||` in a condition costs a branch more than it has to.
search: How the Gloss compiler leads a way past a branch on a phi of constants, which is what the operators && and || leave behind. The page says why the edge can be moved, what happens to the other phis of the block, the five shapes of blocks in which that can be repaired, and each step with its order.

{{dump ssa both start in running/phis.gl :: b2: :: b3: | v13 = Phi, v10 | The function `both` tests `n > 0 && a > 0`. The operator has made a phi of its own, `v13`: false if the first test, `v10`, said no, else the answer of the second. Then `b2` branches on it.}}

`a && b` is a value, so [the builder](../ssa/values.md) makes a branch on a, a block for b, and a phi of the two. If the value is then the condition of an `if`, there is a second branch. On the way that came from "a is false" its answer is known: it goes where false goes. So that way can be led there at once, past the block with the phi. The pass `short circuit` does this. In `both` the way for a no then passes one branch and not two.

{{dump ssa both short circuit in running/phis.gl :: v10 = :: b3: | b2 b4 | The start of `both` after the pass. The first branch goes to `b4` for a no, where the function returns.}}

## Constants in the place of conditions

First the pass makes it plain what is known. If a phi of bools has as its argument the very value on which the block before has branched, then on this way it is true, or false:

```pseudo | The pass `short circuit`. The two constants are made when they are first needed.
shortCircuit(f):
    for each block b of f.blocks, each
            phi v of b whose type is a
            bool, each argument i of v:
        (p, k) <- b.preds[i]
        if p.kind = If
        and p.controls[0] = v.args[i]:
            setArg(v, i, the constant
                "k = 0" of the type bool)
    join(f, [plain, known])
```

Way 0 of an `If` is the one for true. A type is a bool here also if it has a name of its own; the constant has the type `bool` all the same. It comes from [the table of constants](../ssa/values.md#numbers-and-constants), so it stands in the entry and has no position.

`join` is [the loop over the blocks](joins.md), and `plain` joins runs. The change `known` is this page.

## Moving the edge

Let b be a block that branches on a phi of its own, and let the phi have a constant for the way in from p. Then the way from p goes to t, the block that b would go to:

```graph | One way in knows the answer. On the left before, on the right after.
p -> b : knows
q -> b
b -> t, u
p' -> t'
q' -> b'
b' -> t', u'
*p' : p'
```

Between the phi and the branch there may be copies and nots, and nothing else may be in b, for it would be skipped. But b may have other phis, and they are the difficulty: t and what comes after it may use them, and b no longer stands on every way there.

```pseudo | The change `known`. `^` is "exclusive or" of two numbers that are 0 or 1.
known(b):
    -- 1. the condition
    if b.kind is not If: return no
    c <- b.controls[0]
    turn <- 0
    wraps <- 0
    while c.uses = 1 and c stands in b and
            c.op is Copy or Not:
        if c.op = Not: turn <- turn ^ 1
        c <- c.args[0]
        wraps <- wraps + 1
    if c.op is not Phi, or c is not in b,
    or c.uses is not 1: return no
    others <- the phis of b but c
    if others is not empty and b has not
    exactly two ways in: return no
    if b.values has more than c, others
    and the wraps: return no
    if others is not empty, and a phi of b
    has another phi of b as an argument:
        return no
    -- 2. the way that knows
    k <- the first i for which c.args[i]
         is a ConstBool
    if there is none: return no
    (p, pk) <- b.preds[k]
    way <- 1 ^ c.args[k].auxInt ^ turn
    (t, tk) <- b.succs[way]
    if p = b or t = b: return no
    if others is not empty:
        s <- shape(b, way)
        if s is none: return no
    -- 3. the edge
    removePred(b, k)
    take argument k out of c, as
        removeEdge does; simplifyPhi(c)
    p.succs[pk] <- (t, the number of ways
                       into t)
    add (p, pk) at the end of t.preds
    for each phi v of t:
        add v.args[tk] at the end of its
            arguments
    -- 4. the other phis
    if others is not empty:
        repair(b, c, k, s)
    if b has no way in:
        b.kind <- BlockInvalid
        -- and nothing else of b
    simplifyPhi(c)
    return yes
```

`auxInt` is 1 for true. So `way` is 0 for true and 1 for false, and each `Not` turns it round.

**What the phis of t get.** Whatever came to t from b comes from p now too, so the new argument is the one for b. If that was a phi of b, it is wrong for a moment, and step 4 puts it right.

**A block without a way in** gets the kind `BlockInvalid`, and here nothing else about it changes: it keeps its values, its control and its ways out. The next removal of dead code finds it like any block that is not reached, and takes its ways out then.

**A loop that never ends** has p or t equal to b, and is left alone.

One call moves one edge. If there are more constants, the loop comes round again.

## Other phis

With another phi v in b there are two ways in, p and q. After the change only q leads to b, so in b the phi would be its argument from q, called `other` here. On the way through p it is `known`. Whoever uses v further on needs one or the other, and where the ways meet, a phi of the two. This is easy if the blocks behind b have a simple shape, and the pass knows five.

{{check phis-shapes}}
| Shape | t | u | Where the ways meet |
| --- | --- | --- | --- |
| `both` | one way in, one out, to m | one way in, `flows` to m | m, which has two ways in |
| `below` | two ways in | one way in, `flows` to t | t |
| `through` | one way in, one out, to u | two ways in | u |
| `t ends` | one way in, none out | one way in | nowhere |
| `u ends` | one way in | one way in, none out | nowhere |

They are tried in this order, and the first that fits is taken. u is the other way out of b, `b.succs[1 ^ way]`. If a way in of b comes from t or u, no shape fits. In `both`, m is the block that t leads to, and in `through` it is u itself. All counts are from before the edge is moved.

**flows** asks whether everything that starts in u comes together again:

```pseudo | The blocks from u down to m, without m, or none. The first call is go(u).
flows(u, m):
    seen <- empty; meets <- false
    fine <- true
    go(u)
    if not meets or not fine: return none
    for each block x of seen but u:
        if a way into x comes from a block
        not in seen: return none
    return seen

go(x):
    if x is in seen: return
    if x = m: meets <- true; return
    if seen has more than 5 blocks:
        fine <- false; return
    put x into seen
    for each way out of x, to y:
        go(y)
        if not fine: return
```

So all blocks of the result can be entered only through u. A way that ends, in a return, does no harm. Six blocks are allowed at most: the limit is there to bound the time, and any other would do. A loop among these blocks is no hindrance: its way back comes from inside, so u stands on every way in all the same.

```pseudo | Taking the other phis out of b.
repair(b, c, k, s):
    i <- 0
    while i < the length of b.values:
        v <- b.values[i]
        if v.uses = 0 or v = c
        or v.op is not Phi:
            i <- i + 1; go on
        move(v, k, s)
        x <- v.block
        if x = b:
            i <- i + 1; go on
        for each phi w of x but v, each j:
            if w.args[j] = v:
                setArg(w, j, v.args[j])
        if v.uses = 0:
            reset(v, OpInvalid)
        else:
            simplifyPhi(v)
        -- another value is at i now
    for each v of b.values:
        if v.uses = 0:
            reset(v, OpInvalid)
```

A phi of x that had v as an argument read it at the end of the block before x. Now v stands in x itself and has its value only when x begins. So the argument has to be what v gets on the same way.

```pseudo | What each shape does with v. `t`, `u`, `m` and `inner`, the result of `flows`, are from before the edge was moved.
move(v, k, s):
    known <- v.args[k]
    other <- v.args[1 ^ k]
    if s is both, through or "t ends":
        n <- newValue(t, Phi, v.type,
                      [other, known])
        n.pos <- v.pos
        replaceUses(t, v, n)
    if s is both or below:
        for each block x of inner:
            replaceUses(x, v, other)
    if s is "u ends":
        replaceUses(u, v, other)
    if s is both, through or "t ends",
    and v.uses = 0: return
    both:
        moveTo(v, m)
        if t is the first way into m:
            setArgs(v, [n, other])
        else:
            setArgs(v, [other, n])
    below:
        moveTo(v, t)
        setArgs(v, [other, other, known])
    through:
        moveTo(v, u)
        if t is the second way into u:
            setArgs(v, [other, n])
        else:
            setArgs(v, [n, other])
    "t ends":
        moveTo(v, u)
        setArgs(v, [other])
    "u ends":
        moveTo(v, t)
        setArgs(v, [other, known])
```

[`moveTo`](copies.md#one-value-for-each-constant) takes v out of the list of b, puts the last value of that list in its place, and adds v at the end of the other block's list.

The orders are right because of where the edges are: t had one way in, from b, and got the one from p behind it, so its phis are `[other, known]`. In `below`, t had two ways in, from b and from u in some order, and both now bring `other`; the third is p.

In `both` and `through` the two ways into the block where they meet may stand in either order, so the steps ask. The builder makes the edge from b to u first, and no program was found that brings the other order to this pass. But a pass in between may exchange them one day. If the order were taken for granted, v would get its arguments exchanged, and the program would compute something else.

A phi for t is made even if t does not use it, and dead code takes it away.

## What it costs

In 8,955 functions for arm64 the pass changed 4,846. Many of these changes are only runs that are joined, for this is the first time that `plain` runs.

## What can be left out

All of it at first. The next step is `known` for blocks without other phis: there `shape`, `repair`, `move` and `flows` are not needed, and it does what an `if` with `&&` needs in most cases. Memory is a phi too, though. If the second operand calls a function, b has a phi for the memory, and the edge stays without the five shapes.

## Testing your own

1. Compare with the [dump](../ssa/dump.md) after `short circuit`. New phis have new numbers, and all else has to agree.
2. For each shape make a function in SSA form by hand, with a second phi that is used in t, in u, in m and behind m. Go both ways through it, before and after.
3. The check of this site has such functions, made at random, with what the compiler makes of them.
