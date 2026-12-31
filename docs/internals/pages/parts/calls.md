title: Calls with real registers
tab: Calls taken apart
chapter: 4.13
place: 2
need: Required.
search: What happens to values of several words in the Gloss compiler, step by step, with the algorithm, a worked example, its cost and its test, for those who write their own compiler and need every detail of it.

```pseudo
address(b, from, n, t):
    if n = 0 and from.typ.kind in
            [PTR, RAWPTR]:
        return from
    while from.op = OffPtr:
        n <- n + from.num
        from <- from.args[0]
    if from = sp:
        return stackPlace(n, t)
    return newValue(b,
        marked(from.pos, "-"),
        OffPtr, t, [from], n)

stackPlace(n, t):
    v <- constant(OffPtr, t, n)
    if not v.args: addArg(v, sp)
    return v
```

```pseudo
next(c, t):
    c.offset <- roundUp(c.offset, t.align)
    mine <- Cursor(base: c.base,
        offset: c.offset, regs: c.regs,
        at: c.at, out: c.out)
    c.offset <- roundUp(c.offset + t.size,
        t.align)
    if c.regs: c.at <- c.at + count(t)
    return mine

count(t):
    q <- pieces(t)
    if not q: return 1
    return sum(count(x.typ)
        for x in q.list)

roundUp(n, a):
    return (n + a - 1) / a * a
```

```pseudo
bases():
    if not sb:
        sb <- newValue(entry, nowhere, SB,
            uintptr, [])
    if not sp:
        sp <- newValue(entry, nowhere, SP,
            uintptr, [])

expandCalls():
    bases()
    wides <- empty()
    memOf <- empty()
    args <- []
    selects <- []
    calls <- []
    exits <- []
    for b in blocks:
        for v in b.values:
            if v.op in CALLS:
                append v to calls
            if v.op = Arg:
                append v to args
            if v.op = Store:
                x <- v.args[1]
                if x.op = SelectN and
                        not canBe(x.typ):
                    wides[x] <- v
            if v.op = SelectN:
                if v.typ = mem:
                    memOf[v.args[0]] <- v
                    v.num <- registers(
                        v.args[0])
                else: append v to selects
            if v.op = SelectNAddr:
                r <- resultOf(v)
                a <- address(entry, sp,
                    r.offset, v.typ)
                copyOf(v, a)
        if b.kind in [Ret, RetJmp]
                and b.controls[0].op
                    = MakeResult:
            append b to exits
    for v in args:
        p <- first(p for p in fn.args
            if p.sym = v.sym)
        stackPlace(p.offset ?? 0,
            ptr(v.typ))
        gather(entry.pos, entry, v, v,
            start, v.typ, cursor(p))
    for v in selects: select(v)
    for v in calls:
        pass(v)
        v.op <- CALLS[v.op]
        v.typ <- several([t for t in
            parts(v.sym.results)] + [mem])
    for b in exits: giveBack(b)

CALLS <- {StaticLECall: StaticCall,
    ClosureLECall: ClosureCall,
    InterLECall: InterCall,
    TailLECall: TailCall,
    TailLECallInter: TailCallInter}

cursor(p, base, offset, out):
    return Cursor(base: base,
        offset: offset ?? 0, regs: p.regs,
        at: 0, out: out)

registers(call):
    return sum(len(p.regs)
        for p in call.sym.results)
```

```pseudo
gather(p, b, from, v, m, t, c):
    if t.size = 0:
        return build(p, b, v, Empty, t)
    q <- pieces(t)
    if q:
        l <- []
        for x in q.list:
            w <- gather(p, b, from, none,
                m, x.typ, next(c, x.typ))
            append w to l
            if t.kind /= ARRAY:
                p <- marked(p, "-")
        v <- build(p, b, v, q.make, t, l)
    else if from.op = Arg:
        if c.regs:
            r <- c.regs[c.at]
            op, i <- register(r)
            v <- build(p, b, v, op, t, [],
                i, partOf(from.sym,
                    c.offset))
        else if not v:
            v <- newValue(from.block,
                from.pos, Arg, t, [],
                from.num + c.offset,
                from.sym)
    else if c.regs:
        v <- build(p, b, v, SelectN, t,
            [from.args[0]],
            resultNumber(from, c))
    else:
        r <- resultOf(from)
        a <- address(entry, sp,
            r.offset + c.offset, ptr(t))
        v <- build(p, b, v, Load, t,
            [a, m])
    return v

build(p, b, v, op, t, args, num, sym):
    if not v:
        return newValue(b, p, op, t, args,
            num, sym)
    become(v, op, args, num, sym)
    v.pos <- p
    v.typ <- t
    return v

register(r):
    if r startsWith "f":
        return [ArgFloatReg, number(r)]
    return [ArgIntReg, number(r)]

resultOf(v):
    return v.args[0].sym.results[v.num]

resultNumber(v, c):
    before <-
        v.args[0].sym.results[:v.num]
    return c.at + sum(len(p.regs)
        for p in before)
```

```pseudo
select(v):
    call <- v.args[0]
    r <- resultOf(v)
    if not call in memOf:
        m <- newValue(call.block,
            call.pos, SelectN, mem,
            [call], registers(call))
        memOf[call] <- m
    if not v in wides:
        if not r.regs:
            stackPlace(r.offset, ptr(v.typ))
        gather(call.pos, call.block, v, v,
            memOf[call], v.typ, cursor(r))
        return
    s <- wides[v]
    m <- unload(call.pos, call.block, v,
        s.args[2], v.typ,
        cursor(r, s.args[0]))
    copyOf(s, m)

unload(p, b, from, m, t, c):
    if t.size = 0: return m
    q <- pieces(t)
    if q:
        for x in q.list:
            m <- unload(p, b, from, m,
                x.typ, next(c, x.typ))
            if t.kind /= ARRAY:
                p <- marked(p, "-")
        return m
    w <- newValue(b, p, SelectN, t,
        [from.args[0]],
        resultNumber(from, c))
    a <- address(b, c.base, c.offset,
        ptr(t))
    return newValue(b, p, Store, mem,
        [a, w, m], 0, t)
```

```pseudo
spread(p, b, v, m, c):
    t <- v.typ
    if t.size = 0: return m
    if v.op = Dereference: v.op <- Load
    if not c.regs and not canBe(t):
        a <- address(b, c.base, c.offset,
            ptr(t))
        return newValue(b, p, Move, mem,
            [a, v.args[0], m], t.size, t)
    q <- pieces(t)
    if q:
        for x in q.list:
            w <- none
            if v.op = IMake
                    and x.op = IData:
                w <- wordOf(v.args[1])
            else:
                w <- newValue(b, p, x.op,
                    x.typ, [v], x.num)
            p <- marked(p, "-")
            m <- spread(p, b, w, m,
                next(c, w.typ))
        return m
    if c.regs:
        append v to c.out
        return m
    a <- address(b, c.base, c.offset,
        ptr(t))
    return newValue(b, p, Store, mem,
        [a, v, m], 0, t)

wordOf(v):
    while v.op in
            [StructMake, ArrayMake1]:
        v <- first(a for a in v.args
            if a.typ.size > 0)
    return v

pass(v):
    skip <- 0
    if v.op in [InterLECall,
            TailLECallInter]:
        skip <- 1
    if v.op = ClosureLECall: skip <- 2
    n <- len(v.args) - 1
    m <- v.args[n]
    old <- v.args[skip:n]
    base <- sp
    if v.op in
            [TailLECall, TailLECallInter]:
        base <- newValue(v.block, nowhere,
            GetCallerSP, uintptr, [m])
    out <- []
    for i in upto(0, len(old) - 1):
        r <- v.sym.args[i]
        a <- old[i]
        if not isThere(v, a, r):
            m <- spread(v.pos, v.block, a,
                m, cursor(r, base,
                    r.offset, out))
    replace(v, v.args[:skip] + out + [m],
        old)

isThere(v, a, r):
    return v.op = TailLECall
        and a.op = Arg
        and not r.regs and a.num = 0
        and a.sym.class = param
        and a.sym.at + frame = r.offset

replace(v, args, old):
    become(v, v.op, args, v.num, v.sym)
    for a in old:
        if a.uses = 0: drop(a)

drop(v):
    args <- v.args
    become(v, Invalid)
    for a in args:
        if a.uses = 0 and a.op /= Invalid:
            drop(a)
```

```pseudo
giveBack(b):
    v <- b.controls[0]
    n <- len(v.args) - 1
    m <- v.args[n]
    old <- v.args[:n]
    out <- []
    for i in upto(0, n - 1):
        a <- old[i]
        r <- fn.results[i]
        if a.op = Dereference:
            a.op <- Load
        if r.regs:
            m <- spread(v.pos, b, a, m,
                cursor(r, none, 0, out))
        else if not isResult(a, r):
            home <- newValue(b, v.pos,
                LocalAddr, ptr(r.typ),
                [sp, m], 0, r.sym)
            m <- spread(v.pos, b, a, m,
                cursor(r, home))
    replace(v, out + [m], old)
    v.typ <- several(parts(fn.results)
        + [mem])

isResult(a, r):
    return a.op = Load
        and a.args[0].op = LocalAddr
        and a.args[0].sym = r.sym

parts(places):
    l <- []
    for p in places:
        if p.regs: l <- l + words(p.typ)
    return l

words(t):
    q <- pieces(t)
    if not q: return [t]
    if t.kind = SLICE:
        return [bytePtr, int, int]
    if t.kind = INTER:
        return [rawptr, rawptr]
    l <- []
    for x in q.list: l <- l + words(x.typ)
    return l
```

```pseudo
tightenSelectors():
    seen <- empty()
    for b in blocks:
        for v in b.values:
            if v.op in [Select0, Select1,
                    SelectN]:
                tighten(v)

tighten(v):
    from <- v.args[0]
    n <- v.num
    if v.op = Select1: n <- 1
    key <- [from, n]
    if key in seen:
        copyOf(v, seen[key])
        return
    w <- v
    if v.block /= from.block:
        w <- newValue(from.block,
            marked(v.pos, "-"), v.op,
            v.typ, [from], v.num)
        copyOf(v, w)
    seen[key] <- w
```
