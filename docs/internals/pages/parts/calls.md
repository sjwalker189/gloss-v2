title: Expanding calls
tab: Calls taken apart
chapter: 4.13
place: 2
need: Required. Until this pass a call has its arguments as the source has them, and no register or place on the stack is named.
search: How the Gloss compiler gives the parameters of a function, the arguments and results of its calls and its own results their registers and places on the stack. Late expanded calls, strings and structs spread over registers, arguments that are copied to the stack, results too large for a value, tail calls, and why a selection must stand beside its call.

{{dump ssa givesMixed expand calls in running/partsmade.gl :: v24 = StructSelect :: v13 = StaticCall | v13 = StaticCall, v25 v26 v27 v28 v29 v31 | `takesMixed(*m, o, Nothing())`. The call had three arguments, `v12`, `v8` and `v10`. Now it has a value for each register: two for the string in the first struct, one for each of its other fields, and two bytes from the second struct. The third argument has no size, and is not passed at all.}}

The [builder](../build/calls.md) writes a call with the arguments of the source: `StaticLECall v12 v8 v10 v1`, a struct, a struct, a struct and the memory. LE is for *late expansion*. In this form a pass can see that two calls do the same, or that a result is not used, without knowing registers. [[passes:expand calls]] ends it. It asks the [assignment](../ssa/convention.md#the-assignment) of each call, and of the function itself, where everything goes. Then it makes the calls, the parameters and the results ones of single words.

Five things have to change:

| Before | After |
| --- | --- |
| `Arg`, a parameter in one piece | `ArgIntReg` and `ArgFloatReg` for each word in a register, `Arg` for each word on the stack, and make operations of them |
| `SelectN`, a result of a call in one piece | a `SelectN` for each register, a `Load` for each word on the stack, and make operations |
| `SelectNAddr`, the address of a result on the stack | that address, reckoned from the stack pointer |
| `StaticLECall` and its like | `StaticCall`: words in registers as arguments, and a chain of stores before it for those on the stack |
| `MakeResult` | the same: words for the registers, and stores into the places of the others |

The pseudocode uses the words of [the page before](aggregates.md#what-these-pages-borrow). A **place** says where an argument or a result goes. It has a type `typ`, a list `regs` of registers, such as `i0`, `i1`, `f0`, and an `offset` if the list is empty. The places of a call are `v.sym.args` and `v.sym.results`, and those of the function itself `fn.args` and `fn.results`, which also have the variable as `sym`. The offsets of a call count from the stack pointer, so on arm64 they begin at 8, above the address to return to. `partOf(sym, n)` is what a dump shows as `{s+8}`.

## A cursor

An aggregate and its registers are walked side by side. The **cursor** knows where the next piece goes: `regs` and `at`, the registers and the next one of them, or `base` and `offset`, a place in memory. `out` is a list for the values that go into registers.

```pseudo | `next` gives the cursor of a piece of type t and moves c behind it.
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

`count` is the number of registers that a type takes. It is 0 for a type without a size, 1 for a word. `at` moves on by it even where a piece is only stepped over.

The offset is moved up to the alignment of the piece before and after. So the padding between fields is found again without asking the struct.

```pseudo | `address` is the address n bytes above another. An address in the frame of a call has only one form, so that equal ones are one value.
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

## The pass

```pseudo | The order of the lists is the order in which values are numbered. `entry.pos` is the position of the function's head.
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

1. Walk all values once and make lists: the calls, the parameters, the results, the ends of the function. Nothing is rewritten in this walk except `SelectNAddr`. The memory of a call was `SelectN` with the number of its results. Now it gets the number of **registers** of its results, for that is what the call gives before its memory.
2. Take each parameter apart in the entry. `stackPlace` is called for its side effect: it makes the address of the place on the stack, whether it is used or not. A dead value costs nothing, but its number is taken. Leave the line out if your numbers need not agree.
3. Take each result of a call apart.
4. Then the calls, with arguments that are make operations by now. Its type becomes the list of the words in registers, and the memory.
5. Last the ends of the function, for a result may be the result of a call.

### What comes in

```pseudo | `v` is the value to use for the result, or `none` for a new one.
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

`gather` goes down to the words and builds the aggregate on the way back, so the pieces are made before what is made of them, and the value that was there at the start becomes the outermost make operation. Everyone who used it still does. The word itself depends on where it comes from:

- **A parameter in registers**: `ArgIntReg` or `ArgFloatReg` with the number of the register within its sort. The aux is the variable and the offset in it, for the names in a dump and for the [[spill area]].
- **A parameter on the stack**: an `Arg` again, of the word alone, with a larger offset. A later pass [[makes a load of it => 4.16]].
- **A result in registers**: `SelectN` with the number of the register among those of all results.
- **A result on the stack**: a load from the frame, with the memory **after** the call. With an older memory the load could be moved before the call.

### A result that is too large for a value

`five` returns a struct of five pointers. They fit into five registers, but [a value has four fields](../build/state.md#which-variables-are-values) at most. So nobody may hold the whole result, not even for a moment. The builder has seen to it that such a `SelectN` has one use, a store:

{{dump ssa wholeFive early fuse in running/partsmade.gl :: = StaticLECall :: MakeResult | SelectN <Five>, Store | `*to = five(p)` before the pass. The store has the whole struct as its operand. A result like this that lies on the stack is a `SelectNAddr` instead, and is copied.}}

```pseudo | `wides` has the store of each result that is no value.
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
            stackPlace(r.offset,
                ptr(v.typ))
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

`unload` stores each register where its piece belongs, and the old store becomes a copy of the last memory. The new stores stand in the block of the call, and take the memory that the old one had.

### What goes out

```pseudo | `v.args[:skip]` are the arguments that the machine wants and the source does not have: the address of the code, and for a closure also that of its data.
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

1. **On the stack, and no value** (`Dereference`, or a load of the same type): a `Move` from its place to its place in the frame.
2. **An aggregate** is taken apart, with a selection for each piece, although its make operation may be there to be looked at. The rules will do that. The one exception is the second word of an interface: if it was made of a struct around a pointer, the pointer is wanted, so `wordOf` goes through the shells. A piece without a size, which such a struct may have, is not the pointer.
3. **A word for a register** is added to the list `out`.
4. **A word for the stack** is stored. The stores form a chain, and the call takes the last memory.

So all stores of arguments happen before the call, in the order of the arguments, and no other call can come between them: it would use the same bytes of the frame. The builder has made sure of that, for [it computes arguments with calls in them first](../build/calls.md).

In a **tail call** the function's own frame is gone when the call happens. Its arguments go into the places where this function's own parameters are, `GetCallerSP` instead of `SP`. A wrapper that hands on its parameters would copy each to itself. `isThere` finds that. The parameter must lie at just this place, and it must go to the stack.

`replace` gives the call its new arguments. The old aggregates may be without a use then, and `drop` makes them `Invalid`, together with what only they have used. This is more than tidiness: a `Dereference` that is left would be a value that nobody may have.

```pseudo | `isResult` is true if the result is loaded from the very place where it has to be.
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

The results of the function go the same way. A result on the stack is written to its own variable, `{~r0}`. A named result that lives in memory is there already.

A string among the results gives the words `*uint8` and `int`. A list gives `*uint8` as well, whatever its elements are, and an interface two pointers without a type. This matters for a call: whoever makes the types of its results otherwise gets another text in the dump, and no other code.

## An example

`givesMixed(m: *Mixed, o: Odd)` calls `takesMixed(*m, o, Nothing())`. `Mixed` has a string, an `i32` and an `f32`; `Odd` has two bytes with an array of nothing between them.

1. `m` is one word, and `v7` becomes `ArgIntReg {m+0} [0]`.
2. `o` has three pieces. The first is in register `i1`. The second has no size and is `Empty`, and `at` stays. The third is in `i2`, at offset 8: the array of nothing is one of `int`, and its alignment has moved the offset. `v8` is now `StructMake v21 v22 v23`.
3. The call has 3 + 1 words from `v12`, a load that was taken apart before, two from `v8`, and none from the empty struct. `f32` goes into `f0`, and still it stands between the others. The list has the order of the pieces, and `v.sym` knows which register each is for.
4. `v12`, `v8` and `v10` had one use each. `v10` is gone. The others are used by their selections until the rules have run.

The dump shows many dead values, such as `v20 = OffPtr <*Odd> [0] v18`: the addresses that nobody needed.

With an array the place is on the stack:

{{dump ssa givesArray expand calls in running/partsmade.gl :: v4 = OffPtr :: v11 = StaticCall | v2 = Move, {[3]int} [24], v3 = OffPtr | `passArray(*a, 1)`. The array is copied to 8 bytes above the stack pointer on arm64. The index goes into the first register, as if the array were not there.}}

## Selections beside their call

Much later, before the [[registers => 4.20]] are given out, a rule has to hold that has nothing to do with aggregates. **A selection from a value with several results stands in the block of that value, and there is one for each result.** The results are in registers for a moment only, and the selection says where they go. Passes in between may have broken this: two blocks with the same selection, or a selection that [[moved to its use => 4.18]].

```pseudo | `seen` has the selection that is kept, by the value and the number.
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

The first selection found is kept, or a copy of it made beside its value. All others become a copy of that one. For a call this only removes doubles. A selection from a call in another block cannot be mended here, and the compiler stops: between the two the registers have been used again. What does get moved is a selection from a pair that costs nothing, such as the two halves of a product.

## What goes wrong otherwise

- **`at` moved by 1 for each piece.** A string takes two registers, an empty struct none. All that comes after it is in the wrong register, and only calls with such a piece in the middle show it.
- **A result loaded with the memory before the call.** It is mostly right, until a pass moves the load.
- **A call that is an argument of a call.** If the builder has not computed it before, its arguments on the stack overwrite those of the outer call.
- **A self copy that is none.** The compiler has this fault. In `isThere` it does not ask whether the argument goes into a register, `not r.regs`. For such a one its offset is 0. On amd64, where `frame` is 0, a parameter that came on the stack at offset 0 and is handed on in a register looks as if it were there already. It is then missing from the call. No source program is known that does it, for a wrapper hands on its parameters where it got them, and the check of this site shows it with a function written by hand.

## Cost, and what to leave out

The pass took 1.3% of the time of all passes for `std.http`, but it leaves work: in the functions of the check it adds a fifth to the number of values. `decompose builtin` and `late opt` take them away again.

A first version can pass everything on the stack. Then `gather` and `spread` have only their branches for memory, and there is no cursor for registers. It cannot call the assembly functions of the runtime, which want their arguments in registers. Leave out tail calls until you make [[wrappers => 3.22]]. The compiler has more that is not here: copies of memory that may change while they are read, and vectors.

## Testing your own

Compare with the compiler by [the text form](form.md). Every parameter and result has its registers written there, so you can test this pass before you have written the assignment. The functions that find mistakes are the ones at a limit:

- as many words as there are registers, one less and one more, with a string as the last;
- a piece without a size as the first, in the middle, as the last, and alone;
- a byte before an `int`, on the stack;
- a struct of five words as a result: stored, one field of it used, and not used;
- a struct of five words in registers as an argument, and an array;
- an interface around a struct around a pointer, with an empty field before the pointer.
