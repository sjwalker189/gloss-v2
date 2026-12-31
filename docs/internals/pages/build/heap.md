title: New objects on the heap
tab: New objects
chapter: 4.9
place: 5
need: `newObject` is required. The rest makes programs quicker.
search: How the Gloss compiler builds a new object on the heap. The call of the allocator by size class, and how several small variables without pointers that a closure captures share one allocation.

{{build-ssa captureSmall in running/buildmade.gl :: v14 :: v25 | `x`, `y`, `z` and `w` have 1, 2, 4 and 1 byte, and a closure changes them all. They share one object of 8 bytes: `z` lies at 0, `y` at 4, `x` at 6 and `w` at 7.}}

`&T()` that [[outlives its function => 3.31]], and a variable that a longer living closure changes, need memory from [[the allocator => 8.3]]. The general function is `newobject`, which takes a type:

```pseudo
newObject(t):
    if t.size = 0:
        return new(Addr, ptr(t), [sb], 0,
            "runtime.zerobase")
    w <- typeWord(t)
    f <- fastMalloc(t.size, t.pointers)
    if not f:
        return callRuntime("newobject",
            [w],
            [ptr(t)])[0]
    return callRuntime(f,
        [number(uintptr, t.size), w,
            truth(true)], [ptr(t)])[0]

typeWord(t):
    return atEntry(Addr, bytePtr, [sb], 0,
        "type:" + t.link)

fastMalloc(n, pointers):
    if fn.runtime or n > 80: return none
    c <- 1
    for s in [8, 16, 24, 32, 48, 64]:
        if n > s: c <- c + 1
    if pointers:
        return "mallocgcSmall"
            + "ScanNoHeaderSC" + text(c)
    if n < 16: return "mallocgcTinySC2"
    return "mallocgcSmallNoScanSC"
        + text(c)
```

For small sizes the allocator has [a function for each size class](../ref/made-allocators.md), which knows the class without looking it up. `SC3` is the third class, 24 bytes. An object without pointers below 16 bytes goes to the tiny allocator. The third argument says that the memory must be zero. Inside the runtime none of this is used.

An object without size needs no memory. All have the address of `runtime.zerobase`.

## Several in one

```pseudo
toHeap(x):
    s <- x.typ.size
    if x.typ.pointers or s >= 16 or s = 0:
        setHome(x, newObject(x.typ))
        return
    if sum(p.typ.elem.size
            for p in pending) + s > 16:
        flush()
    if pending: r <- pending[0].args[0]
    else:
        r <- callRuntime("newobject",
            [typeWord(x.typ)],
            [ptr(x.typ)])[0]
    p <- offset(x.typ, r, 0)
    append p to pending
    setHome(x, p)

flush():
    l <- pending
    pending <- []
    if len(l) = 0: return
    if len(l) = 1:
        l[0].op <- Copy
        return
    l <- sorted(l)
    r <- l[0].args[0]
    c <- r.args[0]
    n <- 0
    for p in l:
        p.num <- n
        n <- n + p.typ.elem.size
    n <- roundUp(n, l[0].typ.elem.align)
    a <- number(uintptr, n)
    z <- zero(c.args[0].typ)
    f <- fastMalloc(n, false)
    c.args <- [a, z, truth(true),
        c.args[1]]
    c.sym <- "runtime." + f
    c.num <- 32
    c.typ <- several([rawptr, mem])
    r.typ <- rawptr

sorted(l):
    r <- []
    for a in [8, 4, 2, 1]:
        for p in l:
            if p.typ.elem.align = a:
                append p to r
    return r

roundUp(n, a):
    return (n + a - 1) / a * a
```

A counter that a closure changes needs 8 bytes of its own, and a flag 1. Four flags would be four calls. So a variable with fewer than 16 bytes and no pointer waits in `pending`, as an `OffPtr` with the offset 0 to the first one's object. When the group is full, or the block ends, `flush` does what is known only now:

1. One variable alone gets `newobject`, as it is. Its `OffPtr` becomes a `Copy`.
2. Several are sorted by alignment, the largest first, so that there are no gaps. Equal ones keep their order. Each gets its offset.
3. The call that stands in the block already is changed into one for the sum of the sizes.

The changed call comes before all uses, since it was made for the first of them. That is why the group must end with its block.

The number of the call, 32, is the size of its three arguments and the result.

## What can be left out

`toHeap` can call `newObject` for every variable, and `fastMalloc` can always say `none`.

## Testing your own

Write closures that change 1 to 16 variables of 1, 2, 4 and 8 bytes, call each twice, and print them all. A wrong offset shows as one variable that changes with another.
