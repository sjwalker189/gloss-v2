title: Does it outlive the function
tab: The graph
chapter: 3.31
place: 1
need: Required. The runtime does not compile without it, since many of its packages allow no variable and no closure on the heap.
search: Escape analysis in the Gloss compiler, the problem and the graph. Which variables and allocations may stay in the frame and which go to the heap. Locations, edges weighted by dereferences, the four marks, the holes that values flow into, and the order in which a group of functions is analysed.

{{escape-graph loopTwo in running/escape.gl | The graph of `for i in n { var p = keptInt; for j in n { var x = i + j; p = &x; } t += *p; }` with the results. `p = &x` lets the address of `x` flow into `p`. `x` is declared one loop deeper than `p`, so it goes to the heap. A number in brackets is a location without a name, here what each loop runs over.}}

```gloss
fn literalFrame() int { val p = &Small(x: 1); return p.x; }
fn literalHeap() *Small { return &Small(x: 1); }
```

Both functions make an object and take its address. In the first, nobody has the address when the function returns, and the object can lie in the frame, which costs nothing. In the second the caller gets it. The frame is gone by then, so the object must be made on [[the heap => 8.3]].

The source does not say which of the two it is, and need not. **Escape analysis** finds out, for every variable and for everything that is allocated without a name: lists, literals behind `&`, closures, texts that are put together, values that become an `any`. It has to be right in one direction only. An object on the heap that could have been in the frame is slow. An object in the frame that somebody uses later is a program that destroys its own memory. So every doubt sends it to the heap.

## One rule

There is one way to a mistake: *the address of a thing is in a place that lives longer than the thing*. If an address could only go where it is written `p = &x`, a look at each statement would do. But it goes on: `q = p`, `*r = q`, `return f(q)`. So the step draws a graph of the whole function: where can values flow from, and where to. Then it asks for each thing whether its address reaches a place that outlives it.

The program's order plays no role. An assignment behind an `if`, one that is overwritten and one that never runs are all edges. That loses some cases, and it makes the graph small and the answer easy to find.

## Locations and edges

A **location** stands for a place that can hold values: a variable, something that is allocated, or an intermediate result. An **edge** from `q` to `p` says that a value flows from `q` into `p`. It has a number, how often `q` is dereferenced on the way:

| Statement | Edge into `p` | `derefs` |
| --- | --- | --- |
| `p = &q` | the address of `q` | -1 |
| `p = q` | the value of `q` | 0 |
| `p = *q` | what `q` points to | 1 |
| `p = **q` | what that points to | 2 |

```graph right | `p = &x; q = p; r = *q;`. The numbers are `derefs`. From `x` to `q` it is -1 in sum, so the address of `x` gets there. From `x` to `r` it is 0: `r` has the value of `x`, and no address of it.
*x : x
p : p
q : q
r : r
x -> p : -1
p -> q : 0
q -> r : 1
```

No finer difference is made. A struct is one location with all its fields, and so is an array. A list, a map, an interface and a closure are pointers with something behind them: `l[i]` is a dereference of `l`. For what is behind a pointer there is no location, only the count. Whatever is written *through* a pointer counts as gone to the heap, because nobody keeps track of where the pointer leads.

{{escape-graph halfPair in running/escape.gl | `val p = Pair(a: &x, b: &y); return p.a;`. Since a struct is one location, `y` escapes as well as `x`.}}

Four locations are not of the program:

| Location | What flows into it |
| --- | --- |
| `heap` | what is stored where it is not followed: in global variables, behind pointers, in arguments of unknown functions |
| `mutator` | pointers through which something is changed |
| `callee` | functions that are called, and nobody knows what they do |
| `blank` | what leads nowhere: it is thrown away |

## What a location knows

| Field | What it holds |
| --- | --- |
| `n` | the name or the expression that it stands for, or `none` for an intermediate result |
| `f`, `depth` | the function that it belongs to, and how many loops are around it there. 1 is no loop |
| `edges` | the edges *into* it, in the order in which they were made |
| `param`, `result`, `index` | it is a parameter, it is a result, and which one |
| `leaks` | of a parameter: [where it goes](solve.md#what-a-parameter-leaks), a table |
| `taken`, `set`, `captured` | its address flows somewhere; it is assigned a second time; a closure has it. These decide [whether a closure gets a copy](calls.md#function-literals) |
| `far`, `turn`, `queued`, `waits` | [for the search](solve.md) |

and four marks:

{{check escape-marks}}
| Mark | Meaning |
| --- | --- |
| `escapes` | it goes to the heap |
| `persists` | its place may not be used again when the statement that made it runs once more |
| `mutates` | what it points to may be changed |
| `calls` | a function that it holds may be called |

The marks only go from no to yes. `loc` is the location of a name.

## Holes

A walk over an expression goes from the outside in. It takes along where the value is to go: a **hole**, a location with the number of dereferences that have been met so far.

```pseudo
newLoc(e, n, persists):
    l <- Loc(n: n, f: e.f, depth: e.depth,
        edges: [], leaks: empty())
    if persists: l.persists <- true
    if n and n.op = NAME:
        l.param <- n.class = param
        l.result <- n.class = result
        n.loc <- l
    append l to e.b.locs
    return l

hole(l):
    return Hole(to: l, derefs: 0,
        address: false)

through(k, d):
    return Hole(to: k.to, derefs: k.derefs
        + d, address: false)

address(k):
    return Hole(to: k.to,
        derefs: k.derefs - 1,
        address: true)

flow(b, k, from):
    if k.address: from.taken <- true
    if k.to = b.blank: return
    if k.to.escapes and k.derefs < 0:
        escape(from)
        return
    append Edge(from: from,
        derefs: k.derefs) to k.to.edges

spill(e, k, n):
    l <- newLoc(e, n, false)
    flow(e.b, address(k), l)
    return hole(l)

both(e, ks):
    if len(ks) = 1: return ks[0]
    if len(ks) = 0: return hole(e.b.blank)
    l <- newLoc(e, none, false)
    for k in ks: flow(e.b, k, l)
    return hole(l)

escape(l):
    l.escapes <- true
    l.persists <- true
    l.mutates <- true
    l.calls <- true
```

For `p = *q` the walk starts with a hole to `p` and 0. At the `*` it is 1, and at `q` it becomes an edge. An `&` takes one away: `p = &*q` is `p = q`. `address` is remembered, because `&` makes a variable `taken` even if the count is not below zero in the end.

`spill` is for an expression that allocates. It makes a location for the new object, lets its address flow into the hole, and gives a hole for what is put into the object.

`both` is for a value that goes to several places. It needs a location between them, since an edge has one end. If there is one hole or none, it makes no location. That is no matter of speed: a location has a depth and is a place where values stay, and with one too many some results are others.

Two lines of `flow` only save work: what leads nowhere needs no edge, and an address that flows into something that escapes settles the matter at once.

## One group at a time

```pseudo
escapeAll(p):
    p.once <- empty()
    for g in callOrder(p.funcs):
        solveGroup(p, g.funcs)

solveGroup(p, funcs):
    b <- newBatch(p)
    for f in funcs: placeVars(b, f)
    for f in funcs:
        if not captures(f): walkFunc(b, f)
    for c in b.closures:
        flowCaptured(b, c.k, c.n)
    for l in b.locs:
        useConstant(b, l.n, l.f)
        if mustHeap(p, l.n):
            flow(b, address(hole(b.heap)),
                l)
    walkAll(b)
    finish(b, funcs)

newBatch(p):
    b <- Batch(p: p, locs: [],
        closures: [], turn: 0,
        heap: Loc(edges: []),
        mutator: Loc(edges: []),
        callee: Loc(edges: []),
        blank: Loc(edges: []))
    escape(b.heap)
    b.mutator.mutates <- true
    b.callee.calls <- true
    return b

placeVars(b, f):
    f.waiting <- true
    e <- Walk(b: b, f: f, depth: 1)
    for v in f.dcl: newLoc(e, v, true)
    if not f.closure:
        for v in f.captured:
            newLoc(e, v.of, true)
    i <- 0
    for r in f.results:
        r.n.loc.index <- i
        i <- i + 1
```

For each group of [the call graph](../callorder/order.md):

1. Every variable of all functions gets a location, with depth 1. The walk corrects the depth when it comes to the declaration. The depth of a variable that is captured counts in the function that declares it. A result gets its number.
2. The bodies are walked, and edges made: [statements and expressions](expressions.md), [calls and closures](calls.md). A literal with captured variables is walked where it stands, in the function around it.
3. Only now is it known what each closure captures by value.
4. Some things are too large for the frame, or their size is not known. [Their address flows to the heap](summary.md#too-large-for-the-frame).
5. [The graph is solved](solve.md).
6. [The answers](summary.md) go to the nodes, and each parameter gets its summary, for the callers in later groups and in other packages.

`p` is the package. It has its `funcs`, the table `once`, `says` for the messages, and two limits in bytes: `most`, 131,072, is the largest variable that a frame takes, and `hidden`, 65,536, the largest thing without a name. With [a flag](summary.md#too-large-for-the-frame) both are smaller. `waiting` marks the functions of the group in work. For them there is no summary yet, and a call flows directly into the parameters of the callee.

## What it says

With `-gcflags=-m` the build command shows the results. Each row below is a function of its own:

{{check escape-says}}
| Function | What `-m` says |
| --- | --- |
| `fn f() int { var x = 1; return look(&x); }` | |
| `fn f() { var x = 1; keep(&x); }` | `moved to heap: x` |
| `fn f(p: *int) *int { return p; }` | `leaking param: p to result ~r0 level=0` |
| `fn f(p: **int) *int { return *p; }` | `leaking param: p to result ~r0 level=1` |
| `fn f(p: *int) { keep(p); }` | `leaking param: p` |
| `fn f(p: **int) { keep(*p); }` | `leaking param content: p` |
| `fn f(p: *int) int { return *p; }` | `p does not escape` |
| `fn f() int { val l = [1, 2]; return len(l); }` | `[]int{...} does not escape` |
| `fn f(n: int) int { val l = make(List<int>, n); return len(l); }` | `make([]int, n) does not escape` |
| `fn f(x: int) any { return x; }` | `x escapes to heap` |
| `fn f(n: int) int { return run(() => n); }` | `func literal does not escape` |
| `fn f() int { var a: Big; a.a[1] = 2; return a.a[look(kept)]; }` | |

A variable that stays in the frame is not mentioned.
