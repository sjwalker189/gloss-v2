title: Storing
tab: Building stores
chapter: 4.9
place: 4
need: Required.
search: What an assignment builds in the Gloss compiler. A new value for a variable or a store, a struct rebuilt for one field, large values copied in memory, overlapping arrays, and why a value with pointers is stored in two parts.

{{build-ssa storeN in running/buildmade.gl :: v12 :: v25 | The start of `h.n = n; h.t = t`. Of an interface the first word is no pointer that the collector follows, and it goes first; the second is one. Of a string the length goes first, then the pointer.}}

An assignment does one of three things. If the left side is a value, only the table `vars` changes. If it is a place, and the right side a value, there is a store. If the right side is too large for a value, memory is copied to memory.

```pseudo | `n.y` is `none` for the zero, as in `var a: T`. A literal that has nothing in it is the zero as well.
assignment(n):
    if n.x = n.y and n.x.op = NAME: return
    y <- n.y
    if y and y.op in
            [STRUCTLIT, ARRAYLIT,
                SLICELIT]:
        y <- none
    if y and y.op = APPEND
            and same(n.x, y.args[0])
            and not isValue(n.x):
        grow(y, true)
        return
    if n.x.op = NAME and n.x.blank:
        if y: expr(y)
        return
    t <- n.x.typ
    if n.y: t <- n.y.typ
    v <- none
    if not canBe(t):
        if y: v <- addr(y)
        copyTo(n.x, v, overlaps(n))
        return
    if y: v <- expr(y)
    else: v <- zero(t)
    assign(n.x, v, unchanged(n.x, y))
```

`x = x` is dropped only for a variable. For `p.f = p.f` the check for nil has to stay.

## A variable that is a value

```pseudo
assign(x, v, skip):
    if x.op = NAME and x.blank: return
    if isValue(x):
        assignPart(x, v)
        return
    if not skip: redefine(x)
    p <- addr(x)
    t <- x.typ
    store(t, p, v, skip,
        x.op = NAME and x.temp)

assignPart(x, v):
    e <- inEmpty(x)
    if e:
        pushLine(e.pos)
        pastEnd(e)
        popLine()
        return
    if x.op = NAME:
        vars[x] <- v
        note(x, v)
        return
    t <- x.x.typ
    if x.op = DOT:
        old <- expr(x.x)
        if x.typ.size = 0: return
        s <- new(StructMake, t)
        for i in upto(0,
                len(t.fields) - 1):
            f <- v
            if i /= x.field:
                f <- new(StructSelect,
                    t.fields[i].typ,
                    [old], i)
            append f to s.args
        assign(x.x, s)
        return
    pushLine(x.pos)
    i <- expr(x.index)
    if t.size = 0:
        expr(x.x)
        inBounds(i, number(int, t.len), 0,
            false)
    else:
        inBounds(i, number(int, 1), 0,
            false)
        a <- new(ArrayMake1, t, [v])
        assign(x.x, a)
    popLine()
```

An element of an array without elements, or a part of one, has [no place](places.md). The check of its index fails, and nothing is stored. That test comes first, for the element may be too large for a value: then v is `none`, or the address to copy from.

In `p.x = 1` the struct is no place, so it is rebuilt: a new value for p with one field changed and the others taken from the old one. This goes on outwards, for p may be a field itself. After the first cleaning only the parts are left that somebody reads.

## Copying memory

```pseudo
copyTo(x, p, over):
    if x.op = NAME and x.blank: return
    if isValue(x):
        assignPart(x, p)
        return
    redefine(x)
    q <- addr(x)
    if not p: clear(x.typ, q)
    else if over: moveOver(x.typ, q, p)
    else: move(x.typ, q, p)

redefine(x):
    t <- x.typ
    while x.op = DOT
            and len(x.x.typ.fields) = 1
            or x.op = INDEX
            and x.x.typ.kind = ARRAY
            and x.x.typ.len = 1:
        x <- x.x
    if x.op = NAME and onStack(x)
            and (t.pointers or shares(x)):
        begin(x)

shares(x):
    return x.class = auto
        and x.typ.size > 24
        and not x.addrtaken
        and not x.unmergeable
```

`redefine` says that the old content of a variable is gone, before it is overwritten as a whole. A struct with one field, or an array of one, is the whole variable too. It is needed for variables with pointers, and for large ones without, whose places [[several variables share => 4.21]] when their lives do not overlap.

`Move` copies whole blocks and may do so in any order, so the two sides must be the same place or apart. That is always so for a variable. For `*p = *q` with arrays inside one larger array it may be otherwise:

```pseudo | What is no array, or small enough for the machine to load whole before it stores, needs no call. A string's bytes are never written, so they do not count.
overlaps(n):
    if not n.y or n.x.op /= DEREF:
        return false
    y <- bare(n.y)
    if y.op /= DEREF: return false
    p <- bare(y.x)
    return p.op /= SPTR
        or p.x.typ.kind /= STRING

bare(n):
    while n.op = CONVNOP: n <- n.x
    return n

moveOver(t, p, q):
    if t.kind /= ARRAY or t.len < 2
            or t.size <= small:
        move(t, p, q)
    else if t.pointers:
        callRuntime("typedmemmove",
            [typeWord(t), p, q], [])
    else:
        callRuntime("memmove", [p, q,
            number(uintptr, t.size)], [])
```

The compiler has one more case. For arrays of up to 1,024 bytes it asks whether the two pointers can be seen to be apart, such as two constant offsets from one pointer, and then keeps the `Move`. This saves a call and changes no result.

## Storing in parts

While the garbage collector marks, each pointer that is written to the heap goes [[through the write barrier => 4.15]]. A string has a pointer and a number. If it were stored as one, the store of the length would lie between barriers. So a value with pointers is stored in two rounds, first everything that is no pointer, then the pointers. Then the barriers stand side by side and need one test together.

```pseudo
store(t, p, v, skip, quietly):
    if not skip
            and (not t.pointers
            or inFrame(p)):
        put(t, p, v)
        if quietly: hush()
        return
    putPlain(t, p, v, skip)
    if t.pointers and not PTR in skip:
        putPointers(t, p, v)

inFrame(p):
    while p.op in [OffPtr, AddPtr,
            PtrIndex, Copy]:
        p <- p.args[0]
    return p.op in [SP, LocalAddr,
        SelectNAddr, GetCallerSP]

put(t, p, v):
    setMemory(new(Store, mem,
        [p, v, memory()], 0, t))

clear(t, p):
    setMemory(new(Zero, mem,
        [p, memory()],
        t.size, t))

move(t, p, q):
    setMemory(new(Move, mem,
        [p, q, memory()], t.size, t))

hush():
    vars[MEM].pos <- marked(here(), "-")
```

What goes to the frame needs no barrier and is stored whole. `inFrame` follows the address back to see that.

```pseudo | In a struct both rounds go over the fields. The first computes the address of a pointer field too, and does not use it.
putPlain(t, p, v, skip):
    if t.pointer and not t.outside: return
    if t.kind = STRING:
        n <- new(StringLen, int, [v])
        put(int, offset(int, p, 8), n)
    else if t.kind = SLICE:
        n <- new(SliceLen, int, [v])
        put(int, offset(int, p, 8), n)
        if not CAP in skip:
            n <- new(SliceCap, int, [v])
            put(int, offset(int, p, 16),
                n)
    else if t.kind = INTER:
        w <- new(ITab, bytePtr, [v])
        put(uintptr, p, w)
    else if t.kind = STRUCT:
        for i in upto(0,
                len(t.fields) - 1):
            f <- t.fields[i]
            q <- offset(f.typ, p,
                f.offset)
            x <- new(StructSelect, f.typ,
                [v], i)
            putPlain(f.typ, q, x)
    else if t.kind = ARRAY:
        if t.size = 0: return
        x <- new(ArraySelect, t.elem, [v])
        putPlain(t.elem, p, x)
    else: put(t, p, v)

putPointers(t, p, v):
    if t.pointer and not t.outside:
        put(t, p, v)
    else if t.kind = STRING:
        q <- new(StringPtr, bytePtr, [v])
        put(bytePtr, p, q)
    else if t.kind = SLICE:
        e <- ptr(t.elem)
        q <- new(SlicePtr, e, [v])
        put(e, p, q)
    else if t.kind = INTER:
        d <- new(IData, bytePtr, [v])
        put(bytePtr, offset(bytePtr,
            p, 8), d)
    else if t.kind = STRUCT:
        for i in upto(0,
                len(t.fields) - 1):
            f <- t.fields[i]
            if f.typ.pointers:
                q <- offset(f.typ, p,
                    f.offset)
                x <- new(StructSelect,
                    f.typ, [v], i)
                putPointers(f.typ, q, x)
    else if t.size > 0:
        x <- new(ArraySelect, t.elem, [v])
        putPointers(t.elem, p, x)
```

The first word of an interface points to a type or a table of methods. Both live outside the collected heap or are held by other means, so it goes as a number.

## A list cut in place

```pseudo
unchanged(x, y):
    if not y or not y.op in
            [SLICE, SLICE3, SLICESTR]
            or not same(y.x, x):
        return []
    if y.low and (y.low.op /= LITERAL
            or y.low.int /= 0):
        return []
    skip <- [PTR]
    if not y.max: append CAP to skip
    return skip

same(a, b):
    if a.op /= b.op or a.typ /= b.typ:
        return false
    if a.op = NAME: return a = b
    if a.op in [DOT, DOTPTR]:
        return a.field = b.field
            and same(a.x, b.x)
    if a.op = LITERAL:
        return a.int = b.int
    if a.op = INDEX:
        return same(a.x, b.x)
            and same(a.index, b.index)
    return a.op = DEREF and same(a.x, b.x)
```

In `h.s = h.s[:n]` the pointer stays as it is. Then neither the pointer nor the capacity is stored, and there is no barrier. `same` says yes only if both nodes name one place without doubt. After the lowering only these few forms are left on both sides, and a literal among them is an index.

## What can be left out

`unchanged` always `[]` and `moveOver` always a call are right. The two rounds are an optimization, but if you store a string as one value the pass for barriers must take that apart. `hush` is for debuggers.

## Testing your own

Compare the stores of a struct with every kind of field, once in the frame and once behind a pointer. Then run a program that copies arrays of 2, 8, 9 and 200 words onto themselves, shifted by one element in both directions, and one that does nothing but replace pointers while the collector runs.
