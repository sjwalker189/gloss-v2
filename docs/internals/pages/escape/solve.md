title: Solving the graph
tab: The solution
chapter: 3.31
place: 4
need: Required.
search: How escape analysis in the Gloss compiler solves its graph. A search from every location for all that flows into it with the fewest dereferences, when one location outlives another, the marks that spread, results of closures that are lost, leaks of parameters, the order of the work and its cost.

{{escape-graph joinedPairs in running/escape.gl | A graph in which an address takes three steps.}}

The graph says what flows where in one step. An object goes to the heap if its *address* reaches a place that outlives it over any number of steps. For that one needs, for every pair of locations, the way with the fewest dereferences: below 0, the address itself arrives.

## From each location backwards

```pseudo
walkAll(b):
    b.todo <- []
    for l in [b.heap, b.callee, b.mutator]
            + b.locs:
        later(b, l)
    i <- 0
    while i < len(b.todo):
        root <- b.todo[i]
        i <- i + 1
        root.queued <- false
        walkOne(b, root)

later(b, l):
    if not l.queued:
        l.queued <- true
        append l to b.todo

walkOne(b, root):
    b.turn <- b.turn + 1
    root.turn <- b.turn
    root.far <- 0
    if root.calls and root.n
            and root.n.op = CLOSURE:
        loseResults(b, root.n.func)
    ways <- [root]
    i <- 0
    while i < len(ways):
        l <- ways[i]
        i <- i + 1
        l.waits <- false
        if arrive(b, root, l):
            for g in l.edges:
                s <- g.from
                d <- max(l.far, 0)
                    + g.derefs
                if not s.escapes
                        and (
                        s.turn /= b.turn
                        or d < s.far):
                    s.turn <- b.turn
                    s.far <- d
                    if not s.waits:
                        s.waits <- true
                        append s to ways
```

`walkOne` takes one location, the **root**, and finds all that flows into it. `far` is the number of dereferences on the best way so far. `turn` tells whether `far` is of this search or an old one.

It is a search for shortest ways with edges that can be negative, the method of Bellman and Ford: a location whose number falls is looked at again. Such a search does not end if a circle has a sum below 0. That cannot happen here, because of one line:

    d <- max(l.far, 0) + g.derefs

If the address of `l` flows to the root, `far` is -1. But what flows into `l` does not get there as an address. `p = &l; l = x` gives `p` the address of `l`, and nothing says that `p` has the address of `x`. So each step starts from 0 at least, and the lowest number is -1.

A location that has escaped is not entered. It is a root itself, and since the heap outlives everything, whatever reaches it reaches the heap.

## What the root does to what arrives

```pseudo
arrive(b, root, l):
    d <- max(l.far, 0)
    was <- marksOf(l)
    if l.param:
        if outlives(b, root, l):
            leakTo(l, root, d)
        if root.mutates: addLeak(l, 1, d)
        if root.calls: addLeak(l, 2, d)
    if l.far < 0:
        if outlives(b, root, l): escape(l)
        if root.persists:
            l.persists <- true
    if d = 0:
        if root.mutates: l.mutates <- true
        if root.calls: l.calls <- true
    if marksOf(l) = was: return true
    later(b, l)
    return not l.escapes

marksOf(l):
    return [l.escapes, l.persists,
        l.mutates, l.calls]
```

Three things can happen to `l`:

- Its **address** arrives (`far` is below 0). If the root outlives `l`, then `l` escapes. If the root persists, `l` must persist: a turn later its address may still be in use.
- Its **value** arrives without a dereference, `d` is 0. Then what is done with the root is done with `l`: it is changed or called.
- It is a **parameter**. Then its way is noted for the callers.

If `l` got a new mark, it goes back into the queue, for what flows into it has to hear of it. Every mark is set once, so this ends. A location that has just escaped is left at once, and does its work as a root.

## What outlives what

```pseudo
outlives(b, a, l):
    if a.escapes: return true
    if a.result:
        return a.f.lost
            or not inside(a.f, l.f)
    if a.f = l.f and a.depth < l.depth:
        return true
    return inside(l.f, a.f)

inside(f, outer):
    while f.parent:
        f <- f.parent
        if f = outer: return true
    return false
```

1. What has escaped outlives everything.
2. A result outlives everything in its function, for the caller gets it. One exception: a result of a literal does not outlive the variables of the functions *around* the literal, since the literal is called there. That holds as long as all calls are in sight.
3. In one function, a location outside of a loop outlives one inside. The inner one is new in each turn, and an address of the last turn would lead to a place that is used again.
4. A location of a function outlives those of the literals in it.

In all other cases the answer is no. `mutator` and `callee` belong to no function and outlive nothing.

{{check escape-says}}
| Function | What `-m` says |
| --- | --- |
| `fn f(n: int) int { var p = kept; for i in n { var x = i; p = &x; } return *p; }` | `moved to heap: x` |
| `fn f(n: int) int { var t = 0; for i in n { var x = i; val p = &x; t += look(p); } return t; }` | |

## Results that are lost

```pseudo
loseResults(b, f):
    if f.waiting and not f.lost:
        f.lost <- true
        for r in f.results:
            later(b, r.n.loc)
```

`outer` has `var x = 1; val f = () => &x;`. If `outer` itself calls `f`, the result flows into a hole there, and there is an edge for it. But if `f` is given to somebody unknown who calls it, or its result is taken out of sight, no edge says where the result goes. This is what `calls` is for: it goes backwards from `callee`, and when it arrives at a literal, the literal is `lost`. From then on its results outlive the functions around it too, and they have to be searched once more.

## What a parameter leaks

```pseudo
leakTo(l, root, d):
    if not root.escapes and root.result
            and root.f = l.f
            and root.index < 5:
        addLeak(l, 3 + root.index, d)
    else:
        addLeak(l, 0, d)

addLeak(l, i, d):
    d <- min(d, 254)
    if l.leaks[i] = none
            or d < l.leaks[i]:
        l.leaks[i] <- d
```

`leaks` has up to eight entries: 0 for the heap, 1 for a change, 2 for a call, and 3 to 7 for the first five results. A result with a higher number counts as the heap. So does a result that is on the heap itself, and one of another function. Of several ways the one with the fewest dereferences stays, and more than 254 count as 254. That is right, for fewer dereferences claim more.

## The order of the work

All locations are in the queue at the start: the heap first, then `callee`, `mutator` and the others in the order in which they were made. The heap comes first because it settles most.

For most answers the order plays no role: a mark that is right is found in every order. But a location that has escaped is not entered, so a parameter behind it may or may not get an entry for `mutator` or `callee`, depending on what was first. Both are right. For the same bytes as the compiler's, keep the order. The compiler has a queue with two ends, takes the locations from the last to the first, and puts one that has escaped in front. On all packages of the library and the compiler, and on 1,200 programs made at random, this made no difference.

## Cost

There is a search for each location, and each can touch the whole graph. In practice most locations have one or two edges, and searches are short. A location is searched again at most once for each of its marks, and a result once for each literal that is lost.

The size of the graph is what counts. A function that inlining has made large has thousands of locations, and a group works on all its functions at once.

## Testing your own

Make small functions with a few variables of the types `int`, `*int`, `**int` and `***int`, and fill them with random assignments, addresses, loops, closures and calls of each other. This finds what careful examples do not: circles, late marks, ways that become better. The check of this site does it with programs of four to twelve functions.

Test the solution alone too. A slow one is easy: from every root all ways without a repetition, and everything again until no mark changes.
