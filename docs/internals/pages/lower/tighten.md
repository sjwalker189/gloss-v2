title: Moving values to their uses
tab: Moving values
chapter: 4.18
place: 1
need: Optional for most functions: the compiler leaves it out with -N. A function of 10,000 blocks needs it, or its registers take too long to give out.
search: How the Gloss compiler moves a value from the block that computes it to the block that needs it. Which values may move, the lowest block above all uses, why nothing goes into a deeper loop, loads and the state of memory, and constants for phis. With the records that all steps of these chapters work on.

{{dump ssa pick checkLower in running/lower.gl :: b1: :: GT | v12 = MOVDload, v16 = ADDconst | `pick` before the pass. `d` is computed in `b1`, whether anybody needs it or not.}}

{{dump ssa pick tighten in running/lower.gl :: b3: :: Ret | v12 = MOVDload, v16 = ADDconst | Afterwards the three values stand in `b3`, the only block that uses them. If `n` is 5 or less, none of them is computed.}}

{{code docs/internals/running/lower.gl pick}}

A value stands where the program wrote it, or where an earlier pass found that it is known. That is often long before it is needed. From there to its last use it takes a register, and the machine has about 30. If they run out, values are [stored on the stack](../regalloc/edges.md) and loaded again. So a value should stand near its use. As a bonus it is computed only on the ways that need it.

The pass `tighten` does this, after [[lowering]]. `phi tighten` does a little more for constants, after the [critical edges](../phis/edges.md) are split. Within one block neither changes anything: the order in there is not decided yet, and [[4.19]] will put values close to their users.

## The records

The steps of chapters 4.18 and 4.19 are one program, like [those that build SSA](../build/state.md#the-steps-are-a-program), and in the same notation. The check of this site runs them on the functions of a few programs and packages for both machines, and on made ones, and compares each result with the compiler's. A few functions are used on several pages. They work on these records:

{{check lower-state}}
| Record | Fields | What they hold |
| --- | --- | --- |
| `fn`, the function | `blocks`, `entry` | the list of blocks, whose order the layout decides, and the first one |
| | `last`, `lastBlock`, `free`, `freeBlocks` | the highest [number](../phis/copies.md#numbers-come-back) that a value and a block have got, and the numbers to be used again, the next one first |
| | `optimize` | false if the compiler was called with `-N` |
| | `facts` | for each operation its [facts](../rulesch/table.md#an-entry), a list of words |
| | `postorder`, `loops`, `twoWaysIn` | from [[4.4]]: the blocks in [[postorder]], [the loops](../rulesch/loops.md) in the order in which they are found, and whether some loop can be entered at two places, which is called `two` there |
| a block | `id`, `kind`, `pos`, `values`, `controls`, `likely` | as in [the block's record](../ssa/values.md). `likely` is 1 if the first way out is the usual one, -1 if the second is, and 0 if nobody knows |
| | `preds`, `succs` | lists of edges |
| | `parent`, `deep` | its [[nearest dominator => dominator]], and how many blocks are above it in that tree |
| | `loop` | the innermost loop it is in, or none |
| | `live`, `hot`, `size` | results: whether flags are kept beyond its end, and two marks for a loop. At first false, 0 and 0 |
| an edge | `block`, `index` | where it leads, and its place in the list of that block that leads back |
| a loop | `head`, `outer`, `depth`, `inner` | its first block, the loop around it, 1 for an outermost loop, and true if no loop is inside it |
| a value | `id`, `op`, `type`, `auxInt`, `aux`, `args`, `block`, `pos` | as in [the value's record](../ssa/values.md) |
| | `uses` | how many arguments and controls it is, in all blocks |
| a type | `kind` | `memory`, `flags`, `void`, `tuple`, `pointer` for pointers and what is kept as one, else `other` |
| | `parts` | the two types of a tuple. The list of a call's results, which ends with memory, has the kind `memory` |
| | `order` | its place in [the order of types](../backtypes/identity.md#the-order-of-the-passes). Equal types have one number |
| a position | `file`, `place` | the number of the file, and [line, column and mark](../backtypes/positions.md#the-place) as one number |

Steps add fields of their own, such as `v.moves`. A field that nobody has set is `none`, and that counts as no in a condition. These are the facts of operations that they ask for:

{{check lower-facts}}
| Fact | What it says |
| --- | --- |
| `rematerializeable` | making the value again costs no more than loading it: a constant, an address |
| `clobberFlags` | the flags are lost |
| `call` | a call of another function |
| `nilCheck` | it stops the program if a pointer is nil, and gives the pointer |
| `fixedReg` | always in the same register: `SP`, `SB`, on arm64 `ZERO` |
| `earlyOk` | it can be computed although the program might not need it: it cannot fault and has no effect |

The facts of each operation are in two tables, and you need both: that of [the machine](../ref/ops-arm64.md) and that of [the general operations](../ref/ops-general.md), for `Phi`, `SP`, `Select0` and the others that [may stay](arm64.md#what-may-stay).

And these are the small steps. If a value has memory as an argument, it is always the last one. A copy takes over all of the original but its number, its block, and the mark at its position, which becomes 2: [no statement begins here](../backtypes/positions.md#the-marks). `freeValue` is for a value that nobody uses any more: its number is the next one to be given out.

```pseudo | Small steps that the later ones use.
has(v, fact):
    return fact in fn.facts[v.op]

holdsMemory(t):
    return t.kind = "memory" or
        t.kind = "tuple" and
        t.parts[1].kind = "memory"

memoryOf(v):
    if len(v.args) > 0:
        a <- v.args[len(v.args) - 1]
        if holdsMemory(a.type):
            return a
    return none

setArg(v, i, a):
    v.args[i].uses <- v.args[i].uses - 1
    v.args[i] <- a
    a.uses <- a.uses + 1

copyInto(v, b):
    if len(fn.free) > 0:
        id <- fn.free[0]
        fn.free <- fn.free[1:]
    else:
        fn.last <- fn.last + 1
        id <- fn.last
    p <- v.pos.place
    if p /= 0:
        p <- p / 4 * 4 + 2
    c <- Value(id: id, op: v.op,
        type: v.type, auxInt: v.auxInt,
        aux: v.aux, block: b, uses: 0,
        pos: Position(file: v.pos.file,
            place: p),
        args: [a for a in v.args])
    for a in c.args:
        a.uses <- a.uses + 1
    append c to b.values
    return c

freeValue(v):
    for a in v.args:
        a.uses <- a.uses - 1
    v.args <- []
    fn.free <- [v.id] + fn.free
```

## Which values may move

{{check lower-stays}}
| Operation | Why it stays |
| --- | --- |
| `Phi` | it is about the ways into its block |
| `Arg`, `ArgIntReg`, `ArgFloatReg` | parameters are there when the function begins, and in the entry only |
| `LoweredGetClosurePtr` | the same: the register has something else in it soon |
| `Select0`, `Select1`, `SelectN` | they have to stand directly behind the operation whose result they take |
| a `nilCheck` | loads rely on it, and it must happen in its place |

Of the others not all should. If `x + y` moves down, one register is free on the way, but now x and y have to be kept, if nobody else needs them there. That is two for one. So a value moves only if it has at most one argument in a register. An argument that is given twice counts once. `SP` and `SB` do not count, since they take no register from the others.

Flags may always move. There is one set of flags in the machine, so [a comparison has to stand near its reader](flags.md) whatever that costs in registers.

```pseudo | Whether a value may move at all.
stays <- ["Phi", "Arg", "ArgIntReg",
    "ArgFloatReg", "Select0", "Select1",
    "SelectN", "LoweredGetClosurePtr"]

mayMove(v):
    if v.op in stays or
            has(v, "nilCheck"):
        return false
    seen <- []
    for a in v.args:
        if inRegister(a) and
                a.op /= "SP" and
                a.op /= "SB" and
                not a in seen:
            append a to seen
    return len(seen) < 2 or
        v.type.kind = "flags"

inRegister(v):
    return not v.type.kind in ["memory",
        "void", "flags", "tuple"]
```

## Loads and memory

A load reads memory as one store has left it: its last argument says which. It cannot move beyond the next store. So the question for a load is whether the state it reads is still the present one at the start of the block it would move to. That needs the state of memory at the start of each block.

In a block with a phi of memory it is that phi. In another it can be read off a value that uses memory made elsewhere: all in one block that do so use the same. If a block has neither, no value in it cares, and it changes nothing. Then the state is that at the start of the block behind it.

```pseudo | The memory at the start and at the end of each block.
memories():
    queue <- []
    for b in fn.blocks:
        for v in b.values:
            m <- memoryBefore(v, b)
            if m /= none and m /= b.memIn:
                if b.memIn /= none:
                    stop "two memories"
                b.memIn <- m
                append b to queue
    while len(queue) > 0:
        b <- queue[0]
        queue <- queue[1:]
        n <- len(b.preds)
        for i in upto(0, n - 1):
            p <- b.preds[i].block
            if p.memOut = none:
                p.memOut <- b.memIn
                if b.memIn.op = "Phi" and
                        b.memIn.block = b:
                    p.memOut <-
                        b.memIn.args[i]
                if p.memIn = none:
                    p.memIn <- p.memOut
                    append p to queue

memoryBefore(v, b):
    if v.op = "Phi":
        if holdsMemory(v.type):
            return v
        return none
    if v.op = "InitMem":
        return v
    m <- memoryOf(v)
    if m /= none and m.block /= b:
        return m
    return none
```

If a block is never reached in this way, its `memIn` stays none, and no load moves there. This happens in a loop without memory that never ends.

## Where to

A block of the function has to be found that is on every way from the value to its uses and as late as possible: the lowest block that [dominates](../rulesch/dominators.md#the-lowest-block-above-two-others) all of them. A phi needs its argument at the end of the block it comes from, not in its own. A control value is needed at the end of its block.

```pseudo | The target of a value is the lowest block above all its uses.
findTargets():
    for b in fn.blocks:
        for v in b.values:
            n <- len(v.args)
            for i in upto(0, n - 1):
                if v.op = "Phi":
                    need(v.args[i],
                        b.preds[i].block)
                else:
                    need(v.args[i], b)
        for c in b.controls:
            need(c, b)

need(v, b):
    if not v.moves:
        return
    if v.target = none:
        v.target <- b
    else:
        v.target <- above(v.target, b)

above(a, b):
    while a /= b:
        if a.deep < b.deep:
            b <- b.parent
        else:
            a <- a.parent
    return a
```

`above` climbs from the deeper block until the two meet. The compiler answers the same question in constant time with a table, which pays in functions with many blocks. A value that nobody uses has no target and stays.

**Loops.** If the target is in a loop and the value is outside, the move would compute the value again on every turn. So the target goes up to the block above the loop's head, until it is no deeper in loops than the value was.

```pseudo | No value goes into a loop that is deeper than its own.
leaveLoops():
    for b in fn.blocks:
        d <- depthOf(b)
        for v in b.values:
            while v.target /= none and
                    depthOf(v.target) > d:
                l <- v.target.loop
                v.target <- l.head.parent

depthOf(b):
    if b.loop = none:
        return 0
    return b.loop.depth
```

`d` is the depth of the block in which the value stands now, so a value in the inner loop of two may move to a block in another loop of the same depth or less. In a function with a [loop that has two entries](../rulesch/loops.md#a-loop-with-two-entries) this step is left out, since depths mean little there.

## The pass

```pseudo | The pass.
tighten():
    if not fn.optimize and
            len(fn.blocks) < 10000:
        return
    memories()
    for b in fn.blocks:
        for v in b.values:
            v.moves <- mayMove(v)
    changed <- true
    while changed:
        changed <- false
        for b in fn.blocks:
            for v in b.values:
                v.target <- none
        findTargets()
        if not fn.twoWaysIn:
            leaveLoops()
        for b in fn.blocks:
            i <- 0
            while i < len(b.values):
                if moved(b, i):
                    changed <- true
                else:
                    i <- i + 1
```

```pseudo | Moving the value at the place i of b, if it has to and can.
moved(b, i):
    v <- b.values[i]
    t <- v.target
    if t = none or t = b:
        return false
    m <- memoryOf(v)
    if m /= none and m /= t.memIn:
        return false
    append v to t.values
    v.block <- t
    n <- len(b.values) - 1
    b.values[i] <- b.values[n]
    b.values <- b.values[:n]
    return true
```

The last value of the block takes the free place, so the same place is looked at again. The order of a block's values has no meaning yet, but two compilers that are to agree need the same one, as [the numbers of later copies](../phis/copies.md#numbers-come-back) can depend on it.

After one round a value stands near its user. The user may have moved itself, and then the value has a better target. So there is another round until nothing moves. (A value that moves into a block further on in the list is met there again in the same round. It is where it should be then, and stays.) A chain of n values can need n rounds. In `pick` the sum moves first. The product that it takes is used only by the sum, so it follows in the second round, and the load in the third.

All targets of a round are worked out before anything moves. A load looks at `memIn` as it was at the start: moving loads changes no state of memory.

## Constants for phis

{{dump ssa main phi tighten :: v87 = | v87 = FMOVDconst | A new 0 in `main`. The phi that gives what `area` returns has three ways in, and one of them brings a 0, for an enum with a tag that is neither `Circle` nor `Rect`. Before the pass it took the 0 with which `total` begins, and kept it in a register through the whole loop.}}

A phi needs its arguments at the ends of other blocks. If the argument is a constant, `tighten` moves it only as far as one block above all the uses. A constant is cheap, so it can be made in each of these blocks:

```pseudo | Constants for phis.
phiTighten():
    for b in fn.blocks:
        for v in b.values:
            if v.op = "Phi":
                copyArgs(v, b)

copyArgs(v, b):
    for i in upto(0, len(v.args) - 1):
        a <- v.args[i]
        p <- b.preds[i].block
        if madeAgain(a) and a.block /= p:
            setArg(v, i, copyInto(a, p))

madeAgain(v):
    return has(v, "rematerializeable") and
        all(has(a, "fixedReg")
            for a in v.args)
```

The pass runs after `critical` has put blocks on edges, because these are the best places: only the way that needs the constant goes through them. The original is not removed, though it may have lost its last user. The register allocator [makes no instruction](../regalloc/walk.md) of a constant that nobody uses.

If one phi takes the same constant on three ways, three copies are made, and a second phi of the block gets its own. They are not shared.

## Why not more

A value with two arguments could move as well if one of them is needed further down anyway. The compiler does not look for that. A value could be computed twice, in two arms of a branch, in place of once above both. It does that only for constants and flags. Both would be possible, and neither can be judged without knowing how many registers are free, which nobody does at this point.

## What it costs

Each round goes over all values and arguments once. In 8,820 functions, those of `fmt` and of all packages behind it, 5,064 had nothing to move, and none needed more than four rounds, the last of which finds nothing (counted on 31 December 2026). In a function with very many blocks the pass saves time: without it, thousands of values live through thousands of blocks, and [the allocator's lists](../regalloc/before.md) grow with the product. That is why `-N`, which leaves out everything that is not needed, still runs it from 10,000 blocks on.

## Testing your own

Compare with the compiler's result, function by function:

```text
gloss build -a -o /dev/null -gcflags='-d=ssa/late_deadcode/dump=pick,ssa/tighten/dump=pick' main.gl
```

The function before the pass is in the dump of the pass before, `late phielim and copyelim`. Then test what is true of any correct result, on random graphs: each argument dominates its use, a load stands between the store it reads and the next one, and no value is in a deeper loop than before. Things to put into random functions: a value used by a phi only, in a loop's last block; the same argument twice; a load whose store is in the same block; a loop that never ends.
