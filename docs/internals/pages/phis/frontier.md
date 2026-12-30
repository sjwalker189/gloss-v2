title: Placing phis without asking
tab: Phis of large functions
chapter: 4.10
place: 2
need: Optional. The simple algorithm gives a right result for every function. Without this one, functions with thousands of blocks take longer to compile.
search: The second algorithm of the Gloss compiler for placing phis, used for functions of more than 500 blocks. It walks the dominator tree from each block that sets a variable, the deepest first, and puts a phi wherever an edge leaves the part that the block dominates. The page has the heap with its ties, the walk that gives each read its value, and what differs from the simple algorithm.

{{phis-roots largest m | The two phis of `m` in `largest`. The blocks that set `m` are `b1`, `b3` and `b5`; `b2` and `b4` join them when they get a phi. From `b5` an edge leads to `b4`, which `b5` does not dominate, so `m` needs a phi there.}}

The [simple algorithm](simple.md) starts from each read and asks its way back. In a function with thousands of blocks and hundreds of variables, such as a large `match` in a loop, the same edges are gone over again for each of them, and a value is made in many blocks only to be thrown away. This algorithm starts from the assignments. It finds out for each variable where phis have to be, before any read is looked at. The compiler takes it for functions of **more than 500 blocks**. The number is a guess, and the two may be exchanged at will.

What comes in and goes out [is the same](simple.md#what-the-builder-leaves).

## Where a definition ends

Say block b sets x. In all blocks that b [[dominates => dominator]] and that no other assignment lies before, x has that value, for every way to them goes through b. This ends at an edge that leads out of the part that b dominates, to a block c. There another way comes in on which b was not passed, and x may be something else. So c needs a phi of x. The blocks c for which this is so are the **dominance frontier** of b.

A phi is an assignment too, so c is then another block that sets x, with a frontier of its own.

How does one see that an edge leaves the part that b dominates? By [[depth in the dominator tree => 4.4]]. The entry has the depth 0, its children 1, and so on. If an edge leads from a block that b dominates to a block c, the parent of c in the tree dominates the start of that edge. So c is either below b, or at a depth no larger than b's own. Two numbers are compared, and no question about dominance is asked.

If the blocks that set x are taken from the deepest to the highest, nothing has to be walked over twice: a part of the tree that a deeper block has walked over has no edge left that matters to a higher one. For such an edge led to a block at most as deep as the deeper of the two, and if that block is no deeper than the higher one either, it already has its phi.

## The steps

```pseudo | Placing phis in a large function.
large(f):
    vars <- openReads(f)
    if vars is empty: return
    treeOf(f)
    none <- newValue(entry, Unknown,
                     "invalid", [])
    for each x of vars, in order:
        place(x)
    link()
    for each v of f with v.op = FwdRef:
        v.op <- Unknown; v.aux <- nil

openReads(f):
    vars <- empty
    for each block b of f.blocks, each
            FwdRef v of it, in order:
        x <- v.aux
        if b has one way in, from c,
        and defs(c) has x:
            v.op <- Copy; v.aux <- nil
            setArgs(v, [defs(c)[x]])
        else if x is not in vars:
            add x at the end of vars, with
                the type of v
    return vars

treeOf(f):         -- chapter 4.4
    parent <- the dominator tree
    child, sibling <- none for all blocks
    for each block b of f.blocks,
            in order, that has a parent p:
        sibling[b] <- child[p]
        child[p] <- b
    depth[b] <- the number of parents
        above b; 0 also for a block that
        is not reached
```

The first step takes out what is easy: a read whose only way in comes from a block that sets the variable. What stays are the variables that live longer, in the order of their first open read.

`treeOf` hangs the blocks in in the order of `f.blocks`, so the children of a block stand in the opposite order. The [tree of chapter 4.4](../rulesch/dominators.md#two-numbers-for-each-block) goes by the postorder instead. This one is used only here. The order decides in which order the phis of one variable are made, and so their numbers.

```pseudo | The phis of one variable. `heap` holds blocks and gives out one of the deepest.
place(x):
    phiIn, sets, seen <- empty sets
    for each block b of f.blocks,
            in order, whose defs(b) has x:
        add b at the end of heap.a
        put b into sets
    order(heap)
    while heap.a is not empty:
        root <- take(heap)
        put root into seen
        work <- a stack with root alone
        while work is not empty:
            b <- pop from work
            for each way out of b, to c:
                if depth[c] > depth[root]:
                    go on with the next
                if c is in phiIn:
                    go on with the next
                put c into phiIn
                v <- newValue(c, Phi,
                        type of x, [])
                v.pos <- starts(c), not a
                         statement
                variable[v] <- x
                note v as a value of x in
                    the names
                setArgs(v, none, once for
                        each way into c)
                if c is not in sets:
                    put c into sets
                    add(heap, c)
            c <- child[b]
            while c is not none:
                if c is not in seen:
                    put c into seen
                    push c on work
                c <- sibling[c]
```

The position is the start of c, the block that the phi stands in, as in the simple algorithm. Only the mark differs: here it is always "not a statement", for `newValue` gives it to every phi, and nothing sets it again. The value `none` has no position.

A block can be added to the heap while a deeper part is still walked over, for c is never deeper than the present root.

**The heap** has blocks of one depth in it all the time, so its ties decide the order. It is the usual one, in a list a, where the entries under i are 2i+1 and 2i+2:

```pseudo | The heap. `above(i, j)` means depth[a[i]] > depth[a[j]].
order(h):
    for i <- (length of a)/2 - 1 to 0:
        sink(i, length of a)

add(h, b):
    add b at the end of a
    i <- the place of b
    while i > 0 and above(i, (i-1)/2):
        exchange a[i] and a[(i-1)/2]
        i <- (i-1)/2

take(h):
    n <- length of a - 1
    exchange a[0] and a[n]
    sink(0, n)
    take the last entry off a, return it

sink(i, n):        -- a[0] to a[n-1] count
    repeat:
        j <- 2*i + 1
        if j >= n: return
        if j + 1 < n and above(j + 1, j):
            j <- j + 1
        if not above(j, i): return
        exchange a[i] and a[j]
        i <- j
```

Divisions round down. If you do not need the numbers of the real compiler, any order from deep to high will do.

```pseudo | What each read gives. `now[x]` is the value of x at the point of the walk.
link():
    now[x] <- none, for every x of vars
    stack <- [enter the entry]
    while stack is not empty:
        t <- pop from stack
        if t is "x was w":
            now[x] <- w
            go on with the next
        b <- the block that t enters
        for each phi v of b.values that
                place has made:
            set(variable[v], v)
        for each FwdRef v of b.values:
            v.op <- Copy
            setArgs(v, [now[v.aux]])
            v.aux <- nil
        for each x of vars in defs(b):
            set(x, defs(b)[x])
        for each way out of b, to c, where
                it is the way in j:
            for each phi v of c that place
                    has made:
                w <- now[variable[v]]
                if w.op is not Unknown:
                    setArg(v, j, w)
        for each child c of b, by child
                and sibling:
            push "enter c" on stack

set(x, w):
    push "x was now[x]" on stack
    now[x] <- w
```

This is a walk down the dominator tree. What a block sets holds in all that is below it, and is taken back when the walk leaves the block. The entries "x was w" do that: they lie under those of the children, so they come up when all children are done.

**The arguments of a phi are filled in from the other end.** When the walk is in b, it knows what x is at the end of b, and so it writes the argument into the phis of all blocks that b leads to, whether it has been there or not. The test for `Unknown` only saves time: such an argument is `none` from the start.

{{phis-roots area .t1 | The value of the `match` in `area`. The entry sets it to 0, and dominates everything, so all blocks that are left are walked over from there, and no edge leaves.}}

## Phis that nobody needs

This algorithm does not ask whether anybody reads x after the place where two values meet. So it makes phis for nothing, and such a phi may have a way in on which x was never set. That argument keeps the value `none`, an `Unknown` in the entry. This does no harm. A phi that is used has all its arguments, for the builder reads nothing that is not set, and [dead code](copies.md#dead-code) goes before anybody looks at the others.

On the other hand it never makes a phi of a single value. After the cleaning both algorithms have left the same phis, but for the [loops with two entries](simple.md#does-it-make-too-many) for which the simple one makes a pair too much.

## Code that is never reached

A block that nothing reaches has no parent and the depth 0, and the last step does not come there. Its reads become `Unknown`, but for those that the first step has made into copies. If such blocks form a loop that exchanges two variables, the copies may name each other in a ring. `copyelim` [knows of that](copies.md#copies-in-a-ring).

## What it costs

For each variable the walk looks at each block and each edge once at most, whatever the number of reads. The two sets and the heap are emptied and used again, and the sets are [[sparse sets => 4.4]], so emptying them takes no time. What is left are the walks over parts of the tree where nobody needs the variable.

## Testing your own

Give every function to both algorithms, clean up with the steps of [the next page](copies.md), and compare how many phis each block has. The check of this site does so, and compares the numbers of this algorithm's values with the compiler's for a made function of more than 500 blocks. A smaller limit than 500 is a good test of a compiler with both. With the limit 0 the compiler takes this one for every function. That was tried when this page was written: the program printed `total 15.14`, and the tests of `std.fmt`, `std.json`, `std.sync` and of the compiler's own passes went through.
