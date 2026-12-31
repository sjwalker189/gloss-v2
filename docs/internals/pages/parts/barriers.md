title: Putting write barriers in
tab: Write barriers
chapter: 4.15
place: 1
need: Required as soon as the collector marks while the program runs. A collector that stops the whole program first needs none of it.
search: How the Gloss compiler puts write barriers into a function. Which stores need one, how the memory that a new object begins with is known to be zero, how a run of stores shares one test, what goes into the buffer, copies and clears of whole objects, and what may not be interrupted.

{{flow storeTwoApart writebarrier in running/partsmade.gl | b2 | The blocks of a function with four stores after the pass. `b1` ends with the test. `b2` is there for the collector, and is hardly ever entered. All four stores are in `b3`.}}

The [[garbage collector]] finds the objects that are in use by following pointers, and it does so while the program goes on. The program can hide an object from it: it copies the only pointer to it into an object that the collector is done with, and deletes the pointer where it was. The collector then never sees the object, and frees it. The [[write barrier]] prevents this. While the collector [[marks => marking]], every store of a pointer into the heap also tells it **the pointer that is stored, and the one that is overwritten**. Why these two are enough is the matter of [[8.18]]. Here the question is how the code for it gets into a function, and how little of it will do.

The figure is this function:

```gloss-part
fn storeTwoApart(r: *Row, p: *int, q: *int) {
	r.a = p; r.x = 1; r.y = 2; r.b = q;
}
```

A flag in the runtime says whether the collector marks. The function loads it and tests it once. Usually it is 0, and the stores follow at once. If it is not, `b2` gets room for four entries in a buffer, and fills them. Then come the same stores. So a barrier costs a load and a branch most of the time, and the stores stand in the code once.

## What must hold

1. Every store that needs a barrier has one.
2. **Between the test of the flag and the last store of its row the collector cannot begin to mark.** If it did, the test would have said no, and the store would not be told. The collector begins only when each task is at a safe point, and the pass after this has to know that here is none. The value `WBend` marks the end of the stretch for the [[tables of live pointers => 5.3]].
3. So nothing may stand between that can be interrupted: no call and no loop.
4. The old pointer is loaded before the new one is stored.

The pass is [[passes:writebarrier]]. It comes after all that removes or joins stores, and before lowering, because it makes values of the general kind.

## Which stores need one

```pseudo | `v.sym` of these three operations is the type of what is stored.
needs(v):
    if not v.op in [Store, Move, Zero]:
        return false
    t <- v.sym
    p <- v.args[0]
    m <- lastArg(v)
    if not t.pointers or onStack(p):
        return false
    if mayHold(p, t.size, m): return true
    if v.op = Store:
        return not isFixed(v.args[1])
    if v.op = Zero: return false
    return mayHold(v.args[1], t.size, m)

through(v):
    while v.op in [OffPtr, AddPtr,
            PtrIndex, Copy]:
        v <- v.args[0]
    return v

onStack(v):
    p <- through(v)
    return p.op in [SP, LocalAddr,
        SelectNAddr, GetCallerSP]

isFixed(v):
    p <- through(v)
    return p.op in [Addr, ConstNil]
        or p.op = Load
            and isReadOnly(p.args[0])

isReadOnly(v):
    return v.op = ConstNil
        or v.op = Addr and v.sym.readonly

mayHold(p, size, m):
    return not isReadOnly(p)
        and not isZero(p, size, m)

isZero(p, size, m):
    base, n <- split(p)
    if not m in zeros: return false
    z <- zeros[m]
    if base /= z.base
            or n - n / 8 * 8 /= 0:
        return false
    return all(i in z.words
        for i in upto(n / 8,
            (n + size) / 8 - 1))

split(p):
    n <- 0
    while p.op = OffPtr:
        n <- n + p.num
        p <- p.args[0]
    return [p, n]
```

A store needs a barrier unless one of these reasons holds:

- The type has no pointers that the collector follows. A pointer to memory outside the heap, such as `*g` in some places of the runtime, does not count as one.
- The address is on the stack. The collector looks at each stack as a whole while its task stands still.
- **Neither the old nor the new contents can be a pointer to the heap.** The old ones cannot be if the memory is known to be zero, or if it is read-only. The new ones cannot be if the value is the address of a global variable, nil, or something loaded from read-only memory. For a `Zero` there are no new ones. For a `Move` the source is asked as the destination was.

An address of a variable is fixed, but what lies in the variable is not. So `r.a = &number` has no new pointer to tell, and still it overwrites one.

`isZero` asks in words of 8 bytes. An address that is not at a multiple of 8 from its base is never known to be zero.

## Memory that is known to be zero

{{dump ssa newNode writebarrier in running/partsmade.gl :: b2: :: Plain | WB <*uintptr,mem> [2], v7, v8 | `&Node(left: Some(l), right: Some(r), n: 1)`. There are two entries for two stores: the new pointers. The object is new, so nothing is overwritten.}}

Programs make objects and fill them at once. The allocator gives memory full of zeros, so the first store into each field overwrites nil. `zeros` has this knowledge: for a value of memory, one object and the words of it that are still zero **at that time**.

```pseudo | The names in `MAKERS` are those of the allocator for one size each, `runtime.mallocgcSmallScanNoHeaderSC3` for example.
zeroMap():
    zeros <- empty()
    after <- empty()
    for b in blocks:
        for v in b.values:
            if v.op = SelectN
                    and v.num = 1:
                after[v.args[0]] <- v
    for b in blocks:
        for v in b.values:
            m <- isNew(v, after)
            if m:
                n <- min(64,
                    v.typ.elem.size / 8)
                zeros[m] <- Zeros(base: v,
                    words: upto(0, n - 1))
    changed <- true
    while changed:
        changed <- false
        for b in blocks:
            for v in b.values:
                if v.op = Store
                        and passOn(v):
                    changed <- true
    return zeros

isNew(v, after):
    if v.op /= SelectN or v.num /= 0
            or v.typ.kind /= PTR
            or v.args[0].op /= StaticCall
            or not v.args[0].sym.func:
        return none
    name <- v.args[0].sym.func.link
    if name = "runtime.newobject"
            or any(name startsWith x
                for x in MAKERS):
        return after[v.args[0]]
    return none

FLAG <- ["runtime.writeBarrier"]

MAKERS <- [
    "runtime.mallocgcSmallNoScanSC",
    "runtime.mallocgcSmallScanNoHeaderSC",
    "runtime.mallocgcTinySC"]

passOn(v):
    if not v.args[2] in zeros:
        return false
    z <- zeros[v.args[2]]
    base, n <- split(v.args[0])
    if base /= z.base: return false
    end <- n + v.sym.size
    left <- [i for i in z.words
        if 8 * i + 8 <= n or 8 * i >= end]
    if not left: return false
    if v in zeros
            and zeros[v].words = left:
        return false
    zeros[v] <- Zeros(base: base,
        words: left)
    return true
```

- It begins with the memory after a call that makes one new object. All its words are zero, up to 64 of them. What lies further is not known.
- `passOn` takes a store into that object: the memory after it knows the same, without the words that the store touches, even if only in part. A store elsewhere ends the knowledge, though it may do no harm: the table has one object for each memory, and in practice the stores of a new object follow each other.
- A phi of memories, a call or a copy of a memory has no entry, so nothing is known after it.
- The loop goes on until nothing changes, because the values of a block are in no order here, and a store may stand before the one that it follows.

**This is an answer about one memory.** Whoever asks must ask with the memory that the store takes. That is why each address question has the argument `m`.

## Rows

One test for each store would be right, but large. So stores that follow each other share one. For this the values of the block are put into an order in which such stores stand side by side.

```pseudo | `sortBy` keeps the order of those that have the same rank, but for nil checks: those of one rank go by their positions, the smaller line first.
inOrder(l):
    used <- empty()
    chain <- []
    for v in l:
        if isMemory(v.typ):
            append v to chain
            if not v.op in [InitMem, Phi]:
                used[lastArg(v)] <- true
    m <- first(v for v in chain
        if not v in used)
    rank <- empty()
    for n in downto(len(chain), 1):
        rank[m] <- 3 * n
        if n > 1:
            m <- lastArg(m)
    for v in l: rankOf(v, rank)
    return sortBy(l, rank)

rankOf(v, rank):
    if v in rank: return rank[v]
    rank[v] <- 2
    if v.op = Phi: return 2
    n <- 0
    for a in v.args:
        if a.block = v.block:
            n <- max(n,
                rankOf(a, rank) / 3)
    rank[v] <- 3 * n + 2
    if v.op = NilCheck:
        rank[v] <- 3 * n + 1
    return rank[v]

isMemory(t):
    if t = mem: return true
    if not t.kind in [TUPLE, RESULTS]:
        return false
    n <- len(t.fields) - 1
    return t.fields[n].typ = mem

lastArg(v):
    return v.args[len(v.args) - 1]
```

All memories of a block form a chain, for each takes the one before. The last is the one that no other takes. Number them from the first, and give the memory n the rank 3n. What reads memory n, or needs such a value, comes after it with 3n + 2, and nil checks a little sooner with 3n + 1. What needs no memory of this block has the rank 2 and comes before all. So between two stores stands only what must stand there: something that needs the first store done. An address, which needs no memory, is never in between.

```pseudo | `flag` and `zero` are made once for the function, at the first store that needs them.
writeBarriers():
    zeros <- zeroMap()
    flag <- none
    for b in blocks:
        need <- [v for v in b.values
            if needs(v)]
        if need:
            if not flag:
                bases()
                flag <- newValue(entry,
                    entry.pos, Addr,
                    ptr(uint32), [sb], 0,
                    symbol(FLAG[0]))
                zero <- constant(Const32,
                    uint32, 0)
            b.values <- inOrder(b.values)
            while need:
                row <- rowOf(b, need)
                mine <- [v for v in row
                    if v in need]
                guard(b, row, mine)
                need <- [v for v in need
                    if not v in row]
```

```pseudo | A row is found from the end of the block. `need` are the stores of the block that still have no barrier.
rowOf(b, need):
    l <- b.values
    low <- none
    high <- none
    others <- 0
    moves <- false
    for i in downto(len(l) - 1, 0):
        v <- l[i]
        if v in need:
            low <- i
            high <- high ?? i
            others <- 0
            if v.op = Move: moves <- true
        else if high /= none and
                not v.op in
                [VarDef, VarLive]:
            others <- others + 1
            if v.op /= Store or others > 2
                    or moves:
                return l[low:high + 1]
    return l[low:high + 1]
```

The walk goes backwards from the last value of the block to the first:

1. The last store that needs a barrier is the end of the row. `high` stays there.
2. Each further one that needs a barrier makes the row longer.
3. Up to two plain stores without a barrier between them may be taken in. To end the row for them would cost another test. A third ends it, and so does anything else, except the marks for the life of a variable.
4. If the row has a `Move` in it, a plain store ends it at once. A `Move` may later become a call or a loop, and the stretch that cannot be interrupted should be short.
5. `low` is the first store that needs a barrier, so plain stores at the front stay outside.

`storeTwoApart` has two plain stores between two pointers, and gets one row. With a third plain store it has two rows, and then the later one is built first. This is seen in the numbers of values and of blocks.

## The new blocks

```pseudo | The block b keeps what stands before the row. What stands behind it goes to `join`, with the end of the block.
guard(b, row, need):
    p <- row[0].pos
    m <- lastArg(row[0])
    at <- first(i for i in
        upto(0, len(b.values) - 1)
        if b.values[i] = row[0])
    behind <- b.values[at + len(row):]
    b.values <- b.values[:at]
    check <- row[0].args[0]
    if check.op /= NilCheck
            or check.args[1] /= m:
        check <- none
    slow <- newBlock(Plain, p)
    join <- newBlock(b.kind, b.pos)
    b.pos <- p
    moveEnd(b, join)
    x <- newValue(b, p, Load, uint32,
        [flag, m])
    x <- newValue(b, p, Neq32, bool,
        [x, zero])
    b.kind <- If
    b.likely <- 0 - 1
    setControls(b, [x])
    addEdge(b, slow)
    addEdge(b, join)
    addEdge(slow, join)
    g <- Slow(block: slow, pos: p, m: m,
        entries: [])
    c <- copyCheck(check, slow, m)
    record(g, need, check, c)
    callFor(g, b, need, check, c)
    m <- newValue(join, p, Phi, mem,
        [m, g.m])
    c <- copyCheck(check, join, m)
    last <- row[len(row) - 1]
    for v in row:
        m <- again(v, join, check, c, m)
    become(last, WBend, [m])
    last.typ <- mem
    last.pos <- marked(last.pos, "-")
    join.values <- join.values + [last]
        + behind
    for v in [last] + behind:
        v.block <- join
    for v in row:
        if v /= last: become(v, Invalid)
    if check and check.uses = 0:
        become(check, Invalid)

moveEnd(b, join):
    setControls(join, b.controls)
    join.likely <- b.likely
    for e in b.succs:
        append e to join.succs
        e.block.preds[e.at].block <- join
    b.succs <- []

copyCheck(check, b, m):
    if not check: return none
    return newValue(b, check.pos,
        NilCheck, check.typ,
        [check.args[0], m])

swap(p, check, c):
    if p = check: return c
    return p

again(v, b, check, c, m):
    if v.op in [VarDef, VarLive]:
        return newValue(b, v.pos, v.op,
            mem, [m], 0, v.sym)
    l <- [swap(v.args[0], check, c)]
        + v.args[1:len(v.args) - 1] + [m]
    return newValue(b, v.pos, v.op, mem,
        l, v.num, v.sym)
```

1. Cut the block at the row. `join` takes over the kind of the block and all its edges out, at the same places in the lists of ways in, so that no phi has to change.
2. Load the flag, compare it with 0, and branch. The branch is `unlikely`, so that [[the layout => 4.19]] puts the slow block out of the way.
3. Fill the slow block, as below.
4. In `join` make a phi of the two memories, and then each store of the row again. The new ones take their memory from this phi, and their addresses and values from before.
5. The last store of the row becomes `WBend`. All that used its memory uses that of `WBend` now, without being told.

**The nil check** needs care. It usually stands right before the first store, and a [[later pass => 4.26]] removes it if the store itself would fault. For that they must be in one block. So if the address of the first store is a nil check with the memory of the row, it is copied into both new blocks, and the old one goes if nobody else needs it.

## What the slow block does

```pseudo | `stored` and `places` see to it that the same pointer or place is not told twice.
record(g, need, check, c):
    stored <- empty()
    places <- empty()
    for v in need:
        if v.op = Store:
            p <- v.args[0]
            x <- v.args[1]
            if not x in stored
                    and not isFixed(x):
                stored[x] <- true
                enter(g, v.pos, x)
            if not p in places
                    and not isZero(p, 8,
                        v.args[2]):
                places[p] <- true
                old <- newValue(g.block,
                    v.pos, Load, uintptr,
                    [swap(p, check, c),
                        g.m])
                enter(g, v.pos, old)
    flush(g)

enter(g, p, x):
    append Entry(pos: p, x: x)
        to g.entries
    if len(g.entries) = 8: flush(g)

flush(g):
    n <- len(g.entries)
    if n = 0: return
    t <- ptr(uintptr)
    w <- newValue(g.block, g.pos, WB,
        pair(t, mem), [g.m], n)
    q <- newValue(g.block, g.pos, Select0,
        t, [w])
    g.m <- newValue(g.block, g.pos,
        Select1, mem, [w])
    for i in upto(0, n - 1):
        e <- g.entries[i]
        a <- newValue(g.block, e.pos,
            OffPtr, t, [q], 8 * i)
        g.m <- newValue(g.block, e.pos,
            Store, mem, [a, e.x, g.m], 0,
            uintptr)
    g.entries <- []
```

For each store of a pointer there are up to two entries: the new pointer, unless it is fixed, and the old one, unless the word is known to be zero. The old one is loaded as a plain number. A pointer that is stored three times is told once. A place that is stored twice in one row is told once: what the second store overwrites is what the first has stored, and that was told.

`WB` with the number n gives the address of n free entries in the buffer of this [[processor => 8.10]]. If the buffer is full, the runtime empties it first, and keeps all registers. The compiler has forms of that function for 1 to 8 entries. So a full list is written out and another begun. The stores into the buffer have no barrier: it is not in the heap, and they are stores of numbers.

```pseudo | `descriptor(t)` is the symbol of the type's description, and `runtimeCall(name, n)` a call with n words in registers and no result.
callFor(g, b, need, check, c):
    for v in need:
        if v.op /= Store:
            t <- newValue(b, v.pos, Addr,
                uintptr, [sb], 0,
                descriptor(v.sym))
            p <- swap(v.args[0], check, c)
            l <- [t, p]
            name <- "wbZero"
            if v.op = Move:
                append v.args[1] to l
                name <- "wbMove"
            n <- len(l)
            w <- newValue(g.block, v.pos,
                StaticCall,
                several([mem]),
                l + [g.m], 8 * n,
                runtimeCall(name, n))
            g.m <- newValue(g.block,
                v.pos, SelectN, mem, [w])
```

A `Move` or `Zero` of a whole object can have any number of pointers. For these the runtime is called, `wbMove(type, to, from)` or `wbZero(type, to)`. It finds the pointers by the description of the type, and puts old and new ones into the buffer. **It does not move anything.** The move itself follows in `join`, as the stores do. These calls come after all entries of the row, in the order of the row.

{{dump ssa moveFive writebarrier in running/partsmade.gl :: b2: :: v10 = WBend | v16 = StaticCall, v20 = Move, v14 = NilCheck, v19 = NilCheck | `*a = *b` of a struct with five pointers. The nil check of `a` is there twice. That of `b` stays in front, for the source is no address of a store.}}

## An example

`storeTwoApart` before the pass:

{{dump ssa storeTwoApart memcombine in running/partsmade.gl :: v10 = NilCheck :: v24 = MakeResult | v12 = Store, v23 = Store, v16 = Store, v20 = Store | Four stores in a chain. The first and the last are of pointers.}}

1. `v12` and `v23` store pointers into something unknown and need barriers. `v16` and `v20` store numbers.
2. The chain of memories is `v1`, `v12`, `v16`, `v20`, `v23`, `v24`. `v1` has the rank 3, `v10`, a nil check, 4, and the addresses, which need `v10`, 5. The stores have 6, 9, 12 and 15.
3. From the end: `v24` is no store of the list, and no row has begun, so it is passed. `v23` begins the row. `v20` and `v16` are plain and two. `v12` is in the row. `v22`, an address, ends it.
4. The first store goes to `v11`, an `OffPtr` of the nil check and not the check itself. So `v10` stays where it is.
5. The new pointers `v8` and `v9` and the old ones `v3` and `v2` make four entries: `WB [4]`. New and old take turns, in the order of the stores.
6. `v36` is the phi of `v1` and `v35`, and the four stores follow with new numbers. `v23` is now `WBend`, and `v24` still takes it.

## What goes wrong otherwise

Nothing, for a long time. A missing barrier loses an object only if the collector marks at that moment and the program moves a pointer in just this way. The object is then used after it was freed and given to somebody else, and the program stops somewhere else, minutes later. So do not look for these faults by running programs. Compare with the compiler, or let a checker go over the finished function: each store that `needs` a barrier must have, on every way to it, a test of the flag with nothing between that can be interrupted.

- **Asking the new contents only.** The old pointer is the half that is forgotten most often. `r.a = nil` needs a barrier.
- **Asking `isZero` with another memory**, such as the last one of the block. The object is no longer zero there, or not yet.
- **Leaving out the old contents where the address is read-only or nil.** It would be right, and the compiler does not do it: `record` asks `isZero` and no more. The store faults anyway.

## Cost, and what to leave out

In `std.http` 149 rows were made in 96 of 512 functions, on 31 December 2026. 73 of them have two entries, and 44 have one. The pass takes 0.6% of the time of all passes. One thing it could do better is seen in `newTwice`, which stores twice into the same field of a new object. The first store is removed, but a `Copy` of the memory is left in its place, and `zeros` does not look through copies. So the old pointer is loaded and told, though it is nil.

A first version with a collector that stops the program leaves all of this out, and the page can wait. After that begin with one row for each store, without `zeros`, without copies of nil checks, and with a call for every store instead of the buffer. The rest is speed. What may not be left out is the second rule at the top, about interruption.

The runtime has functions in which a barrier would be wrong, since they work without a processor, or are a part of the collector. They are marked, and [the compiler checks](../contract/rules.md#no-write-barrier) that this pass has put nothing in.

## Testing your own

`-d=wb=1` prints the line of each store that got a barrier:

```text
gloss build -a -o /dev/null -gcflags=-d=wb=1 main.gl
```

To compare the code itself use [the text form](form.md). Try rows with one, two, three plain stores in the middle; 8 and 9 entries; the same pointer three times; an object of 64 words and of 65, with a store into the last; a store on each of two ways out of one allocation; and a `Move` before, in and after a row. The check of this site does this with short functions, and with the running programs and `std.json`. Before that, 12,600 functions with stores in random order were compared once, and found two mistakes in the steps that no program of the library had shown.
