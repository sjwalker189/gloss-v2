title: Edges from statements and expressions
tab: Making the edges
chapter: 3.31
place: 2
need: Required.
search: How escape analysis in the Gloss compiler walks a function. Loop depth, the holes of assignments, addresses, dereferences, literals, conversions to an interface, ranges, returns and switches, and which operations hand a value on, throw it away or allocate.

{{escape-graph literalHolds in running/escape.gl | `return &Pair(a: &x, b: keptInt);`. The literal is a location of its own. Its address flows into the result, and the address of `x` into the literal.}}

The walk goes through each statement once, in the order of the source, and gives every expression a hole. This page has the statements and those expressions that call nobody.

## Where a node is

The depth counts the loops around a statement within its function:

```pseudo
walkFunc(b, f):
    e <- Walk(b: b, f: f, depth: 1,
        loops: empty())
    for n in nodes(f):
        if n.op = LABEL and not n.blank:
            e.loops[n.label] <- false
        if n.op = GOTO
                and n.label in e.loops:
            e.loops[n.label] <- true
    block(e, f.body)

block(e, l):
    old <- e.depth
    stmts(e, l)
    e.depth <- old

stmts(e, l):
    for n in l: stmt(e, n)

stmt(e, n):
    stmts(e, n.init)
    if n.op = BLOCK: stmts(e, n.list)
    if n.op = DCL:
        n.x.loc.depth <- e.depth
    if n.op = LABEL and not n.blank:
        if e.loops[n.label]:
            e.depth <- e.depth + 1
    if n.op = CHECKNIL: discard(e, n.x)
    if n.op = RECV: discard(e, n.x)
    if n.op = IF:
        discard(e, n.cond)
        block(e, n.body)
        block(e, n.else)
    if n.op = FOR:
        e.depth <- e.depth + 1
        discard(e, n.cond)
        if n.post: stmt(e, n.post)
        block(e, n.body)
        e.depth <- e.depth - 1
    if n.op = RANGE: range(e, n)
    if n.op = SWITCH: switch(e, n)
    if n.op = SELECT:
        for c in n.cases:
            if c.comm: stmt(e, c.comm)
            block(e, c.body)
    if n.op = SEND:
        discard(e, n.chan)
        expr(e, hole(e.b.heap), n.value)
    if n.op in [AS, ASOP]:
        assign(e, n, [n.x], [n.y])
    if n.op = AS2FUNC:
        stmts(e, n.rhs[0].init)
        ks <- [addr(e, x) for x in n.lhs]
        call(e, ks, n.rhs[0])
        markSet(ks, n)
    else if n.op in LISTS:
        assign(e, n, n.lhs, n.rhs)
    if n.op = RETURN:
        assign(e, n,
            [r.n for r in e.f.results],
            n.results ?? [])
    if n.op in CALLS: call(e, none, n)
    if n.op = TAILCALL:
        call(e, none, n.call)
    if n.op in [GO, DEFER]:
        goOrDefer(e, n)

markSet(ks, n):
    if n.op = AS and n.y = none
            and n.x.op = NAME
            and n.x.defn = none:
        return
    for k in ks:
        v <- k.to.n
        if not (v and v.defn = n
                and n.op /= RANGE):
            k.to.set <- true
```

`e` has the batch `b`, the function `f` and the `depth`. A `DCL` gives its variable the depth of the place where it stands.

A loop can also be made of a label and a jump back to it. Gloss has no `goto`, but the packages below the library do, and so do the functions that the compiler makes. `walkFunc` first looks which labels have a jump behind them in the text that leads back. Such a label makes the depth one greater until its block ends. Since a label is entered into `loops` as the walk comes to it, a jump that comes before its label is one forward, and makes no loop.

The condition and the step of a `FOR` are one deeper than the loop. The expression of a `RANGE` is not: it is computed once.

`n.init` of any node is walked before the node. These are statements that run first.

`markSet` notes which variables get a second value. What defines a variable does not count, and neither does `var a: int;`, which has no value. The loop that defines a variable does count, since it sets it in every turn. So the variable of a loop would never be captured by value, if [the copy](../turns/turns.md) in the body did not define it.

## Assignments

```pseudo
assign(e, n, xs, ys):
    ks <- [addr(e, x) for x in xs]
    for i in upto(0, len(xs) - 1):
        y <- none
        if i < len(ys): y <- ys[i]
        k <- ks[i]
        if y and xs[i]
                and isSelf(xs[i], y):
            saySelf(e, n)
            k <- hole(e.b.blank)
        expr(e, k, y)
    markSet(ks, n)

saySelf(e, n):
    say(e.b, n.pos,
        [e.f.name,
        " ignoring self-assignment in ",
        n])

addr(e, n):
    if n = none or n.op = NAME
            and n.blank:
        return hole(e.b.blank)
    if n.op = NAME and n.class /= global:
        return hole(canonical(n).loc)
    if n.op = DOT: return addr(e, n.x)
    if n.op = INDEX:
        discard(e, n.index)
        if n.x.typ.kind = ARRAY:
            return addr(e, n.x)
    if n.op in [INDEX, DEREF, DOTPTR]:
        expr(e, hole(e.b.mutator), n.x)
    if n.op = INDEXMAP:
        discard(e, n.x)
        m <- n.x
        while m.op = DOT or m.op = INDEX
                and m.x.typ.kind = ARRAY:
            m <- m.x
        if m.op = NAME
                and m.class /= global:
            canonical(m).loc.set <- true
        expr(e, hole(e.b.heap), n.index)
    return hole(e.b.heap)

discard(e, n):
    expr(e, hole(e.b.blank), n)
```

All holes are made before the first value is walked, in the order from left to right. A return is an assignment to the results. If there are fewer values than places, as in `a, ok = m[k]`, the first goes to the first place and the rest gets none.

`addr` gives the hole for what stands on the left:

| Left side | The value flows into |
| --- | --- |
| `x`, `x.a`, `x[i]` of an array | `x` |
| a global variable | the heap |
| `*p`, `p.a` through a pointer, `l[i]` of a list | the heap, and `p` is a pointer through which something is changed |
| `m[k]` | the heap, for the key too |
| `_` | nowhere |

{{check escape-says}}
| Function | What `-m` says |
| --- | --- |
| `fn f(p: *Pair) { var x = 1; p.a = &x; }` | `p does not escape` `moved to heap: x` |
| `fn f() int { var x = 1; var p = Pair(a: &x, b: &x); p.a = &x; return *p.b; }` | |
| `fn f() { var x = 1; val l = [kept]; l[0] = &x; }` | `[]*int{...} does not escape` `moved to heap: x` |
| `fn f() int { var x = 1; var a = Array<*int, 1>([&x]); a[0] = &x; return *a[0]; }` | |

In the third row the list is in the frame, and `x` could be too. But the store goes through the list's pointer, and there all knowledge ends.

An assignment to a map counts as setting the variable that holds it. The value of the variable stays the same, but a map of the frame that a closure has copied would be read there in an old state.

## A value put back where it came from

`b.b = b.b[1:]` cuts off the front of a list that `*b` has. By the rules above the pointer in `b.b` flows to the heap, and `b` would leak what it points to. But nothing new gets there: the pointer was in `*b` before. Such an assignment is left out:

```pseudo | `sameSafe` says [whether two expressions are one](../nodes/walks.md#whether-two-expressions-are-one).
isSelf(x, y):
    if x.op in [DEREF, DOTPTR]
            and x.x.op = NAME
            and (y.op in [SLICE, SLICE3,
            SLICESTR]
            or y.op in [SLICEARR,
            SLICE3ARR] and y.x.op /= ADDR)
            and y.x.op in [DEREF, DOTPTR]
            and x.x = y.x.x:
        return true
    if x.op /= y.op: return false
    if x.op in [DOT, DOTPTR]:
        return sameSafe(x.x, y.x)
    if x.op = INDEX:
        return harmless(x.index)
            and harmless(y.index)
            and sameSafe(x.x, y.x)
    return false

harmless(n):
    if n.op in [NAME, LITERAL, NIL]:
        return true
    if n.op in [ADD, SUB, OR, XOR, MUL,
            LSH, RSH, AND, ANDNOT, DIV,
            MOD]:
        return harmless(n.x)
            and harmless(n.y)
    if n.op = INDEX:
        return harmless(n.x)
            and harmless(n.index)
    return n.op in [CONVNOP, CONV, LEN,
        CAP, NOT, BITNOT, PLUS, NEG, DOT,
        DOTPTR, DEREF] and harmless(n.x)
```

There are two forms. The first is a cut of a field or of `*p`, put into any field of the same `p`, where `p` is a plain variable. An array that is cut must be reached without an `&` of its own, for then the list is new and points into the object itself. The second is a copy from one field to another of the same thing, or from one element to another, if the index calls nobody.

{{dump escape-messages selfCut selfField in running/escape.gl | ignoring self-assignment | Messages of such assignments.}}

## Expressions

```pseudo
expr(e, k, n):
    if n = none: return
    stmts(e, n.init)
    if k.derefs >= 0
            and not n.typ.pointers:
        k <- Hole(to: e.b.blank,
            derefs: k.derefs,
            address: k.address)
    if n.op = NAME:
        if n.class /= global
                and n.class /= func:
            flow(e.b, k, canonical(n).loc)
    else if n.op = ADDR:
        expr(e, address(k), n.x)
    else if n.op in [CONV, CONVNOP]
            and n.typ.kind = RAWPTR
            and n.x.typ.kind = UINTPTR:
        fromNumber(e, k, n.x)
    else if n.op in THROUGH:
        expr(e, reach(k, n), n.x)
        for c in [n.y, n.index, n.low,
                n.high, n.max]:
            discard(e, c)
    else if n.op = STRINGHEADER:
        expr(e, k, n.ptr)
        discard(e, n.len)
    else if n.op in LITERALS:
        build(e, k, n)
    else if n.op in NEWS:
        spill(e, k, n)
        for c in butInit(parts(n),
                n.init):
            discard(e, c)
    else if n.op = CONVIFACE:
        if n.x.typ.kind /= INTER
                and not n.x.typ.direct:
            k <- spill(e, k, n)
        expr(e, k, n.x)
    else if n.op = CLOSURE:
        closure(e, k, n)
    else if n.op = METHVALUE:
        methodValue(e, k, n)
    else: call(e, [k], n)

reach(k, n):
    if n.op in [DEREF, DOTPTR, SLICE2ARR]:
        return through(k, 1)
    if n.op = INDEX
            and n.x.typ.kind /= ARRAY:
        return through(k, 1)
    if n.op in [DOTTYPE, DOTTYPE2,
            DYNAMICDOTTYPE,
            DYNAMICDOTTYPE2]:
        return asserted(k, n.typ)
    return k

asserted(k, t):
    if t.kind = INTER or t.direct:
        return k
    return through(k, 1)

butInit(l, init):
    return l[len(init ?? []):]
```

At first a question that saves most of the work: a value without a pointer in it can carry no address. Its hole becomes `blank`, and only what is computed on the way still matters. But below 0 the address is wanted, and that of an `int` is a pointer.

Then the operation decides:

| Operations | What happens to the hole |
| --- | --- |
| a variable | an edge from it. A global one or a function has nothing to say |
| `&x` | one less |
| `*p`, `p.a` through a pointer, `l[i]` of a list, a list taken as an array | one more |
| `x.a`, `a[i]` of an array, cuts, conversions that keep the value | the same |
| `x.(T)` | one more if T is not kept in the interface itself |
| arithmetic, comparisons, `len`, a read of a map, a constant | everything in it is thrown away |
| what allocates | a location of its own |

`x.(T)` depends on [how an interface holds a value](../ref/descriptors.md). If T is one pointer, or another interface, the value is the word itself. Every other type lies behind it.

A conversion to an interface, `CONVIFACE`, is the reverse: it allocates room for the value, unless the value is one pointer or an interface already.

```pseudo | The tables are of operations, with the names of [the tree](../nodes/tree.md).
THROUGH <- [DOT, DOTINTER, DOTPTR, DEREF,
    INDEX, SLICE, SLICEARR, SLICE3,
    SLICE3ARR, SLICESTR, CONV, CONVNOP,
    DOTTYPE, DOTTYPE2, DYNAMICDOTTYPE,
    DYNAMICDOTTYPE2, SLICE2ARR,
    SLICE2ARRPTR, ITAB, IDATA, SPTR,
    UNSAFEADD, UNSAFESLICE, UNSAFESTRING,
    UNSAFESTRINGDATA, UNSAFESLICEDATA]
PLAIN <- [LITERAL, NIL, GETG, METHEXPR,
    LINKSYMOFFSET, DYNAMICTYPE, PLUS, NEG,
    BITNOT, NOT, ADD, SUB, OR, XOR, MUL,
    DIV, MOD, LSH, RSH, AND, ANDNOT, EQ,
    NE, LT, LE, GT, GE, ANDAND, OROR,
    INDEXMAP, RECV, MAKECHAN, LEN, CAP,
    REAL, IMAG, COMPLEX, RECOVER, CLOSE,
    DELETE, PRINT, PRINTLN]
LITERALS <- [ARRAYLIT, STRUCTLIT,
    SLICELIT, PTRLIT, MAPLIT]
NEWS <- [NEW, MAKESLICE, MAKEMAP,
    RUNES2STR, BYTES2STR, STR2RUNES,
    STR2BYTES, RUNESTR, ADDSTR]
CALLS <- [CALLFUNC, CALLINTER, INLCALL,
    CLEAR, CLOSE, COPY, DELETE, PANIC,
    PRINT, PRINTLN, RECOVER]

build(e, k, n):
    if n.op in [SLICELIT, PTRLIT, MAPLIT]:
        k <- spill(e, k, n)
    if n.op = PTRLIT: expr(e, k, n.x)
    for c in n.list:
        if n.op = MAPLIT:
            expr(e, hole(e.b.heap), c.key)
            expr(e, hole(e.b.heap),
                c.value)
        else if c.op in [KEY, STRUCTKEY]:
            expr(e, k, c.value)
        else:
            expr(e, k, c)
```

A cut of an array, `a[:]`, has an `&a` in it, so `SLICEARR` changes nothing itself. `s[i:j]` of a list is a list with the same pointer.

In a list literal the elements flow into the memory behind the list, which is the new location, and in an array or a struct into the hole of the whole. Keys and values of a map literal go to the heap. The map itself is a location, and may be in the frame.

`STRINGHEADER` is made by the compiler where [[an enum keeps a text in two slots => 3.28]]. `NEW`, `goto` and what has `UNSAFE` in its name stand in the packages below the library.

## Ranges, switches and channels

```pseudo
range(e, n):
    l <- newLoc(e, none, true)
    expr(e, hole(l), n.x)
    e.depth <- e.depth + 1
    ks <- [addr(e, n.key),
        addr(e, n.value)]
    if n.x.typ.kind = ARRAY:
        flow(e.b, ks[1], l)
    else: flow(e.b, through(ks[1], 1), l)
    markSet(ks, n)
    block(e, n.body)
    e.depth <- e.depth - 1

switch(e, n):
    if n.tag and n.tag.op = TYPESW:
        discard(e, n.tag.x)
    else:
        discard(e, n.tag)
    for c in n.cases:
        for x in c.list: discard(e, x)
        block(e, c.body)
```

A range evaluates its expression into a location that `persists`: it has to be there for all turns. The value flows from there with one dereference, and from an array with none. The key gets no edge. That of a list is a number, and that of a map was sent to the heap when it was put in.

A `match` over types comes here with its cases taken apart: `typeof(x)` is only looked at, and the variable of a case is an ordinary assignment in the case's body. `SELECT` has a statement for each case, and `SEND` puts its value on the heap, for another task takes it.

## What can be left out

`isSelf` may always say no. Then methods that cut their own lists leak their receiver's content, and in the runtime some of them must not.

## Testing your own

`running/escape.gl` has nearly two hundred functions, each about one of these rules. The recorder writes the answers behind `=== after`, and the messages behind `=== says`. A wrong hole seldom shows in the function itself: look at the notes of parameters, which name the way with its dereferences.
