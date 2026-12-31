title: Write barriers
tab: Write barriers
chapter: 4.15
place: 1
need: Required.
search: What happens to values of several words in the Gloss compiler, step by step, with the algorithm, a worked example, its cost and its test, for those who write their own compiler and need every detail of it.

```pseudo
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

```pseudo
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

```pseudo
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

```pseudo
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

```pseudo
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
        else if high /= none and not v.op in
                [VarDef, VarLive]:
            others <- others + 1
            if v.op /= Store or others > 2
                    or moves:
                return l[low:high + 1]
    return l[low:high + 1]
```

```pseudo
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

```pseudo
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

```pseudo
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
