title: Loops
tab: Loops of a function
chapter: 4.4
place: 2
need: Required. Without it no value is kept in a register over a loop, and the order of the blocks is poor, but the code is right.
search: How the Gloss compiler finds the loops of a function in its graph of blocks, which loop stands inside which, how deep each is, and whether every turn of a loop makes a call. It also says what happens with loops that can be entered at two places.

{{flow column opt deadcode in running/rulesch.gl | b2, b6 | A function with a loop in a loop. `b2` begins the outer one and `b6` the inner one.}}

What is inside a loop runs more often than what is around it. So the compiler moves work out of loops, keeps the values that a loop uses in registers, and lays its blocks side by side. For that it has to know where the loops are. The source does not say so any more: `for`, a `break` out of two loops and a `goto` have all become [[edges]].

This is the function of the figure. The programs on these pages that are not the running one are from `running/rulesch.gl`.

{{code docs/internals/running/rulesch.gl column}}

## What a loop is

If a block t leads to a block h that dominates t, the function goes back to h, and there is a loop. h is its **head**, also called the [[loop header]], and dominates every block of it. In the loop are h and all blocks that can reach t without going through h. If several blocks lead back to one h, it is one loop, not several.

So a block of the source may stand inside the braces of a `for` and not be in the loop: one that returns, or that leaves with `break`, never comes back to the head.

One loop is inside another if its head is in the other. The **innermost** loop of a block is the smallest that it is in. The number of loops that a block is in is its **depth**, 0 if it is in none.

{{rulesch-tree column opt deadcode in running/rulesch.gl | The blocks of `column`, with the innermost loop of each. `b5` is after both loops.}}

## Finding them

All loops are found in one pass over the blocks in [[postorder]]. A block then comes after all blocks that it leads to, but for the ways back. What is known of those tells which loop the block is in: if it leads into a loop whose head is above it, it is in that loop too.

For each loop there is a record with its head, the loop around it, the number of blocks of which it is the innermost loop, and whether some loop is inside it. `loopOf[b]` is the innermost loop of b. All start with none.

```pseudo | The loops of a function. "Above" is said of a block that dominates another and is not it.
for b in the postorder:
    best <- none
    for each way out of b, to a block s:
        l <- loopOf[s]
        if s is b, or s is above b:
            if l is none:
                l <- a new loop, head s
                loopOf[s] <- l
        else if s is not done:
            two <- true
        else:
            while l is not none, and
                    its head is neither b
                    nor above b:
                l <- the loop around l
        if l is none or l is best:
            go on with the next way
        if best is none:
            best <- l
        else if the head of best is above
                the head of l:
            put best around l
            best <- l
        else if the head of l is above the
                head of best:
            put l around best
    if best is not none:
        loopOf[b] <- best
        add 1 to the blocks of best
    b is done
```

A way out of a loop needs the `while`. In `column`, `b4` is behind the inner loop and leads to `b2`, the head of the outer one, so it is in the outer loop. `b6` has two ways, to `b7` in the inner loop, whose head it is, and to `b4` in the outer one. The inner one wins, and here the compiler learns that the outer loop is around it.

A new loop may have to go between two that are known, because loops are met in any order:

```pseudo | put outer around inner
x <- inner
while there is a loop o around x, and
        the head of outer is above
        the head of o:
    x <- o
o <- the loop around x, or none
if o is outer: stop
if o is not none:
    put o around outer
the loop around x <- outer
outer has a loop inside
```

The list of loops has them in the order in which they were met. The depth of a loop is 1 plus the number of loops around it.

## A loop with two entries

With `goto` one can jump into the middle of a loop. Then no block of it dominates the rest, and by the definition above there is no loop at all, though the function goes round. Only the runtime's layer of the language has a `goto`, and no function of the library or the runtime makes such a graph today. The branch `s is not done` finds it: b leads to a block that the walk has not finished and that is not above b.

The compiler then only notes the fact in `two`, and l stays what `loopOf[s]` says, which is none unless s is also the head of an ordinary loop. Passes that rely on loops for more than speed look at `two`: [the register allocator](../regalloc/before.md#loops) uses a slower method in such a function.

## Whether every turn makes a call

A call overwrites all registers. A loop in which each turn makes a call keeps no value in a register from one turn to the next, so there is no point in preparing registers for it. It is not enough that some block of the loop has a call: a turn may go round it.

```pseudo | Whether each turn of the loop l has a call.
found <- empty
work <- [the head of l]
while work is not empty:
    b <- take the last of work
    if b has a call: go on with the next
    for each way out of b, to a block s:
        if s is the head of l:
            return false
        if s is in found:
            go on with the next
        if loopOf[s] is not l, and is
                not deeper than l:
            go on with the next
        put s into found
        add s to work
return true
```

The third test leaves the loop: s is in no loop, whose depth is 0, or in one that is around l or beside it. A deeper loop can only be one inside l: another one could only be entered through the head of the loops around it, the first of which is no deeper than l. The answer is true also if the head itself has the call. `found` keeps a block from being looked at twice.

Only the register allocator asks for this, so it is worked out there and not with the rest.

## Who asks

- [[Moving values => 4.18]] never moves one into a deeper loop.
- [[Layout and scheduling => 4.19]] prefer the way that stays in the loop.
- [The register allocator](../regalloc/before.md#loops) needs heads, depths and innermost loops, and whether a turn has a call.
- A [rule of amd64](memory.md#a-load-inside-another-operation) that overwrites a value asks whether that would happen in a deeper loop than the value was made in.

## Testing your own

Print the loops that the compiler finds for a function, with the blocks for which each is the innermost, `INNER` if none is inside it, and `o=` the head of the loop around it:

```text
gloss build -a -o /dev/null -gcflags=-d=ssa/loop_invariant/debug=2 main.gl
```

The blocks are those after the pass before, `checkLower`. `-d=ssa/checkLower/dump=main` writes them to a file.

And compare with the definition on small random graphs, as on [the page before](dominators.md#testing-your-own): for each head the blocks that reach a way back without it, the depth as the number of such sets that a block is in. Leave out graphs with a loop of two entries, for the definition says nothing about them. Give a quarter of the blocks a call, and look for a way round without one.
