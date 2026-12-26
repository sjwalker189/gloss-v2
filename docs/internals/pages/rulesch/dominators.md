title: Which blocks every way goes through
tab: The dominator tree
chapter: 4.4
place: 1
need: Required.
search: How the Gloss compiler orders the blocks of a function and finds which block dominates which. It gives the postorder, the dominator tree with the numbers that make a question about it two comparisons, and the lowest common ancestor in constant time.

{{flow main opt deadcode | b4, b6 | The blocks of `main`, without what is in them. Every way to `b6` goes through `b4`, and none of the ways between them is taken every time.}}

A compiler asks one question again and again: if this value is worked out in block a, is it there in block b? It is, if there is no way to b that leaves a out. Then a **dominates** b. Every block dominates itself, and the entry dominates all that can be reached.

In the figure `b4` dominates `b6`, but `b11` does not: a way leads from `b5` through `b12`. In a function of eleven blocks one sees this. A program needs a rule, and one that is quick, because nearly every pass over [[SSA]] asks.

What comes in is the graph: the [[blocks]] of a function, and for each the blocks it goes to and those that lead to it, in their order. What goes out is a tree, some numbers for each block, and on [the next page](loops.md) the loops.

## The postorder

Most of this chapter needs the blocks in an order in which a block comes after those that it leads to. In a loop that is impossible for one of them. The **postorder** comes as near as it can: walk through the graph from the entry, never enter a block twice, and write a block down when the walk leaves it.

```pseudo | The postorder of the blocks. The ways out of a block are taken in their order.
order <- empty
seen <- {the entry}
stack <- [(the entry, 0)]
while stack is not empty:
    (b, i) <- the top of stack
    if b has more than i ways out:
        the top <- (b, i + 1)
        s <- the block that way i leads to
        if s is not in seen:
            put s into seen
            push (s, 0) on stack
    else:
        take the top away
        add b at the end of order
```

A block that nothing reaches is not in the order. The entry is the last. Read from its end to its start, the order is the **reverse postorder**, in which a block comes before those it leads to, loops apart.

The order of the ways out matters, and so does the moment at which a block counts as seen. Another walk gives another postorder that is as good, but then the children in the tree below stand in another order, and later passes that go by it make other code.

{{rulesch-tree main opt deadcode | What this page and the next work out for the blocks of the figure. The first column is the place in the postorder, and `parent` the nearest block above.}}

## The nearest dominator

If a and b both dominate c, one of them dominates the other: on a way to c one of the two comes last, and what comes before it could be left out otherwise. So the dominators of a block form a chain, from the block itself up to the entry. The next one in the chain is its **parent**, also called the immediate dominator. All chains together are a tree, the [[dominator tree]].

The parent of a block has to lie on every way into it. So it is the place where the chains of all its [[predecessors]] first meet. That gives a way to find it: guess, and correct the guesses until nothing changes.

```pseudo | The parent of each block. `number[b]` is the place of `b` in the postorder.
parent[b] <- none, for every block b
parent[the entry] <- the entry
repeat:
    for b in the reverse postorder,
            but not the entry:
        d <- none
        for each block p that leads to b:
            if parent[p] is none:
                go on with the next
            if d is none: d <- p
            else: d <- meet(d, p)
        parent[b] <- d
until no parent changed
parent[the entry] <- none

meet(d, q):
    while d is not q:
        if number[d] < number[q]:
            d <- parent[d]
        else:
            q <- parent[q]
    return d
```

A predecessor whose parent is none has not been looked at yet in this round, or is never reached. Either way it says nothing, and is passed over. In the reverse postorder at least one predecessor of each block comes before it, so `d` is never none at the end.

`meet` climbs from the lower of the two blocks. A dominator has a higher number than what it dominates, so the block with the smaller number cannot be above the other.

The first round finds all, and the second sees that nothing changes. A way back in a loop comes from a block that the head of the loop dominates, so it cannot move the head's parent. Only a loop [that can be entered at two places](loops.md#a-loop-with-two-entries) needs more rounds. A parent then moves up, and never down, so there is an end.

**What the compiler does.** It uses another algorithm, by Lengauer and Tarjan, whose time hardly grows faster than the graph even in the worst case. In the one above `meet` can climb far, if the tree is deep. The result is the same, because a block has only one parent: no choice is made anywhere. The source has both, and a test compares them. This one is shorter, and enough.

## Two numbers for each block

To ask whether a dominates b by climbing from b would take as long as the chain is. Instead, walk round the tree once and count. Each block gets a number when the walk comes to it, and one when it leaves:

```pseudo | First the children of each block, then the numbers.
for every block b:
    child[b], sibling[b] <- none
    enter[b], leave[b] <- 0
for b in the postorder:
    p <- parent[b]
    if p is not none:
        sibling[b] <- child[p]
        child[p] <- b
count(the entry, 1)

count(b, next):
    enter[b] <- next + 1
    free <- next + 3
    c <- child[b]
    while c is not none:
        free <- count(c, free)
        c <- sibling[c]
    leave[b] <- free + 1
    return free + 3
```

All that stands below b gets its numbers between those of b. So

```pseudo | a dominates b, and is not b.
enter[a] < enter[b] and
        leave[b] < leave[a]
```

The same numbers answer for many blocks at once. A block dominates all blocks of a set if its two numbers enclose the smallest `enter` and the largest `leave` of the set. [The register allocator](../regalloc/edges.md#where-a-spill-goes) finds the place for a store like that.

And if blocks are sorted by `enter`, a dominator stands before what it dominates, with the blocks it dominates directly behind it. The pass that looks for [[values that are computed twice => 4.22]] sorts them so. It then has to compare each value only with the first of a run, and can stop at the first block that is not below that one.

**The gaps.** The numbers grow by three, and two of them around each are never given out. They are meant for points just before and just after a block. Nothing in the compiler asks for them any more, and numbers without gaps do as well.

**The order of the children.** Each block is put in front of its siblings, and the last one put there is the last in the postorder. So the children of a block stand in reverse postorder. Several passes walk over the tree by `child` and `sibling`, and meet blocks in this order.

**Blocks that are never reached** have no parent and keep 0 for both numbers. No block is above them by the rule, and they are above none.

## The lowest block above two others

A value that is needed in two blocks can be moved to a block that dominates both, and best to the lowest one. This is the [[lowest common ancestor]] of the two in the tree. A pass that [[moves many values => 4.18]] asks for many pairs. Then a table is worth its price, with which each answer takes the same short time.

Walk round the tree again, and write a block down when the walk comes to it and once more after each of its children. In this **tour** the highest block between any place of a and any place of b is the answer. So the question is where the smallest depth is in a stretch of a list.

```pseudo | The tour, and a table over it. It starts with tour(the entry, 1). `at[b]` may be any place of `b`.
tour(b, deep):
    depth[b] <- deep
    add b to the tour
    for each child c of b:
        tour(c, deep + 1)
        add b to the tour
    at[b] <- the last place of b

least[0] <- the tour
half <- 1
while 2 * half < length of the tour:
    before <- the last row of least
    for each i from 0 to
            length of the tour - 2 * half:
        x <- before[i]
        y <- before[i + half]
        if depth[y] < depth[x]:
            row[i] <- y
        else:
            row[i] <- x
    add row to least
    half <- 2 * half
```

`least[k][i]` is the highest block among the `2^k` that begin at the place i. Two such stretches cover any stretch, and it does no harm that they overlap:

```pseudo | The lowest block above a and b.
if a is b: return a
i, j <- the smaller and the larger of
        at[a] and at[b]
k <- the largest k with 2^k <= j - i
x <- least[k][i]
y <- least[k][j - 2^k + 1]
return x if depth[x] < depth[y], else y
```

{{rulesch-tour main opt deadcode | The tour of `main` and the rows above it. For `b9` and `b12` take the stretch from the last place of one to that of the other, which two entries of one row cover.}}

For b9 and b12 the answer is b5, where the ways part. The tour has at most twice as many places as there are blocks, and the table as many rows as that number has bits. Both blocks have to be reached.

## When the graph changes

The function keeps these results and hands them out until an edge is added or removed. Then all are thrown away, and worked out when somebody asks again.

One change does not count: a rule that [exchanges the two ways out of a block](driver.md#rules-for-blocks), because its condition was turned round. The parents are right after it, and so is every answer. Only the order of the children can be the one from before. Somebody who compares numbers with the compiler's in the middle of its work will find such trees.

## Testing your own

The definition itself is a program, and too simple to be wrong: a dominates b if b is reached from the entry, and is not reached when the walk may not enter a. Make graphs with a few blocks and random ways, some with blocks that nothing reaches and some with ways back into the middle of a loop, and compare all pairs of blocks. The parent is the block, other than b, that dominates b and has the most dominators itself. For the lowest common ancestor, climb. The check of this site does that with 3,000 graphs.

To see the compiler's graph of a function, print it after a pass:

```text
GLOSS_SSAFUNC=main+ GLOSS_SSADIR=/tmp gloss build -a -o /dev/null main.gl
```
