title: A block on every edge that needs one
tab: Critical edges
chapter: 4.12
place: 3
need: Splitting critical edges is required before registers are given out. Taking the empty blocks out again is optional: without it a program has jumps to jumps.
search: How the Gloss compiler puts an empty block on each critical edge, from a block with several ways out to one with several ways in, so that the register allocator has a place for the moves of phis. Edges that bring the same value into a single phi share a block. The page also has the pass trim, which takes out the blocks that stayed empty and merges their phis into those of the next block.

{{dump ssa both critical in running/phis.gl :: b4: :: $ | b3 b6 | The last blocks of `both` for arm64. It returns `a` in `b4` if either of its two tests says no. These edges went from blocks with two ways out to one with two ways in. Now an empty block is on each, `b3` and `b6`.}}

A phi is no instruction. When registers are given out, its result gets a register, and each of its arguments has to be in that register when the block begins. So a move may be needed on the edge. If the block that the edge comes from has no other way out, the move can stand at its end. If the block that it leads to has no other way in, the move can stand at its start. If it is neither, there is no place: at the end of the one the move would be done on the other way too, and at the start of the other for all ways in.

Such an edge is **critical**. The remedy is a new block that holds nothing yet and has one way in and one out. [The allocator](../regalloc/before.md#what-comes-in) relies on it that no critical edge is left.

## Splitting

```pseudo | The pass `critical`. The list of blocks grows while the loop goes over it, and the new ones are looked at as well.
critical(f):
    for each block b of f.blocks, with
            those that are added:
        if b has fewer than two ways in:
            go on with the next
        phi <- the phi of b, if it has
               exactly one, else none
        made <- an empty table
        i <- 0
        while i < the number of ways in:
            (p, k) <- b.preds[i]
            if p.kind = Plain:
                i <- i + 1
                go on with the next round
            if phi is not none:
                a <- phi.args[i]
                if made has a:
                    share(b, i, made[a])
                    if phi is a Copy now:
                        phi <- none
                    go on with the next
                        round, the same i
            d <- a new block, Plain
            d.pos <- p.pos
            if phi is not none:
                made[a] <- d
            p.succs[k] <- (d, 0)
            d.preds <- [(p, k)]
            d.succs <- [(b, i)]
            b.preds[i] <- (d, 0)
            i <- i + 1

share(b, i, d):  -- lead the way i of b
                 -- into d instead
    (p, k) <- b.preds[i]
    n <- the number of ways into d
    p.succs[k] <- (d, n)
    add (p, k) at the end of d.preds
    removePred(b, i)
    take argument i out of the phi, as
        removeEdge does
    simplifyPhi(the phi)
```

Only a `Plain` block counts as one with a single way out. All other kinds that lead somewhere have two or more. A new block goes to the end of `f.blocks`, and gets a number that [was given back](copies.md#numbers-come-back), if there is one.

**Sharing.** If a block has one phi, two edges that bring it the same value need the same move, so one new block serves both. With two phis or more this is not looked for, and with none each edge gets a block of its own. The next pass would find little to do in either case: blocks that stay empty go in the end.

The shared block has several ways in, and they come from blocks with several ways out. So these edges are critical too. This is why the loop looks at the new blocks: when it comes to d, it puts a block on each of them, and since d has no phi, each has its own.

**A phi of one value.** The last removal of copies comes before this pass, so a phi has two different arguments here, and nothing in between changes that at present. The question after `share` is for the day on which something does. If three ways bring one value, the phi has two arguments after the first `share` and one after the second, and `simplifyPhi` makes a copy of it. A copy has no argument for the third way. So from then on the block counts as one without a phi, and each edge that is left gets a block of its own.

## An example with three ways

This function has three branches that lead to `b3`, and two of them bring `v3`:

```text
  b1:
    (?) v1 = InitMem <mem>
    (?) v2 = Arg <bool> {c}
    (?) v3 = Const64 <int> [1]
    (?) v4 = Const64 <int> [2]
    If v2 -> b2 b3
  b2: <- b1
    If v2 -> b3 b4
  b4: <- b2
    If v2 -> b3 b5
  b5: <- b4
    Ret v1
  b3: <- b1 b2 b4
    v5 = Phi <int> v3 v3 v4
    Ret v1
```

The loop comes to `b3` last. Its first way gets the block `b6`, for the argument `v3`. The second way brings `v3` as well, so it is led into `b6`, and taken from `b3`; the third way moves into its place. It brings `v4` and gets `b7`. Then the loop comes to `b6`, which has two ways in, from `b1` and `b2`. Both have two ways out. So `b8` and `b9` are put on these edges.

```graph | After the pass. `b8` and `b9` will stay empty.
b1 -> b2, b8
b2 -> b9, b4
b4 -> b7, b5
b8 -> b6
b9 -> b6
b6 -> b3 : v3
b7 -> b3 : v4
*b6 : b6
```

The four new blocks are there at once, and the move for `v3` stands in `b6` alone.

## Taking them out again

Most of the new blocks get no move, because the value is in the right register already. The pass `trim` runs after the registers are given out and the blocks have [[their order => 4.19]]. It takes out each block that only leads on:

```pseudo | The pass `trim`.
trim(f):
    for each block b of f.blocks:
        if b.kind = Plain
        and b is not the entry:
            (s, j) <- b.succs[0]
            if s is not b and
            (s has one way in, or b.values
            are all phis):
                skip(b, s, j)
                take b out of f.blocks

skip(b, s, j):
    n <- the number of ways into s
    m <- the number of ways into b
    (p, k) <- b.preds[0]
    s.preds[j] <- (p, k)
    p.succs[k] <- (s, j)
    for each further (p, k) of b.preds:
        p.succs[k] <- (s, number of ways
                          into s)
        add (p, k) at the end of s.preds
    if b.pos is marked: handOver(b, s)
    if n > 1:
        for each phi v of s:
            widen(v, j, b, m)
        for each phi v of b:
            if v.uses = 0:
                setArgs(v, [])
                take v out of b.values
            else:
                old <- v.args
                setArgs(v, [v, j times,
                    old[0],
                    v, n - 1 - j times,
                    old[1], old[2], ...])
    v.block <- s, for each v of b.values
    s.values <- b.values, then s.values

widen(v, j, b, m):
    u <- v.args[j]
    if u stands in b:       -- a phi
        setArg(v, j, u.args[0])
        add u.args[1], u.args[2], ...
            at the end of v.args
    else:
        add u at the end of v.args,
            m - 1 times
```

A block that holds instructions can go too, if the next has no other way in: then the two are one block. A block with phis and nothing else goes into a block with several ways in. All its ways in become ways into s, the first in the place of the old one and the others at the end, and the phis of s get arguments for them.

**A phi of b may be needed after all**, by something other than a phi of s. Then it moves into s and needs an argument for each way into s. For the ways that came through b it has them. The other ways can only be ways back in a loop from a place that s dominates, for else the value would not be known there. On these the value is still the same, so the argument is the phi itself.

Every phi that is merged here has [the same place](../regalloc/edges.md) as its arguments: that is what the allocator has made sure of. So no move is lost.

The values of b come before those of s, since the values have their final order now. The order of blocks does not change otherwise. What is taken out here, block or phi, is only taken off its list: no number is given back for new values or blocks, as `deadcode` does it.

```pseudo | The mark of a block that goes. The page before has the poor operations.
handOver(b, s):
    v <- the first of s.values whose
         operation is not poor
    if there is one:
        if v is on the line of b.pos:
            v.pos <- v.pos, marked
    else if s.pos is on the line of b.pos:
        s.pos <- s.pos, marked
```

The poor operations of `handOver` are in [the table of the page before](lines.md#a-better-place).

`trim` is given only blocks that are reached. A block without a way in has no first one, and the compiler would stop.

## What it costs

In the 8,955 functions of a small program for arm64, `critical` changed 2,609 and `trim` 2,730. Leaving `trim` out changes nothing but a jump here and there.

A compiler that puts a block on every edge into a block with a phi, critical or not, is right too, and simpler. It has more to trim.

## Testing your own

1. After `critical` ask of each edge: does it come from a block with several ways out and lead to one with several ways in? None may.
2. Compare with the [dump](../ssa/dump.md) after the pass. The new blocks have the numbers of blocks that were removed. If your order differs, compare new blocks by what they lie between.
3. `trim` needs a function with registers. Take the dump from before it, which has places behind the values, and compare after. In made functions give some blocks one phi, some two, and let some have no use. The values of a block must stay in their order.
4. The program itself is a test: follow it through the blocks before and after, noting the values of the phis.
