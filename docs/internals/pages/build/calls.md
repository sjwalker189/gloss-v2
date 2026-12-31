title: Calls
tab: Building calls
chapter: 4.9
place: 6
need: Required.
search: How the Gloss compiler builds a call. A function known by name, a closure, a method of an interface, and calls of the runtime, what their arguments and results become, large results in memory, and calls that do not return.

{{build-ssa twice in running/buildclosure.gl | `twice` is `f(inside(1))`: a function by its name, then a closure. For the closure the first two arguments are the code and the closure itself.}}

A call is [one value](../ssa/calls.md) with the function as its symbol, whatever is passed as arguments, and memory at the end. Each result, and the memory after it, is selected from it. Registers do not show yet. `num` is how many bytes the call needs in the frame.

```pseudo
call(n, how, wantPlace):
    lastCall <- none
    f <- n.fun
    plain <- how in [normal, tail]
    name <- none
    closure <- none
    code <- none
    receiver <- none
    if n.op = CALLINTER:
        v <- expr(f.x)
        w <- new(ITab, uintptr, [v])
        nilCheck(w)
        code <- offset(uintptr, w,
            f.offset + 24)
        receiver <- new(IData, bytePtr,
            [v])
        code <- load(uintptr, code)
    else if plain and f.op = NAME
            and f.class = func:
        name <- f.sym
    else: closure <- expr(f)
    size <- f.typ.area
    if name and f.abi0:
        size <- f.typ.area0
    ts <- []
    if plain: ts <- f.typ.results
    out <- several(ts + [mem])
    if how = deferStack:
        x <- newTemp(deferRecord)
        p <- addr(x)
        x.unmergeable <- true
        put(closure.typ,
            offset(closure.typ,
            p, 24), closure)
        c <- new(StaticLECall, out,
            [p, memory()], 8,
            "runtime.deferprocStack")
    else:
        args <- []
        if not plain:
            append closure to args
            size <- size + 8
        if receiver:
            append receiver to args
        if cur = entry and open:
            b <- newBlock()
            goto(b)
            startBlock(b)
        for i in upto(0, len(n.args) - 1):
            append argument(n.args[i],
                f.typ.params[i]) to args
        append memory() to args
        op <- StaticLECall
        if how = deferred:
            name <- "runtime.deferproc"
        else if how = go:
            name <- "runtime.newproc"
        else if closure:
            op <- ClosureLECall
            code <- load(uintptr, closure)
            args <- [code, closure] + args
        else if code:
            op <- InterLECall
            args <- [code] + args
        if how = tail:
            size <- 0
            op <- TailLECall
        c <- new(op, out, args, size,
            name)
    c.inregs <- f.typ.inregs
    if name and f.abi0:
        c.inregs <- [false for t in ts]
    lastCall <- c
    setMemory(new(SelectN, mem, [c],
        len(ts)))
    for x in n.alive:
        setMemory(new(VarLive, mem,
            [memory()], 0, x))
    v <- none
    if how = normal and ts:
        if wantPlace:
            v <- resultPlace(c, 0, ts[0])
        else:
            v <- new(SelectN, ts[0], [c])
        if n.reshape:
            v <- new(Copy, n.typ, [v])
    if how in [deferred, deferStack]:
        recovery(c)
    return v
```

The order counts: the function or the interface first, then the arguments, left to right.

| What is called | First arguments | Operation |
| --- | --- | --- |
| a name | none | `StaticLECall` |
| a closure | the code, loaded from the closure; the closure | `ClosureLECall` |
| a method of an interface | the code, from the table of methods; the second word of the interface | `InterLECall` |

**The table of methods** begins at 24 bytes in the [[itab => 3.39]]. `NilCheck` comes first: the itab of a nil interface is nil.

`go f()` is a call of `newproc` with the closure. By now the lowering has made every `go` and `defer` a call without arguments of a closure that knows them. The `defer` of [the next page](defers.md) uses the same steps.

`n.alive` are variables that must be seen as used until the call returns, such as one whose address was passed as a number.

A tail call has no frame of its own, so its size is 0. The compiler uses it only where a function without arguments and results is known to assembly and to Gloss, and the one form calls the other. So it is always a call by name.

## Arguments

```pseudo
argument(n, t):
    if canBe(t): return expr(n)
    p <- addr(n)
    return new(Dereference, t,
        [p, memory()])
```

What is too large for a value is passed as `Dereference` of its place, and [[copied into the frame of the call later => 4.13]].

## Results

```pseudo
resultOf(c, i, t):
    return new(SelectN, t, [c], i)

resultPlace(c, i, t):
    if not c.inregs[i]:
        return new(SelectNAddr, ptr(t),
            [c],
            i)
    p <- newPlace(t)
    v <- new(SelectN, t, [c], i)
    put(t, p, v)
    hush()
    return p

newPlace(t):
    x <- newTemp(t)
    if t.pointers or shares(x): begin(x)
    return addr(x)

newTemp(t):
    x <- newName(".autotmp_"
        + text(len(fn.names)), t)
    x.temp <- true
    return x

newName(name, t):
    x <- Name(op: NAME, name: name,
        typ: t, class: auto,
        number: len(fn.names))
    append x to fn.names
    return x
```

With several results the lowering leaves the call as a statement, and after it `RESULT` nodes that ask for result i of the last call. If somebody wants the address of a result, it depends on how it is returned. In memory it has one already, `SelectNAddr`. In registers it has to be stored first, into a new temporary.

## Calls that do not come back

```pseudo
callStmt(n):
    call(n, normal)
    f <- n.fun
    if f.op = NAME and f.class = func
            and endless(f):
        finish(Exit, memory())

endless(f):
    if f.helper: return f.called in NEVER
    return fn.runtime
        and f.called endsWith ".throw"

NEVER <- ["runtime.gopanic",
    "runtime.panicwrap", "runtime.block",
    "runtime.panicmakeslicelen",
    "runtime.panicmakeslicecap",
    "runtime.panicunsafeslicelen",
    "runtime.panicunsafeslicenilptr",
    "runtime.panicunsafestringlen",
    "runtime.panicunsafestringnilptr",
    "runtime.panicrangestate"]
```

A block that ends in such a call is an `Exit`. Nothing leads on from it, so nothing is live behind it. The list counts only where the compiler has put in the call itself, for a `panic` in the source. For `throw` the runtime's own sources count too.

If you leave this out, the code behind a `panic` seems to be reached, and the function returns results that nobody has set. It still runs right.

## Calls of the runtime

```pseudo
callRuntime(name, args, ts, ends):
    lastCall <- none
    n <- 0
    for t in [a.typ for a in args]:
        n <- roundUp(n, t.align) + t.size
    n <- roundUp(n, 8)
    c <- new(StaticLECall,
        several(ts + [mem]),
        args + [memory()], n,
        "runtime." + name)
    setMemory(new(SelectN, mem, [c],
        len(ts)))
    if ends:
        finish(Exit, c)
        return []
    vs <- []
    for i in upto(0, len(ts) - 1):
        n <- roundUp(n, ts[i].align)
            + ts[i].size
        append new(SelectN, ts[i], [c], i)
            to vs
    c.num <- roundUp(n, 8) + frame
    return vs
```

Many steps call [the runtime](../ref/runtime-calls.md) without a node in the tree. `num` is worked out as if all were passed in memory: the arguments one after the other, each aligned, then rounded up to 8, then the results. If the call does not return, the results and the last rounding are missing.

## What can be left out

Tail calls can be plain calls. `alive` cannot: without it a program breaks only when the collector runs at the wrong moment.

## Testing your own

Compare the values of calls with 0 to 20 arguments, of every type, with 0 to 3 results, large and small ones, by name, as a closure and through an interface. Then run them: a function that prints all it gets finds a wrong order at once.
