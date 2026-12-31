title: One set of flags
tab: One set of flags
chapter: 4.19
place: 3
need: Required, also with -N: without it a branch can read the flags of another comparison.
search: How the Gloss compiler makes sure that the condition flags of the processor hold the right comparison at every branch and selection. Which flags are kept from one block to the next, where a comparison is made again, and what is different on amd64, where the comparison may be a load.

{{dump ssa clip schedule in running/lower.gl :: v23 = :: v26 = | v23 = CMP, v22 = CMPconst | Before the pass. `v23` compares a and b, and two selections read it, `v15` and `v26`. Between them stands `v22`, another comparison. The processor has one set of flags, and after `v22` it holds the wrong ones.}}

{{dump ssa clip flagalloc in running/lower.gl :: v22 = :: v26 = | v27 = CMP | Afterwards the first comparison is made again, as `v27`, directly before the second reader.}}

{{code docs/internals/running/lower.gl clip}}

A comparison leaves its answer in four bits of the processor, the [[flags]]. In the SSA this answer is a value like any other: it has a name, and can be used anywhere below. But the machine has these bits once only. The next comparison overwrites them, and so does a call and, on amd64, almost any arithmetic.

Other values have the same problem with registers, and [[4.20]] solves it by storing them on the stack. Flags are not worth storing. A comparison costs one instruction, as much as a load, so it is simply made again. The pass `flagalloc` finds the places.

**In** comes a function whose blocks and values have [their final order](schedule.md). **Out** goes a function in which at every place where flags are read, the last value above that has anything to do with flags is the one that is read. `live` of a block says whether flags are kept beyond its end.

## Who writes the flags

`isFlags(v)` is [true](schedule.md#the-classes) if the type of v is `flags`.

```pseudo | Whether the flags are lost after v.
spoils(v):
    return has(v, "clobberFlags") or
        v.type.kind = "tuple" and
        any(p.kind = "flags"
            for p in v.type.parts)
```

[The scheduler](schedule.md#the-classes) counts a pair such as that of `ADDSflags`, a sum and the flags, among what gives flags. Here the pair counts as a value that spoils them. They are there again with its `Select1`, which is a value of the type `flags` and stands directly behind it.

## What the ends of blocks keep

The best place for a comparison is in the block that reads it. But a loop would pay for that on each turn, and two branches in a row can ask the same comparison. So flags may be kept over the end of a block. Every block has room for one: `keeps`.

```pseudo | The pass.
placeFlags():
    for i in [1, 2]:
        for b in fn.postorder:
            v <- wantedAtStart(b)
            if v /= none:
                for e in b.preds:
                    e.block.keeps <- v
    for b in fn.blocks:
        if b.kind = "Defer" or
                any(isFlags(c) and
                    c /= b.keeps
                    for c in b.controls):
            b.keeps <- none
    for b in fn.blocks:
        findAgain(b)
    old <- []
    for b in fn.blocks:
        makeAgain(b, old)
    for b in fn.blocks:
        b.live <- b.keeps /= none
    removeOld(old)
```

```pseudo | Which flags have to be there when b begins, seen from its end.
wantedAtStart(b):
    want <- b.keeps
    for c in b.controls:
        if isFlags(c):
            want <- c
    for i in downto(len(b.values) - 1, 0):
        v <- b.values[i]
        if v = want or spoils(v):
            want <- none
        for a in v.args:
            if isFlags(a):
                want <- a
    return want

atStart(b):
    if len(b.preds) = 0:
        return none
    f <- b.preds[0].block.keeps
    for e in b.preds:
        if e.block.keeps /= f:
            stop "the ways in disagree"
    return f

after(v, f):
    if isFlags(v):
        return v
    if spoils(v):
        return none
    return f
```

`wantedAtStart` goes backwards through a block and answers one question: which flags does somebody below read, that nobody above in this block makes? If b wants some at its start, all blocks that lead to b should keep them. Nothing else is asked for, and the last who writes `keeps` wins. Two rounds are made, because a wish passes through at most a few blocks: in the postorder nearly all blocks come after those they lead to, so the first round carries it all the way up, and the second goes once round a loop. A true analysis would go on until nothing changes. It is not needed: a wrong `keeps` costs an instruction and is no mistake, since the next steps make the flags wherever they are missing.

Then `keeps` is corrected. If the end of b reads flags for its branch, there is no place behind that where others could be made, so nothing but those can be kept. A block of the kind `Defer` ends with a call and a test in the machine code, so it keeps none.

`atStart` looks at any of the ways in. They all have the same `keeps`, or the compiler stops. The reason is that all [[critical edges => critical edge]] were split. If b has several ways in, each of them comes from a block with b as its only way out, and gets its wish from b alone.

## Making them again

```pseudo | Making them there.
makeAgain(b, old):
    f <- atStart(b)
    values <- b.values
    b.values <- []
    for v in values:
        takeApart(v, old)
        for i in upto(0, len(v.args) - 1):
            a <- v.args[i]
            if isFlags(a) and a /= f:
                n <- copyFlags(a, b)
                setArg(v, i, n)
                f <- a
        append v to b.values
        f <- after(v, f)
    for i in upto(0, len(b.controls) - 1):
        c <- b.controls[i]
        if isFlags(c) and c /= f:
            append c to old
            n <- copyFlags(c, b)
            c.uses <- c.uses - 1
            n.uses <- n.uses + 1
            b.controls[i] <- n
            f <- c
    if b.keeps /= none and b.keeps /= f:
        append b.keeps to old
        copyFlags(b.keeps, b)

copyFlags(v, b):
    made <- [none for a in v.args]
    for i in upto(0, len(v.args) - 1):
        k <- v.args[i].type.kind
        if k = "flags" or k = "tuple":
            made[i] <-
                copyFlags(v.args[i], b)
    c <- copyInto(v, b)
    for i in upto(0, len(made) - 1):
        if made[i] /= none:
            setArg(c, i, made[i])
    return c
```

Two of these steps are for amd64 alone and [explained there](#what-amd64-does-otherwise): `findAgain` and `takeApart`. On arm64 they change nothing in the result, so leave both out.

f is what the flags hold while the walk goes down the block. If a value reads others, a copy of the comparison goes directly before it. If the branch does, the copy goes to the end. And if the block has promised to keep some that are not there, it makes them last of all. That copy has no user that the SSA could show: the values further down still name the original. It is not dead, and [[dead code]] must not be removed after this pass.

The arguments of the comparison have to be known here, and they are, since the original [dominates](../rulesch/dominators.md) its uses. So they stay in registers for longer. If an argument is itself flags, or a tuple, it is copied too, from the innermost outwards. An addition with carry reads the flags of the one before it, and the whole chain is made again.

`old` collects the originals that may have lost their last user:

```pseudo | The first ones may be used by nobody now.
removeOld(old):
    i <- 0
    while i < len(old):
        v <- old[i]
        if v.uses = 0:
            for a in v.args:
                a.uses <- a.uses - 1
            v.args <- []
            v.gone <- true
            i <- i + 1
        else:
            old[i] <- old[len(old) - 1]
            old <- old[:len(old) - 1]
    for b in fn.blocks:
        b.values <- [v for v in b.values
            if not v.gone]
```

It goes on as long as one of them has no user. When a comparison goes, its arguments may be others in the list. The numbers of the removed values are not given out again: `freeValue` is not called here. Only originals that a branch or the end of a block replaced are in the list. One whose readers were all inside of blocks may stay behind without a user, which costs an instruction, and is rare: the scheduler has put it next to its first reader.

## What amd64 does otherwise

There a comparison can have [an operand in memory](arm64.md#what-amd64-does-otherwise): `CMPQload` loads and compares. It cannot be made again further down, where memory may have changed. So before anything is copied, every comparison that will be needed again is known, which is what `findAgain` is for:

```pseudo | Which flags are needed at a place where they are not, on amd64.
findAgain(b):
    f <- atStart(b)
    for v in b.values:
        for a in v.args:
            if isFlags(a) and a /= f:
                a.again <- true
                f <- a
        f <- after(v, f)
    for c in b.controls:
        if isFlags(c) and c /= f:
            c.again <- true
    if b.keeps /= none and b.keeps /= f:
        b.keeps.again <- true

takeApart(v, old):
    if v.again and
            memoryOf(v) /= none:
        append v to old
        split(v)

split(v):
    stop "see chapter 4.17"
```

`split` takes such a value apart by [21 rules of their own](../ref/rules-amd64-late.md): `(CMPQload p x mem)` becomes `(CMPQ (MOVQload p mem) x)`. The new load is put before it, into the block's new list, and is made once. The comparison can be made again from its register.

Because so many instructions of amd64 spoil the flags, the scheduler's rule that [readers come early and comparisons late](schedule.md#the-classes) matters more there.

## What it costs

The steps go over all values four times and never repeat until nothing changes. What they add to the code is one comparison now and then.

A first compiler can do with less: keep nothing beyond the end of a block, so that `keeps` is always none. Then each block that reads flags makes them itself. `placeFlags` without its first two loops does just that.

## Testing your own

Go through every block of the result with one variable for the flags, as the processor would. Set it at each value that gives flags, empty it at each that spoils them, and at each reader ask whether what is there is the comparison that is read or a copy of it: the same operation, constants and arguments. At the start of a block it has to hold on all ways in. This test needs no other compiler, and finds every mistake that matters.

To compare the instructions as well, use the dumps:

```text
gloss build -a -o /dev/null -gcflags='-d=ssa/late_nilcheck/dump=clip,ssa/flagalloc/dump=clip' main.gl
```

Random functions for this need few integers, many comparisons with several readers each, chains of additions with carry, calls, and loops whose end reads a comparison from before the loop.
