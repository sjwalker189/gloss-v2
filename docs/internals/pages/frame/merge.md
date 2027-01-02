title: Variables that share a place
tab: Shared variables
chapter: 4.21
place: 2
need: Optional. Without this page a program is right, and some frames are larger.
search: How the Gloss compiler lets large variables on the stack share a place if they are never needed at the same time. It has pseudocode for which variables may, which instructions touch a variable directly or by its address, from which instruction to which each is needed, and who shares with whom.

{{dump ssa either regalloc in running/frame.gl :: b6: :: v102 | v72 = VarDef, {.autotmp_11} | The start of one arm of `either`. `VarDef` says that nothing in the variable is needed before this point.}}

[The page before](slots.md) lets *values* share a slot. A list of 96 bytes is no value. It is a variable in memory, and the instructions store into it piece by piece. Such variables are few, but large.

{{code docs/internals/running/frame.gl small}}

{{code docs/internals/running/frame.gl either}}

`longest` gives the largest area among the four shapes. `large` is like `small`, with other shapes. Both are inlined into `either`. A literal is first put together in a variable of its own, `.autotmp_10` and `.autotmp_11`, and then copied into `a` and `b`. Only one arm of the `if` runs, so one place does for the first two:

{{dump asm either in running/frame.gl :: MOVD $main..autotmp_10 | e1 63 03 91 | In the first arm: the address of `.autotmp_10`, to clear the variable.}}

{{dump asm either in running/frame.gl :: MOVD $main..autotmp_11 | e1 63 03 91 | In the second arm, that of `.autotmp_11`. The bytes are the same, so the address is.}}

This is done between the two halves of the second step, when the unused variables are known and before any variable has an offset. The other two, `a` and `b`, would fit as well. But the program takes their addresses, and nobody knows for how long somebody keeps one.

## Who may

```pseudo | The whole. In the end `x.sharedWith` names the variable in whose place x lies.
shareVars():
    l <- [x for x in fn.vars
        if mayShare(x)]
    l <- notAlone(sortBy(l, "larger"))
    findUses()
    l <- [x for x in l if not x.lost]
    findSpans(l)
    for run in runsOf(l):
        shareRun(run)

mayShare(x):
    return x.class = "auto" and
        x.used and x.type.size > 24 and
        not x.addrtaken and
        not x.unmergeable and
        not x.deferslot
```

- **More than 24 bytes.** What is smaller is hardly ever in memory: it is [handled as values](../build/state.md), and these share already.
- **No address in the program.** With `addrtaken` a pointer to the variable may be anywhere.
- The two other marks are for variables that the runtime reads, at times that the function does not show.

With `-N` none of this runs, and with the setting `-d=mergelocals=0` neither.

```pseudo | The order. The one that comes first will lend its place.
larger(a, b):
    s <- a.type
    t <- b.type
    if s.pointers /= t.pointers:
        return s.pointers
    if s.align /= t.align:
        return s.align > t.align
    if s.size /= t.size:
        return s.size > t.size
    if a.name /= b.name:
        return compare(a.name,
            b.name) < 0
    return compare(placeText(a),
        placeText(b)) < 0

placeText(x):
    return "{" + text(x.pos.file) + " "
        + text(x.pos.place) + "}"
```

Whoever lends must be good enough for all that follow: with pointers if one of them has, for the collector looks only at [the top of the frame](slots.md#the-order-in-the-frame); aligned as well as they are; and as large. The name and the position are there so that the order is always the same. The position is compared as a *text*, `{` file, blank, place `}`. So 1000 comes before 999, and 999 before 99, for `}` comes behind all digits. This matters only for two variables of one name.

```pseudo | A new run begins where the size grows. Only within a run can variables share.
runsOf(l):
    runs <- []
    size <- 0
    for x in l:
        if x.type.size > size:
            append [] to runs
        append x to runs[len(runs) - 1]
        size <- x.type.size
    return runs

notAlone(l):
    out <- []
    for run in runsOf(l):
        if len(run) > 1:
            out <- out + run
    return out
```

Along the sorted list the size falls, until the pointers end or the alignment gets smaller. There it may grow again. With each such step begins a new **run**. In a run every variable fits into those before it. One that is alone in its run is dropped at once.

## Who touches a variable

To know when a variable is needed, one has to know which instructions read or write it. Many name it. Others have only its address, which an instruction before them has made: arm64 has none that clears 96 bytes of a variable by name. For three facts the [table of operations](../rulesch/table.md) is asked. `fn.facts` has the list of them for each operation:

{{check frame-facts}}
| Fact | In the table | Meaning |
| --- | --- | --- |
| `address` | `symEffect=addr` | it makes the address of the variable that it names |
| `throughArg0` | `addrSinkArg0` | it uses its argument 0 as an address, and the address goes no further |
| `throughArg1` | `addrSinkArg1` | the same for argument 1 |

```pseudo | `touched(v)` is the variable that v names itself, or `none`. The three operations of the allocator name it by a home.
has(v, fact):
    return fact in fn.facts[v.op]

touched(v):
    if v.op in ["LoadReg", "KeepAlive"]:
        return onStack(v.args[0])
    if v.op = "StoreReg":
        return onStack(v)
    return v.aux

onStack(v):
    return v.home.var
```

A store by name does not only touch: `VarDef` names a variable too, and says that its content is gone. The next step takes care of it.

Now each address is followed. A value **holds** a variable if it is, or may be, an address in it.

```pseudo | `v.through` becomes the list of the variables that v touches by an address. A variable whose address cannot be followed is `lost`.
findUses():
    countUses()
    for b in fn.blocks:
        for v in b.values:
            v.through <- []
        for v in b.values:
            if has(v, "address") and
                    v.uses > 0:
                v.holds <- touched(v)
                v.left <- v.uses
            n <- len(v.args)
            for i in upto(0, n - 1):
                a <- v.args[i]
                if a.holds /= none:
                    passOn(v, i)
        for v in b.values:
            if v.holds /= none:
                v.holds.lost <- true

passOn(v, i):
    a <- v.args[i]
    if not has(v, "throughArg"
            + text(i)):
        if v.holds /= none:
            return
        v.holds <- a.holds
        v.left <- v.uses
    append a.holds to v.through
    a.left <- a.left - 1
    if a.left = 0:
        a.holds <- none

countUses():
    for b in fn.blocks:
        for v in b.values:
            v.uses <- 0
    for b in fn.blocks:
        for v in b.values:
            for a in v.args:
                a.uses <- a.uses + 1
        for c in b.controls:
            c.uses <- c.uses + 1
```

1. Only within one block is an address followed. `v.left` counts how many uses of the holder are still to come. At 0 it holds nothing any more.
2. If v takes a holder as an argument, it touches the variable. If the table says that the address goes no further, that is all. Else v may *be* an address in the variable, for example the sum of it and 8, and holds the variable from there on, with its own uses to be counted.
3. What still holds something at the end of the block has a use in another block, or as a control, or in a value that this step has not met. Then the variable is `lost`: it shares with nobody.

A value has one `holds`. If it gets a second address, as a call may that is given two, or a phi, this one is not followed: the use is not counted, the count never comes to 0, and the variable is lost. Little is lost by that, for a variable whose address goes into a call has `addrtaken` as a rule.

In `either` it is short. In `b5`, `v87` is the address of `.autotmp_10` and has two uses: `v15` clears the variable, and `v63` copies it. Both give back only memory. So the last use of `.autotmp_10` is `v63`.

## From where to where

The instructions of the function are numbered in the order of the blocks, from 0. A **span** `[from, to]` says that a variable is needed from number `from` on, up to but without `to`. A variable has several spans if it is needed again later, or in blocks that do not stand side by side.

```pseudo | What is needed at the start and the end of each block, and then the spans.
findSpans(l):
    for b in fn.blocks:
        b.inLive <- []
        b.outLive <- []
    changed <- true
    while changed:
        changed <- false
        n <- len(fn.blocks)
        for k in downto(n - 1, 0):
            if flowBack(fn.blocks[k], l):
                changed <- true
    for x in l:
        x.spans <- []
        first <- 0
        for b in fn.blocks:
            spansIn(x, b, first)
            first <- first
                + len(b.values)

flowBack(b, l):
    live <- []
    for e in b.succs:
        for x in e.block.inLive:
            if not x in live:
                live <- live + [x]
    b.outLive <- live
    n <- len(b.values)
    for i in downto(n - 1, 0):
        v <- b.values[i]
        x <- touched(v)
        if x in l:
            if v.op = "VarDef":
                live <- [y for y in live
                    if y /= x]
            else if not x in live:
                live <- live + [x]
    grew <- len(live) > len(b.inLive)
    b.inLive <- live
    return grew
```

```pseudo | The spans of x in the block b. `first` is the number of b's first instruction.
spansIn(x, b, first):
    live <- x in b.outLive
    end <- first + len(b.values)
    n <- len(b.values)
    for i in downto(n - 1, 0):
        v <- b.values[i]
        if v.op = "VarDef" and v.aux = x:
            if live:
                append [first + i + 1,
                    end] to x.spans
            live <- false
        else if not live and
                (touched(v) = x or
                x in v.through):
            live <- true
            end <- first + i + 1
    if live:
        append [first, end] to x.spans
```

- A variable is needed before each instruction that touches it, up to the last `VarDef` above. A **store** counts like a load. For [the collector's tables => 5.3]] it does not: whoever stores into a variable that is never read again does not need it. But the store happens, and would overwrite whoever has the place now.
- The span begins *behind* the `VarDef` and ends behind the last instruction that touches the variable. So the one can end where the other begins.
- `flowBack` goes over the blocks until no list grows. It looks at the instructions that name the variable. What touches it by an address needs no mention there: the address was made in the same block, by an instruction that names it.
- The spans of blocks are not joined, though they may touch. For the next step it makes no difference.

It is taken for granted that each life begins with a `VarDef`. [The builder](../build/stores.md) writes one before a variable is stored whole. If there were none, the variable would be needed from the start of the function on, and share with fewer.

## Who shares with whom

```pseudo | The first of a run lends its place to all that fit. Then the first of the rest does.
shareRun(run):
    left <- run
    while len(left) > 1:
        lead <- left[0]
        group <- [lead]
        spans <- lead.spans
        rest <- []
        for x in left[1:]:
            if overlap(spans, x.spans):
                append x to rest
            else:
                x.sharedWith <- lead
                append x to group
                spans <- spans + x.spans
        if len(group) > 1:
            append group to fn.shares
        left <- rest

overlap(a, b):
    return any(any(s[0] < t[1] and
        t[0] < s[1] for t in b)
        for s in a)
```

Each variable is held against the spans of the *whole* group, not of the first only: two followers may not overlap either. This is not the best that could be done, for that is a hard problem. But the largest places come first.

```pseudo | The order of a group in the list of variables, behind the one that lends.
byName(a, b):
    return compare(a.name, b.name) < 0
```

`givePlaces` on [the page before](slots.md#the-order-in-the-frame) gives the group one offset. The followers stand directly behind the lender in `fn.vars`, by their names, those of one name in the order of the group.

```layout 304 | `either` on arm64, from `SP + 8` up. `.autotmp_10` and `.autotmp_11` lie at the same place. Without this page the frame would have 400 bytes.
8 for calls
8 - : the sum is rounded to 16
96 b : offset -288
96 a : offset -192
96 *.autotmp_10 : offset -96, and `.autotmp_11` too
```

## What it is worth

Of the 37,822 functions of the library, the runtime and the compiler, 669 had such a group on 31 December 2026, for arm64. In them 2,676 variables lay in the place of another, and 272,720 bytes were saved, where all variables of all functions had 2,106,744. For amd64 it was 613 functions of 37,838. This is little on average and much for a few: a function that has many literals in the arms of one `match`, of which only one runs.

## How to test your own

The compiler says what it has saved:

```run
GLOSS_OS=linux GLOSS_ARCH=arm64 gloss build \
  -gcflags=-d=mergelocalstrace=1 -o prog \
  "$ROOT/docs/internals/running/frame.gl" 2>&1 |
  grep saved
```

```output
either: 96 bytes of stack space saved via stack slot merging (96 nonpointer 0 pointer)
```

With 2 in place of 1 it prints the variables that may share, their spans and the groups.

- **The rule.** Go forward through the function, and note for each place which variable was begun there last, by its `VarDef`. No instruction may touch another variable of the group, by its name or by an address, on any way.
- **Compare** which variables have one offset, as [on the page before](slots.md#how-to-test-your-own). The check of this site does this with the same functions. In two cases the compiler does otherwise than these steps, and none of those functions has them. If a `VarDef` is the last instruction of its block, the compiler does not see that a span begins there: it takes the variable as needed before it, up to the span before, and shares less. If a value gets two addresses, and one is of a variable that may not share anyway, the compiler follows the other one, and shares more.
- **If a program breaks**, `-d=mergelocals=0` shows whether this step is at fault, and [`mergelocalshash`](../backend/search.md) finds the variable.
