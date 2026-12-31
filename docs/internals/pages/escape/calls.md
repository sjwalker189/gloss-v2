title: Calls and closures
tab: Calls and closures
chapter: 3.31
place: 3
need: Required.
search: How escape analysis in the Gloss compiler treats calls. Finding the callee, using the summaries of its parameters, calls within a group, unknown functions, append and copy, function literals and which variables they capture by value, method values, defer and go, and numbers that are addresses.

{{escape-graph notThrough in running/escape.gl | `val p = give(&x); return *p;`. The summary of `give` says that its parameter comes back as result 0. So the address of `x` flows into `p`, and from there nowhere.}}

`give(&x)` is a call of a function that was analysed before. Its summary says of each parameter where it goes. The caller puts an edge there, as if the body stood in its place.

## Who is called

```pseudo
calledBy(e, x):
    o <- onceFor(e.b.p, e.f)
    v <- staticValue(o, x)
    f <- namedFunc(v)
    if f: return [f]
    if v.op /= NAME: return []
    fs <- []
    for s in o.calls[canonical(v)]:
        f <- namedFunc(s.y)
        if f = none or f.keepalive:
            return []
        append f to fs
    return fs

namedFunc(x):
    if x.op = METHEXPR: return x.method
    if x.op = CLOSURE: return x.func
    if x.op = NAME and x.class = func:
        return x.func
    return none

onceFor(p, f):
    while f.parent and not f.parent.init:
        f <- f.parent
    if not f in p.once:
        p.once[f] <- onceOf(f)
    return p.once[f]
```

`staticValue` and `calls` are the answers to [whether a variable is set once](../callorder/once.md). There are three outcomes:

- The callee is one function: named in the call, a method of a known type, a literal, or a variable that is set once.
- It is one of several, which are all known. Then the argument flows into the parameters of all of them.
- The list is empty: nobody knows. A function that takes [numbers for addresses](#numbers-that-are-addresses) counts as unknown if it is one of several, since the call itself has to be changed for it.

`onceFor` asks for the outermost function. The function that sets up the package's variables does not count as one, for its literals have nothing to do with each other.

## The arguments

```pseudo
callFunc(e, ks, n):
    fs <- []
    if n.op = CALLFUNC:
        fs <- calledBy(e, n.fun)
    for f in fs:
        if f.waiting and ks:
            for r in f.results:
                k <- ks[r.n.loc.index]
                expr(e, k, r.n)
    args <- n.args ?? []
    if n.op = CALLINTER:
        args <- [n.fun.x] + args
    else:
        k <- hole(e.b.blank)
        if len(fs) = 0
                and any(h.to /= e.b.blank
                for h in ks):
            k <- hole(e.b.callee)
        expr(e, k, n.fun)
    for i in upto(0, len(args) - 1):
        keepNumber(e, args[i], n, fs)
        holes <- []
        for f in fs:
            p <- f.params[i]
            append paramHole(e, ks, f,
                p) to holes
        if len(fs) = 0:
            holes <- [hole(e.b.heap)]
        expr(e, both(e, holes), args[i])

paramHole(e, ks, f, p):
    if f.waiting: return addr(e, p.n)
    if p.note = none:
        return hole(e.b.heap)
    holes <- []
    for i in upto(0, len(p.note) - 1):
        d <- p.note[i] - 1
        h <- placeOf(e, ks, i)
        if d >= 0 and h:
            append through(h, d) to holes
    return both(e, holes)

placeOf(e, ks, i):
    if i = 0: return hole(e.b.heap)
    if i = 1: return hole(e.b.mutator)
    if i = 2: return hole(e.b.callee)
    if ks: return ks[i - 3]
    return none
```

`ks` are the holes for the results, or `none` if nobody wants them.

**A callee of the same group** has no summary yet. Its parameters are locations of the same graph, so the argument flows into the parameter, and each result out into its hole. Several calls share these locations. What one caller puts in can come out at another, which loses some cases and is safe.

**A callee that is done** has a note for each parameter, [a list of bytes](summary.md#the-summary). Byte 0 is about the heap, 1 about the mutator, 2 about the callee, and the others about the results. A byte is 0 if there is no way, and else the number of dereferences plus one. A parameter without a note leaks altogether.

**An unknown callee**, or one behind an interface, sends every argument to the heap, the receiver too. What a function value itself points to flows to `callee`, if somebody looks at a result. This matters for a closure of this group: [its results are no longer in sight](solve.md#results-that-are-lost).

## Operations that work like calls

```pseudo
call(e, ks, n):
    if n.op in [CALLFUNC, CALLINTER]:
        callFunc(e, ks, n)
    if n.op = INLCALL:
        stmts(e, n.body)
        i <- 0
        for r in n.results:
            k <- hole(e.b.blank)
            if ks: k <- ks[i]
            expr(e, k, r)
            i <- i + 1
    if n.op = APPEND:
        appended(e, ks[0], n)
    if n.op = COPY:
        expr(e, hole(e.b.mutator), n.x)
        expr(e, contents(e, n.y), n.y)
    if n.op = PANIC:
        expr(e, hole(e.b.heap), n.x)
    if n.op = CLEAR:
        expr(e, hole(e.b.mutator), n.x)
    if n.op in [MIN, MAX]:
        for a in n.args: expr(e, ks[0], a)
    if n.op in PLAIN:
        for c in butInit(parts(n),
                n.init):
            discard(e, c)

contents(e, l):
    if l.typ.kind = SLICE
            and l.typ.elem.pointers:
        return through(hole(e.b.heap), 1)
    return hole(e.b.blank)

appended(e, k, n):
    h <- both(e, [k, hole(e.b.mutator)])
    h <- both(e,
        [h, contents(e, n.args[0])])
    expr(e, h, n.args[0])
    for a in n.args[1:]:
        if n.spread:
            expr(e, contents(e, a), a)
        else: expr(e, hole(e.b.heap), a)
    room <- spill(e, k, n)
    room.to.depth <- 0
```

`append(l, x)` can give back the list that it got, or a new one:

1. The old list flows into the result, and it is changed.
2. If the new list is larger, the elements are copied to memory that is on the heap. So what they point to goes there, if the elements have pointers. `contents` is a hole for that: one dereference, and then the heap.
3. A new element flows to the heap. With `m...` it is the content of `m`.
4. The new memory is an allocation of its own. Its depth is 0, outside of all loops. So the list stays in the frame only if it reaches nothing at all.

`copy` changes its first argument and reads the content of the second. The value of `panic` goes to the heap. `min` and `max` of texts give one of their arguments. `INLCALL` is a call that inlining has already replaced: its body is a list of statements, and its results are expressions.

## Function literals

```gloss
fn closureAssignsLater(n: int) fn() int { var x = n; val f = () => x; x = 2; return f; }
fn closureAssignedBefore(n: int) fn() int { var x = n; x = 2; return () => x; }
```

A closure is an object with the address of the code and what it has captured. If a variable never changes once the closure exists, its value can be put in. Otherwise the closure needs its address, and if the closure outlives the function, the variable goes to the heap with it. In the first function `x` goes there, and in the second it does not.

```pseudo
closure(e, k, n):
    k <- spill(e, k, n)
    append Closure(k: k,
        n: n) to e.b.closures
    if captures(n.func):
        for c in n.func.captured:
            l <- c.of.loc
            if not l.captured:
                l.captured <- true
                if l.depth = e.depth:
                    l.set <- false
        walkFunc(e.b, n.func)

flowCaptured(b, k, n):
    for c in n.func.captured:
        v <- c.of
        v.byval <- not v.loc.taken
            and not v.loc.set
            and v.typ.size <= 128
        h <- k
        if not v.byval:
            v.taken <- true
            h <- address(k)
        flow(b, h, v.loc)
```

When the walk comes to the first closure that takes a variable, and the variable was declared at the same depth, all writes so far were before the closure was made. They are forgotten: `set` starts again. At a greater depth, in a loop, a write that stands before the closure can run after it, in the next turn. So `set` is kept. Later closures must not forget what was written since the first, hence `captured`.

Whether the variable is set later is known only at the end of the walk. So the closures wait in a list, and `flowCaptured` decides for all: by value if no address of the variable is taken, no write is left, and it has at most 128 bytes.

{{check escape-says}}
| Function | What `-m` says |
| --- | --- |
| `fn f(n: int) fn() int { return () => n; }` | `func literal escapes to heap` |
| `fn f(n: int) fn() int { var x = n; val g = () => x; x = 2; return g; }` | `moved to heap: x` `func literal escapes to heap` |
| `fn f(n: int) fn() int { var x = n; x = 2; return () => x; }` | `func literal escapes to heap` |
| `fn f() int { var t = 0; return run(() => { t += 1; return t; }) + t; }` | `func literal does not escape` |

The body of a literal that captures something is walked here, at the place of the literal, with depth 1 and its own `Walk`. One that captures nothing had its turn in a group before.

## Method values, defer and go

```pseudo
methodValue(e, k, n):
    room <- spill(e, k, n)
    ks <- [hole(e.b.heap)
        for i in upto(1, n.gives)]
    h <- hole(e.b.heap)
    if n.method:
        h <- paramHole(e, ks, n.method,
            n.method.params[0])
    expr(e, both(e, [h, room]), n.x)

goOrDefer(e, n):
    k <- hole(e.b.heap)
    if n.op = DEFER and e.depth = 1
            and n.at = none:
        k <- hole(newLoc(e, none, true))
        n.esc <- never
    f <- n.call.fun
    if f.op = CLOSURE and n.op = GO:
        f.gowrap <- true
    expr(e, k, f)
```

`s.area` without a call is a closure with a copy of the receiver. Nobody knows who will call it, so its results count as gone to the heap. The parameter of the receiver says whether the receiver goes further.

A `defer` runs when the function returns, and its frame is still there. So a `defer` that is not in a loop keeps its closure in the frame, in a location of its own that `persists`. In a loop there can be any number of them, and each closure goes to the heap. So does what is given to `go`: the new task may run longer than this function. `n.at` stands on a `defer` in the body of a `for` over an iterator, which runs at the end of another function.

## Numbers that are addresses

The packages below the library call the system with addresses as numbers. The garbage collector does not follow a number, and neither does the walk, but for one case: an address that is made into a number, computed with, and made into an address again in *one* expression.

```pseudo | `known(x.x.pos)` is no for a node that has no place.
fromNumber(e, k, n):
    stmts(e, n.init)
    if n.op in [CONV, CONVNOP]:
        if n.x.typ.kind = RAWPTR:
            expr(e, k, n.x)
        else: discard(e, n.x)
    else if n.op in [PLUS, NEG, BITNOT]:
        fromNumber(e, k, n.x)
    else if n.op in [ADD, SUB, OR, XOR,
            MUL, DIV, MOD, AND, ANDNOT]:
        fromNumber(e, k, n.x)
        fromNumber(e, k, n.y)
    else if n.op in [LSH, RSH]:
        fromNumber(e, k, n.x)
        discard(e, n.y)
    else:
        discard(e, n)

keepNumber(e, a, n, fs):
    if not any(f.keepalive for f in fs):
        return
    l <- [a]
    if a.op = SLICELIT: l <- a.list
    for x in l:
        if x.op = CONVNOP
                and x.typ.kind = UINTPTR
                and x.x.typ.kind = RAWPTR:
            v <- copyOf(e, x, n)
            x.x <- v
            k <- hole(e.b.mutator)
            if any(f.uintptrescapes
                    for f in fs):
                k <- hole(e.b.heap)
            flow(e.b, k, v.loc)
            v.taken <- true
            n.alive <- (n.alive ?? [])
                + [v]

copyOf(e, x, n):
    pos <- x.pos
    if x.x.op /= NAME and known(x.x.pos):
        pos <- x.x.pos
    v <- tempAt(e.f, pos, x.x.typ)
    newLoc(e, v, true)
    v.defn <- Node(op: AS, pos: pos, x: v,
        y: x.x)
    l <- [Node(op: DCL, pos: pos, x: v),
        v.defn]
    n.init <- (n.init ?? []) + l
    stmts(e, l)
    return v
```

`fromNumber` goes down to the place where the number was made. A product can still be the address, for all one knows, so both sides are followed. The number of places for a shift cannot.

The author of a function can promise something about its parameters with [an attribute](../ref/attributes.md):

| Attribute | Meaning |
| --- | --- |
| `@noescape` | of a function without a body: no parameter goes anywhere |
| `@uintptrkeepalive` | a number that is given to it may be an address, which is needed until the call returns |
| `@uintptrescapes` | the same, and what it points to goes to the heap |

For the second and third, `keepNumber` puts the pointer into a new variable before the call. The variable is in the list `alive` of the call, so the garbage collector sees it until the call is over. A function without a body gets the second for itself.

## What can be left out

`calledBy` can know only functions that are named in the call. All of `keepNumber` is needed as soon as [[the system is called => 8.13]] with addresses. A compiler that captures every variable by its address is right, and sends more to the heap.

## Testing your own

The most telling test is a pair of functions that differ in one word: a write before or after the literal, a literal in or outside of a loop, a callee that is known or a parameter. `running/escape.gl` has them under "Calls" and "Functions written inside others". For the notes of callees use a chain, `f1` calls `f2` with `*p`, and so on, and see the count rise by one each time.
