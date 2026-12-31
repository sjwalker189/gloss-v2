title: Stack slots and the frame
tab: Stack slots
chapter: 4.21
place: 1
need: Required. A first version may be much shorter: [see the end](#what-can-wait).
search: How the Gloss compiler gives places on the stack, after the registers have been given out. It has pseudocode for which spilled values may share a slot, for the order of the variables in the frame and their offsets, and for the size of the frame, and says at which address each is on arm64 and amd64.

{{dump ssa price regalloc in running/frame.gl :: b1: :: v38 | : .autotmp_10[float64], : .autotmp_11[float64], : a[float64] | The start of `price` when all values have places. A `StoreReg` puts a value on the stack, and behind the colon stands where. `v36` and `v38` are at the same place.}}

[[The register allocator => 4.20]] has decided *which* values go to the stack. It has not said where. This page gives each of them a [[stack slot]], gives each variable that has to be in memory an offset, and adds up the size of the [[frame]]. After that the function is ready to be [[made into instructions => 5.1]].

This is the function in the figure:

{{code docs/internals/running/frame.gl price}}

A call overwrites all registers, so what is needed after one waits on the stack: `p.x`, `p.y`, `n` and two results of `area`. The frame should be small. A task begins with a small stack, a deep recursion has thousands of frames, and the collector goes through each frame that has pointers in it. So two values share a slot if they are never needed at the same time. `p.x` is read for the last time before the second call, and the second result is stored behind that call. One slot does for both:

```timeline | The three slots of `price`. A slot is in use from the store to the last load.
lanes .autotmp_10 | .autotmp_11 | a
before the 1st call | holds `p.x` | holds `p.y` | |
behind it | " | " | holds the 1st result
before the 2nd call | is read | " | "
behind it | *holds the 2nd result | " | "
before the 3rd call | " | is read | "
the sum | is read | | is read
```

The work is done in two steps, and other passes run between them:

1. **Slots**, right after the registers and in the same pass. Each value that is on the stack gets a variable, and an offset in it. This may make new variables.
2. **The frame**, after the last pass. Each variable gets its offset from the top of the frame. Only now is it known which variables are left.

## What comes in

{{check frame-state}}
| Record | Fields | What they hold |
| --- | --- | --- |
| `fn` | `blocks`, `vars` | the blocks in their final order, the entry first; the variables, which are parameters, results and all others, in the order in which they were made |
| | `names` | which values a variable has had: a list of places, each with its `values`. A [dump](../ssa/dump.md) shows it in the lines `name`, in the same order |
| | `optimize`, `machine` | false with `-N`; `arm64` or `amd64` |
| | `facts` | for each operation a list of words. Only [the next page](merge.md#who-touches-a-variable) asks for them |
| a block | `id`, `kind`, `values`, `controls`, `preds`, `succs` | as in [every function](../ssa/values.md). The values are in their final order, the phis first |
| | `stored` | the spills that count as used at its end: see below |
| an edge | `block`, `index` | the block at the other end, and which of that block's edges it is |
| a value | `id`, `op`, `type`, `pos`, `auxInt`, `args`, `block` | as in every function |
| | `aux`, `auxOff` | the variable that the value names, or `none`; and the offset, if it names a part of one |
| | `home` | its place: a register, a place on the stack, or `none` |
| a place | `var`, `off`, `type` | a variable, an offset in it, and the type of what is there |
| | `values` | only in `fn.names` |
| a type | `kind`, `size`, `align`, `pointers`, `name` | the kind is `memory`, `void` or `flags` for what has no bytes to keep, and another word for all else. `pointers`: there is a pointer in it |
| a variable | `id`, `name`, `class`, `type`, `offset`, `pos` | the class is `param`, `result`, or `auto` for one of the function's own. The `offset` of a parameter or a result is [given by the convention](../ssa/calls.md); that of a `deferslot` is its number; any other is 0 |
| | `inregs`, `addrtaken`, `unmergeable`, `deferslot`, `zeroed` | marks: a result that is returned in registers; [three that the builder sets](../build/state.md#marks-for-later); one that the function clears at its start, for the collector may look at it before anything is stored there |
| a position | `file`, `place` | two numbers |

In the steps `Slot(...)` makes a place and `Var(...)` a variable. Values, types and variables are equal if they are the same one. The compiler has one record for each type, so this holds for types too.

`stored` comes from the register allocator, which [makes that list](../regalloc/edges.md#places-on-the-stack) for each block. It will put loads on the edges between blocks, and they do not exist yet. The list stands for them.

The check of this site runs the pseudocode of these two pages. Its [notation](../build/state.md#the-steps-are-a-program) is that of the builder's pages, with two more functions:

| Function | What it gives |
| --- | --- |
| `sortBy(l, "p")` | the list `l` sorted: a stands before b if `p(a, b)`. If neither `p(a, b)` nor `p(b, a)`, they keep their order |
| `compare(a, b)` | compares two texts byte by byte: below 0 if a comes first, 0 if they are equal, above 0 if b comes first. A text comes before a longer one that begins with it |

## Which values need a slot

```pseudo | The first step. In the end every value that has bytes has a home.
slots():
    for b in fn.blocks:
        for v in b.values:
            v.needs <- needsPlace(v)
            v.clashes <- []
            if v.op = "StoreReg":
                v.args[0].spill <- v
    findLive()
    findClashes()
    nameValues()
    for b in fn.blocks:
        for v in b.values:
            if v.op = "Arg":
                v.home <- Slot(var: v.aux,
                    off: v.auxInt,
                    type: v.type)
            else if v.needs:
                v.home <- placeFor(v)

needsPlace(v):
    return v.home = none and
        not v.type.kind in ["memory",
            "void", "flags"]
```

- A value **needs** a slot if the allocator has left it without a home, and it has bytes. Nearly always it is a `StoreReg`. The others are phis whose arguments are on the stack, so that the phi may as well be there itself, and `Arg`.
- An `Arg` is a parameter that came on the stack, or a part of one. It is there already. Nothing has to be chosen.
- `v.args[0].spill <- v` leads from a value to its spill. The phis below ask for it.

The values are gone through in the order of the blocks, and the first gets the first slot. So the same function has the same frame each time it is compiled.

## What is needed at the same time

Two values **clash** if one is made while the other is still needed. The search is like the one that the [register allocator begins with](../regalloc/before.md), and simpler. How far away a use is does not matter here, only whether there is one.

```pseudo | `b.live` becomes the list of the values that are needed behind the end of b. `x.block` is the block in which x is made.
findLive():
    for b in fn.blocks:
        b.live <- []
    for b in fn.blocks:
        for x in b.stored:
            liveAfter(x, b)
        for v in b.values:
            n <- len(v.args)
            for i in upto(0, n - 1):
                a <- v.args[i]
                if v.op /= "Phi":
                    if a.needs:
                        liveInto(a, b)
                else:
                    p <- b.preds[i].block
                    if a.needs:
                        liveAfter(a, p)
                    if a.spill /= none:
                        liveAfter(a.spill,
                            p)

liveAfter(x, b):
    if not x in b.live:
        append x to b.live
        liveInto(x, b)

liveInto(x, b):
    todo <- [b]
    while len(todo) > 0:
        c <- todo[len(todo) - 1]
        todo <- todo[:len(todo) - 1]
        if c /= x.block:
            for e in c.preds:
                p <- e.block
                if not x in p.live:
                    append x to p.live
                    append p to todo
```

`liveInto` begins at a use and goes backwards along the edges, until it comes to the block where the value is made. If a block has the value on its list already, the way was gone before. So each block is entered once for each value. This is quicker than to go over the whole function until nothing changes, for there are few such values, and most of them live in few blocks.

The argument of a **phi** is needed at the end of the block that its edge comes from, and not in the phi's own block. If that argument is in a register, but has a spill, the spill counts as needed there as well: the moves on this edge may load it.

```pseudo | Each block from its end to its start, with the list of what is needed.
findClashes():
    for b in fn.blocks:
        live <- b.live
        n <- len(b.values)
        for i in downto(n - 1, 0):
            v <- b.values[i]
            if v.needs:
                live <- [x for x in live
                    if x /= v]
                for x in live:
                    append x to v.clashes
                    append v to x.clashes
            for a in v.args:
                if a.needs and
                        not a in live:
                    live <- live + [a]
```

At each value the list is what is needed *behind* it. The value itself is taken out, and clashes with all others that are on it. Then its arguments are added, since they are needed before it. So a value does not clash with an argument that it is the last to use, and a phi on the stack may lie where one of its arguments lies.

Phis happen all at once, and here they are gone through one by one. It comes to the same, as long as each phi is used: then all of them are on the list when the last one is met. An unused phi on the stack would be missed, and another could get its place while it is written. No pass has left one: of the 330 phis on the stack in the library, the runtime and the compiler, for both machines, each is used.

Only values of one type can share a slot, as you will see. So the compiler notes a clash only between two of one type, or with an `Arg`. The slots are the same, and there is less to store.

## A place for each

```pseudo | The first variable in `fn.names` that has had the value.
nameValues():
    for n in fn.names:
        for v in n.values:
            if v.name = none and
                    fits(v, n):
                v.name <- n

fits(v, n):
    if v.op in ["ArgIntReg",
            "ArgFloatReg"]:
        return n.var = v.aux and
            n.off = v.auxOff
    return n.var.class /= "param"
```

A value that was the content of a variable `x` should lie in `x`. The debugger looks for `x` there, and a variable that is in memory anyway needs no second place. If a value has been the content of several, the first in the table counts, even if its place turns out to be taken. A parameter is offered only to the value that brings it in its register. Its place is the one that the caller has [left free for this](../ssa/calls.md#the-spill-area), so it costs nothing.

```pseudo | The value's own variable, or a slot of its type, or a new one. `v.type.slots` begins as `none` for each function.
placeFor(v):
    n <- v.name
    if v.op = "StoreReg":
        n <- v.args[0].name
    if n /= none and n.type = v.type
            and not taken(n, v):
        return n
    if v.type.slots = none:
        v.type.slots <- []
    for s in v.type.slots:
        if not taken(s, v):
            return s
    s <- Slot(var: newLocal(v), off: 0,
        type: v.type)
    append s to v.type.slots
    return s

taken(s, v):
    return any(x.home /= none and
        x.home.var = s.var and
        x.home.off = s.off
        for x in v.clashes)

newLocal(v):
    x <- Var(name: ".autotmp_"
            + text(len(fn.vars)),
        class: "auto", type: v.type,
        pos: v.pos, offset: 0,
        inregs: false, addrtaken: false,
        unmergeable: true,
        deferslot: false, zeroed: false)
    append x to fn.vars
    return x
```

1. A spill asks for the variable of the value that it stores. The types have to be equal. A half of a string that is kept has its own entry in `fn.names`, with an offset.
2. If that place is taken, or there is none, the slots made for this type are tried in the order in which they were made.
3. If all are taken, there is a new variable. Its name is `.autotmp_` and the number of variables that there are so far.

A place is **taken** if a value that clashes is there already. Clashes go both ways, so of two values the one that comes later looks at the one that came first.

**Why only slots of the same type?** With another type the size and the alignment would have to fit. More than that, the collector is told for each *variable* [[which of its words are pointers => 5.3]]. If a slot held a number first and a pointer later, this would have to be said anew for each point of the function.

The new variables are `unmergeable`. [The next page](merge.md) lets whole variables share a place, and finds out from the stores and loads when each is needed. It is not needed for these, which have shared already.

**In `price`** the spills are `v33`, `v36`, `v54`, `v25` and `v38`, in this order. `v33` is that of `n` and goes to the parameter. `v36` and `v54` keep the parts of `p`. They clash, so there are two new variables of the type `f64`, numbers 10 and 11, for the function had ten. `v25` keeps the content of `a`, which is free. `v38` was no variable's content, as a sum was made of it at once. It clashes with `v33`, `v54` and `v25`, and `.autotmp_10` has none of these.

## The order in the frame

Passes have run since then, and may have taken the last use of a variable away. So the second step looks through the function again.

```pseudo | The second step. `shareVars` is on the next page and can be left out.
layout():
    markUsed()
    fn.shares <- []
    if fn.optimize:
        shareVars()
    fn.vars <- sortBy(fn.vars, "before")
    givePlaces()
    setFrame()

inFrame(x):
    return x.class = "auto" or
        x.class = "result" and x.inregs

markUsed():
    for x in fn.vars:
        x.used <- x.deferslot
    for b in fn.blocks:
        for v in b.values:
            x <- v.aux
            if x /= none and v.op /=
                    "VarDef":
                x.used <- true
            if x /= none and
                    x.class /= "result":
                x.used <- true
            if v.home /= none and
                    v.home.var /= none:
                v.home.var.used <- true
```

A parameter, and a result that is returned in memory, lie in the frame of the *caller*. All others lie in this one: they are **in the frame**.

A variable is **used** if an operation names it, or a value has its home in it. A `VarDef` says only that the old content is gone. For a result this is no use: if nothing else names it, nothing is stored there. For any other variable it counts. A `deferslot` always stays, for the runtime finds it by its place, and no instruction may name it.

```pseudo | Whether a comes before b. The first question that tells the two apart decides.
before(a, b):
    if inFrame(a) /= inFrame(b):
        return inFrame(b)
    if not inFrame(a):
        return a.offset < b.offset
    s <- a.type
    t <- b.type
    if s.pointers /= t.pointers:
        return s.pointers
    if a.zeroed /= b.zeroed:
        return a.zeroed
    if s.align /= t.align:
        return s.align > t.align
    if a.deferslot /= b.deferslot:
        return a.deferslot
    if a.deferslot:
        return a.offset > b.offset
    return compare(a.name, b.name) < 0
```

What is first in this order lies highest in the frame, next to the caller. Each question has its reason:

- **Pointers first.** The collector has a [[bit for each word => 5.3]] from the top of the frame down to the last pointer. When all variables with pointers lie together, that is a short row, and the numbers below cost nothing.
- **Then what has to be cleared.** One piece of memory is cleared with fewer instructions than several.
- **Then the larger alignment.** If the variables aligned to 8 come before those aligned to 4 and to 1, few bytes are lost between them.
- **Then the closures of deferred calls.** After a panic the runtime runs these calls. It knows only [[where the first of them lies => 8.9]] and goes on from there, number 0 at the lowest address. What comes later in the order lies lower, so the highest number comes first.
- **Then the name.** This means nothing, but the order must not be left to chance. Two variables may have one name, and then keep the order that they had. That is why the sort has to be stable.

```pseudo | Offsets, from the top of the frame down. `fn.pointers` says how many bytes, from the top, the collector looks at.
givePlaces():
    size <- 0
    pointers <- 0
    afterPointer <- false
    order <- []
    fn.unused <- []
    for x in fn.vars:
        if not inFrame(x):
            append x to order
        else if not x.used:
            append x to fn.unused
        else if x.sharedWith = none:
            w <- x.type.size
            if w = 0 and afterPointer:
                w <- 1
            size <- roundUp(size + w,
                x.type.align)
            x.offset <- 0 - size
            afterPointer <-
                x.type.pointers
            if afterPointer:
                pointers <- size
            append x to order
            for y in sharers(x):
                y.offset <- x.offset
                append y to order
    fn.vars <- order
    fn.size <- roundUp(size, 8)
    fn.pointers <- pointers

sharers(x):
    for g in fn.shares:
        if g[0] = x:
            return sortBy(g[1:],
                "byName")
    return []

roundUp(n, align):
    return (n + align - 1) / align
        * align
```

An offset is negative: the highest word is at -8. The size of the variable is added first, and then the sum is rounded, so that the variable *begins* at a multiple of its alignment. A gap is above it.

**A variable without bytes**, an empty struct, gets one byte if the variable before it has pointers. Without that byte the two would have the same address. The collector would take a pointer to the empty struct for one to its neighbour, and go through that variable when it may have no content yet, or an old one.

Unused variables get no place and leave the list. Parameters and results in memory stay, used or not.

## The size

```pseudo | The room for calls, and the sum.
setFrame():
    most <- 0
    for b in fn.blocks:
        for v in b.values:
            if v.op in ["CALLstatic",
                    "CALLclosure",
                    "CALLinter",
                    "CALLtail",
                    "CALLtailinter"]:
                most <- max(most,
                    v.auxInt)
    fn.args <- roundUp(most, 8)
    fn.frame <- fn.args + fn.size
    if fn.machine = "arm64":
        fn.frame <- roundUp(fn.frame, 16)
```

At the bottom of the frame is room for what other functions need from their caller: arguments and results without a register, and the [spill area](../ssa/calls.md#the-spill-area). The call has the number of bytes in `auxInt`. The 24 in the figure at the top are the spill area for a `Shape`, which `area` gets in three registers. Calls do not run at the same time, so the largest of them decides. What the compiler calls for itself at the very end, such as the [[write barrier]], takes nothing on the stack.

`fn.frame` is the size that a function in [[assembly => 5.2]] has behind `TEXT`. The machine's own words are not in it: the address to return to, and the caller's [[frame pointer]]. They are added with [[the prologue => 5.8]]. On arm64 these are 8 bytes, and then 8 or 16 more until the sum is a multiple of 16, because the stack pointer has to be one whenever it is used. Here are both frames of `price`, from the stack pointer up:

```layout 96 down | `price` on arm64. `fn.frame` is 48, and the whole frame has 64 bytes.
8 return address : of `price`, which the prologue stores
24 for calls : `area` may store its three registers here
8 a : offset -24
8 .autotmp_11 : offset -16
8 .autotmp_10 : offset -8. This is the top of `fn.frame`
8 frame pointer : the *caller* has stored one here, right below its own frame
8 return address : of the caller. Its frame begins here, at 64
16 p : its spill area has room for `p`
8 *n : and for `n`: offset 16
```

```layout 88 down | `price` on amd64. `fn.frame` is 48, too.
24 for calls
8 a : offset -24
8 .autotmp_11 : offset -16
8 .autotmp_10 : offset -8
8 frame pointer : of the caller, pushed by the prologue
8 return address : of `price`, pushed by the instruction `CALL`
16 p : the caller's frame begins here, at 64
8 *n : offset 16
```

So the address is, for a variable in the frame and for a parameter:

- on arm64 `SP + 8 + fn.frame + offset`, and `SP + whole + 8 + offset`, where `whole` is the size with the machine's words;
- on amd64 `SP + fn.frame + offset`, and `SP + fn.frame + 16 + offset`. A function that calls nothing and has `fn.frame` 0 stores no frame pointer: then it is 8 and not 16.

{{check frame-places}}
| Variable | Offset | On arm64 | On amd64 |
| --- | --: | --- | --- |
| `.autotmp_10` | -8 | `SP+48` | `SP+40` |
| `.autotmp_11` | -16 | `SP+40` | `SP+32` |
| `a` | -24 | `SP+32` | `SP+24` |
| `n` | 16 | `SP+88` | `SP+80` |

The instructions of `price` have these distances. In a listing you see the offset for arm64 and the distance for amd64:

{{dump asm price in running/frame.gl :: autotmp_10 :: autotmp_11 | -8(SP), -16(SP) | arm64. The text has the offsets, and the bytes the distances 48 and 40.}}

{{dump asm price on linux/amd64 in running/frame.gl :: autotmp_10 :: autotmp_11 | +40(SP), +32(SP) | amd64. The last byte of each is the distance.}}

**Too large.** A frame has less than 1 GB, `1 << 30` bytes, so that every offset fits into 32 bits with a sign. If `fn.size` has that much, or the room that the function's own caller has to keep for it, the program is refused, at the function's name: `stack frame too large (>1GB): 0 MB locals + 1200 MB args`. If only `fn.frame` has, the message goes on: `0 MB locals + 0 MB args + 1200 MB callee`, where the last is `fn.args`. What is left below 1 MB is dropped. Such a frame nearly always comes from a parameter, for a variable of this size is [[on the heap => 3.31]].

## What can wait

A program is right without most of this. For a first version:

1. Give each value that needs a slot a new variable. Leave out the clashes, the names and the search for a slot.
2. Leave out `shareVars`.
3. Sort nothing. Only the closures of deferred calls have to lie side by side.
4. Keep the rounding, the extra byte, and the room for calls.

This costs stack. In the library, the runtime and the compiler, compiled for arm64 on 31 December 2026, 15,709 of 37,822 functions had a value that needed a slot. The 144,937 values were given 123,109 places, so sharing saved every seventh. Nearly one value in five went to the place of a parameter, in the caller's frame. `fn.frame` was 88 bytes on average, with the 9,857 functions counted that have 0.

Time is spent on the clashes. A function of thousands of blocks with thousands of spills has millions of pairs. Two things keep this small: only pairs of one type are noted, and `liveInto` stops where it has been.

## How to test your own

**Look at places.** A dump after the pass `regalloc` shows the home of each value, and the listing of a function shows where its variables are and how large its frame is:

```run
GLOSS_OS=linux GLOSS_ARCH=arm64 gloss build -a \
  -gcflags=-S -o prog main.gl 2>listing.txt
grep '^main\.main STEXT' listing.txt |
  grep -o 'args=.* locals=0x[0-9a-f]*'
grep -o 'main\.[a-z0-9_.]*-[0-9]*(SP)' listing.txt |
  LC_ALL=C sort -u
```

```output
args=0x0 locals=0x78
main..autotmp_14-24(SP)
main..autotmp_14-40(SP)
main..autotmp_14-64(SP)
main..autotmp_21-16(SP)
```

Behind `locals=` stands the size of the whole frame less the 8 bytes for the return address. The listing is of `main` alone, for `area` needs no frame. `.autotmp_14` is the list of the two shapes, and three of its parts are named.

**Hold it to two rules**, which need no compiler to compare with. For each function go backwards over its blocks once more, with a program that shares nothing with yours, and collect what is needed at each point:

1. No two values that are needed at one point have places that overlap. A place is a variable with an offset and a size, or, after the second step, a row of bytes in the frame.
2. Every place is inside the frame, above the room for calls, and at a multiple of its alignment.

**Compare.** The check of this site runs the pseudocode on functions as the compiler had them before each step, and wants the same variables, offsets and sizes. A changed compiler writes these functions down. The check takes all functions of the running programs, of `strconv`, `text` and `fmt`, with `-N` too, and some 120 small ones that were made up, each for one rule: two values that miss each other by one instruction, a phi and its argument, a variable of 0 bytes behind a pointer. On 31 December 2026 the same was done with all of the library, the runtime and the compiler, 37,822 functions for arm64 and 37,838 for amd64. There was no difference.

**Then run programs** whose frames move: in a deep recursion the runtime copies the stack to a larger place, and in a program that makes many small objects the collector reads the frames again and again. [The tests of the runtime](../seams/suites.md#the-library-and-the-runtime) have both. A slot that two values share by mistake shows as a wrong number or a crash, often far from the function.
