title: Registers, and how far away the next use is
tab: Before the walk
chapter: 4.20
place: 1
need: Required. The wishes, at the end of the page, can wait: without them the code is right, and has more copies.
search: What the register allocator of the Gloss compiler is given and what it makes, on arm64 and amd64. It lists the registers it gives out and in which order, the four sorts of values it adds, and the state it keeps, and shows how it computes, before it chooses any register, which values are live at the end of each block, how far away their next use is, and which registers would suit them.

{{dump ssa area regalloc :: b1: :: ZW | v3, v11, R0 | The start of `area` when registers are given out. After the colon stands the register of each value. `v11` takes the register of `v3`, which nothing needs any more.}}

Until this pass a function has as many values as it likes, and nobody asks where they are. A processor has some thirty registers for integers and thirty for floating-point numbers, amd64 about half as many. Each instruction wants its operands in registers, often in one of a few, and a call overwrites them all. [[Register allocation]] decides which value is in which register at each point, and what is done when there are too few.

This page has what is known before the first register is chosen. [The next one](walk.md) walks over the blocks and chooses. [The last](edges.md) puts the values that did not fit on the stack, and joins the blocks.

## What comes in

The pass gets a function in [[SSA]] form that is nearly finished. Each point of this list is the work of an earlier chapter, and the allocator relies on it.

- The operations are those of the machine: [[lowering => 4.16]] has replaced the general ones. A few stay general, such as `Phi`, `Copy`, `Convert`, `Arg`, `Select0` and `SP`.
- [Each operation's entry](../ref/ops.md) says in which registers its arguments and results may be, and what else it overwrites. For a call [[the calling convention => 4.1]] adds a register for each argument and result that is passed in one.
- The blocks have [[their final order => 4.19]], and so have the values in each block, with the phis first. The allocator adds values and moves none.
- Every block but the entry has a predecessor that comes before it in the order.
- There is no [[critical edge]]: if several ways lead into a block, each comes from a block that leads nowhere else. So the moves that belong to one way in can stand at the end of the block that it comes from.
- [[Flags]] are where they are needed. A value that is flags gets no register, and nothing the allocator adds disturbs them.
- For a branch it may be known which way is likely.

Besides, it needs the tree of [[dominators]] and the [[loop nest]], both from [[4.4]]. This much of them is enough here:

- A block dominates another if every way from the entry to the other goes through it, and every block dominates itself. A block's parent in the tree is the nearest other block that dominates it. The children of a block are in [[reverse postorder => postorder]].
- If a block t leads to a block h that dominates t, there is a loop, and h is its **head**. In the loop are h and all blocks from which t can be reached without going through h. Several such t for one h make one loop, not several.
- One loop is inside another if its head is in the other. The **innermost** loop of a block is the smallest that it is in, and its depth is the number of loops that it is in.

## What goes out

The same function, in which each value has a place: a register, two or more for a value with several results, or a [[stack slot]]. Its arguments are now values that are in the right registers. For this the allocator adds values of four sorts:

{{check regalloc-added}}
| Operation | What it is | Its argument | Its place |
| --- | --- | --- | --- |
| `Copy` | a move from one register to another | a value in a register | a register |
| `StoreReg` | a [[spill]]: the value goes to the stack | a value in a register | a stack slot |
| `LoadReg` | a [[restore]]: it comes back | a value in a stack slot | a register |
| the operation of a value | the value is [made again](#values-that-are-made-again) | what the value had | a register |

Each of these holds what some value of the input holds. The text calls the values of the input v, and those that stand for them in the output c. For most values c is v itself. When v has been copied, c is the copy, and there may be several c for one v at one time. An instruction's argument v is replaced by the c that is in the right register.

The values of the input stay in their blocks and in their order. Only those that are made again go, and stand wherever they are needed.

## The idea

The allocator is a **linear scan**: it goes over the function once from the start to the end, as if it were one long block, and keeps a note of what each register holds. A value gets a register when it is computed. It keeps it until its last use, or until a call. When a register is needed and none is free, one value has to leave.

The one that leaves is the one whose [[next use]] is farthest away. In a straight line of code no choice needs fewer loads. In a function with branches and loops "farthest" is a guess, and this page is mostly about making it a good one.

## Which registers are given out

{{table regalloc-registers}}

The registers have numbers, those of the [reference pages](../ref/ops-arm64.md#registers), and the lists are in their order, but for those of parameters. Whenever the allocator may take any of several registers, it takes the one with the lowest number. arm64 has 64 of them in this numbering and amd64 57, so a set of registers is a word of 64 bits, a bit for each. The source has two words, for machines with more. The second is always 0.

A function that calls nothing keeps the address it returns to in R30 on arm64, so there R30 is left out of the set. A call that does not come back to the function, a tail call, does not count. The set that remains for a function is called **open** below.

**Which values need a register.** All but those whose type is memory, flags, void or a pair of results. The results of a pair, and of a call, are taken out of it by `Select0`, `Select1` and `SelectN`, and these need one. The type also says which kind: floating-point numbers of both sizes, and the values of 128 bits by which memory is copied, are in the registers for floating-point numbers. All else is in those for integers. `kind(v)` is that set, cut to the open registers.

**Vectors on amd64.** X16 to X31 and K1 to K7 are open too, but no `kind` has them. Only the entries of some vector operations allow them, and only a program that uses [vector types](../ref/ops-general-vectors.md) meets such an operation. The kind of a vector is X0 to X14, and that of a mask, which has a bit for each part of a vector, is the registers for integers. How a value then comes into a K register is [said where values are brought](walk.md#bringing-a-value-into-a-register). A first version can leave all of this out. The check of this site does not cover it.

## Operations with a rule of their own

Seven fields of an operation's entry concern only this pass. General operations and those on vectors are left out of the table.

{{table regalloc-special}}

Three general operations have such a field: `SP` and `SB` have `fixedReg`, and `Convert` has `resultInArg0`. `Convert` has no registers in its entry: its argument and its result are in any open register for integers. `ArgIntReg` and `ArgFloatReg` are the parameters that come in registers. Their number in `auxInt` says which register of the list for parameters in the table above it is, from 0 on. The arguments of `MakeResult`, with which a function returns, have to be in the registers of the results.

### Values that are made again

A constant need not be kept in a register, nor stored on the stack: it can be made once more in one instruction. This is [[rematerialization]]. A value is **made again** if its operation has `rematerializeable` and the operations of all its arguments have `fixedReg`, as `SP` and `SB` do. So the address of a variable on the stack is one, and the address of a field of a list is not.

Where such a value stands in the input, the allocator makes nothing. It makes it before each use, unless a register still has it from the last time.

{{dump ssa main regalloc :: v95 = :: v109 | v95 = MOVDaddr, v110 = FMOVDconst, v92 = MOVDconst | The start of `main`, where the list of shapes is filled. In the input all the constants stand at the top. Now each stands before the store that needs it.}}

## What the allocator keeps

For each value of the input:

{{check fields compiler/lib/backend/ssa/regalloc.gl ValState}}
| Field | Type | Meaning |
| --- | --- | --- |
| `regs` | `RegMask` | the registers that hold it now, usually one, or none |
| `uses` | `*Use` | [the distances of its uses](walk.md#the-uses-in-a-block), the nearest first |
| `spill` | `*Value` | the `StoreReg` that stores it, if one was ever needed |
| `restoreMin` | `i32` | with the next: [which blocks load it](edges.md#where-a-spill-goes) |
| `restoreMax` | `i32` | the same |
| `needReg` | `bool` | whether it needs a register |
| `rematerializeable` | `bool` | whether it is made again |

For each register `held[r]` is the pair (v, c): the value of the input that it holds, and the value of the output that stands for it. Both are missing in a free register. For these registers the two tables agree at all times: `r` is in `regs[v]` just when `held[r]` has `v`.

The registers that are not given out are of two sorts.

- **Fixed values.** `SP`, `SB`, `ZERO` and `Zero128` are the values whose operation has `fixedReg`. Each is in its own register for ever. `regs` of the value has that register from the moment it is made to the end of the function, also when a block begins and all else is set anew, and `held` knows nothing of it. A copy of a fixed value may be in an ordinary register besides. That one is in `held`, and is freed like any other.
- **The register g.** The value of `GetG` comes into it, and leaves it again. So `held`, `used` and `ends` treat `g` as they do an open register. But it is in no `kind`, so nothing else is put there.

The rest is in the state of the whole walk. This table is for looking up: the next page explains each part where it first uses it.

{{check regalloc-state}}
| Here | In the source | What it is |
| --- | --- | --- |
| open | `allocatable` | the registers that this function may use |
| used | `used` | those that hold something |
| pinned | `nospill` | those that an argument of the present value is in: [they must keep it](walk.md#an-ordinary-value) |
| busy | `tmpused` | those that the present value reads or overwrites: no copy of another value goes there |
| touched | `usedSinceBlockStart` | those that were given out or read since the block began. The others need not be [filled before it](walk.md#when-no-register-is-free) |
| ends | `endRegs` | for each block that is done, what the registers hold at its end |
| starts | `startRegs` | for each block with several ways in, what they have to hold when it begins, phis apart |
| stored | `spillLive` | for each block, the spills of the values that are live at its end and [in no register there](walk.md#how-a-block-ends) |
| in case | `copies` | the copies that are [made in case](walk.md#when-no-register-is-free), and whether an edge has used each |
| live | `live` | for each block, [the values that are live at its end](#what-is-live-at-the-end-of-a-block), with distances |
| wishes | `desired` | for each block, [the registers that would suit](#registers-that-would-suit) the values at its end |

## Distances

{{regalloc-uses area :: b1 | The uses of each value when `area` begins. `v3` is used by the value at place 3 of the block. `v11` is used at place 4, which is the end of the block: the branch. The others are used in later blocks.}}

A distance is counted in values, not in processor cycles. The first value of a block has the place 0, phis among them. In a block of n values, a use by the value at place i has the distance i, seen from the start of the block. The [[control => 4.2]] of the block, the value that its branch asks about, has the distance n. A use in a later block is n, plus what the way there costs, plus its distance from the start of that block.

{{check regalloc-distances}}
| Way from a block to the next | Adds |
| --- | --- |
| `likelyDistance` | 1 |
| `normalDistance` | 10 |
| `unlikelyDistance` | 100 |

The first is for the likely way out of a block that has two, and the last for the other one. Everything else adds 10: the only way out, both ways if nothing is known of them, and each way of a block with more than two. A way must add at least 1. If it added nothing, the branch at the end of a block and the first value of the next would be equally far away.

A call between here and there adds 100 more. A value that is needed only after a call will lose its register at the call anyway, so it is the best one to lose it now.

The numbers 1, 10 and 100 are not measured. They say no more than that an unlikely way is much farther than a likely one.

## What is live at the end of a block

{{regalloc-live main | What is live at the end of the blocks of `main`, the nearest use first. At the end of `b4` the value `v138` is needed at once, and `v2` after a call.}}

A value is [[live]] at a point if some way leads from there to a use of it. For each block the allocator needs the list of what is live at its end, each with the smallest distance over all ways. If the function has one block the lists are empty, and this section and the next are left out.

One pass over the blocks in [[postorder]] finds nearly all: each block then comes after those that it leads to, but for the way back in a loop. The postorder is that of a walk that starts at the entry and takes the ways out of a block in their order. `live` is a [[sparse map => 4.4]] from values to distances.

```pseudo | One pass. `n` is the number of values in `b`, and `d(b, s)` what the way from `b` to `s` adds.
for b in postorder:
    live <- the list of b so far
    for each way out of b, to a block s:
        for each phi p of s:
            a <- the argument of p for
                    this way
            if a needs no register: go on
                    with the next
            if a is not in live, or d(b,
                    s) is less than its
                    distance there:
                live[a] <- d(b, s)
    the list of b <- live
    add n to every distance in live
    for each control c of b:
        if c needs a register: live[c] <-
                n
    for v at place i in b, from the last:
        remove v from live
        if v is a phi: go on with the next
        if v is a call:
            add 100 to every distance in
                    live
            remove the values made again
        for each argument a of v:
            if a needs a register: live[a]
                    <- i
    if b is the head of a loop:
        begins[that loop] <- live
    for each way into b, from a block p:
        for a, far in live:
            if a is not in the list of p,
                    or far + d(p, b) is
                    less than its distance
                    there:
                put a, far + d(p, b) in it
```

A phi's argument is used on the edge and not in the block of the phi, so it is live at the end of the block that the edge comes from. An argument that is not a value with a register, such as memory, is in no list.

Values that are made again are taken out at a call because nobody will carry them over it. Left in, they would be worked out on some edge before the call, for nothing.

### Loops

In `main` the constant `v64`, which is 3.14, is needed in `b12` on each turn of the loop. It has to be live in the whole loop, on the ways that do not use it too. One pass cannot see that: when it comes to `b9`, the loop's head has not been looked at yet.

The usual answer is to repeat the pass until nothing changes. The allocator does so only in a function with a loop that can be entered at two places. That needs a `goto`, which only the runtime's layer has, and no function of the library or the runtime has such a loop today. In such a function the three steps below are left out, and the lists stay in the order of the sparse map: a new value goes to the end, and when one is taken out, the last takes its place.

For all others a value that is live where a loop begins is live everywhere in it, for the loop's head [[dominates => dominator]] all of the loop and every way leads back to it. So the rest takes three steps.

1. **From outer loops to inner ones.** For each loop inside another, in the order of their depth: what is in `begins` of the outer loop and not in that of the inner one is added to it.
2. **From loops to blocks.** For each block in a loop: what is in `begins` of its innermost loop and not in the block's list is added, with the distance -1 for "not known yet". The distances in `begins` are of no use.
3. **Distances.** All blocks are gone through in postorder, again and again, but after the first time only those that still have a -1. A distance that is found is used at once, by the blocks that come later in the same round. For each way from b to s, in order, and each value in the lists of both whose distance at s is known, a candidate is

```pseudo | The distance of a value at the end of b, by way of s.
far <- its distance at the end of s
    + the number of values in s
    + d(b, s)
    + 100 for each call in s
if it is -1 at b, or more than far:
    it is far
```

At last each list is sorted by distance, and values with the same distance by their number. The walk uses this order when it [prepares a loop](walk.md#before-a-loop). In a function without a loop the lists are complete after the one pass, and need no order.

**An example.** `v2` is the stack pointer and needed after the call in `b20`. Its distance of 215 at the end of `b4` is 100 for the unlikely way out of the loop, 15 for its place in `b20`, and 100 for the call before that place.

## Registers that would suit

{{dump ssa area regalloc :: b9: :: Plain | F0 | The second arm of `area`. The product goes into F0, because the phi of the result is in F0 on the other way in, and because a result is returned there.}}

A value that will be the first argument of a call had best be computed in the register for first arguments. If it is not, a move follows. So the allocator goes over the function once more, backwards, and notes **wishes**: for a value up to four registers, the best one first. A wish binds nobody. It is taken if that register is allowed and free when the value gets its register.

With the wishes goes a set of registers called **avoid**: all those that some value waits for. Other values stay out of them if they can.

These operations change the wishes:

- **add** r to v: r becomes the first wish of v. If it was in the list, it moves to the front. If there are five now, the last is dropped. r is put into avoid.
- To add a whole list to v, its registers are added from the last to the first, so that they stand in the same order in front.
- **clobber** a set: its registers are taken out of every list and out of avoid. A list that is empty then goes.
- **remove** v: its list is given back and forgotten. Its registers stay in avoid.

This is what a value does to the wishes, on the way back over it. The [walk](walk.md#wishes-in-the-block) uses the same `back` for the block that it is in.

```pseudo | back(w, v): the wishes before a value v, made of w, those after it. It returns what was wished for v itself.
own <- remove v
clobber what v overwrites
for each input i in the order of its
        entry:
    if i may be in one register r only:
        clobber r
        add r to that argument
if v has resultInArg0, or is ADDQconst,
        ADDLconst or Select0:
    if v is commutative:
        add own to its second argument
    add own to its first argument
return own
```

`ADDQconst` and `ADDLconst` of amd64 may have their result in any register. But if it is that of the argument, the instruction is an `ADDQ` and not a longer `LEAQ`, so they count as if they had `resultInArg0`. The wishes of a `Select0` are those of the first result of the pair.

"The order of its entry" is not that of the arguments: the input with the fewest registers [comes first](../ref/ops.md#the-flags-of-an-operation).

For whole blocks, the wishes at the end of each are found first:

```pseudo | Wishes at the end of each block.
repeat:
    for b in postorder:
        w <- a copy of the wishes at b's
                end
        for v in b, from the last to the
                first that is no phi:
            back(w, v)
        e[i] <- no wishes, for each way in
                i
        for each phi p of b, from the
                last:
            own <- remove p from w
            take the registers of own out
                    of avoid
            for each way in i:
                if b is the head of a
                        loop, and way i
                        comes from a block
                        whose innermost
                        loop is that one:
                    go on with the next
                in e[i], add own to the
                        argument of p for
                        i
        for each way in i, from a block p:
            merge w into the wishes of p
            merge e[i] into the wishes of
                    p
until no avoid set has changed, or there
        is no loop
```

To **merge** wishes into others is to add each list to the same value there, and to put avoid into avoid. If the function has no loop, one round is enough, and if it has a single block, there is nothing to find: its wishes start empty. The test for another round looks at the avoid sets only: lists that still change alone do not count.

The exception for loops leaves a phi's wish out on the way back. The value at the end of a loop's body would be pulled into the register that is wanted after the loop, and keep other values out of it all the way, to save one move.

## Cost

The pass takes {{m regalloc.arm64.share}} % of the time of all passes over SSA on arm64 and {{m regalloc.amd64.share}} % on amd64, measured over {{m regalloc.arm64.functions}} functions of five packages of the library (`{{m regalloc.commit}}`, {{m regalloc.date}}). No other pass takes as much. Most of it grows with the number of values. The lists of live values can grow faster: a value that lives through the whole function is in the list of every block.
