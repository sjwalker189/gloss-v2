title: Asking an interface for its type
tab: Type assertions
chapter: 4.9
place: 9
need: Required. The cache is optional.
search: How the Gloss compiler builds a type assertion. Comparing the type word for a concrete type, asking the runtime for an interface with methods, the cache of answers that is searched first, and what a failed assertion calls.

{{build-ssa pointerOf in running/buildmade.gl :: b1: :: If | `val p, ok = x.(*int)`: the type word of `x` is compared with the address of the type `*int`.}}

An interface is two words. The second is the value, or a pointer to it. The first says what it is: of an interface without methods the type, of any other the itab, a table for this pair of interface and type, with the type at offset 8 and [a hash of it](../ref/descriptors.md) at offset 16.

`x.(T)` asks if it is a T. With one result a no is a panic. With two, the second says whether.

```pseudo
assertStmt(n):
    y <- n.rhs[0]
    v, ok <- assert(y, true)
    if canBe(y.typ): assign(n.lhs[0], v)
    else:
        copyTo(n.lhs[0], v.args[0], false)
    assign(n.lhs[1], ok)

assert(n, soft):
    v <- expr(n.x)
    w <- typeWord(n.typ)
    tab <- none
    if n.itab: tab <- expr(n.itab)
    if n.nilpanic:
        a <- new(ITab, bytePtr, [v])
        a <- nilCheck(a)
        b <- new(IData, bytePtr, [v])
        v <- new(IMake, v.typ, [a, b])
    if n.typ.empty:
        return toAny(n, v, w, soft)
    if n.typ.kind = INTER:
        return toInter(n, v, w, soft)
    return toType(n, v, w, tab, soft)
```

`nilpanic` comes from a call of a method where the compiler has worked out the type of the interface: such a call on nil must panic as a nil pointer does, not as a failed assertion.

## For a concrete type

```pseudo
toType(n, v, w, tab, soft):
    t <- n.typ
    from <- n.x.typ
    a <- new(ITab, bytePtr, [v])
    want <- tab
    if from.empty: want <- w
    p <- none
    if soft and not canBe(t):
        pushLine(n.pos)
        p <- newPlace(t)
        popLine()
    c <- new(EqPtr, bool, [a, want])
    yes <- newBlock()
    no <- newBlock()
    branch(c, yes, no, 1)
    if not soft:
        startBlock(no)
        f <- "panicdottypeI"
        if from.empty:
            f <- "panicdottypeE"
        callRuntime(f, [a, w,
            typeWord(from)], [], never)
        startBlock(yes)
        return [content(t, v), none]
    end <- newBlock()
    m <- mark()
    startBlock(yes)
    if p:
        q <- new(IData, ptr(t), [v])
        move(t, p, q)
    else: vars[m] <- content(t, v)
    vars[OK] <- truth(true)
    goto(end)
    startBlock(no)
    if p: clear(t, p)
    else: vars[m] <- zero(t)
    vars[OK] <- truth(false)
    goto(end)
    startBlock(end)
    if p: r <- load(t, p)
    else: r <- variable(m, t)
    return [r, variable(OK, bool)]

content(t, v):
    if t.direct: return new(IData, t, [v])
    p <- new(IData, ptr(t), [v])
    return load(t, p)
```

One comparison is enough. There is one record for each type in a program, and one itab for each pair, so the same address means the same type. If the interface has methods, what is wanted is the itab of that pair, `n.itab`, which the linker has.

A type that is one pointer lies in the second word itself (`direct`). Everything else lies in memory that nobody changes, and is loaded.

## For any

```pseudo
toAny(n, v, w, soft):
    from <- n.x.typ
    a <- new(ITab, bytePtr, [v])
    c <- new(NeqPtr, bool,
        [a, zero(bytePtr)])
    if from.empty and soft: return [v, c]
    yes <- newBlock()
    no <- newBlock()
    branch(c, yes, no, 1)
    if not soft:
        startBlock(no)
        callRuntime("panicnildottype",
            [w], [], never)
        startBlock(yes)
        if from.empty: return [v, none]
        p <- offset2(a, 8)
        b <- load(bytePtr, p)
        d <- new(IData, bytePtr, [v])
        r <- new(IMake, n.typ, [b, d])
        return [r, none]
    startBlock(yes)
    p <- offset2(a, 8)
    vars[TYP] <- load(bytePtr, p)
    endBlock()
    startBlock(no)
    vars[TYP] <- a
    endBlock()
    end <- newBlock()
    edge(yes, end)
    edge(no, end)
    startBlock(end)
    d <- new(IData, bytePtr, [v])
    b <- variable(TYP, bytePtr)
    return [new(IMake, n.typ, [b, d]), c]

offset2(p, n):
    return new(OffPtr, bytePtr, [p], n)
```

Every type will do, so only nil is a no. The first word has to become a type, if it was an itab.

## For an interface with methods

```pseudo
toInter(n, v, w, soft):
    from <- n.x.typ
    a <- new(ITab, bytePtr, [v])
    d <- new(IData, rawptr, [v])
    no <- newBlock()
    yes <- newBlock()
    end <- newBlock()
    c <- new(NeqPtr, bool,
        [a, zero(bytePtr)])
    branch(c, yes, no, 1)
    startBlock(no)
    if soft:
        vars[TYP] <- a
        goto(end)
    else:
        callRuntime("panicnildottype",
            [w], [], never)
    startBlock(yes)
    t <- a
    if not from.empty:
        t <- load(bytePtr, offset2(a, 8))
    s <- new(Addr, bytePtr, [sb], 0,
        n.descriptor)
    if caches: search(s, a, t, from, end)
    r <- callRuntime("typeAssert",
        [s, t], [bytePtr])[0]
    vars[TYP] <- r
    goto(end)
    startBlock(end)
    a <- variable(TYP, bytePtr)
    ok <- none
    if soft:
        ok <- new(NeqPtr, bool,
            [a, zero(bytePtr)])
    return [new(IMake, n.typ, [a, d]), ok]
```

Whether a type has all methods is a search, which the runtime does with `typeAssert`. It gets a descriptor of the question, and the type. It returns the itab, or nil, or panics itself: the descriptor says which.

The answer for a type never changes. So the descriptor has room for a pointer to a table of answers, and that is searched first:

```pseudo
search(s, a, t, from, end):
    head <- newBlock()
    body <- newBlock()
    hit <- newBlock()
    miss <- newBlock()
    both <- new(AtomicLoadPtr,
        several([bytePtr, mem]),
        [s, memory()])
    table <- new(Select0, bytePtr, [both])
    setMemory(new(Select1, mem, [both]))
    p <- offset(uint32, a, 16)
    h <- load(uint32, p)
    h <- new(ZeroExt32to64, uintptr, [h])
    vars[HASH] <- h
    mask <- load(uintptr, table)
    goto(head)
    startBlock(head)
    h <- variable(HASH, uintptr)
    i <- new(And64, uintptr, [h, mask])
    i <- new(Mul64, uintptr,
        [i, word(16)])
    i <- new(Add64, uintptr, [i, word(8)])
    e <- new(AddPtr, ptr(uintptr),
        [table, i])
    vars[HASH] <- new(Add64, uintptr,
        [h, word(1)])
    x <- load(uintptr, e)
    c <- new(EqPtr, bool, [t, x])
    branch(c, hit, body, 0)
    startBlock(body)
    c <- new(EqPtr, bool,
        [x, zero(bytePtr)])
    branch(c, miss, head, 0)
    startBlock(hit)
    p <- offset(bytePtr, e, 8)
    vars[TYP] <- load(bytePtr, p)
    goto(end)
    startBlock(miss)
```

The table is a mask, then pairs of a type and an itab from offset 8 on. The search begins at the hash and goes on by one until it finds the type, or an empty entry. The runtime fills the table, and replaces it as a whole when it grows, so one load of the pointer is enough. It must be `AtomicLoadPtr`: another thread may store it.

## What the pages leave out

A `match` over several interfaces is one node in the tree, `INTERFACESWITCH`. It works like `toInter` with a descriptor for all cases, whose answer is the number of the case and an itab. A chain of assertions does the same, and a first version can lower it to that. Types that are known only at run time, in code shared by several instances, come as `DYNAMICDOTTYPE`: `toType` with the type word taken from a node instead of the symbol.

`caches` can be no.

## Testing your own

Ask values of five types, and nil, for a pointer, a small struct, one of 100 bytes, `any`, and an interface with one method, with one result and with two, from `any` and from an interface with methods. That is every way through these steps. Do it twice, for the second time the cache answers.
