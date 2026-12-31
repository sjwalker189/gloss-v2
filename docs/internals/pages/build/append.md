title: Appending to a list
tab: Appending to lists
chapter: 4.9
place: 8
need: `grow` is required. Room in the frame is optional.
search: How the Gloss compiler builds an append to a list. The check for room, the call of growslice, storing the new elements, the shorter way for a list that is assigned to itself, and small lists that begin in the frame.

{{build-ssa growVar in running/buildmade.gl :: b4: :: v47 | `append(l, m[i])` with elements of 56 bytes. `b2` has seen that there is no room, and goes to `b4`. `v38` to `v40` are what both ways have left in `PTR`, `LEN` and `CAP`.}}

`append(s, x, y)` puts elements behind the end of a list, and moves the list if there is no room. It is so common that the test is built in place, and only the growing is a call.

```pseudo
grow(n, inPlace):
    e <- n.typ.elem
    pe <- ptr(e)
    x <- n.args[0]
    if inPlace:
        a <- addr(x)
        s <- load(n.typ, a)
    else: s <- expr(x)
    more <- newBlock()
    ready <- newBlock()
    p <- new(SlicePtr, pe, [s])
    old <- new(SliceLen, int, [s])
    c <- new(SliceCap, int, [s])
    k <- number(int, len(n.args) - 1)
    l <- new(Add64, int, [old, k])
    full <- new(Less64U, bool, [c, l])
    vars[PTR] <- p
    vars[LEN] <- l
    if not inPlace: vars[CAP] <- c
    branch(full, more, ready, 0 - 1)
    if not inPlace and n.local:
        room <- roomFor(x)
        if room and not room.taken:
            more <- tryRoom(room, n, more,
                ready, old, l)
    startBlock(more)
    w <- expr(n.fun)
    s <- callRuntime("growslice",
        [p, l, c, k, w], [n.typ])[0]
    p <- new(SlicePtr, pe, [s])
    l <- new(SliceLen, int, [s])
    c <- new(SliceCap, int, [s])
    vars[PTR] <- p
    vars[LEN] <- l
    vars[CAP] <- c
    if inPlace:
        if x.op = NAME
                and x.class /= global:
            begin(x)
        put(int, offset(int, a, 16), c)
        put(pe, a, p)
    goto(ready)
    startBlock(ready)
    p <- variable(PTR, pe)
    l <- variable(LEN, int)
    if inPlace:
        put(int, offset(int, a, 8), l)
    else: c <- variable(CAP, int)
    vs <- []
    for y in n.args[1:]:
        if canBe(y.typ):
            append expr(y) to vs
        else: append addr(y) to vs
    old <- new(Sub64, int, [l, k])
    q <- new(PtrIndex, pe, [p, old])
    for i in upto(0, len(vs) - 1):
        r <- new(PtrIndex, pe,
            [q, number(int, i)])
        if canBe(n.args[i + 1].typ):
            store(e, r, vs[i])
        else: move(e, r, vs[i])
    if inPlace: return none
    return new(SliceMake, n.typ,
        [p, l, c])
```

1. Take the list apart, and add the number of new elements to the length.
2. If the capacity is less, as unsigned numbers, call `growslice`, which returns a new list with the new length. This way is marked as unusual.
3. Both ways set `PTR` and `LEN`, so that behind them there is one pointer and one length.
4. Take the new elements. The lowering has put each into a variable, or it is a constant, so nothing is computed here that could fail.
5. Store them, one after the other, from the old length on.

**In place.** For `h.s = append(h.s, x)` the list is in memory and goes back to the same place. Usually only the length changes there. So the length is stored on both ways, and the pointer and the capacity only if the list has moved. This saves a write barrier on each append.

## Room in the frame

A list that starts empty and stays in the function would need the heap for its first element. If the lowering says `local`, the builder gives it room for 32 bytes in the frame:

```pseudo
roomFor(x):
    e <- x.typ.elem
    if e.size = 0 or e.size > 32:
        return none
    if not x in rooms:
        k <- 32 / e.size
        r <- newTemp(roomType(e, k))
        r.addrtaken <- true
        r.count <- k
        r.used <- newTemp(bool)
        entry.defs[r.used] <- truth(false)
        rooms[x] <- r
    return rooms[x]

roomType(e, k):
    a <- "struct { _ [0]uintptr; _ ["
        + text(k) + "]"
    return Type(kind: STRUCT, align: 8,
        size: roundUp(e.size * k, 8),
        pointers: e.pointers,
        text: a + e.text + " }",
        link: a + e.link + " }")

tryRoom(r, n, first, ready, old, l):
    r.taken <- true
    unused <- newBlock()
    empty <- newBlock()
    take <- newBlock()
    more <- newBlock()
    k <- number(int, r.count)
    startBlock(first)
    c <- new(Leq64, bool, [l, k])
    branch(c, unused, more, 1)
    startBlock(unused)
    c <- new(Not, bool, [expr(r.used)])
    branch(c, empty, more, 1)
    startBlock(empty)
    c <- new(Eq64, bool,
        [old, number(int, 0)])
    branch(c, take, more, 1)
    startBlock(take)
    if n.typ.elem.pointers: begin(r)
    p <- addr(r)
    clear(r.typ, p)
    vars[PTR] <- p
    vars[LEN] <- l
    vars[CAP] <- k
    assign(r.used, truth(true))
    goto(ready)
    return more
```

`roomType` is an array of k elements e, behind an array of `uintptr` without elements. That one takes no room, but it aligns the whole to 8 bytes, as memory from `growslice` would be. The room is taken if the new length fits, if nobody has it yet, and if the list was empty. `r.used` is asked at run time, for the append may be in a loop. Each variable has one room, used by the first append in the source that gets here.

The memory is cleared, since the frame may hold anything, and the collector will look at it.

## What can be left out

`inPlace` can always be no, and then `assignment` needs no case for `APPEND`. The compiler has another optimization that is not here: a list that is built in the frame and moved to the heap only when it is returned, `MOVE2HEAP` in the tree. A builder that does not know it must tell escape analysis not to ask for it.

## Testing your own

Append 0, 1, 2 and 100 elements of 0, 1, 8, 24 and 200 bytes to a nil list, to one with room and to one without. Then let the element be an element of the same list: `l = append(l, l[0])`. It must be read before the list moves.
