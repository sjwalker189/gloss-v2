title: Turning loops round
tab: Turning loops
chapter: 4.19
place: 4
need: Optional. It saves one jump on each turn of a loop.
search: How the Gloss compiler turns a loop so that its test stands at the end. Which block comes first, how loops in loops are moved together, and how a small loop is placed in one line of the cache.

{{dump ssa count flagalloc in running/lower.gl :: b2: :: b5: | GT v12, Plain -> b2 | The loop of `count` before the pass. `b2` tests, `b4` works and jumps back. Each turn runs a branch and a jump.}}

A loop `for i < n { ... }` tests first, so its [[head => loop header]] has the test, and at the end of the body there is a jump back to it. If the end of the body is put *above* the head, it runs into the head without a jump, and the branch in the test goes up to the body:

| Before | After |
| --- | --- |
| `b1` runs into `b2` | `b1` jumps to `b2` |
| | `b4`: work, runs into `b2` |
| `b2`: test, branch to `b5` at the end | `b2`: test, branch to `b4` if there is more |
| `b4`: work, jump to `b2` | |
| `b5` | `b5` |

The jump from `b1` is run once, where the other was run on each turn. The pass `loop rotate` does this for all loops. It runs after [registers are given out](../regalloc/walk.md), and changes only the order of the blocks. So nothing that was worked out before becomes wrong.

## The steps

They work on [the records of the chapter before](tighten.md#the-records), as they are after the register allocator.

```pseudo | The pass.
rotate():
    if fn.twoWaysIn or len(fn.loops) = 0:
        return
    for i in upto(0, len(fn.blocks) - 1):
        fn.blocks[i].at <- i
        fn.blocks[i].then <- []
    most <- 0
    for l in fn.loops:
        most <- max(most, l.depth)
    for d in downto(most, 1):
        for l in fn.loops:
            if l.depth = d:
                turn(l)
    order <- []
    for b in fn.blocks:
        if not b.follows:
            putBlock(b, order)
    fn.blocks <- order

putBlock(b, order):
    append b to order
    for c in b.then:
        putBlock(c, order)
```

In a function with a [loop that has two entries](../rulesch/loops.md#a-loop-with-two-entries) nothing is done.

```pseudo | Turning one loop round.
turn(l):
    h <- l.head
    p <- none
    for e in h.preds:
        if e.block.kind = "Plain" and
                e.block.loop = l:
            p <- e.block
    if p = none:
        return
    l.top <- p
    p.hot <- 2
    p.size <- sizeOf(l)
    if p = h:
        return
    p.hot <- 3
    p.then <- [h]
    i <- h.at + 1
    while fn.blocks[i] /= p:
        c <- fn.blocks[i]
        o <- c.loop
        if o /= none and (o = l or
                o.outer = l and
                o.top = c):
            append c to p.then
        i <- i + 1
    for c in p.then:
        c.follows <- true
    fn.blocks[h.at] <- p
    fn.blocks[p.at] <- h
```

p is the block that ends the loop: it is in the loop itself, not in one inside it, and its only way out leads to the head. If there are several, the last in the head's list counts. If there is none, because the loop ends with a branch, the loop stays, and it has no jump to save.

p comes to the place of the head, and behind it follow the head and all blocks of the loop that stood between the two, in their old order. What does not belong to the loop and stood there stays where it was, and so ends up after the loop. Blocks behind p do not move.

**Loops in loops.** Inner loops are turned first. Then the first block of an inner loop is its `top`, and it stands for the whole: only this one enters the list of the outer loop, and `putBlock` brings all others after it, through its own `then`. That is why the condition has two halves: a block of this loop itself, or the top of a loop directly inside. An inner loop that was not turned has no `top`, and its blocks are not taken along.

For this the head and p change places in `fn.blocks` at once, though the true order is made only at the end. When the outer loop looks through the row, it has to meet the top of the inner one before its other blocks. The fields `at` are not changed with it. It is not needed, as each block changes its place at most once. A head changes only for its own loop, and the end of a loop is in no loop inside it, so it is not the head of another one.

The head always stands before p in the row, since [the layout](layout.md) places a block only after one that leads to it, and into a loop with one entry the way leads through the head.

In `find` the row `b1 b2 b8 b4 b7 b5` becomes `b1 b4 b2 b8 b7 b5`:

{{dump ssa find loop rotate in running/lower.gl :: b4: :: b7: | Plain -> b2, EQ v33 | `b4` runs into `b2`, and that into `b8`, which goes back up to `b4` if the element is another one. No jump is left in the loop.}}

## A loop in one line of the cache

The pass leaves two notes for the code generator at the block that is first now. `hot` is 2 for the first block of a loop, and 3 if the loop is entered by a jump, not from above. `size` is a guess at the number of its instructions, for loops without another inside:

```pseudo | A guess at the number of instructions of an innermost loop.
nothing <- ["Phi", "Convert", "InlMark",
    "VarDef", "VarLive", "KeepAlive"]

sizeOf(l):
    n <- 0
    if l.inner:
        for b in fn.blocks:
            if b.loop = l:
                k <- worksIn(b)
                if k > 0 or
                        b.kind /= "Plain":
                    k <- k + 1
                n <- n + k
    return n

worksIn(b):
    return sum(1 for v in b.values
        if not v.op in nothing)
```

A processor fetches instructions in lines of 64 bytes. A loop of five instructions that lies across the border of two lines took 1.97 times as long as the same loop within one, on an Apple M5. So before the first block of a loop the code generator does this:

1. Let s be `size` times 4, the bytes that the loop takes at about 4 for each instruction.
2. Do nothing if s is 0 or more than 64. If the loop is entered from above, with `hot` equal to 2, do nothing if s is more than 32: there the filling is run once for each entry.
3. If fewer than s bytes are left in the present line, fill it with instructions that do nothing.

With `-N` neither the pass nor the filling is done. If the compiler is given a profile of a run, it adds 4 to `hot` in the functions that ran most, which you can leave out.

## Testing your own

```text
gloss build -a -o /dev/null -gcflags='-d=ssa/regalloc/dump=find,ssa/loop_rotate/dump=find' main.gl
```

In any result all blocks are there once, the entry is first, and no value has changed. Cases to make: a loop of one block; two and three loops in each other, some of which end with a branch; a loop with `continue` in several places; a panic whose block stood inside the loop; and a loop that never ends.
