title: Work that every turn repeats
tab: Moving out of loops
chapter: 4.18
place: 2
need: Optional. It only makes loops quicker.
search: How the Gloss compiler moves a computation out of a loop if it gives the same on every turn. Which values are bound to the loop, why addresses and loads stay, where the others go, and why only innermost loops are looked at.

{{dump ssa fill checkLower in running/lower.gl :: b2: :: Plain | v18 = MUL | The loop of `fill`. The product `v18` has two arguments from outside the loop. Each turn computes it again, and gets the same.}}

{{code docs/internals/running/lower.gl fill}}

`w * h` is [[loop-invariant code]]. The pass `loop invariant` puts it before the loop, into the block that leads to the loop's head. A loop of a million turns then does one multiplication. It runs after [[lowering]], when the values are instructions, and before [values are moved to their uses](tighten.md), which never moves one back into a loop.

## What is bound

A value is **bound** to its loop if it can give something else on the next turn, or if it must not be computed unless the program really gets there. The list begins with values that are bound by themselves, and grows by all that use them:

```pseudo | Values that are the same in each turn move before the loop.
hoist():
    if fn.twoWaysIn:
        return
    for b in fn.blocks:
        for v in b.values:
            v.bound <- isBound(v)
    changed <- true
    while changed:
        changed <- false
        for b in fn.blocks:
            if inner(b):
                for v in b.values:
                    if not v.bound and
                            takesBound(v):
                        v.bound <- true
                        changed <- true
    for b in fn.blocks:
        if inner(b) and any(not v.bound
                for v in b.values):
            leave(b)

takesBound(v):
    return any(a.bound and inner(a.block)
        for a in v.args)

inner(b):
    return b.loop /= none and b.loop.inner

isBound(v):
    if v.op in ["Select0", "Select1"]:
        return false
    return not has(v, "earlyOk") or
        v.type.kind = "pointer"
```

The values that are not bound by themselves are those with the fact `earlyOk`: arithmetic without a fault, comparisons, conversions. The others are all in one of these groups:

- A phi has another value on each turn.
- A store and a call have effects, and a load may see another store.
- A division by a number that may be 0 stops the program on amd64, and it has no `earlyOk` there. On arm64 it gives 0 and could move.
- **A pointer that is computed.** In `if i < len(l) { ... l[i] ... }` the address is right only behind the test. Computed before it, it could point behind the end of its object, into the next one, and the [[garbage collector]] would find it in a register and keep the wrong object alive, or stop the program. The kind `pointer` counts here, and no other.

`Select0` and `Select1` have no `earlyOk`, but are left out of the first list on purpose: such a value goes where the operation that gives the pair goes. If that is bound, so is the `Select`, as its user. On arm64 every operation that gives a pair is bound, so the rule decides something only on amd64, for `MULQU2`, `BSFQ` and `BSRQ`.

## Where they go

```pseudo | Moving the values of b that are not bound.
leave(b):
    h <- b.loop.head
    if len(h.preds) /= 2:
        return
    i <- 0
    if h.preds[0].block.loop = b.loop:
        i <- 1
    out <- h.preds[i].block
    if out.kind /= "Plain":
        out <- between(h, i)
    for v in b.values:
        if not v.bound:
            v.block <- out
            append v to out.values
    b.values <- [v for v in b.values
        if v.bound]

between(h, i):
    e <- h.preds[i]
    if len(fn.freeBlocks) > 0:
        id <- fn.freeBlocks[0]
        fn.freeBlocks <- fn.freeBlocks[1:]
    else:
        fn.lastBlock <- fn.lastBlock + 1
        id <- fn.lastBlock
    m <- Block(id: id, kind: "Plain",
        pos: e.block.pos, likely: 0,
        controls: [], values: [],
        preds: [e], succs: [Edge(
            block: h, index: i)],
        live: false, hot: 0, size: 0)
    e.block.succs[e.index] <-
        Edge(block: m, index: 0)
    h.preds[i] <- Edge(block: m, index: 0)
    append m to fn.blocks
    return m
```

The head of a loop has two ways in after the passes before: one from outside, and one from the end of the loop. An innermost loop with several `continue` has one block in which they meet. If it is otherwise the values stay.

The block outside gets the values if it leads nowhere else. If it ends with a branch, some of its ways do not go to the loop, and the work would be for nothing there. Then a new block goes on the edge, with the position of the block before it. Of the 8,820 functions of `fmt` and the packages behind it one needed that, since the builder of the SSA puts a block of its own before each `for`. The new block is in no loop and gets no other fields, since [dominators and loops](../rulesch/loops.md) are worked out again for the next pass that asks.

Values are not sorted when they arrive. They keep the order in which they stood in their blocks, one block after another.

## Only the innermost loops

`inner` asks for a loop with none inside. In an outer loop a value might use one that is computed in the loop inside it. Then "all its arguments are outside" could no longer be said by looking at the marks of one loop. The work of an inner loop is moved into the outer one and remains there. So `w * h` in the inner of two loops is computed once for each turn of the outer one, and not once in all.

The other cost is registers: what stands before the loop is alive through all of it. There is no limit here. A loop with thirty values that never change takes all registers, and some [come back from the stack](../regalloc/edges.md) on each turn, which costs more than an addition would have. The compiler takes that risk, for such loops are rare.

A loop that is not entered at all pays for the work too: `fill` with an empty list still multiplies.

## Testing your own

```text
gloss build -a -o /dev/null -gcflags='-d=ssa/checkLower/dump=fill,ssa/loop_invariant/dump=fill' main.gl
```

Made loops should have: a value whose arguments are outside, and one that uses only that; a phi that never changes; a division; a pointer plus a constant; a pair, once outside of the loop and once in it; a loop in a loop; a head with three ways in; and a branch directly before the head. Check on each result that every argument still dominates its use.
