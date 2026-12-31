title: How a function begins and ends
tab: Start and end
chapter: 4.8
place: 3
need: Required.
search: What the Gloss compiler builds before the first statement of a function and after the last one. Parameters from registers and from the frame, captured variables of a closure, results that start as zero, variables that move to the heap, the return, and the positions of empty blocks.

{{build-ssa adder.func1 in running/buildclosure.gl | A closure that adds to a variable outside, `all += x; return all;`. The register with the closure is `GetClosurePtr`. The home of `all`, its address, is loaded from there.}}

Before the first statement every variable must have a value or a place, for a read may come at once. The whole way from the head to the return is this:

```pseudo
build(f):
    fn <- f
    pushLine(f.pos)
    entry <- newBlock()
    start <- atEntry(InitMem, mem)
    open <- mayOpen()
    sp <- atEntry(SP, uintptr)
    sb <- atEntry(SB, uintptr)
    startBlock(entry)
    setMemory(start)
    if open: startOpen()
    for x in f.names:
        if x.class in [param, result]:
            t <- ptr(x.typ)
            v <- atEntry(LocalAddr, t,
                [sp, start], 0, x)
            x.address <- v
    for x in f.names:
        if x.class = param: takeParam(x)
    if f.closure: takeCaptured()
    zeroResults()
    for x in f.params + f.results:
        if x and not x.blank
                and not onStack(x):
            toHeap(x)
            if x.class = param:
                p <- expr(x.home)
                move(x.typ, p, x.address)
    stmts(f.body)
    if cur:
        pushLine(f.end)
        exit()
        popLine()
    for b in blocks:
        if known(b.pos): lineBefore(b)
```

The order of the first values is fixed, so that two builders give the same numbers: memory as the caller left it, the stack pointer `SP`, the base of all globals `SB`, and then the address of each parameter and result. An address that nobody uses goes with the first removal of dead code.

## Parameters

```pseudo
takeParam(x):
    if isValue(x):
        v <- new(Arg, x.typ, [], 0, x)
        vars[x] <- v
        note(x, v)
        return
    if len(x.regs) = 0: return
    if canBe(x.typ):
        v <- new(Arg, x.typ, [], 0, x)
        store(x.typ, x.address, v)
        return
    for r in x.regs:
        op <- ArgIntReg
        if r.typ.float: op <- ArgFloatReg
        v <- new(op, r.typ, [], r.number,
            Part(x: x, offset: r.offset))
        p <- offset(r.typ, x.address,
            r.offset)
        store(r.typ, p, v)

offset(t, p, n):
    return new(OffPtr, ptr(t), [p], n)
```

There are three cases:

1. The parameter can be a value. It is one `Arg`. In which registers it comes [[is decided later => 4.13]].
2. It comes in the frame and has to stay there. Nothing is to do: it has its place already.
3. It comes in registers and must have a place, since somebody takes its address. The caller has left room for it. It is stored there, whole or, if it is too large for a value, register by register.

## Captured variables

A closure is a pointer to a record: first the address of the code, then what it has captured. The register that brings it is a value of its own, `GetClosurePtr`, which stands in the entry before anything else can use that register.

```pseudo
takeCaptured():
    c <- atEntry(GetClosurePtr, bytePtr)
    for x in fn.captured:
        p <- offset(x.slot, c, x.captured)
        if not x.byval:
            p <- load(x.slot, p)
        if x.byval and not x.addrtaken
                and canBe(x.typ):
            x.class <- auto
            x.number <- len(fn.names)
            append x to fn.names
            assign(x, load(x.typ, p))
        else: setHome(x, p)

setHome(x, p):
    x.home <- newName("&" + x.name,
        ptr(x.typ))
    if x.class = result:
        x.home.resulthome <- true
    assign(x.home, p)
```

A variable that nobody changes is captured as a copy (`byval`). If it can be a value it becomes a variable of this function like any other. In all other cases the function keeps the **home** of the variable: a hidden variable `&x` with its address.

## Results and the heap

```pseudo
zeroResults():
    for x in fn.results:
        if onStack(x):
            if canBe(x.typ):
                assign(x, zero(x.typ))
            else:
                if x.typ.pointers:
                    begin(x)
                clear(x.typ, x.address)

begin(x):
    setMemory(new(VarDef, mem, [memory()],
        0, x))
```

Results start as zero, for the source may read them, and a `defer` too. A place in the frame that holds pointers needs `VarDef` before it is written whole: [[the lists of live pointers => 5.3]] take what was there before as gone.

Then `build` moves to the heap what [[outlives the function => 3.31]]. A parameter is copied to its new home. That is after all results are zero, because the call of the allocator may start a garbage collection, which looks at them.

## The return

```pseudo
exit():
    if open: openExit()
    else if fn.defers:
        pushLine(fn.end)
        callRuntime("deferreturn", [], [])
        popLine()
    vs <- []
    for x in fn.results:
        if isValue(x):
            if not x.inregs
                    and x.typ.pointers:
                begin(x)
            v <- variable(x, x.typ)
            append v to vs
        else:
            p <- none
            if not onStack(x):
                if x.typ.pointers:
                    begin(x)
                p <- expr(x.home)
            else: p <- addr(x)
            append new(Dereference, x.typ,
                [p, memory()]) to vs
    append memory() to vs
    ts <- [x.typ for x in fn.results]
    m <- new(MakeResult,
        several(ts + [mem]),
        vs)
    return finish(Ret, m)
```

Results that are values go into the `MakeResult` as they are, and one with a place as `Dereference`, which stands for its content. The last argument is the memory. A result on the heap is first brought back to its place.

A function returns in several places, and each has its own copy of these steps. There is no common last block.

## Empty blocks have lines too

A jump whose block holds nothing would have no line, and a debugger would step over it. When all is built, such a block gets the line of what comes after it:

```pseudo
lineBefore(b):
    p <- none
    for a in b.preds:
        if lacksLine(a):
            if not p:
                p <- b.pos
                v <- first(v
                    for v in b.values
                    if not isVague(v)
                        and known(v.pos))
                if v: p <- v.pos
            a.pos <- p
            lineBefore(a)
```

`build` asks this for each block that has a position, in order, and a block that gets one passes it on.

## On the running program

The dump at the top of [the first page](state.md) shows `v1` to `v7` of `area`: the three fixed ones, the addresses of `s` and of the result, the parameter as one `Arg`, and the zero of the result. `v7` is also the first value of `.t1`, for the source of `area` gives that no other.

## What it costs, and what can be left out

Every parameter costs two values, most of which are dead soon. `lineBefore` is for debuggers only. Closures by address and results on the heap you need as soon as a program has closures.

If you leave out the `VarDef`, the program still works until the garbage collector finds an old pointer in a place that was given up. Such a mistake shows days later in another function, so do not.

## Testing your own

Build functions with an empty body first, with every kind of parameter: one register, several, more than there are registers, a large struct, a struct of floats, one whose address is taken, one on the heap. [The text form](text.md) shows the result, and `GLOSS_SSAFUNC` the compiler's.
