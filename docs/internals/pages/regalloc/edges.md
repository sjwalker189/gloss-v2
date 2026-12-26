title: Spills, and the moves between blocks
tab: Spills and edges
chapter: 4.20
place: 3
need: Required. The search for the best place of a spill can wait: directly after the value is always right.
search: The end of register allocation in the Gloss compiler. It says where the store of a spilled value goes, what the allocator needs of the stack slots, how the registers of one block are made those of the next with a set of moves that must act as if all at once, how a cycle of moves is broken, which copies are taken out again, and how to test an allocator by replaying what it made.

{{dump ssa both regalloc in running/regalloc.gl :: v31 = :: v15 = | v31 = StoreReg, v27 = LoadReg, v6 = StoreReg | A function that calls `area` twice. The parts of its second parameter are stored before the first call and loaded after it.}}

When all blocks have been walked over, three things are open. Some spills have been asked for and are in no block. The values that are in no register have no place. And where several ways lead into a block, each way still has its own idea of what is in which register.

## Where a spill goes

A value is stored once, however often it is loaded, for it never changes. The store must come after the value is made, it must come before each load on every way, and the value must be in a register there.

Directly behind the value all three hold. So that is where a spill goes at first. But often the value is loaded on some ways only, and then it is better stored where these begin.

{{dump ssa total regalloc in running/regalloc.gl :: b2: :: v18 = | v15 = StoreReg, v25 = StoreReg | The loop of `total`. The count `v13` and the sum `v40` are phis of `b2`, and are stored in `b4`, which has the call. The way out of the loop stores nothing.}}

During the walk the allocator noted for each spill the blocks that load it, and [those at whose end it is live](walk.md#how-a-block-ends). The store has to [[dominate => dominator]] them all. So the search goes down the [[dominator tree]] from the block of the value, as long as one block is above all that were noted.

```pseudo | The place of the spill s of v.
best <- the block of v
arg <- v
b <- best
look <- 0
repeat while look < 100:
    next <- none
    for each child c of b in the tree,
            while look < 100:
        if c dominates all the noted
                blocks, or is one and
                dominates the others:
            next <- c; leave this loop
        add 1 to look
    if next is none: stop
    b <- next
    add 1 to look
    if b is in more loops than best:
        go on with the next round
    if a register holds v when b begins:
        best <- b
        arg <- the c that holds v there,
                in the lowest such
                register
s gets the argument arg
if best is the block of v, and v is not
        one of the first values:
    s goes directly behind v
else:
    s goes to the start of best, behind
            the first values
```

What the registers hold when b begins is `ends` of the block before it, if there is one way in, and `starts` of b if there are several. **The first values** of a block are the run of `Phi`, `ArgIntReg`, `ArgFloatReg` and `LoweredGetClosurePtr` that it begins with. Nothing may come between them: the phis are made on the edge, and the others are in their registers only until something overwrites these. The spills at the start of one block stand in the order of the numbers of their values. The children of a block in the tree are in [[reverse postorder => postorder]].

A block in more loops is passed over, for the store would be done on every turn there. The search still goes on below it.

In the source, "dominates all the noted blocks" is two comparisons. The tree is numbered so that each block has a number where the walk over the tree enters it and one where it leaves, and a block dominates another if its two numbers lie around the other's. For each spill the smallest number of entering and the largest of leaving are kept, in `restoreMin` and `restoreMax`.

The limit of 100 keeps the search short in a function with thousands of blocks. It is a guess, and what is missed is only a better place.

## Places on the stack

Now each value that needs a register, has none and is not made again gets a [[stack slot]]. These are the `StoreReg`s, the phis on the stack, and `Arg`, which has its place in the caller's frame. [[The next chapter => 4.21]] shows how values that never live at the same time share a slot. The rest of this page works with any slots, so long as two values that are live at once never have the same.

A first version gives each value a slot of its own. It then chooses the same registers in all functions of the library and the runtime but five, which are on amd64: there an argument of a phi on the stack is in the slot of the phi already, and needs no move.

The edges need one more thing: for each block the stack values that are live at its end. They are found before the first move is made, and the loads that the edges will make are not there to be seen. `stored` stands for them: a spill in `stored` of a block counts as used at the end of that block, and is live on every way that leads there from where it stands.

```pseudo | Which stack values are live at the end of each block.
for each value x with a slot, in the order
        of the numbers:
    visit <- empty
    for each block b with x in its stored:
        x is live at the end of b
        visit gets b
    for each phi with the argument x, or
            with an argument that x
            stores, for the way from a
            block b:
        x is live at the end of b
        visit gets b
    for each other value with the argument
            x, in a block b:
        visit gets b
    until visit is empty:
        take a block b out of visit
        if x is in b, or b was here before
                for x: go on with the next
        for each way into b, from a block
                p:
            x is live at the end of p
            visit gets p
```

"x is in b" means that `x` itself, the `StoreReg`, the phi or the `Arg`, stands in b: before that nothing is in the slot. "An argument that x stores" is asked of every phi, also of one that is in a register. It means that `x` is a `StoreReg` whose argument is that very value. A `StoreReg` of a copy of it is not found here, and need not be: if the value is in no register at the end of b, its spill is in `stored`.

## The moves on an edge

{{regalloc-edges main | What each way into a block with several ways in needs. In most cases it is nothing.}}

A block with several ways in begins with what `starts` and its phis say. It was made from the end of one predecessor. On the others the values may be in other registers, or on the stack. The moves that put this right go to the end of the predecessor, which leads nowhere else.

All moves of an edge belong together: they have to act **as if all at once**. A move into R1 must not destroy what the next move wants to take from R1. This is the problem of the [[parallel move]].

The edges are taken block by block in the order of the function, and for each block in the order of its ways in.

### What is given

- `held[p]`, for each place p, a register or a slot: a value v, the c that stands for it there, and a mark **final**, which says that this is what belongs there. At first it is `ends` of the predecessor, in the order in which `ends` has them, and then each stack value that is live at its end, in the order of the numbers, if its block dominates the predecessor or is it. Nothing is final yet.
- `of[v]`, all the c that stand for v now, in the order in which they came. When one is taken out, the last one takes its place.
- `more`, what has to be reached again because a register was lent. It is empty at first.
- `want`, a list of what is to be reached. Each entry has a place, a value v, and for a phi the argument that is to be set. First come the entries of `starts`, in the order of the registers, then the phis of the block that have a place, in their order: the place is that of the phi, and v is its argument for this way.

A slot whose spill does not dominate the edge has nothing in it yet. In that case the value is in a register: otherwise its spill would be in `stored` there, and would have been put above this block.

The order of the stack values decides something only when [no register can be lent](#a-register-to-lend), and any order is right. In the compiler it cannot be foretold from these pages: a new value is given the number of one that an earlier pass deleted, if there is any.

### The loop

```pseudo | All moves of an edge.
more <- empty
repeat while want is not empty:
    for each entry w of want, in order:
        if reach(w): w is done
    if any was done:
        want <- those not done, then more
        more <- empty
        go on with the next round
    -- what is left are cycles
    p <- the place of the first entry
    (v, c) <- held[p]
    r <- room(c)
    erase r
    c2 <- a new Copy of c, or a LoadReg if
            p is a slot
    set r to (v, c2)
```

`more` is emptied when it is put into `want`, and at no other time. In a round that did nothing `erase r` may add to it, and that has to last until a later round. An allocator that forgets it there makes wrong code only where registers are scarce: in 3 of the 14,597 functions on amd64 that are [compared below](#how-to-test-your-own), and in none on arm64.

`reach` does one entry, or says that it cannot yet, since the place has the only copy of something.

```pseudo | reach(w), w = (place p, value v)
(v2, c2) <- held[p], if it has something
if v2 is v:
    mark p as final
    if w is of a phi: its argument is c2
    if c2 is a copy made in case: note
            that it is used
    return done
if of[v2] has one entry, and v2 is not
        made again and not fixed:
    return not yet
c <- v itself, if v is fixed
c <- else of of[v] the last one that is in
        a register, or if none is, the
        first
erase p
if v is made again:
    if p is a register that v may be made
            in:
        x <- v made again
    else if p is a register, and c is in
            one:
        x <- a new Copy of c
    else:
        r <- room(v)
        erase r
        t <- v made again; set r to (v,t)
        x <- a new Copy of t, or a
                StoreReg if p is a slot
else if c is in a register:
    x <- a new Copy of c, or a StoreReg if
            p is a slot
else if p is a register:
    x <- a new LoadReg of c
else:
    r <- room(c)
    erase r
    t <- a new LoadReg of c; set r to
            (v,t)
    x <- a new StoreReg of t
set p to (v, x), final
if w is of a phi: its argument is x
return done
```

New values go to the end of the predecessor, one behind the other. **Setting** a place makes `held` say so, adds the c to the end of `of[v]`, and gives the c its place. **Erasing** a place takes its c out of `of`, and the place is no longer final. If it was, an entry with the place and its v, and no phi, is added to `more`: what belonged there has to come back.

The place is erased before the value is moved into it, not after. A move from slot to slot needs a register on the way. If that register's value had its only other copy in the slot that is about to be overwritten, both copies would be lost. With the slot erased first, `room` sees that the register has the only one.

A value that is made again is made again here even if a register has it. A constant costs no more than a move.

### A register to lend

`room(c)` lends a register. Of `kind(c)`, the first of these sets that is not empty, and of it the lowest:

1. registers that hold nothing,
2. those that are not in the set `alone`, and were not set as final,
3. those that are not in `alone`,
4. those with a value that is made again.

"Set as final" is meant literally. A register that had the right value from the beginning is marked final in `held`, but is not left out in 2. If it is lent, it comes back through `more`.

`alone` is meant to have the registers whose value is nowhere else. It is not worked out from `of` each time, but kept along with it, and is not quite what it is meant to be. For the same choices it has to be kept in the same way. It starts empty for each edge, and these rules hold from the first c that is put into `held`:

- When a c is put into a *register* and is then the only entry of its `of[v]`, that register gets into `alone`.
- When a c is put into a *register* and is the second entry, the register of the first one, if it is in one, leaves `alone`.
- When a c is put into a slot, `alone` stays as it is. So a register whose value was in it first, and is in a slot besides, is still in `alone`, and is not lent by 2 or 3.
- When a c is taken out of a register or a slot, and one entry is left that is in a register, that register gets into `alone`.
- A register that is erased stays in `alone`. If a second copy of some value comes in there, it is still in the set, and is not lent as easily as it could be.

A register in `alone` that need not be there costs a store. One that is missing would be a fault: the only copy of a value could be lost. None can be missing, for a register gets into the set whenever it has the one entry that is left.

If all four are empty, a register has to be emptied. The values are gone through in the order in which they first came into `of`, and for each its c in their order. The first of them that is in a register of the kind that is looked for gives it up. It is stored first: a new `StoreReg` of it goes to the end of the predecessor, and is set, not as final, to a new slot of its own. Then its register is the answer. In the functions of the library and the runtime, some 14,600 for each machine, this happened on seven edges on amd64 and never on arm64.

### A cycle

{{dump ssa turn regalloc in running/regalloc.gl :: b2: :: v13 = | v12 = Copy, v17 = Copy, v13 = Copy | `turn` exchanges the two parts of a point on each turn of its loop. `v25` is in R1 and has to be in R0 for the next turn, and `v26` the other way round.}}

At the end of `b4` three things are wanted: `v24` in R2, `v26` in R1 and `v25` in R0. The first is there. R1 has the only copy of `v25` and R0 that of `v26`, so neither can be overwritten.

```graph right | The two moves of the edge from b4 to b2 wait for each other. A third register opens the cycle.
r0 : R0 / v26
r1 : R1 / v25
*r3 : R3 / a copy of v25
r0 -> r1 : 2nd
r1 -> r3 : 1st
r3 -> r0 : 3rd
```

The loop above finds nothing done in a round. It takes the first entry that is left, which is R1, since the phi `v25` comes before `v26`, and copies what is in R1 to the lowest free register. Now R1 may be overwritten, and in the next round both moves are done. One copy is enough for a cycle of any length, for after the first move each register that is read becomes free for the next.

{{regalloc-edges turn in running/regalloc.gl | The edges of `turn`.}}

A processor that exchanges two registers in one instruction could do it without the third one. The allocator does not look for that.

### A register that was lent

It can happen that a place is filled, lent, and filled again. The second time there is no phi in the entry, so the phi goes on naming the c that was there first. The right value is in the right register, but the name in the dump is that of another copy. Whoever reads the function after this pass must go by the places and not by the names.

## Copies that nothing needs

The copies [made in case](walk.md#when-no-register-is-free) that no value, no control and no edge has used go now. A copy is used if `reach` found it in its place, or if something has it as an argument. Taking one out can make another useless, so this is repeated until nothing goes.

## The result is not SSA any more

{{dump ssa main regalloc :: b15: :: Plain | v113 = FMOVDconst | An arm of the loop in `main`. The register F2 gets the constant 3.14, and nothing uses `v113`.}}

`b6` begins as `b12` ended, and there F2 has the constant `v64`. So the two other ways into `b6` make it as well. A value that is used behind such a point is named by the c of one of the ways, whose definition does not dominate the use. To be SSA again the function would need a phi for each register of `starts`, and the allocator does not make them.

Two things follow. The [[checker => 4.3]] does not ask any more whether definitions dominate their uses. And [[dead code]] must not be removed after this pass: `v113` looks as if nothing needed it, and so does every move for a register of `starts`.

Here it is right that nothing needs it. The next use of the constant is on the next turn, and `b4` does not begin with it in a register. The allocator does not see this when it chooses for `b6`, and two of the three ways through the loop have one instruction too many.

## Line numbers

Each value has [[a position in the source => 5.1]] for the debugger, with a mark if it is a place to stop at. They change nothing in the choice of registers, but the line tables depend on them.

| New value | Its position | Its mark |
| --- | --- | --- |
| a load, copy or value made again by `bring` | that of the value that it is for; for a control, and before a loop, that of the block | none. A value made again keeps its own mark if it had one and both positions are in one line |
| a copy because no register is free, or to save a phi's argument | that of the value that it copies | none |
| a spill | that of its value | that of its value |
| a move on an edge | for a phi that of the phi, else that of the first use in the block that it leads to | none |
| a value made again on an edge, into its register | its own | none |

## What each part is worth

The parts below can be left out of a first version. The code stays right, for the replay below accepts it. The table has what the allocator adds to {{m regalloc.arm64.functions}} functions on arm64 and {{m regalloc.amd64.functions}} on amd64, those of five packages of the library, if one part is missing. The numbers are for arm64 and then for amd64. The last column weighs each value: ten times as much for each loop that it is in.

| Left out | Moves | Loads | Stores | Made again | Weight |
| --- | --: | --: | --: | --: | --: |
| nothing | {{m regalloc.arm64.all.copies}} / {{m regalloc.amd64.all.copies}} | {{m regalloc.arm64.all.loads}} / {{m regalloc.amd64.all.loads}} | {{m regalloc.arm64.all.stores}} / {{m regalloc.amd64.all.stores}} | {{m regalloc.arm64.all.again}} / {{m regalloc.amd64.all.again}} | |
| [wishes](before.md#registers-that-would-suit) | {{m regalloc.arm64.wishes.copies}} / {{m regalloc.amd64.wishes.copies}} | {{m regalloc.arm64.wishes.loads}} / {{m regalloc.amd64.wishes.loads}} | {{m regalloc.arm64.wishes.stores}} / {{m regalloc.amd64.wishes.stores}} | {{m regalloc.arm64.wishes.again}} / {{m regalloc.amd64.wishes.again}} | {{m regalloc.arm64.wishes.more}} % / {{m regalloc.amd64.wishes.more}} % |
| [making values again](before.md#values-that-are-made-again) | {{m regalloc.arm64.again.copies}} / {{m regalloc.amd64.again.copies}} | {{m regalloc.arm64.again.loads}} / {{m regalloc.amd64.again.loads}} | {{m regalloc.arm64.again.stores}} / {{m regalloc.amd64.again.stores}} | {{m regalloc.arm64.again.again}} / {{m regalloc.amd64.again.again}} | {{m regalloc.arm64.again.more}} % / {{m regalloc.amd64.again.more}} % |
| [preparing loops](walk.md#before-a-loop) | {{m regalloc.arm64.prepare.copies}} / {{m regalloc.amd64.prepare.copies}} | {{m regalloc.arm64.prepare.loads}} / {{m regalloc.amd64.prepare.loads}} | {{m regalloc.arm64.prepare.stores}} / {{m regalloc.amd64.prepare.stores}} | {{m regalloc.arm64.prepare.again}} / {{m regalloc.amd64.prepare.again}} | {{m regalloc.arm64.prepare.more}} % / {{m regalloc.amd64.prepare.more}} % |
| [copies made in case](walk.md#when-no-register-is-free), for lack of a register or for a phi | {{m regalloc.arm64.copies.copies}} / {{m regalloc.amd64.copies.copies}} | {{m regalloc.arm64.copies.loads}} / {{m regalloc.amd64.copies.loads}} | {{m regalloc.arm64.copies.stores}} / {{m regalloc.amd64.copies.stores}} | {{m regalloc.arm64.copies.again}} / {{m regalloc.amd64.copies.again}} | {{m regalloc.arm64.copies.more}} % / {{m regalloc.amd64.copies.more}} % |
| [the place of a spill](#where-a-spill-goes): directly behind the value | {{m regalloc.arm64.places.copies}} / {{m regalloc.amd64.places.copies}} | {{m regalloc.arm64.places.loads}} / {{m regalloc.amd64.places.loads}} | {{m regalloc.arm64.places.stores}} / {{m regalloc.amd64.places.stores}} | {{m regalloc.arm64.places.again}} / {{m regalloc.amd64.places.again}} | {{m regalloc.arm64.places.more}} % / {{m regalloc.amd64.places.more}} % |
| [the farthest use](walk.md#why-the-farthest): the lowest register goes | {{m regalloc.arm64.farthest.copies}} / {{m regalloc.amd64.farthest.copies}} | {{m regalloc.arm64.farthest.loads}} / {{m regalloc.amd64.farthest.loads}} | {{m regalloc.arm64.farthest.stores}} / {{m regalloc.amd64.farthest.stores}} | {{m regalloc.arm64.farthest.again}} / {{m regalloc.amd64.farthest.again}} | {{m regalloc.arm64.farthest.more}} % / {{m regalloc.amd64.farthest.more}} % |

Wishes are worth the most. They halve the moves on arm64. To make values again saves a third of the loads and stores, and takes nearly as many constants for it, which are cheaper. The copies made in case make the code longer by this count, since a move that saves a load on one way is done on the other ways for nothing. The rest is small change on these functions. A single loop may gain much more.

Of {{m regalloc.arm64.functions}} functions {{m regalloc.arm64.spilling}} have a spill on arm64. Most are of values that live across a call: no register is kept over a call in Gloss, so each such value is stored and loaded.

## How to test your own

**Replay.** The strongest test needs no compiler to compare with. It goes through the finished function as the processor would, but notes for each place only which value of the input is in it. The rules:

1. In each block the values of the input stand in their old order, less those that are made again. Each has its operation, its `aux` and its old arguments, or what stands for them.
2. The state at the start of a block is what all known ways in agree on. The blocks are gone through until no state changes, and faults are noted after that.
3. A phi with a place: on each way in, its argument for this way is in the same place as the phi, and the place holds the phi's old argument at the end of the block before. All phis of a block change at once.
4. An argument that needs a register is in one that the entry allows, and the register holds the old argument. For a commutative operation the first two may be exchanged.
5. After its arguments are read, a value destroys what is in the registers that it overwrites, in those of arguments with `clobbersArg0` and `clobbersArg1`, and in its temporary, which must not be a register of an argument or a result.
6. A result is in a register that the entry allows and that is open. With `resultInArg0` it is that of the first argument, and with `resultNotInArgs` that of none.
7. When a value is made, no other place has it any more. What is there is from the turn before. This rule finds what is wrong only on the second turn of a loop.
8. `Copy`, `LoadReg` and `StoreReg` carry what is in one place to another, from a register to a register, from a slot to a register, and from a register to a slot. A value made again is like one of the input, in a register that its entry allows. All equal constants count as one.
9. The controls are in registers of their kind, with the right values.

The site's check has such a judge, `gen/regallocreplay.gl`, some 400 lines long. It accepts what the compiler makes of the functions of three programs, for both machines. It also puts faults into them, one at a time: a copy, a load, a store or a constant that something uses is left out, or a result that has to be in one register gets the next one. The judge has to refuse every one.

**Compare.** The site's check also has a second allocator, written by the rules of these pages. It makes the same of those functions, register by register and move by move. On 26 December 2026 it was compared with the compiler on all functions of the library and of the runtime under it, 14,581 for arm64 and 14,597 for amd64, both on Linux. There was no difference. For this a changed compiler wrote each function down before and after the pass. A third allocator, some 900 lines of Python by somebody who had only these pages, was run on the same functions with a slot for each stack value. Once this text was corrected by what it showed, it made the same choices in all but the [five functions](#places-on-the-stack) where the compiler shares a slot.

**Take registers away.** With all its registers the compiler hardly ever comes to the last resort on an edge, and an allocator with a fault there passes nearly every test above. So let yours give out as few as it can: in each function those that some operation insists on, and the lowest others until there are four for integers and three for floating-point numbers, or two more than any operation of the function has arguments of that kind. The replay has to accept the result all the same. In the site's check the second allocator does this with its three programs.

The compiler was changed in this way too, and compared again on all those functions, each stack value in a slot of its own. Some 450 edges had no register to lend. The choices were the same in all functions but one on amd64, where [the numbers of the stack values](#what-is-given) decide. The two rules that no function needs, for a loop that is entered at two places and for one block that leads to itself, were compared on three functions written for them.

To compare your own, walk over both functions side by side, and keep a table from your new numbers to the compiler's. The first difference in a function is the one to look at. All later ones may follow from it.

```run slow | The state of one function after this pass, as the compiler writes it.
export GLOSS_SSAFUNC=area+
gloss build -a -o prog main.gl >ssa.txt 2>&1
sed -n '/^  pass regalloc end/,/^  pass /p' \
    ssa.txt >regalloc.txt
test -s regalloc.txt
```

With `-gcflags=-d=ssa/regalloc/debug=3` the compiler prints its state too: the lists of live values with their distances and wishes, the lists of uses at the start of each block, each register that is taken and freed, and each move on an edge. Do not compare the registers of such a run. To print the lists the compiler sorts them by the numbers of the values, and leaves them so. It then [prepares loops](walk.md#before-a-loop) in that order, which can give other registers. That is a fault of the compiler.

**Cases to start with**, in this order: a function of one block; a branch with a phi; a call with a value that lives across it; a loop; a loop with a call in it; two values that are exchanged in a loop; more values than there are registers; on amd64, a shift by a variable, whose count must be in CX, and a division, which takes AX and DX.
