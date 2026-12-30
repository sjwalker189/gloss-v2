title: Expressions
tab: Building expressions
chapter: 4.9
place: 1
need: Required.
search: How the Gloss compiler turns an expression into SSA values. Which operation a plus or a comparison becomes for each type, division by zero and negative shifts, and and or, min and max, fields, lengths, and strings that share the bytes of a list.

{{build-ssa area :: b9: :: Plain | The arm `Rect(w, h) => w * h`. Reading `.t2` gives one placeholder, `w` and `h` are two selections, and `w * h` is `v25`.}}

`expr` takes a node and gives the value for it. It builds the parts first, from left to right, and then one operation for the node. So values stand in the order in which the program computes them. That matters for whatever can panic or read memory.

```pseudo | Whether a node has a position of its own: names do not, for that would be the place of their declaration, nor do literals that are a declared constant.
expr(n):
    own <- known(n.pos) and n.op /= NAME
        and not n.named
    if own: pushLine(n.pos)
    stmts(n.init)
    v <- exprOf(n)
    if own: popLine()
    return v
```

```pseudo
exprOf(n):
    t <- n.typ
    if n.op = NAME: return nameValue(n)
    if n.op = LINKSYMOFFSET:
        return load(t, addr(n))
    if n.op = CFUNC:
        return atEntry(Addr, t, [sb], 0,
            n.sym)
    if n.op in [NIL, STRUCTLIT, ARRAYLIT]:
        return zero(t)
    if n.op = LITERAL: return literal(n)
    if n.op in BINARY: return binary(n)
    if n.op in [ANDAND, OROR]:
        return shortCut(n)
    if n.op in [MIN, MAX]: return least(n)
    if n.op in [LSH, RSH]: return shift(n)
    if n.op = CONV:
        v <- expr(n.x)
        return convert(v, n.x.typ, t)
    if n.op = CONVNOP: return rename(n)
    if n.op in [NEG, NOT, BITNOT]:
        a <- expr(n.x)
        return new(opFor(n.op, t), a.typ,
            [a])
    if n.op = PLUS: return expr(n.x)
    if n.op = ADDR: return addr(n.x)
    if n.op = DEREF:
        return load(t, pointer(n))
    if n.op = DOT: return field(n)
    if n.op = DOTPTR:
        p <- offset(t, pointer(n),
            n.offset)
        return load(t, p)
    if n.op = INDEX: return element(n)
    if n.op in [LEN, CAP]: return size(n)
    if n.op in PARTS:
        a <- expr(n.x)
        return new(PARTS[n.op], t, [a])
    if n.op = SPTR:
        a <- expr(n.x)
        op <- StringPtr
        if n.x.typ.kind = SLICE:
            op <- SlicePtrUnchecked
            if n.bounded: op <- SlicePtr
        return new(op, t, [a])
    if n.op = MAKEFACE:
        a <- expr(n.x)
        b <- expr(n.y)
        return new(IMake, t, [a, b])
    if n.op = STRINGHEADER:
        p <- expr(n.ptr)
        l <- expr(n.len)
        return new(StringMake, t, [p, l])
    if n.op = SLICEHEADER:
        p <- expr(n.ptr)
        l <- expr(n.len)
        c <- expr(n.cap)
        return new(SliceMake, t,
            [p, l, c])
    if n.op = UNSAFEADD:
        p <- expr(n.x)
        i <- expr(n.y)
        i <- convert(i, i.typ, uintptr)
        return new(AddPtr, t, [p, i])
    if n.op in [BYTES2STRTMP,
            STR2BYTESTMP]:
        return borrow(n)
    if n.op in SLICINGS: return slicing(n)
    if n.op = RESULT:
        return resultOf(lastCall, n.index,
            t)
    if n.op in [CALLFUNC, CALLINTER]:
        return call(n, normal)
    if n.op = GETG:
        return new(GetG, t, [memory()])
    if n.op = DOTTYPE:
        return assert(n, false)[0]
    if n.op = APPEND:
        return grow(n, false)
    if n.op = NEW:
        return newObject(t.elem)
    stop "no such expression"

PARTS <- {ITAB: ITab, IDATA: IData}
```

A call among the arguments has been taken out by the lowering, so the order of calls is settled before this chapter. A statement `t = f()` stands before.

## Names and literals

```pseudo
nameValue(n):
    if n.class = func:
        return atEntry(Addr, ptr(n.typ),
            [sb], 0, n.called + "·f")
    if isValue(n):
        return variable(n, n.typ)
    return load(n.typ, addr(n))

load(t, p):
    return new(Load, t, [p, memory()])

literal(n):
    t <- n.typ
    if t.kind = BOOL:
        return truth(n.bool = 1)
    if t.kind = STRING:
        if n.string = '""': return zero(t)
        return atEntry(ConstString, t, [],
            0, n.string)
    if t.float: return float(t, n.float)
    return number(t, n.int)
```

A function used as a value is the address of its closure record, `f·f`, which holds only the address of the code.

## Operations by type

The tree has one `ADD`. The machine has one for each size, and another for floats. The [generic operations](../ref/ops-general.md) have the size in their name.

```pseudo
binary(n):
    a <- expr(n.x)
    b <- expr(n.y)
    op <- n.op
    t <- n.x.typ
    if op in [GE, GT]:
        a, b <- b, a
        if op = GE: op <- LE
        else: op <- LT
    if op in [EQ, NE, LT, LE]:
        return new(opFor(op, t), bool,
            [a, b])
    if op in [DIV, MOD] and not t.float:
        if not b.op startsWith Const
                or b.num = 0:
            z <- zero(n.typ)
            c <- new(opFor(NE, n.typ),
                bool,
                [b, z])
            check(c, "panicdivide")
    if op = ANDNOT:
        b <- new(opFor(BITNOT, b.typ),
            b.typ, [b])
        op <- AND
    return new(opFor(op, n.typ), a.typ,
        [a, b])

BINARY <- [ADD, SUB, MUL, DIV, MOD,
    AND, OR, XOR, ANDNOT,
    EQ, NE, LT, LE, GT, GE]

opFor(op, t):
    if op = NOT: return Not
    name <- STEMS[op]
    if op in [EQ, NE]:
        if t.kind = BOOL:
            return name + "B"
        if t.pointer: return name + "Ptr"
        if t.kind = INTER:
            return name + "Inter"
        if t.kind = SLICE:
            return name + "Slice"
    name <- name + text(t.bits)
    if t.float: return name + "F"
    if t.signed: return name
    if op in [DIV, MOD]: return name + "u"
    if op in [LT, LE]: return name + "U"
    return name

STEMS <- {ADD: Add, SUB: Sub, MUL: Mul,
    DIV: Div, MOD: Mod, AND: And, OR: Or,
    XOR: Xor, NEG: Neg, BITNOT: Com,
    EQ: Eq, NE: Neq, LT: Less, LE: Leq}
```

- There is no greater-than. `a > b` is `b < a`, with the sides exchanged after both were built.
- Signed and unsigned numbers differ in `Div`, `Mod`, `Less` and `Leq`, and in a shift to the right. Adding and multiplying are the same for both.
- `DIV` of integers needs a check, unless the divisor is a constant other than 0. The quotient of the smallest number and -1 [[is the machine's or the rules' concern => 4.14]].
- Strings and structs are not compared here: the lowering has made calls or single comparisons of them.

## A check that panics

```pseudo
check(c, name):
    b <- finish(If, c)
    b.likely <- 1
    next <- newBlock()
    key <- [name, lineOf(here())]
    if not key in panics:
        panics[key] <- newBlock()
        startBlock(panics[key])
        callRuntime(name, [], [], never)
    edge(b, next)
    edge(b, panics[key])
    startBlock(next)
```

All divisions of a line go to one block that calls `panicdivide`, for the traceback names only the line. Other checks have blocks of their own, since they pass on what was wrong.

## Shifts

```pseudo
shift(n):
    a <- expr(n.x)
    b <- expr(n.y)
    if b.typ.signed:
        z <- zero(b.typ)
        c <- new(opFor(LE, b.typ), bool,
            [z, b])
        check(c, "panicshift")
    op <- "Lsh" + text(n.typ.bits)
    if n.op = RSH:
        op <- "Rsh" + text(n.typ.bits)
        if not n.typ.signed:
            op <- op + "U"
    op <- op + "x" + text(b.typ.bits)
    return new(op, a.typ, [a, b])
```

The size of both operands is in the name: `Lsh64x8` shifts 64 bits by an 8-bit number. A count of 64 or more [has to give 0](../ref/rules-generic-shifts.md), or copies of the sign, which no machine does by itself. A negative count panics.

## And, or, and choices

```pseudo
shortCut(n):
    a <- expr(n.x)
    vars[n] <- a
    b <- finish(If, a)
    right <- newBlock()
    end <- newBlock()
    if n.op = ANDAND:
        edge(b, right)
        edge(b, end)
    else:
        edge(b, end)
        edge(b, right)
    startBlock(right)
    v <- expr(n.y)
    vars[n] <- v
    goto(end)
    startBlock(end)
    return variable(n, bool)

least(n):
    t <- n.typ
    x <- expr(n.args[0])
    for a in n.args[1:]:
        y <- expr(a)
        if t.float:
            op <- "Min" + text(t.bits)
                + "F"
            if n.op = MAX:
                op <- "Max" + text(t.bits)
                    + "F"
            x <- new(op, t, [x, y])
        else if t.kind = STRING:
            f <- "strmin"
            if n.op = MAX: f <- "strmax"
            x <- callRuntime(f, [x, y],
                [t])[0]
        else:
            c <- [y, x]
            if n.op = MAX: c <- [x, y]
            c <- new(opFor(LT, t), bool,
                c)
            x <- choose(c, y, x)
    return x

choose(c, x, y):
    m <- mark()
    yes <- newBlock()
    no <- newBlock()
    end <- newBlock()
    branch(c, yes, no, 0)
    startBlock(yes)
    vars[m] <- x
    goto(end)
    startBlock(no)
    vars[m] <- y
    goto(end)
    startBlock(end)
    return variable(m, x.typ)
```

`shortCut` is for an `&&` whose value is wanted, as in `return p == q` for two structs. The node is the variable that both ways set. In a condition `condition` does [without a value](flow.md#if).

`min` and `max` of floats are operations of their own, because of NaN and -0. For integers it is a comparison and a choice. The new value is compared first, so that of two equal ones the earlier stays.

## Conversions that change only the type

```pseudo
rename(n):
    v <- expr(n.x)
    if n.same: return v
    if n.typ.pointer /= n.x.typ.pointer:
        return new(Convert, n.typ,
            [v, memory()])
    return new(Copy, n.typ, [v])
```

From a pointer to a number the operation is `Convert`, which takes the memory. It must not be moved across a point where the garbage collector could run: a number keeps nothing alive.

## Fields

```pseudo
field(n):
    if hasPlace(n) and not isValue(n):
        return load(n.typ, addr(n))
    v <- expr(n.x)
    return new(StructSelect, n.typ, [v],
        n.field)

hasPlace(n):
    while n.op = DOT or n.op = INDEX
            and n.x.typ.kind = ARRAY:
        n <- n.x
    if n.op = INDEX:
        return n.x.typ.kind /= STRING
    if n.op = NAME: return n.class /= func
    return n.op in
        [DEREF, DOTPTR, LINKSYMOFFSET]
```

A field of a variable in the frame is loaded alone. A field of something that is no variable, such as the result of a call, is selected from the whole value.

## Lengths

```pseudo
size(n):
    a <- expr(n.x)
    t <- n.x.typ
    if t.kind = SLICE:
        if n.op = CAP:
            return new(SliceCap, int, [a])
        return new(SliceLen, int, [a])
    if t.kind = STRING:
        return new(StringLen, int, [a])
    return mapSize(n, a)

mapSize(n, m):
    z <- constant(ConstNil, uintptr, 0)
    c <- new(EqPtr, bool, [m, z])
    yes <- newBlock()
    no <- newBlock()
    end <- newBlock()
    branch(c, yes, no, 0 - 1)
    startBlock(yes)
    vars[n] <- zero(n.typ)
    goto(end)
    startBlock(no)
    v <- load(uint64, m)
    vars[n] <- convert(v, uint64, n.typ)
    goto(end)
    startBlock(end)
    return variable(n, n.typ)
```

A map is a pointer to a record that begins with the count, and a nil map has the length 0.

## Strings without a copy

```pseudo
borrow(n):
    v <- expr(n.x)
    if n.op = BYTES2STRTMP:
        p <- new(SlicePtr, bytePtr, [v])
        l <- new(SliceLen, int, [v])
        return new(StringMake, n.typ,
            [p, l])
    p <- new(StringPtr, bytePtr, [v])
    if not n.nonnil:
        z <- zero(bytePtr)
        c <- new(NeqPtr, bool, [p, z])
        z <- new(Addr, bytePtr, [sb], 0,
            "runtime.zerobase")
        p <- choose(c, p, z)
    l <- new(StringLen, int, [v])
    return new(SliceMake, n.typ,
        [p, l, l])
```

These two come from the lowering where it knows that nobody changes the bytes meanwhile, as in `m[string(b)]`. The pointer of an empty string may be nil, but a list made from a string is never the nil list. So it gets the address of `runtime.zerobase`, a place for things without size.

## What can be left out

`borrow`, `MIN` and `MAX` as operations, and the shared blocks of `check` are savings. Without them the lowering makes calls or copies, or there are more blocks.

`COMPLEX` numbers are no part of Gloss. The compiler still has them, for `internal/strconv`, and the pages leave them out. A call that the machine has an instruction for is [[an intrinsic => 4.11]].

## Testing your own

Make a small function for every operation and every type of number, 15 operations and 10 types, and compare the names of the operations. Then run them with the largest and the smallest number, 0, -1 and NaN, beside another compiler. The pages were checked with such functions: `running/buildmade.gl` has one for each case that the usual programs do not have.
