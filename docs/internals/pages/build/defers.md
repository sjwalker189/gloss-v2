title: Defers
tab: Three kinds of defer
chapter: 4.9
place: 7
need: `deferred` is required. The other two kinds save time.
search: The three ways in which the Gloss compiler builds a defer. A record on the heap, a record in the frame, and open defers, which are a bit in a byte and a call at the end of the function, with the block that a recovered panic returns to.

{{build-ssa late in running/buildclosure.gl :: b4: :: Plain | The end of a function with two open defers: ask for bit 1, clear it, call. The same follows for bit 0.}}

A `defer` remembers a call for the end of the function. It must run when the function returns and also when it panics. For the second case the runtime has to find it. There are three ways to keep it:

| Kind | Where it is kept | When |
| --- | --- | --- |
| `deferred` | [[a record on the heap => 8.9]] | always possible; needed in a loop |
| `deferStack` | a record in the frame | the statement runs once at most |
| open | the closure in the frame, and a bit | few defers and returns, none in a loop |

```pseudo
deferStmt(n):
    if open: record(n.call)
    else if n.stack:
        call(n.call, deferStack)
    else: call(n.call, deferred)
```

The runtime links records in a list. `deferprocStack` gets a record whose function, at offset 24, is filled in already.

## Coming back after a panic

```pseudo
recovery(c):
    b <- finish(Defer, c)
    b.likely <- 1
    next <- newBlock()
    edge(b, next)
    if not deferReturn:
        r <- newBlock()
        startBlock(r)
        exit()
        deferReturn <- r
    edge(b, deferReturn)
    startBlock(next)
```

If a deferred function calls `recover`, the panicking function must return to its caller as if nothing had happened. The runtime does this by letting the call of `deferproc` return **a second time**, with 1 instead of 0. So a block of the kind `Defer` has two ways out: on with the function, or straight to a return, [which runs the other defers first](start.md#the-return). One such block serves all defers of a function.

That is why results have a place in a function that defers. The second return knows nothing of what was in registers.

## Open defers

Most functions have one or two defers that always run. For these no list is needed: they can be [[open defers]]. The function calls them itself at its end, and leaves the runtime enough to do it in case of a panic.

```pseudo
mayOpen():
    if not fn.defers or fn.noopen:
        return false
    if any(not onStack(x)
            for x in fn.results):
        return false
    return fn.returns * fn.defers <= 15

startOpen():
    bits <- newTemp(uint8)
    bits.addrtaken <- true
    z <- atEntry(Const8, uint8)
    vars[BITS] <- z
    bitsAt <- addr(bits)
    put(uint8, bitsAt, z)
    live(bits)

live(x):
    v <- new(VarLive, mem, [memory()], 0,
        x)
    setMemory(v)
```

The product is the number of calls that the ends of the function need: every return calls every defer. Above 15 it would be too much code. The lowering sets `noopen` if a defer stands in a loop, and if there are more than 8, since one byte has a bit for each. A result on the heap would have to be copied back after the defers have run, which is not provided for.

`bits` says which defers were reached, and `deferslot` which bit belongs to a closure's place. The runtime finds the closures one behind the other in the frame, [in the order of the bits](state.md#marks-for-later). `bits` is a value for the function's own use, and also a byte in the frame for the runtime, so each change is stored.

```pseudo | The closure's place gets its life in the entry, because the runtime may look at it whenever a panic comes.
record(n):
    v <- expr(n.fun)
    i <- len(saved)
    t <- n.fun.typ
    x <- newTemp(t)
    x.deferslot <- i
    if cur /= entry:
        m <- entry.defs[MEM]
        m <- atEntry(VarDef, mem, [m], 0,
            x)
        m <- atEntry(VarLive, mem, [m], 0,
            x)
        entry.defs[MEM] <- m
        p <- atEntry(LocalAddr, ptr(t),
            [sp, m], 0, x)
    else:
        begin(x)
        live(x)
        p <- placeOf(x)
    put(t, p, v)
    append [n.fun, x, p] to saved
    b <- number(uint8, power(i))
    b <- new(Or8, uint8,
        [variable(BITS, uint8), b])
    vars[BITS] <- b
    put(uint8, bitsAt, b)
```

At the end:

```pseudo
openExit():
    b <- newBlock()
    goto(b)
    startBlock(b)
    z <- number(uint8, 0)
    for i in downto(len(saved) - 1, 0):
        f, x, p <- saved[i]
        run <- newBlock()
        end <- newBlock()
        bits <- variable(BITS, uint8)
        m <- number(uint8, power(i))
        c <- new(And8, uint8, [bits, m])
        c <- new(Eq8, bool, [c, z])
        b <- finish(If, c)
        edge(b, end)
        edge(b, run)
        edge(run, end)
        startBlock(run)
        m <- new(Com8, uint8, [m])
        bits <- new(And8, uint8,
            [bits, m])
        put(uint8, bitsAt, bits)
        vars[BITS] <- bits
        ts <- several([mem])
        if f.op = NAME and f.class = func:
            c <- new(StaticLECall, ts,
                [memory()], 0, f.sym)
        else:
            v <- load(p.typ.elem, p)
            w <- load(uintptr, v)
            c <- new(ClosureLECall, ts,
                [w, v, memory()])
        setMemory(new(SelectN, mem, [c]))
        live(x)
        endBlock()
        startBlock(end)
```

1. The defers run in reverse order.
2. The bit is cleared **before** the call. If the deferred function panics, the runtime must not call it again.
3. `VarLive` behind the call keeps the closure's place in use until then.

While the first argument of a call is built in the entry, the block is ended first (see `call`). So nothing that the call needs stands before the `VarDef` that `record` may still add to the entry.

## What can be left out

Everything but `deferred`. Then `mayOpen` says no, and `n.stack` is ignored.

## Testing your own

Take a function with defers in every position: before and after an `if`, in a loop, behind a `return`. Let it end in all ways: at each return, with a panic, with a panic that one of the defers recovers, and with a panic in a defer. Print from every one. All three kinds must print the same.
