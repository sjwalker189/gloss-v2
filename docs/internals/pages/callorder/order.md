title: Which function comes first
tab: The order
chapter: 3.23
place: 1
need: Required. Escape analysis reads what is known of a callee, so the callee must have been done before.
search: Call graph order in the Gloss compiler. Strongly connected components of functions from the bottom up, the numbering of a depth first search, functions that call each other, closures that are part of the function they stand in, and the notation of the pseudocode of the chapters on call order, loop variables and escape analysis.

{{dump escape-order in running/callorder.gl :: group times :: group above | second, times | The first groups of `running/callorder.gl`. `times` is called by `(*Square).area`, and stands before it. `first`, `second` and `third` call each other in a circle, so they are one group.}}

`main` hands the address of a variable to `f`. Does the address stay alive after the call? Only the body of `f` says so. If `f` hands it on to `g`, only the body of `g` says so. A step that wants an answer without looking into the callee again and again has to go through the functions from the bottom up: first those that call nobody, then those that call only these.

Two callers ask for such an order: [[the choice of what is inlined => 3.25]] and [escape analysis](../escape/graph.md). Functions that call each other in a circle have no order among themselves. They are handed over together, as one **group**, and the step has to treat them at once.

What comes in are the functions of the package, in the order in which [they were read](../bodies/statements.md), and behind them those made since. What goes out is the list of the groups.

## The steps are a program

The three chapters on [call order](order.md), [loop variables](../turns/turns.md) and [escape analysis](../escape/graph.md) are one program. The check of this site reads it from the pages, runs it on packages of the compiler and of the library, on four programs that are made for these chapters and on programs made at random, and compares everything that it says with the compiler. So it has a fixed notation:

- `x <- e` sets a variable, a field or an entry of a table. `append x to l` adds to the end of a list, and everybody who holds this list sees it. A line that begins further to the right than it should, or with `and`, `or`, `+` or `<-`, continues the one above.
- `=` compares, and `/=` is unequal. Two nodes, names, types, functions or locations are equal if they are the same record; numbers, texts and lists if their content is. `x in l` asks with this `=`, of a list or of the keys of a table.
- `none` is nothing. A field that nobody has set is `none`, an argument that is not given is too, and so is the entry of a table whose key is not there. A field of `none` is `none`, and a loop over `none` runs no times. In a condition `none`, `false` and an empty list count as no, and all else as yes, the number 0 too.
- `not` is stronger than `and`, `and` stronger than `or`, and all three are weaker than a comparison. `x ?? y` is x, or y if x is `none`.
- Numbers are integers of 64 bits with a sign. `/` drops the remainder.
- `Kind(field: value)` makes a new record. `[f(x) for x in l if c]` is a list made from another, `l[1:]` and `l[:i]` are new lists with a part of one, and `l + m` is a new list too.
- Words in capitals are the operations of [the tree](../nodes/tree.md) and the kinds of its types. `param`, `result`, `auto`, `captive`, `func`, `global` and `never` are words of their own.

| Function | What it gives |
| --- | --- |
| `len(l)`, `min(a, b)`, `max(a, b)`, `any(c for x in l)`, `all(c for x in l)` | as you expect; over an empty list `any` is no and `all` is yes |
| `upto(a, b)` | the numbers from a to b, both included; none if b is less than a |
| `empty()` | a table with nothing in it |
| `text(n)`, `power(n)` | a number in decimal digits; 2 to the power of n |
| `known(p)` | whether the place p has a line |

A function is a record with these fields. [The next page](text.md) has the text form of all this.

| Field | What it holds |
| --- | --- |
| `body` | its statements |
| `params`, `results` | records with the name `n`, the type `typ` and the place `pos` |
| `dcl` | its variables, [in their order](../nodes/names.md#the-order-of-the-variables), the parameters and results too |
| `closure`, `parent` | it is a function literal, and the function around it |
| `captured` | [the variables that it takes from outside](../nodes/names.md#variables-of-a-closure). For each it has a name of its own, whose field `of` is the variable |
| `outside` | its body belongs to another package |

## Who calls whom

An edge leads from a function to every function that it *names*, for a function that is named can be called later:

```pseudo | `parts` has the fields that can hold nodes, in the order in which these chapters go through a tree.
callees(f):
    found <- []
    for n in nodes(f):
        t <- none
        if n.op = NAME and n.class = func:
            t <- n.func
        if n.op in [METHEXPR, METHVALUE]:
            t <- n.method
        if n.op = CLOSURE: t <- n.func
        if t and not t.outside:
            append t to found
    return found

nodes(f):
    found <- []
    for n in f.body: gather(n, found)
    return found

gather(n, found):
    append n to found
    for c in parts(n): gather(c, found)

parts(n):
    l <- [n.var, n.comm, n.tag, n.cond,
        n.post, n.fun, n.chan, n.ptr, n.x,
        n.y, n.key, n.index, n.value,
        n.low, n.high, n.max, n.len,
        n.cap, n.source, n.rtype, n.itab,
        n.call, n.at]
    l <- [c for c in l if c]
    l <- (n.init ?? []) + l
    for m in [n.lhs, n.rhs, n.args,
            n.list, n.cases, n.body,
            n.else, n.results]:
        if m: l <- l + m
    return l
```

- `NAME` is a function of the source or one that the compiler has made. A call of it needs no rule of its own, since its name stands in the call.
- `METHEXPR` is a method that is called directly or taken as a function, and `METHVALUE` one with its receiver, `s.area`. If the receiver is an interface, `n.method` is `none`: nobody knows the callee, and there is no edge.
- `CLOSURE` is a function literal.

```graph right | `main` calls `odd` and `sum`. `even` and `odd` call each other, and `sum` calls `odd`. The groups are `even` with `odd`, then `sum`, then `main`.
main : main / third
sum : sum / second
*odd : odd / first
*even : even / first
main -> sum
main -> odd
sum -> odd
odd -> even
even -> odd
```

`gather` puts a node before its parts. So the callees come in the order in which the source has them, a name twice if it stands there twice.

## Numbers for the functions

The algorithm is Tarjan's search for strongly connected components. It goes through the graph in depth, gives each function a number, and finds in one walk both the groups and their order.

```pseudo
callOrder(funcs):
    g <- Order(ids: empty(), count: 0,
        stack: [], groups: [])
    for f in funcs:
        if not captures(f):
            visitFunc(g, f)
    return g.groups

visitFunc(g, f):
    if f in g.ids: return g.ids[f]
    id <- g.count + 1
    g.ids[f] <- id
    g.count <- id + 1
    low <- id + 1
    append f to g.stack
    for t in callees(f):
        low <- min(low, visitFunc(g, t))
    if low >= id and not captures(f):
        takeGroup(g, f, low = id)
    return low

takeGroup(g, f, recursive):
    i <- len(g.stack) - 1
    while g.stack[i] /= f: i <- i - 1
    group <- g.stack[i:]
    g.stack <- g.stack[:i]
    for x in group:
        g.ids[x] <- power(32) - 1
    append Group(funcs: group,
        recursive: recursive) to g.groups

captures(f):
    return f.closure
        and len(f.captured) > 0
```

`ids` has the number of each function that was reached, and `stack` the functions that no group has yet. `visitFunc` returns the lowest number of all functions on the stack that f leads to.

1. A new function gets the number `id`, and `low` starts at `id + 1`. The number `id + 1` belongs to nobody. That is why `count` goes on by two for each function.
2. A callee that has a number returns it. If it is on the stack, that is a way back up, and `low` falls.
3. If `low` is not below `id`, nothing that f leads to can reach a function above f. So f and all that lies above it on the stack are a group.
4. All functions of a group get the greatest number there is, 4,294,967,295. From now on a call of one of them does not lower anything.

If `low` is `id`, some way leads back to f, and the group is `recursive`. If it is still `id + 1`, no way does. So `recursive` tells a function that calls itself from one that is alone in its group.

A group has its functions in the order in which they were reached. Groups come in the order in which they are complete, and that is the order from the bottom up: before a group is taken, `visitFunc` has come back from all its callees.

## Closures belong to the function around them

```gloss
fn withClosure(n: int) int {
	val f = () => alone(n);
	return f();
}
```

By the rule above the closure would be a group of its own, before `withClosure`. But it works with the variables of `withClosure`. Whether `n` may stay in the frame cannot be said of one of the two alone. So a function literal that captures something is never the head of a group:

- `callOrder` does not begin with it.
- In `visitFunc` it is not taken off the stack, even if it leads nowhere. It stays there until the function that is reached before it takes its group. That is the function around it, for only there does the literal stand.

A literal that captures nothing is a function like any other.

{{dump escape-order in running/callorder.gl :: group closureBack :: group closureSelf closureSelf.func2 | closureBack.func1, closureFree.func1 | Function literals. `closureBack.func1` captures and is in the group of its function. `closureFree.func1` captures nothing, so it comes before. The group of `closureSelf` is not recursive: what the literal calls is a variable.}}

`setInside` in the same file shows the difference to a circle. Its closure calls nobody back. The two are one group, and it is not `recursive`.

## Cost

Each function is visited once and each edge followed once. The depth of the calls is the longest chain of functions that name each other, so a compiler whose own stack is small needs a stack of its own here.

`onceFor` on [the page about single assignment](once.md) and the walks of escape analysis look into every body again. The order itself is the cheapest part.

## What can be left out

Without groups, a step can go through the functions in any order if it assumes the worst of a callee that has not been done. Then every address that goes into such a call escapes. The runtime does not compile that way: [it forbids](../escape/summary.md#what-can-be-left-out) moving variables to the heap.

## Testing your own

Feed graphs that somebody has made up: `f0` to `f9`, each with a body that names a few others at random, and compare the groups with those of a slow method, by which two functions are in one group if each reaches the other. Then compare the order: no function may name one in a later group. Include a function that names itself, two that name each other, a literal with and one without captured variables, a literal inside a literal, and one that names the function around it.

The site's check does this with the compiler's own order in place of the slow method. In the file that the recorder writes, `=== order` stands before the groups, one on a line, with ` recursive` at the end.
