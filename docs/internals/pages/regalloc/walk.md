title: Choosing registers, value by value
tab: The walk
chapter: 4.20
place: 2
need: Required. Some steps only make the code better; the last page says what each is worth.
search: How the Gloss compiler's register allocator walks over a function: how a block begins with the registers of the one before it, which registers phis get, how each argument is brought into an allowed register, which value gives up its register when none is free, and what happens for operations that overwrite an argument. Every step has its ties, and an example shows the registers after each value.

{{regalloc main :: b5 | The body of the loop in `main`, up to its first branch. Each row is a value of the input. The last column has the registers after it, with the values of the input that they hold.}}

In the first row two values want R0. `Convert` makes a pointer of the number `v138` and needs it in no other register than the argument's, and `v138` is needed again at the end of the loop. So it is copied to R2 first. The next rows are simpler: `v77` takes R0 as soon as `v53` is done with.

The allocator goes through the blocks in their final order, and through each block from its first value to its last. For each value it brings the arguments into registers, and then gives the result one. All that it knows of the past is in [its state](before.md#what-the-allocator-keeps), and all that it knows of the future is in the distances and the wishes.

## The uses in a block

At the start of a block the allocator goes over it from the end and makes the list `uses[v]` of every value: the [distances](before.md#distances) of all its uses in this block, and, if it is live at the end, one more for the time after. The nearest is first, and a value that uses v twice is there twice. As the walk goes on, uses that are past are taken off, so that the first of the list is always the next use.

{{regalloc-uses main :: b5 | The lists at the start of the block above. It has seven values, so the branch is at 7 and what comes after starts at 8. `v48` is used in a later block, 25 beyond the end.}}

On the same way back two more things are found. `nextCall[i]` is the place of the first call at the place i or after it, or none. And `here` is the set of the values that may be in a register when the block begins:

```pseudo | Before the walk over block b, with n values.
for v, far in the list of live values at
        the end of b, in its order:
    put n + far into uses[v]; here gets v
for each control c that needs a register:
    put n into uses[c]; here gets c
for v at place i in b, from the last:
    here loses v
    if v is a phi: go on with the next
    if v is a call:
        here keeps only SP and SB
    for each argument a that needs a
            register:
        put i into uses[a]; here gets a
```

"Put" is at the front of the list. A value that is needed only after a call is not in `here`: nobody would use the register before the call takes it.

## How a block begins

**The entry** begins with all registers free. Its parameters come in as values, `ArgIntReg` and `ArgFloatReg`, which stand first in the block.

**A block with one way in** begins with what the registers held at the end of the block before, which is `ends` of that block. Values that are not in `here` are freed.

**A block with several ways in** is the hard case. On each way the registers may hold other things, and the block needs one answer. The allocator takes the end of one predecessor as it is. [Moves on the other ways](edges.md#the-moves-on-an-edge) will then bring everything into the same registers. Which one it takes decides where the moves are.

```pseudo | The predecessor to begin with.
best <- none
for each way in, from a block p, in order:
    if p comes after b, or is b:
        go on with the next
    if best is none:
        best <- p
    else if p has fewer in stored:
        best <- p
    else if it has as many, and (p is
            likely and best is not, or p
            is earlier than best):
        best <- p
```

A block is likely here if it has a way in, and each way into it is the only one or the likely one out of where it comes from. `stored` has the spill of each value that is live at the end of a block and in no register, as [the end of the block](#how-a-block-ends) notes them. So the way with the fewest of them is taken, which is seldom one with a call: it still has most values in registers.

### Registers for phis

A phi takes its place in the register where one of its arguments is already. Then there is no move on that way. In the steps below, "the argument" of a phi is the one for the way from `best`, and phis that need no register, such as those of memory, are passed over. The set `taken` starts empty.

1. **Choose.** For each phi in order: of the registers that hold its argument, those that are open and not taken. If there are any, the lowest is the phi's, and taken.
2. **Save the arguments.** For each phi that has a register r now, in order. If its argument a is in `here`, something besides the phi needs it, and it may be copied first. That is done if a is not made again, if it is in no other register than r, and if `kind(a)` has a register that is free and not taken. The copy goes into the lowest of these. It is a `Copy` at the end of the block `best`, and is [made in case](#when-no-register-is-free): if nothing comes to use it, it is taken out again. It is also put into `ends` of `best`, behind all that is there. Copied or not, r is then freed.
3. **The others.** For each phi without a register: the set is `kind` of the phi, if free and not taken. If the set is empty, the phi has its place on the stack: it is its own spill. Else the other ways in are looked at, in order. For each, r is the lowest register that holds the phi's argument for that way at the end of the block that it comes from. A block that has not been walked over yet has none. If r is in the set, it is the phi's, and the search is over. If not, the next way is looked at. If no way gives one, the phi has the lowest register of the set.
4. **Put.** Each phi with a register is put there.
5. **Free** every register without a phi whose value is not in `here`.
6. **Note** the rest, all registers in use but those of phis, in `starts` of the block, with their values.

At last, for blocks with phis, each phi whose value is not needed before a call gives up its register again. The rule is that of `drop`, [further down](#when-a-register-becomes-free), with the phi at its own place in the block.

A phi on the stack is rare. Of {{m regalloc.arm64.phis}} phis in {{m regalloc.arm64.functions}} functions there were {{m regalloc.arm64.stacked}} on arm64, and {{m regalloc.amd64.stacked}} of {{m regalloc.amd64.phis}} on amd64.

{{regalloc main :: b4 | The head of the loop. It begins as `b2` ended, for the end of the loop is not done yet. The three phis take the registers of their arguments.}}

## Wishes in the block

The [wishes at the end of the block](before.md#registers-that-would-suit) were found before any register was chosen. Now some choices are made, and they count for more. So the wishes are made again for this block, just before its values are walked over.

```pseudo | The wishes for the values of block b.
w <- a copy of the wishes at the end of b
for each way out, to a block s, in order:
    for r, v in starts[s]:
        add r to v
    for each phi p of s that needs a
            register:
        r <- the register of p, or if it
                has none, that of the
                first of its arguments
                that has one
        if there is one:
            add r to the argument of p for
                    this way
for v in b, from the last to the first
        that is no phi:
    own[v] <- back(w, v), of the page
            before
    want[v] <- the lists that w has now
            for the first three arguments
            of v
    if v is a Select1 and own[v] is not
            empty:
        second[its argument] <- own[v]
```

The two lists are taken once the rule for v is done, so what v has just asked for is in `want[v]`, and is the first there. `starts` and the registers of phis are known for a block that was walked over before, at the way back of a loop, and for b itself. "The register of an argument" is the one that the value itself was made in, not one that a copy of it is in.

`w` ends as it is at the top of the block, and its set `avoid` is used for the whole of it. So a register that the last value of the block wants is avoided from the start, unless something in between overwrites it.

## Taking and giving registers

Everything below is done with two operations. **Freeing** a register takes it from its value: `held` and `regs` forget it. **Putting** (v, c) into a register that is free makes `held` and `regs` say so, and c gets that register for good.

### When no register is free

`choose(set)` picks a register of a set, and empties it if it must.

```pseudo | choose(set)
take away from set what is not open and
        what is pinned
if set is empty: an error of the compiler
if some of set are free:
    r <- the lowest of these
    touched gets r
    return r
r <- the one of set whose value has the
        farthest next use, and of several
        the lowest
old, c <- held[r]
room <- those of kind(old) that are free,
        not busy, and not r
if room is not empty, and old is not made
        again, and only r holds old:
    r2 <- the lowest of room
    c2 <- a new Copy of c, at the end of
            the block as it is so far
    note c2 as a copy made in case
    put (old, c2) into r2
    touched gets r
if r is not in touched:
    strike r from the start of the block
free r
touched gets r
return r
```

The set may have no free register while others are free, because an operation wants one register and no other. Then the value moves over to one of these. The allocator does not know whether that is of any use: the value may lose its new register before it is needed. So the copy is **made in case**: it is noted in a list of such copies, and [taken out at the end](edges.md#copies-that-nothing-needs) if nothing came to use it.

If all are in use the value just loses its register. No store is made here. If the value is needed again it will be loaded, and only then is it clear that it has to be stored, and [where](edges.md#where-a-spill-goes).

To **strike** r from the start of the block is for blocks with several ways in. The value in r came in from the block before, and is now thrown out without having been used. No way into the block has to bring it there, so r is taken out of `starts` when the block is done.

### Bringing a value into a register

`bring(v, set, pin)` gives the c that stands for v in a register of the set. With `pin` the register is pinned too.

```pseudo | bring(v, set, pin)
at <- the registers of set that hold v
if at is not empty:
    r <- SP if it is among them, else the
            lowest
    if r is not open: return v
    touched gets r
    if pin: pinned gets r
    return the c of held[r]
r <- choose(set)
if v is in some register:
    if one of these is not open:
        from <- v
    else:
        r2 <- the lowest of them
        from <- the c of held[r2]
        touched gets r2
    c <- a new Copy of from
else if v is made again:
    c <- a new value with the operation,
            aux, auxInt and arguments of v
else:
    c <- a new LoadReg of the spill of v
put (v, c) into r
if pin: pinned gets r
return c
```

New values go to the end of the block as it is so far, so they stand before the value that they are for. A `LoadReg` needs the spill of v. If there is none yet, a `StoreReg` is made that is in no block and has no argument, and in either case the block that loads is [noted](edges.md#where-a-spill-goes).

With [vectors on amd64](before.md#which-registers-are-given-out) the register r may be of another sort than the one that a load or a value made again can go to: a K register, where a load needs one for integers. Then a second register is chosen from the sort that is needed, the value is put there, and what goes into r is a `Copy` of it.

### When a register becomes free

After a value v at the place i has its arguments, its uses are past. Both boxes are gone through then: the second, `drop`, is about v itself.

```pseudo | The uses of v at place i are past.
for each argument a that needs a register:
    take the first from uses[a]
    if uses[a] is empty, or a is not fixed
            and its next use is after
            nextCall[i]:
        free all registers of a
drop v
```

```pseudo | drop v: free its registers, if it is not needed before the next call.
call <- nextCall[i]
if v is a call: call <- nextCall[i + 1],
        or none if v is the last of the
        block
if uses[v] is empty, or v is not fixed and
        its next use is after call:
    free all registers of v
```

"After" is strict. A use by the call itself is at the place of the call, and the register has to last until then. A value that is needed only later is given up here, and not at the call: from now on its register is of no use to it.

A [fixed value](before.md#what-the-allocator-keeps) keeps its copies over a call by this rule, and the call then takes them. "All registers" of it are those that hold copies of it: its own register is never freed. `drop v` is for a value that nothing uses, or nothing before a call, such as the result of a function that is kept over the next call.

## Values that are not like others

These are asked for in this order, and end the work on the value. In each case the value goes to the end of the block, unless it is said otherwise, and then its uses are past.

| Value | What is done |
| --- | --- |
| an operation with `fixedReg` | it is put into its own register: `SP`, `SB`, `ZERO`, or for `Zero128` X15 |
| `Select0`, `Select1`, `SelectN` | the value that it takes from already has a register for each result. If it needs one, it is put into the register of its result |
| `GetG` | it is put into `g`, which is freed first if something has it |
| `Arg` | a parameter that the caller has put on the stack: it is its own spill, and has no register. Who needs it loads it |
| `KeepAlive a, m` | see below |
| no inputs and no outputs in its entry | the registers that it overwrites are freed |
| a value that is [made again](before.md#values-that-are-made-again) | it is not put into the block |

`KeepAlive` says that a pointer has to be seen by the [[garbage collector]] up to this point, though nothing reads it any more. It makes no instruction.

```pseudo | x = KeepAlive a, m.
the uses of x are past
if a is in no register, and is not made
        again:
    the first argument of x <- the spill
            of a, noted for this block
else if a is made again, and its aux is a
        variable of this function:
    x <- a VarLive with that aux and the
            argument m
else:
    x <- a Copy of m
x goes to the end of the block
```

The first case keeps the slot on the stack alive up to here. In the second the pointer is to a place in the frame, and it is this that has to live. In the third the pointer is in a register, or is a constant, and `Copy` of memory does nothing.

## An ordinary value

For all others there are nine steps. Between them `pinned` has the registers that the arguments are in.

1. [Arguments that are where they must be](#the-arguments), and those that must be in one register that is free.
2. The other arguments.
3. If the result takes the place of the first argument, [the argument is saved](#when-the-first-argument-is-overwritten).
4. With `clobbersArg0` or `clobbersArg1`: these arguments are saved too.
5. With `needIntTemp`: a register to work in.
6. The registers of the arguments of step 4 are freed, for the operation changes them. Then, if it has no `resultNotInArgs`: busy becomes what is pinned, nothing is pinned any more, and the uses are past.
7. The registers that the value overwrites are freed, and become busy.
8. [A register for each result](#the-results).
9. With `resultNotInArgs`: nothing is pinned any more, and the uses are past. Busy becomes empty. The arguments are replaced, the value goes to the end of the block, and is dropped if it is not needed.

That the uses are past in step 6, before the results get registers, is why a result can have the register of an argument: the last use of the argument has just freed it. An operation whose instructions write the result before they have read everything must not have that, and keeps its arguments pinned until step 9.

### The arguments

The inputs of an entry are listed with [the most constrained one first](../ref/ops.md#the-flags-of-an-operation): the one with the fewest registers, and of two with as many the one that is the earlier argument. For a call, the arguments in registers come first, in their order, and then those of its entry, which are the function's address or its closure.

An argument that needs no register stays as it is. The others are brought in three rounds.

```pseudo | The arguments of a value x.
for each input i in the order of the
        entry:
    if i may be in one register only, and
            its value is there:
        bring it, pinned

repeat:
    again <- no
    for each input i not brought yet:
        if i may be in one register r
                only, and r is free:
            a <- its value
            bring a, pinned
            if all registers of a, with r,
                    are among those x
                    overwrites, or x is
                    the last to use a:
                free those of a but r and
                        the pinned ones
                again <- yes
until again is no

for each input i not brought yet:
    a <- its value; set <- where i may be
    if no register of set holds a:
        take away what is not open or
                pinned
        if i is argument 0, 1 or 2, and a
                register of want[x] for it
                is free and in set:
            set <- the first such register
        if set has any not in avoid:
            take away those in avoid
    if SP is in set and holds a:
        set <- SP
    bring a from set, pinned
```

`again` is looked at only when a round is over: the inputs behind the one that set it still have their turn in that round. The three arguments that have wishes are the first three of x, not the first three of the entry.

The first two rounds are for calls. If the arguments of a call were brought in their order, one could be put where the next one is, throw it out, and that one the one after it. Those that are right are pinned first. Then those whose register is free: moving them may free the register that another waits for, so the round is repeated.

A use by the same value at two places counts as one here: x is **the last to use** a if all distances in `uses[a]` are the same. It has not been taken off yet.

### When the first argument is overwritten

{{dump ssa both regalloc on linux/amd64 in running/regalloc.gl :: v16 = | ADDSD | An addition of amd64 has two operands and writes the sum over the first.}}

Most instructions of amd64 write their result over their first operand, and some of arm64 do. Such an operation has `resultInArg0`. Its argument is lost, and if it is needed later it had better be somewhere else too. These questions are asked in order, and the first that is answered with yes ends the search. `a` and `b` are the first two arguments, and *exchange* means that the two change places, which is asked only of an operation with `commutative`.

1. Is x the last to use `a`? Nothing to do.
2. Exchange possible, and x the last to use `b`? Exchange.
3. Is `a` made again? Nothing to do.
4. Exchange possible, and `b` made again? Exchange.
5. Is `a` in two registers or more? Nothing to do.
6. Exchange possible, and `b` in two or more? Exchange.
7. `room` is `kind(a)`, if free. Is it empty? Nothing to do: whoever needs `a` later will have to load it.
8. Is a register of `own[x]` in `room` and in `result`? Bring `a` into the first such one, and use this c as the argument.
9. Is a register of `want[x]` for `a` in `room`? Bring `a` into the first such one, as a copy made in case. The argument stays the old one.
10. Exchange possible, and a register of `want[x]` for `b` in `room`? Bring `b` there, as a copy made in case, and exchange.
11. Else `room` loses what is in `avoid`, if something is left then. Bring `a` into the lowest, as a copy made in case. The argument becomes the new copy if two things hold: the new register is in `result`, and the old one is in `want[x]` for `a`. Then `a` stays where it is wanted, and the copy is overwritten. In all other cases the argument stays the old one.

`result` is the set of the first result *in the order of the entry*. An operation such as `ADDQconstflags`, which also gives flags, lists the flags first, and they have no register. So for these the set is empty: question 8 is never answered with yes, and in 11 the argument stays the old one. Nothing would be wrong with the set of the other result. It would save a move now and then.

All of these are brought pinned. In 8 the copy is what the instruction overwrites. In 9 to 11 it is what is left when the old one is overwritten.

**Arguments that are changed.** A few operations count in the registers of their arguments: the loops that clear or copy memory. Each such argument is saved, the first before the second, if x is not the last to use it, it is not made again, it is in one register only, and `kind` of it has a free one. It is brought into the lowest free one, pinned, as a copy made in case. The argument stays the old one.

**A register to work in.** The set is all open registers for integers, without those that a result has to be in, if that is one register only. If some of it is neither in `avoid` nor pinned, it loses `avoid`. Then `choose(set)`. The register is pinned and busy, and it is noted with the value as its temporary. No result may have it.

### The results

The results are listed like the inputs, the one with the fewest registers first. A result that is in no register, such as flags or memory, is passed over.

```pseudo | A register for the result number o of x.
set <- where o may be, if open and not
        given to another result nor the
        temporary
if x has resultInArg0 and o is 0:
    r0 <- the register of the first
            argument
    r1 <- that of the second, if
            commutative
    if own[x] has r0 or r1, in set and
            free:
        set <- the first such one
        if it is r1: exchange the
                arguments
    else:
        set <- r0
wish <- own[x] if o is 0, second[x] if o
        is 1, else empty
if a register of wish is in set and free:
    set <- the first such one
if some of set is free, not pinned and not
        in avoid:
    take away those in avoid
r <- choose(set)
busy gets r
```

If x has one result it is put into r. If it has several, the list of their registers is noted with x, and each is put when its `Select` comes. Nothing can get into these registers before, because the [[scheduler => 4.19]] puts the `Select`s directly after x.

`Zero` registers and other fixed ones are never open, so no result is given one.

## When registers run out

{{regalloc norm on linux/amd64 in running/regalloc.gl :: b1 v27 v40 | A function with more values than amd64 has registers. It starts with nine parameters and computes seven products.}}

At `v27` the last free register, R15, is taken for a copy of `v42`, because the product takes the place of its first argument. From then on all thirteen are in use.

`v29` needs `v45` in the register that it overwrites, and `v45` is needed again. By question 7 there is no room for a copy, so `v45` is lost. The same happens to `v39` and `v34`.

At `v35` it is needed. It has to be loaded, and some value must go: `v28`, whose use is at the very end. The free registers that appear from `v37` on are those of products that are used up.

## How a block ends

1. **The controls** are brought in, in order, each from `kind` of it, and not pinned. Then for each the first of its `uses` is taken off, and if none is left its registers are freed. The question about the next call is not asked here.
2. If the block has one way out, whatever is in the register `g` is freed: no block with several ways in may begin with something there, for no value can be loaded into it on the other ways. Then [the loop is prepared](#before-a-loop), if one follows.
3. `ends` of the block is noted: all registers in use, in their order, with their (v, c).
4. For each value in the list of live values, in its order: if it is in no register and not made again, it is in memory, or has to be. Its spill is made if there is none, this block is noted as one that loads it, and the spill is added to `stored`.
5. The lists of uses are emptied. Of `starts` of this block, the registers that were struck are taken out.

### Before a loop

What a loop needs is loaded best once, before it, and not in it on each turn. A block that leads only to the head of a loop, and stands before it, is where that can be done. (A loop of one block that never ends leads only to itself. It is treated as if it stood before itself.) If every way round the loop has a call, nothing is prepared, since the registers will not last for one turn.

```pseudo | Is there a way round the loop with the head h that has no call?
visit <- h
seen <- empty
until visit is empty:
    take a block b out of visit
    if a value of b is a call: go on with
            the next
    for each way out of b, to a block s:
        if s is h: the answer is yes
        if s is in the loop and not in
                seen:
            put s into seen and visit
the answer is no
```

A call in the head itself is on every way, so then the answer is no.

```pseudo | Before the head of a loop. The list of live values has the nearest use first.
soon <- the registers of all live values
        with a distance below 100
for v, far in the list of live values, if
        far is below 100:
    if v is an argument of a phi of the
            head, for this way:
        if v is in a register of kind(v):
            go on with the next
    else if v is in any register, or is
            made again:
        go on with the next
    set <- kind(v), without soon
    if set is empty: go on with the next
    if a register of w for v is in set:
        set <- the first such one
    if some of set is not in avoid:
        take away those in avoid
    bring v from set, not pinned
    soon gets the registers of v
```

`w` and `avoid` are still those of [the wishes in this block](#wishes-in-the-block). A phi's argument has to be in a register that the phi can have, so a constant is made here, and the register that is always 0 is copied into another. In `main` this puts `v4` and `v10`, the starts of the sum and the counter, into F1 and R1 at the end of `b2`. The constant 3.14, `v64`, is needed soon as well. But it is made again wherever it is used, so it is left out.

A value that is used only after 100 or more is needed behind the loop, or behind a call. Nothing is thrown out for it, and it may be thrown out itself.

## Why the farthest

If a value has to leave, each choice costs a load later, at the next use of that value. The later it is, the more other values can use the register in between. For a straight piece of code it can be proved that no other rule needs fewer loads. The proof is that of the best way to choose which page of memory to drop, by Bélády.

It is not proved for a whole function, and other things would count too: that a value has been stored already, or stands in two registers. The allocator looks at neither. On arm64 it hardly matters. With thirty registers a value is seldom thrown out for lack of room, and most of the loads are after calls.
