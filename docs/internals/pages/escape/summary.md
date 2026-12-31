title: The answers and the summary of a parameter
tab: The answers
chapter: 3.31
place: 5
need: Required.
search: What escape analysis in the Gloss compiler leaves behind. What is too large for the frame, constants found for sizes and interfaces, the note of each parameter in export data byte by byte, the words on the nodes, the messages of -m, and how to test a rebuilt version.

{{dump escape-tree after giveLess in running/escape.gl :: func :: param n0 | note | `fn giveLess(p: **int) (**int, *int) { keptInt = *p; return p, *p; }`. Byte 0 of the note is 2: the heap gets `*p`. Byte 3 is 1: the first result is `p` itself. Byte 4 is 2, but the heap has that already, so it is left out.}}

When the graph is solved, every location knows whether it escapes. Three things are left to do: the parameters' summaries, for callers in other groups and packages, a word on each node, for [[the lowering => 3.34]], and the messages. Two things come before the search: sizes, and constants.

## Too large for the frame

```pseudo
mustHeap(p, n):
    if n = none: return false
    if n.op = NAME
            and n.class in [param,
            result]:
        return false
    if n.typ.size > p.most: return true
    size <- 0
    if n.op in [NEW, PTRLIT]:
        size <- n.typ.elem.size
    if n.op = CLOSURE:
        size <- closureSize(n.func)
    if n.op = METHVALUE:
        size <- 8 + n.x.typ.size
    if n.op = MAKESLICE:
        one <- n.typ.elem.size
        if one = 0: return true
        r <- n.cap ?? n.len
        most <- p.hidden / one
        if r.op = LITERAL
                and r.number < power(31):
            return r.number > most
    return size > p.hidden

closureSize(f):
    size <- 8
    for c in f.captured:
        if c.of.byval:
            t <- c.of.typ
            size <- roundUp(size, t.align)
                + t.size
        else:
            size <- roundUp(size, 8) + 8
    return size

roundUp(n, a):
    return (n + a - 1) / a * a
```

{{check escape-limits}}
| In the compiler | Bytes | Small |
| --- | --- | --- |
| `maxStackVarSize` | 131,072 | 65,536 |
| `maxImplicitStackVarSize` | 65,536 | 16,384 |

The first is `most`, for a variable and for the value of any expression. The second is `hidden`, for what an allocation without a name makes. The last column holds with the flag `-smallframes`.

What has exactly the limit still fits. The elements of a list with a constant size count together: `size * number`, computed by a division so that it cannot run over. A list whose elements have no size goes to the heap.

A list whose size is not known may be in the frame too: `make(List<int>, n)` does not go to the heap here if nothing else sends it there. [[Walk => 3.35]] then sets 32 bytes of the frame aside, and asks when the program runs whether the list fits. If not, it takes the heap after all. Parameters and results are never sent there for their size, since the caller has made room for them.

The type of a closure is a struct with the address of the code and then the captured variables in their order, as values or as pointers of 8 bytes. A method value has the receiver behind the code. Both sizes would be rounded up to a multiple of 8. The limit is one, so that changes nothing here.

The compiler also asks whether the type has to stand at a multiple of more than 8, which no frame can promise. No type of Gloss does.

## Constants

```pseudo
useConstant(b, n, f):
    if n = none: return
    if n.op = MAKESLICE:
        r <- n.cap ?? n.len
        if r.op = LITERAL: return
        o <- onceFor(b.p, f)
        v <- staticValue(o, r)
        size <- none
        if v.op = LITERAL: size <- v
        if v.op = LEN:
            x <- staticValue(o, v.x)
            if x.op = SLICELIT:
                size <- Node(op: LITERAL,
                    typ: int, sort: "int",
                    number: x.count,
                    plain: text(x.count))
        if size and size.number >= 0:
            c <- keepValue(n, r, size, f)
            if n.cap: n.cap <- c
            else: n.len <- c
    if n.op = CONVIFACE:
        if n.x.op = LITERAL: return
        v <- staticValue(onceFor(b.p, f),
            n.x)
        if v.op = LITERAL:
            n.x <- keepValue(n, n.x, v, f)

keepValue(n, x, v, f):
    w <- tempAt(f, n.pos, x.typ)
    w.defn <- Node(op: AS, pos: n.pos,
        x: w, y: x)
    n.init <- (n.init ?? [])
        + [Node(op: DCL, pos: n.pos,
            x: w), w.defn]
    return Node(op: LITERAL,
        typ: x.typ, pos: n.pos,
        sort: v.sort, number: v.number,
        plain: v.plain)
```

`val n = 8; make(List<int>, n)` is a list of a known size, if one looks, and may have all its room in the frame. So the size is asked [for its value](../callorder/once.md#the-value-of-an-expression): a constant, or the length of a list that is written out. A negative one is left as it is, since it has to fail when the program runs.

In the same way `val x = 7; keptAny = x;` can use a constant in the data of the program in place of an allocation. The conversion still counts as one that escapes, but [[walk => 3.35]] makes nothing for it.

The old expression may do something, or fail. So it is kept, as the value of a variable that nobody reads, before the node.

## The summary

```pseudo
finish(b, funcs):
    for f in funcs:
        f.waiting <- false
        for p in f.params:
            p.note <- noteOf(b, f, p)
    for l in b.locs:
        if l.n: settle(b, l, l.n)

noteOf(b, f, p):
    loud <- not f.wrapper and not f.dupok
    name <- p.n.name
    if f.nobody:
        f.keepalive <- true
        if p.typ.kind = UINTPTR:
            say(b, p.pos,
                ["assuming ", name,
                " is unsafe uintptr"])
            return none
        if not p.typ.pointers: return none
        if p.unnamed: loud <- false
        if f.noescape:
            if loud:
                say(b, p.pos,
                    [name,
                    " does not escape"])
            return [0, 1, 1]
        if loud:
            say(b, p.pos,
                ["leaking param: ", name])
        return none
    if f.uintptrescapes:
        end <- none
        t <- p.typ
        if t.kind = UINTPTR:
            end <- "uintptr"
        if p.variadic
                and t.elem.kind = UINTPTR:
            end <- "...uintptr"
        if end:
            say(b, p.pos,
                ["marking ", name,
                " as escaping ", end])
            return none
    if not p.typ.pointers: return none
    if p.unnamed or p.blank: return []
    l <- p.n.loc
    out <- [l.leaks[i]
        for i in upto(0, 7)]
    if out[0] /= none:
        for i in upto(1, 7):
            if out[i] /= none
                    and out[i] >= out[0]:
                out[i] <- none
    if loud and not l.escapes:
        report(b, f, p, name, out)
    if out[0] = 0: return none
    while len(out) > 0
            and out[len(out) - 1] = none:
        out <- out[:len(out) - 1]
    return [byteOf(d) for d in out]

byteOf(d):
    if d = none: return 0
    return d + 1
```

The summary of a parameter is its **note**. In the text form and in [export data](../pkgbits/container.md) it is a text that begins with `esc:`, followed by the bytes:

| Byte | About |
| --- | --- |
| 0 | the heap |
| 1 | what is changed through it |
| 2 | what is called |
| 3 to 7 | the results 0 to 4 |

A byte is 0 if nothing goes there, and else the number of dereferences plus one, at most 255. Zeros at the end are left out. So `esc:` alone is a parameter that goes nowhere, and `esc:` with the bytes 0, 2 says that `*p` is changed.

No note at all means the worst: the value itself goes to the heap. That is also what a caller assumes that finds nothing. A parameter without pointers has no note either, and none is needed, for no caller has an edge from such an argument.

An entry that says no more than the one for the heap is dropped: if `*p` is on the heap, then it does not matter that `*p` is a result too.

A function without a body gets its notes from its attributes. With `@noescape` they are 0, 1, 1: the parameter goes nowhere, and may be changed and called. Without it everything leaks. The compiler cannot look into assembly.

## Every location

```pseudo
settle(b, l, n):
    loud <- not (n.op = CLOSURE
        and n.func.wrapper)
    if n.op = NAME:
        n.esc <- "stack"
        if l.escapes:
            n.esc <- "heap"
            say(b, n.pos,
                ["moved to heap: ", n])
        return
    what <- "append"
    if n.op /= APPEND: what <- n
    if l.escapes:
        n.esc <- "heap"
        if loud:
            say(b, n.pos,
                [what,
                " escapes to heap"])
    else:
        n.esc <- "stack"
        if loud:
            say(b, n.pos,
                [what,
                " does not escape"])
        if not l.persists
                and n.op in [CLOSURE,
                METHVALUE, SLICELIT]:
            n.transient <- true
    if n.op = STR2BYTES and not l.mutates:
        say(b, n.pos,
            ["zero-copy ",
            "string->[]byte conversion"])
        n.op <- STR2BYTESTMP

say(b, pos, what):
    append [pos, what] to b.p.says
```

A variable that has escaped is on the heap from its beginning: [the builder of SSA](../build/heap.md) allocates it where it is declared. For an allocation without a name, `heap` or `stack` decides what the lowering makes of it.

`transient` is a stronger promise than `stack`: when the statement runs again, the old object is no longer in use. Then a closure or a list in a loop needs one place in the frame, and no new one for each turn.

`mutates` serves one purpose here. `List<u8>(s)` copies the text, since a text must never change. If nobody changes the list, it can use the text's own memory, and the operation becomes `STR2BYTESTMP`.

## The messages

```pseudo
report(b, f, p, name, out):
    if out[0] = 0:
        say(b, p.pos,
            ["leaking param: ", name])
    else if out[0] /= none:
        say(b, p.pos,
            ["leaking param content: ",
            name])
    for i in upto(3, 7):
        if out[i] /= none:
            say(b, p.pos,
                ["leaking param: ", name,
                " to result ",
                f.results[i - 3].n.name,
                " level=", text(out[i])])
    if all(out[i] = none
            for i in [0, 3, 4, 5, 6, 7]):
        say(b, p.pos,
            [name, " does not escape"])
```

A line of `-m` is a message with [its place](../callorder/text.md#types-and-places) before it. It is written as soon as it is made. So for each group comes first what is said during the walk, then its parameters, then its locations. Nothing is sorted, and nothing dropped that is there twice. By then every constant has been put in, and the text of an expression, [as in the source](../nodes/source-form.md), has it.

A variable stands in `moved to heap` as a node, and in the messages about parameters by its name. The two differ if [the text form](../callorder/text.md#a-function) has `as`. Functions that the compiler has made, `wrapper` and `dupok`, say nothing of their parameters.

{{dump escape-messages main.gl: | does not escape, escapes to heap | All that escape analysis says of the running program. The first list is in the frame. The text goes to the heap since `fmt.fprintln` hands its values on.}}

## What can be left out

The first version can send everything to the heap whose address is taken: `noteOf` gives `none`, and `settle` says `heap` for each variable that is `taken` and for each allocation. Programs are right and slow. But the runtime cannot be compiled so. The allocator must not call itself, so many of its packages are compiled with the flag `-+`, and then these are errors:

- a variable that goes to the heap: `x escapes to heap, not allowed in runtime`
- a closure with captured variables that goes there, unless it is what `go` calls: `heap-allocated closure outer.func1, not allowed in runtime`. [[Walk => 3.35]] says this one.

A second way is to send only the runtime through the analysis. One more error belongs to `newLoc`, for a type that may never be in the frame or on the heap, which only the runtime has: `T is incomplete (or unallocatable); stack allocation disallowed`.

The bytes 1 and 2 of the note can go if `STR2BYTES` always copies and every literal that leaves its function counts as `lost`.

`-m=2` explains each decision with the way that led to it. It needs for each location the edge by which it was reached, and is left out here. So is the check of pointers for debugging, `-d=checkptr`, which changes a few rules for conversions.

## Testing your own

The compiler shows its results in two forms: the messages of `-m`, for each package, and the notes in export data.

    gloss build -a -gcflags=-m -o /dev/null main.gl

`-a` compiles the package again even if it is in the cache. Leave out the lines that begin with `can inline` and `inlining call`.

For a package of the library `gloss build -a -gcflags=std/json=-m` does the same. Compare all lines as a set, and then the notes. A missing `does not escape` is a slow program. A missing `moved to heap` is a wrong one, so look at those first. And try the limits: a variable of exactly 131,072 bytes and one a byte larger, 254 stars and 255, six results.

The site's check runs the pseudocode of all pages of these chapters on programs that are written for them, on packages of the tree and on programs made at random. It compares the order of the groups, the loops, `once`, each word of `after` and each message. It fails if a step is taken by none of them, or a condition is never a no. Mistakes that are planted, one at a time, have to be noticed.
