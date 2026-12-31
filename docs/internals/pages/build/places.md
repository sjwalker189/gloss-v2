title: Addresses, nil and bounds
tab: Places and checks
chapter: 4.9
place: 2
need: Required.
search: How the Gloss compiler computes the address of a variable, a field or an element, where it checks for nil and for an index out of range, what a failed check passes to the runtime, and how a slice is cut without a pointer beyond its end.

{{build-ssa at in running/buildmade.gl | `s[i]` with a string and an index of 8 bits: wider, check, address, load. The block between them is the panic.}}

What lives in memory is read and written by its address. The builder has a second function beside `expr`: `addr` gives a pointer to what a node names. This page has it, and the two checks that make a pointer safe.

```pseudo
addr(n):
    if n.op = NAME: return place(n)
    pushLine(n.pos)
    p <- place(n)
    popLine()
    return p

place(n):
    t <- n.typ
    if n.op = NAME: return placeOf(n)
    if isValue(n): return noPlace(n)
    if n.op = LINKSYMOFFSET:
        p <- atEntry(Addr, ptr(t), [sb],
            0,
            n.sym)
        if n.offset = 0: return p
        return atEntry(OffPtr, ptr(t),
            [p],
            n.offset)
    if n.op = RESULT:
        return resultPlace(lastCall,
            n.index, t)
    if n.op = INDEX:
        if n.x.typ.kind = SLICE:
            a <- expr(n.x)
            i <- expr(n.index)
            l <- new(SliceLen, int, [a])
            i <- inBounds(i, l, 0,
                n.bounded)
            a <- new(SlicePtr, ptr(t),
                [a])
        else:
            a <- addr(n.x)
            i <- expr(n.index)
            l <- number(int, n.x.typ.len)
            i <- inBounds(i, l, 0,
                n.bounded)
        return new(PtrIndex, ptr(t),
            [a, i])
    if n.op = DEREF: return pointer(n)
    if n.op = DOT:
        return offset(t, addr(n.x),
            n.offset)
    if n.op = DOTPTR:
        return offset(t, pointer(n),
            n.offset)
    if n.op = CONVNOP:
        p <- addr(n.x)
        return new(Copy, ptr(t), [p])
    if n.op in [CALLFUNC, CALLINTER]:
        return call(n, normal, true)
    if n.op = DOTTYPE:
        return assert(n, false)[0].args[0]
    stop "no such place"

placeOf(x):
    if x.home: return expr(x.home)
    t <- ptr(x.typ)
    if x.class = global:
        return atEntry(Addr, t, [sb], 0,
            x.sym)
    if x.class = param: return x.address
    v <- new(LocalAddr, t, [sp, memory()],
        0, x)
    if x.temp: v.pos <- marked(v.pos, "-")
    return v

noPlace(n):
    e <- inEmpty(n)
    if e: pastEnd(e)
    return new(Addr, ptr(n.typ), [sb], 0,
        "runtime.zerobase")

inEmpty(n):
    e <- none
    while n.op = DOT or n.op = INDEX
            and n.x.typ.kind = ARRAY:
        if n.op = INDEX
                and n.x.typ.len = 0:
            e <- n
        n <- n.x
    return e

pastEnd(n):
    expr(n.x)
    i <- expr(n.index)
    l <- number(int, n.x.typ.len)
    inBounds(i, l, 0, n.bounded)
```

A variable of the frame gets a new `LocalAddr` for each use, with the memory of this moment as an argument. That keeps the address behind the `VarDef` that begins its life. Globals and parameters live as long as the function runs, so their addresses stand in the entry.

`noPlace` is for one odd case. An array without elements is [a value](state.md#which-variables-are-values), so its elements have no place, however large they are. Yet a program may say `a[i]`. Such code always panics, and the check that does it is all that counts. The address behind it is never used.

`inEmpty` finds the index to check. The node may be a part of such an element, as in `a[i].f` or `a[i][j]`, and then the check belongs to `a[i]` further in. Without the search the program would read zeros and go on. If several arrays on the way are empty, the innermost is taken, since its index is checked first. [Storing](stores.md) needs the same search.

## Nil

```pseudo
pointer(n):
    p <- expr(n.x)
    if n.bounded or n.x.nonnil: return p
    return nilCheck(p)

nilCheck(p):
    if fn.nonilchecks: return p
    return new(NilCheck, p.typ,
        [p, memory()])
```

`NilCheck` gives its argument back, and what uses the pointer takes the result of the check. So nothing can move before it. Most checks cost nothing in the end: [[the access itself faults => 4.26]] if the offset is small, and the signal becomes the panic. `nonnil` and `bounded` come from the front, which knows that `&x` is no nil.

## Bounds

```pseudo
inBounds(i, len, kind, sure):
    if i.typ.bits < 64:
        op <- "ZeroExt"
        if i.typ.signed: op <- "SignExt"
        i <- new(op + text(i.typ.bits)
            + "to64", int, [i])
    if sure: return i
    next <- newBlock()
    bad <- newBlock()
    if not i.typ.signed: kind <- kind + 1
    op <- IsSliceInBounds
    if kind < 2: op <- IsInBounds
    c <- new(op, bool, [i, len])
    branch(c, next, bad, 1)
    startBlock(bad)
    m <- new(PanicBounds, mem,
        [i, len, memory()], kind)
    finish(Exit, m)
    startBlock(next)
    return i
```

First the index gets 64 bits, by its own sign. `IsInBounds` is 0 <= i < len as one unsigned comparison, and `IsSliceInBounds` is 0 <= i <= len.

`PanicBounds` gets both numbers and says what failed:

{{check build-bounds}}
| Number | Failed |
| --- | --- |
| 0 | `s[x]` with x beyond the length |
| 2 | `s[:x]`, x beyond the length |
| 4 | `s[:x]`, x beyond the capacity |
| 6 | `s[x:y]`, x beyond y |
| 8 | `s[i:j:x]`, x beyond the length of an array |
| 10 | `s[i:j:x]`, x beyond the capacity |
| 12 | `s[:x:y]`, x beyond y |
| 14 | `s[x:y:k]`, x beyond y |
| 16 | a list too short for the array it is taken as |

The next odd number means the same of an unsigned x with 64 bits. The runtime prints the number, and must know whether all bits set are -1 or a very large number. An x with fewer bits is an `int` by then, so it has the even number.

`n.bounded` comes from the lowering, for an index that cannot be wrong. The index is made wider even then.

## Elements

```pseudo
element(n):
    t <- n.x.typ
    if t.kind = STRING: return byteOf(n)
    if t.kind = SLICE or not canBe(t):
        return load(t.elem, addr(n))
    a <- expr(n.x)
    i <- expr(n.index)
    l <- number(int, t.len)
    if t.len = 0:
        inBounds(i, l, 0, false)
        p <- zero(ptr(n.typ))
        return load(n.typ, p)
    inBounds(i, l, 0, n.bounded)
    return new(ArraySelect, n.typ, [a])

byteOf(n):
    if n.bounded and n.x.op = LITERAL
            and n.index.op = LITERAL:
        b <- byteAt(n.x.string,
            n.index.int)
        return new(Const8, uint8, [],
            wrap(b, 8))
    a <- expr(n.x)
    i <- expr(n.index)
    l <- new(StringLen, int, [a])
    i <- inBounds(i, l, 0, n.bounded)
    p <- new(StringPtr, bytePtr, [a])
    if n.index.op = LITERAL:
        p <- offset(uint8, p, n.index.int)
    else:
        p <- new(AddPtr, bytePtr, [p, i])
    return load(uint8, p)
```

An array that is a value has one element at most, so after the check the answer is that element. A list that is no variable, such as `f()[i]`, goes through `addr`, which only needs its pointer.

## Slices

```pseudo
slicing(n):
    v <- expr(n.x)
    if n.op = SLICE2ARRPTR:
        l <- number(int, n.typ.elem.len)
        c <- new(SliceLen, int, [v])
        inBounds(l, c, 16, false)
        op <- SlicePtr
        if n.typ.elem.len = 0:
            op <- SlicePtrUnchecked
        return new(op, n.typ, [v])
    i <- none
    j <- none
    k <- none
    if n.low: i <- expr(n.low)
    if n.high: j <- expr(n.high)
    if n.max: k <- expr(n.max)
    r <- cut(v, i, j, k, n)
    if n.op = SLICESTR:
        return new(StringMake, n.typ,
            r[:2])
    return new(SliceMake, n.typ, r)

SLICINGS <- [SLICE, SLICEARR, SLICESTR,
    SLICE3, SLICE3ARR, SLICE2ARRPTR]

cut(v, i, j, k, n):
    t <- v.typ
    given <- j
    three <- k /= none
    inLen <- n.inlen and t.kind = SLICE
    if t.kind = SLICE:
        e <- t.elem
        p <- new(SlicePtr, ptr(e), [v])
        len <- new(SliceLen, int, [v])
        cap <- new(SliceCap, int, [v])
    else if t.kind = STRING:
        e <- uint8
        p <- new(StringPtr, ptr(e), [v])
        len <- new(StringLen, int, [v])
        cap <- len
    else:
        e <- t.elem.elem
        v <- nilCheck(v)
        p <- new(Copy, ptr(e), [v])
        len <- number(int, t.elem.len)
        cap <- len
    if not i: i <- number(int, 0)
    if not j: j <- len
    if not k: k <- cap
    up <- 0
    if t.kind = SLICE: up <- 2
    if three:
        if k /= cap:
            k <- inBounds(k, cap, 8 + up,
                n.bounded)
        if j /= k:
            j <- inBounds(j, k, 12,
                n.bounded)
        if inLen and given:
            j <- inBounds(j, len, 2,
                n.bounded)
        i <- inBounds(i, j, 14, n.bounded)
    else:
        if j /= k:
            if inLen:
                if j /= len:
                    j <- inBounds(j,
                        len, 2,
                        n.bounded)
            else:
                j <- inBounds(j, k,
                    2 + up,
                    n.bounded)
        i <- inBounds(i, j, 6, n.bounded)
    l <- new(Sub64, int, [j, i])
    c <- l
    if j /= k and t.kind /= STRING:
        c <- new(Sub64, int, [k, i])
    if i.op = Const64 and i.num = 0:
        return [p, l, c]
    w <- number(int, e.size)
    d <- new(Mul64, int, [i, w])
    m <- new(Slicemask, int, [c])
    d <- new(And64, int, [d, m])
    return [new(AddPtr, p.typ, [p, d]), l,
        c]
```

1. Take pointer, length and capacity from what is cut. An array comes as a pointer to it.
2. Fill in what is not given: 0, the length, the capacity.
3. Check from right to left: the capacity against the old one, the end against that, the start against the end. What was not given needs no check.
4. The new length is j - i, the new capacity k - i.
5. The new pointer is i elements further, but only if the new capacity is not 0.

The last step is the one that is easy to forget. `s[len(s):]` of a full list would point behind the list's memory, at the next object, and would keep that alive for the garbage collector. `Slicemask` is all ones if its argument is above 0, and 0 otherwise, so `And64` makes the distance 0 without a jump.

With `inlen` the end of a list may not be beyond its length. The front asks for this if the elements have no zero value: behind the length there is nothing that could be read. In `s[:j]` this check takes the place of the one against the capacity. In `s[:j:k]` it comes in addition.

## What it costs

A check is a comparison and a jump that is never taken. The block of the panic is cold and stands at the end of the function. Chapter 4.24 [[removes checks that cannot fail => 4.24]].

## Testing your own

Check first that a checked access panics with the right words, at every limit: -1, 0, `len - 1`, `len`, `len + 1`, and the same with an index of 8 bits without a sign. For slices do this with all three positions, on an empty list, on a full one and on one with room behind it.
