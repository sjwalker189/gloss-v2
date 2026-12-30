title: Which assignment a read sees
tab: Placing phis
chapter: 4.10
place: 1
need: Required. This algorithm is enough for functions of any size. The one on the next page is quicker for large ones.
search: How the Gloss compiler turns reads of variables into SSA values. The builder leaves a placeholder where a block reads a variable that it has not set. The page gives the data that it leaves, and the simple algorithm, which asks every way in, makes a phi where two values meet and a copy where one does, with every step of it on the running program and on a loop.

{{dump ssa digits start in running/phis.gl :: b2: :: v16 = | v9 = Phi, v21 = Phi, v12 = Copy, v15 = Copy | The loop of `digits`, a small function that counts the digits of a number. `left` and `count` have a value from before the loop and one from its last turn, so each needs a phi. The reads in the body need none, only the name of the phi.}}

In [[SSA]] a value never changes, and a variable does. The builder, which [[turns the tree of a function into values => 4.8]], goes through the statements one after the other, and while it stays in one block this is easy: it keeps a table with the present value of each variable. An assignment changes the table, and a read looks into it.

At the start of a block the table is empty, for the builder does not know what is in the variables. Another block may lead here that has not been built yet, such as the end of a loop. So the question is put off. For a read of a variable that the block has not set, the builder makes a placeholder, the operation `FwdRef`, and goes on. When all blocks are there, the placeholders are resolved. That is this chapter.

**In** comes a function whose blocks and edges are complete, with a `FwdRef` for each open read. **Out** goes the same function in SSA form: each `FwdRef` is a [[phi]] now or a [[copy]]. This happens before the first pass, and the dump called `start` shows it done.

## What the builder leaves

A **variable** is here whatever the builder keeps in its table: a parameter or a local variable that [fits into registers](../ssa/values.md), a temporary of the compiler, such as the result of an `&&`, and memory. [Memory is one value](../ssa/values.md#memory) that changes with each store, so for the builder it is a variable like any other. It goes by the name `mem` here.

| What | What it holds |
| --- | --- |
| the block's reads | a value `FwdRef` in the block, with the variable as its `aux` and the variable's type. A block has at most one for each variable: a second read finds the first |
| `defs(b)` | for each block b the variables that it sets, each with the value that it has **at the end** of b. Empty for a block that sets nothing |
| `starts(b)` | the [[position => 3.12]] at which b begins: that of the first statement of which something was built there, or none. Phis get it |
| the names | for a debugger, [which values each variable was](../ssa/values.md#names-of-variables) |

Three things follow from how the builder works, and the algorithm relies on them.

- `defs(b)` does not contain a variable that b only reads.
- The value in `defs(b)` need not stand in b. After `s = "large"` it is a constant, and [constants stand in the entry](../ssa/values.md#numbers-and-constants). After `m = b` it is the value of `b`, which may be another `FwdRef`.
- The entry has no `FwdRef`. A variable is set before it is read, at least to its zero value, and every parameter is set at the start.

## Asking the ways in

What a variable x is at the start of a block b is what it is at the end of the block before. If several lead to b, ask each. If all give the same value, x is that value, whichever way was taken. If they give different ones, the way decides, and that is a phi.

A block asked may not know either: it has neither set x nor read it. Then it gets a `FwdRef` of its own, to be resolved in its turn, and that value is the answer for now. It need not be good yet, only have a number.

```pseudo | Placing phis, the simple algorithm. `work` is a stack: what was put on it last is taken first.
simple(f):
    reached <- the blocks that a walk from
        the entry comes to
    work <- empty
    for each block b of f.blocks, each
            value v of b.values, in order:
        if v.op = FwdRef:
            x <- v.aux
            push v on work
            if defs(b) has no x:
                defs(b)[x] <- v
    while work is not empty:
        resolve(pop from work)

resolve(v):
    b <- v.block
    x <- v.aux
    if b is the entry: stop with an error
    if b is not in reached:
        v.op <- Unknown; v.aux <- nil
        return
    args <- empty
    for each way in e of b, in order:
        add atEnd(e.b, x, v) to args
    others <- args without v itself
    v.aux <- nil
    if others is empty: stop with an error
    if all of others are one value w:
        v.op <- Copy
        setArgs(v, [w])
    else:
        v.op <- Phi
        setArgs(v, args)
        v.pos <- starts(b)

atEnd(b, x, v):    -- x at the end of b
    repeat:
        if defs(b) has x:
            return defs(b)[x]
        if b has not exactly one way in:
            leave the loop
        b <- the block it comes from
        if b is not in reached:
            leave the loop
    r <- newValue(b, FwdRef, v.type, [])
    r.aux <- x
    r.pos <- v.pos
    defs(b)[x] <- r
    note r as a value of x in the names
    push r on work
    return r
```

`setArgs` and `newValue` are [those of chapter 4.2](../ssa/values.md#changing-a-function). A walk leaves a block of the kind `First` only by its first way, as in [the dump's marks](../ssa/dump.md#dead). The builder makes none, so this matters only if you use the function elsewhere.

**Why a read is entered as a definition.** `defs(b)[x] <- v` says that at the end of b the variable is what it was at its start. That is so because b does not set it, and it ends the search: a loop that leads back to b finds v, and does not ask again. Without this line the algorithm would go round every loop for ever.

**The value itself does not count.** In a loop that only reads x, one way in brings the value from before the loop, and the other v. Both are the value from before, so v is a copy and no phi.

{{phis-steps digits | The reads of `digits`, the last found first. `v9` and `v15` were made by the builder. `v20` and `v21` are new: the block `b5` asked for `mem` and `count`, and `b2` had no answer. `v20` sees itself on the way back from the loop.}}

**A chain of blocks is passed over.** `atEnd` goes up through blocks with one way in, and leaves nothing in them. A new `FwdRef` stands only where ways meet, or in a block that is not reached. This saves many values, and no phi can be needed in between.

**What the memory was is a copy too.** Nothing in `digits` stores, so `mem` is `v1` everywhere, and `v18` and `v20` say so.

A `Copy` keeps the number and the position of the `FwdRef`. That position is marked as one [where no statement begins](lines.md), for `newValue` gives every new `FwdRef` this mark. A phi takes over the position of `starts(b)` with the mark that it has there, which is mostly none.

## On the running program

{{phis-steps area | `area` has five reads. `v23` is what the function returns, set on three ways in three blocks. `v24` is memory: all ways bring the same.}}

`.t1` is the temporary that holds the value of the `match`, `.t2` the shape that it looks at, and `.autotmp_7` the tag. The arms read `.t2`, so there is a copy in each arm, though `v6` could have been written there at once. [The first cleaning pass](copies.md) takes them out.

## Does it make too many?

A phi that joins one value and itself is made a copy at once, if this is known when it is resolved. It may be known only later. In `largest`, below, `v21` becomes a copy after `v19` has used it, and `v19` is a copy of that copy. This is harmless: [the pass that removes copies](copies.md) looks at every phi again until none can go.

{{phis-steps largest | The reads of `largest`, which sets `m` on two of its ways. `v15` and `v18` are its two phis.}}

What is left then is what is needed, with one exception. If two blocks of a loop can both be entered from outside, a pair of phis may name only each other and one value: `v11 = Phi v3 v2` and `v2 = Phi v3 v11 v2`. Neither sees that both are `v3`. The builder makes no loop that is entered at two places, whatever the program, so this is not looked for. (Later passes can make one, when they [lead a way past a branch](short.md), and whoever relies on the shape of loops has to ask.) In 3,000 functions made at random, with branches to any block, 22 had such a pair. [The other algorithm](frontier.md) makes no phi there.

## Blocks that nothing reaches

After a `return` or a `panic` the builder may still have made blocks. For a read in such a block there may be no value at all: the ways in come from blocks that are dead too, or from the block itself. So it becomes `Unknown`, an operation without arguments that stands for no value in particular. The block goes with [the first removal of dead code](copies.md#dead-code), before anybody asks what it means.

A block that is reached may have a way in from a dead one, and then the phi has an argument that is `Unknown`, or a copy of it. This is right as well. The argument goes with the way.

The two errors of `resolve` cannot happen in a function that the builder has made: every read that is reached is behind a definition. They are worth keeping, for they are how a mistake in the builder shows.

## What it costs

A read asks each way in of its block, and each answer ends at a definition or makes one new `FwdRef`. So for each variable the work is at most a walk over the edges of the part of the function where it is asked for, and the chains of single blocks. A function with v variables and e edges takes v times e steps at worst. Most variables are read near where they are set. The compiler uses this algorithm for all functions of up to **500 blocks**, which is all but 107 of the 33,617 functions of the toolchain and its libraries for arm64.

Nothing asks for `defs` and `starts` afterwards.

## Testing your own

1. The page of a pass that [`GLOSS_SSAFUNC`](../ssa/dump.md) writes has a column `before insert phis`, with the reads as `FwdRef` and `{{[] x}}` for the variable x, and one called `start`, after it. Nobody has changed a number in between, so with `defs` right the result has to be the same to the number of each value. The page does not show `defs`. For a function in which each assignment makes a new value it can be read from the names behind the values. The check of this site does this for five functions, those of the figures among them, on both machines.
2. Make functions at random: a few blocks, edges between any two of them, a few variables that are set and read here and there. Then follow a random way through the blocks twice. The first time keep the variables in a table and note what each read sees. The second time go by the phis. Both must agree. This test needs no other compiler.
3. Do the same with both algorithms, clean up, and count the phis of each block.

The steps above were run beside the compiler's when this page was written, on one function in twelve of the toolchain and on 3,000 made ones, and gave the same values with the same numbers.
