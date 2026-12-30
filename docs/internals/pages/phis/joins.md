title: Fewer blocks and fewer branches
tab: Joining blocks
chapter: 4.12
place: 4
need: Optional. Without it a program has more jumps and branches, and later passes, which mostly look at one block at a time, find less.
search: How the Gloss compiler joins blocks. A run of blocks that can only be gone through as one becomes one. A branch whose two ways meet again at once, with the same values, is left out. Two branches in a row that compare one value with constants become one, so that a range or a pair of numbers is tested by a single comparison. The page has the loop that all of them share, its order, and every condition.

{{dump ssa digit early fuse in running/phis.gl :: b2: :: If | AndB, If v20 | The start of `digit` after the pass `early fuse`. The function asks `c >= '0' && c <= '9'` in an `if`, which made two branches at first. Now both comparisons are made at once, and `AndB` joins their answers for one branch.}}

The builder makes a block wherever two ways might part or meet. When constants are known and copies are gone, many of these are not needed: an `if` whose test has been decided leaves a line of blocks with a single way through. Most passes look at one block at a time, so they find more when the blocks are larger. And a branch costs time, even one that is guessed right.

One loop serves all the changes of blocks in this chapter. It is given the changes that it is to look for:

{{check phis-kinds}}
| Pass | Changes, in the order in which they are tried on a block |
| --- | --- |
| `short circuit` | `plain`, `known` |
| `early fuse` | `range`, `one bit`, `not a number`, `plain` |
| `late fuse` | `empty if`, `plain` |

```pseudo | The loop. A change returns whether it has changed something.
join(f, changes):
    repeat:
        again <- false
        for each block b of f.blocks, from
                the last to the first:
            for each change c of changes:
                if c(b): again <- true
    until not again
```

`plain` and `known` are always the last two, in this order. `known` [has a page of its own](short.md). `early fuse` does something else first, and `late fuse` has one more step in each round. Both follow branches [[whose answer is known from an earlier one => 4.25]], and can wait.

A block that has been joined to another stays in `f.blocks` with the kind `BlockInvalid`, no values and no edges, until [dead code](copies.md#dead-code) is removed. Each change begins with a test of the kind, so it passes over such blocks.

## Runs of blocks

{{dump ssa sure generic deadcode in running/phis.gl :: b1: :: $ | Plain | After the ranges are known, the second test in `sure`, `n > 3` where `n > 5` is known already, is gone. Its blocks are left, one behind the other.}}

If b is a `Plain` block, and the block that it leads to has no other way in, then one is always followed by the other. They can be one block. A whole run is joined at once, for else a run of n blocks would copy the values of the first one n times.

```pseudo | The change `plain`.
plain(b):
    if b.kind is not Plain: return no
    c <- the block that b leads to
    if c = b or c has several ways in:
        return no
    -- the first block of the run
    while b has one way in, from a Plain
            block q other than c:
        b <- q
    -- the last one
    while c.kind = Plain:
        n <- the block that c leads to
        if n = b or n has several ways in:
            leave this loop
        c <- n
    run <- the blocks from b on that come
        before c
    for each x of run, in order:
        if x.pos is marked:
            markOn(x, where x leads to)
    c.values <- the values of all of run,
        in order, and then those of c
    v.block <- c, for each of them
    c.preds <- b.preds
    (p, k) <- c.preds[i], for each i:
        p.succs[k] <- (c, i)
    if f.entry = b: f.entry <- c
    for each x of run:
        x.kind <- BlockInvalid
        its values and edges <- empty
    return yes
```

**The last block stays**, since it has the branch at the end and the controls. So the entry can be another block afterwards, and it need not be the first of the list any more.

A phi in a block with one way in would be wrong here: the block that takes its values may have another number of ways in. Such a phi joins one value and is a copy since the last `copyelim`.

The two loops stop at a circle of blocks. A circle that nothing leads into is joined to one block that leads to itself.

```pseudo | The mark at the end of x goes to a statement of the next block, if there is one.
markOn(x, n):
    later <- false
    for each v of n.values, in order:
        if v.pos is "not": go on
        if v is on the line of x.pos:
            v.pos <- v.pos, marked
            return
        if v is in the file of x.pos, on a
                line with a larger number:
            later <- true
    if later: return
    if n.pos is on the line of x.pos,
    or n.pos is not marked:
        n.pos <- x.pos
```

"On the line" asks for [file, copy and line](lines.md#the-rule), as everywhere. A line of another file may have the same number, for x can be from a function that was copied in.

## A branch that makes no difference

If both ways of a branch come to one block at once, without doing anything on the way, and bring the same values, it does not matter which is taken. A way does nothing if it leads there directly, or through one **hollow** block: a `Plain` block without a value that counts.

```pseudo | The change `empty if`. An edge is a pair (block, index), as in `succs`.
emptyIf(b):
    if b.kind is not If: return no
    for k <- 0, 1:
        s <- b.succs[k].b
        if hollow(s):
            mid[k] <- s
            end[k] <- s.succs[0]
        else:
            mid[k] <- none
            end[k] <- b.succs[k]
    if end[0].b is not end[1].b:
        if mid[0] or mid[1] is none:
            return no
        if mid[0] = end[1].b:
            mid[0] <- none
            end[0] <- b.succs[0]
        else if mid[1] = end[0].b:
            mid[1] <- none
            end[1] <- b.succs[1]
        else:
            return no
    for each phi v of end[0].b with uses:
        if v.args[end[0].i]
        is not v.args[end[1].i]:
            return no
    removeEdge(b, 0)
    s <- mid[0]
    if s is not none and has no way in:
        removeEdge(s, 0)
        add s.values at the end of
            b.values
        v.block <- b, for each of them
        make s a BlockInvalid, empty
    b.kind <- Plain; b.likely <- 0
    take away the control of b
    sweep(b)
    return yes

hollow(s):
    s.kind = Plain, and no value of s
        has uses, or
        has a type void, or
        has an operation with the flag
            call, hasSideEffects, nilCheck
```

So there are four shapes: both ways go through a hollow block, only the first, only the second, or none.

The second test is for two hollow blocks of which the first leads to the second. Then the second is itself the place where the ways meet.

`b` keeps the other way, and with it perhaps the other hollow block. That is a run now, and `plain` joins it.

```pseudo | What only the branch has needed.
sweep(b):
    work <- those v of b.values that may
        go, in order, as a stack
    while work is not empty:
        v <- pop from work
        if v may go:
            push v.args on work, in order
            reset(v, OpInvalid)

v may go:
    v has no uses, its type is not void
    and not memory, and its operation has
    neither nilCheck nor hasSideEffects
```

`OpInvalid` is the first of the table of operations, and stands for no operation at all. It has no arguments, and a [dump](../ssa/dump.md) writes its name in full. The value stays in its list until [dead code](copies.md#dead-code) is removed.

A type is memory here if it is `mem`, or a pair or a list of results with `mem` as its last part. The sweep is there so that a value that only the branch has used does not keep the next block from being hollow. It would not be needed if dead code were removed in between.

## Two tests that become one

`if a && b` makes two branches. If the second test costs next to nothing and cannot fail, both may be made at once, and one branch is saved. That alone would seldom be worth it. It is done where the [[general rules => 4.14]] can then make one comparison of the two:

| In the program | After this change | After the rules |
| --- | --- | --- |
| `c >= '0' && c <= '9'` | both, joined by `AndB` | `c - '0' <= 9`, compared as numbers without a sign |
| `n == 4 \|\| n == 6` | both, joined by `OrB` | `n \| 2 == 6` |
| `x != x \|\| x > 1.5` | both, joined by `OrB` | `x <= 1.5`, with the ways out exchanged |

{{dump ssa even late opt in running/phis.gl :: v24 = :: If | Or64, Eq64 | The function `even`, which asks `n == 4 \|\| n == 6`, after the rules. The bit in which 4 and 6 differ is set, and there is one comparison.}}

So the three changes of this kind differ only in the question whether two comparisons go together. That is `fits(c, d, op)`: c is the condition of the second branch, d that of the first, and `op` is `AndB` or `OrB`. For the change `range` it is the function `range` further down, for `one bit` it is `oneBit`, and for `not a number` it is `notANumber`. All else is the same:

```pseudo | The changes `range`, `one bit` and `not a number`.
both(b, fits):
    if b.kind is not If, or b has not
    exactly one way in: return no
    p <- the block that it comes from
    if p.kind is not If: return no
    if p.likely = 1 and
    p.succs[0].b is not b: return no
    if p.likely = -1 and
    p.succs[1].b is not b: return no
    for i <- 0, 1:
        if p.succs[i].b
        is not b.succs[i].b: go on
        op <- OrB if i = 0, else AndB
        c <- b.controls[0]
        d <- p.controls[0]
        if not fits(c, d, op): return no
        if not harmless(b): return no
        (s, j) <- b.succs[i]
        for each phi v of s with uses:
            if v.args[j]
            is not v.args[p.succs[i].i]:
                return no
        v <- newValue(b, op, c.type,
                      [d, c])
        v.pos <- c.pos
        setControl(b, v)
        removeEdge(p, i)
        p.kind <- Plain; p.likely <- 0
        take away the control of p
        return yes
    return no

harmless(b):     -- its values may be
                 -- made for nothing
    for each v of b.values:
        if v.op is Phi, OffPtr, AddPtr,
                SubPtr or a division
        or v.type is memory
        or v.op has hasSideEffects
        or v.op is not InlMark, and
              v.args ends with a memory:
            return no
    return yes
```

The way that both blocks have in common says what the program means. If it is the way for "true", index 0, the answer is yes as soon as one test says so: an or. If it is the way for "false", it is an and. An `a && b` whose value is returned or stored has only one branch, and nothing is joined. If p is likely to go past b, the second test would mostly be made for nothing, so nothing is done.

After this p leads only to b, and `plain` makes one block of them. Of three tests in a row only two are joined: the control is an `AndB` or `OrB` then, and `fits` knows only comparisons.

**The phis behind both tests** must bring the same value for both ways, for only one way is left. An operand can set a variable, since it may be a block:

{{code docs/internals/running/phis.gl last}}

The assignment is in the block b, where it needs no instruction. So b is harmless, and `a > 3` and `a < 10` are a range. But the phi of `q` behind both tests has 0 for the way from p and 5 for that from b:

{{dump ssa last early fuse in running/phis.gl | Phi | The function `last` after the pass. Both branches are still there, for the phi has another value on each way.}}

Without the question the change would drop the way from p, and `last(1)` would give 5 and not 0. The compiler comes from Go's, where an operand cannot set a variable that is not in memory, and the question is not needed there. It was missing here until this page was written. Whenever you take over an optimization, ask what the other language cannot express. A phi without uses does not count.

What must not be made for nothing: a load, since the address may be wrong if the first test says no; a division, which can fail; and the address of a field or an element, since a pointer that points nowhere [[must not exist => 8.16]]. The divisions are these:

{{check phis-words divides}}
| Division | Remainder |
| --- | --- |
| `Div8`, `Div8u`, `Div16`, `Div16u`, `Div32`, `Div32u`, `Div64`, `Div64u`, `Div128u`, `Div32F`, `Div64F` | `Mod8`, `Mod8u`, `Mod16`, `Mod16u`, `Mod32`, `Mod32u`, `Mod64`, `Mod64u` |

There is no limit on how many values b may have. The source says so in a remark, and that a limit might be good.

```pseudo | Whether two comparisons go together. A constant is one of the operations Const8, Const16, Const32, Const64.
range(c, d, op):
    if both are Less or Leq of integers
            with a sign, of any size,
    or both are Less or Leq of integers
            without one:
        return against(c, d)
    return no

oneBit(c, d, op):
    if c.op is not d.op: return no
    if op = OrB and c.op is not an Eq of
            integers: return no
    if op = AndB and c.op is not a Neq of
            integers: return no
    return against(c, d), and their two
        constants differ in just one bit

against(c, d):
    i <- the first of c.args that is a
        constant
    j <- the same for d
    return both exist, and the other
        argument of c is that of d

notANumber(c, d, op):
    if op is not OrB: return no
    r <- nan(c, d)
    if r is "none": r <- nan(d, c)
    return r = yes

nan(x, y):
    if x.op is not Neq64F or Neq32F, or
            has not one value twice:
        return none
    if y is not a Less or Leq of the same
            size: return no
    if no argument of y is a constant of
            that size: return none
    w <- the other argument, if the first
        that is a constant is left out
    if w.op is Neg of that size, or Abs
            and the size is 64 bits:
        if w.args[0] = x.args[0]:
            return yes
    return w = x.args[0]
```

"The bits differ" is asked of `auxInt`. `Eq` and `Neq` of integers are those of 8, 16, 32 and 64 bits, and `Less` and `Leq` with and without the `U` behind. Pointers, bools and strings are not among them. The size of the two in `range` need not be asked: they have one argument in common. A sign does not change whether a number is none, so `-x > 1.5` and `abs(x) > 1.5` count as tests of x. The table of operations has no `Abs` of 32 bits.

## What it costs

A round looks at each block once, and another round follows only if something has changed. In the 8,955 functions of a small program for arm64, `early fuse` changed 1,846 and `late fuse` 1,205.

## Testing your own

1. A run of blocks: compare with the [dump](../ssa/dump.md) of `early fuse` and `late fuse`. Both contain steps of [[4.25]], which can change more. If your result differs, look whether the difference is a branch that was led past another.
2. Make functions with every shape by hand, with a hollow block that has a value without uses, a store, or a nil check in it.
3. For the pairs of tests: give each of the comparisons to a compiler of yours that does not join them, with all numbers around the constants, and to one that does. The answers must be the same. For floating-point numbers try infinity and the number that is none.
