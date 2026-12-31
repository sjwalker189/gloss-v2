title: The order of the blocks
tab: Order of the blocks
chapter: 4.19
place: 1
need: Required: machine code is one line of instructions, so the blocks need an order. Any order with the entry first is correct. The guess which way is likely is optional.
search: How the Gloss compiler puts the blocks of a function in a row. A guess for each branch which way it goes, from loops, calls, returns and panics, and an order in which the likely way needs no jump and the blocks that end in a panic come last.

{{flow find schedule in running/lower.gl | b2, b8 | The blocks of `find`. `b2` asks whether the list is at its end, `b8` whether the element is the one, and `b4` counts on.}}

{{code docs/internals/running/lower.gl find}}

A function is a [[graph of blocks => basic block]], and the machine wants a row. At the end of a block the processor goes on with the next instruction. If the next block in the row is where the program goes, that costs nothing. If not, a jump is needed. A branch has two ways out, and only one of them can be next.

So the order decides how many jumps are run. It decides too what lies together in the [[cache]]: a call to a panic between two halves of a loop takes room there and is never run.

Two passes do this. `likelyadjust` guesses for each branch which way is taken more often. `layout` walks through the graph along the likely ways. The records are [those of the last chapter](tighten.md#the-records).

## Guessing the way

Some branches have their mark from the start. The builder of the SSA marks the [[bounds check]] as passed and the pointer as not nil. For the others the graph is asked. How badly does a way end? There are four ranks, and more is less likely:

| Rank | What is there |
| --: | --- |
| 0 | nothing special |
| 1 | a call |
| 2 | the end of the function |
| 3 | the end of the program: a panic |

Each block gets two of them. `near` is what the block itself has. `sure` is what the program comes to from here in any case: of the ranks of the two ways, the smaller one. A block with two panics below it is as bad as a panic. If one way is harmless, so is the block.

```pseudo | Which way out of a block is likely.
guess():
    for b in fn.postorder:
        b.near <- 0
        b.sure <- 0
        if b.kind = "Exit":
            b.near <- 3
            b.sure <- 3
        else if b.kind in ["Ret",
                "RetJmp"]:
            b.near <- 2
            b.sure <- 2
        else if b.kind = "Defer":
            b.near <- 1
            b.sure <- max(1, sureOf(b, 0))
        else:
            guessWay(b)

guessWay(b):
    if len(b.succs) = 1:
        b.sure <- sureOf(b, 0)
    if len(b.succs) = 2:
        b.sure <- min(sureOf(b, 0),
            sureOf(b, 1))
        if b.likely = 0:
            b.likely <- likelyWay(b)
    if any(has(v, "call")
            for v in b.values):
        b.near <- 1
        b.sure <- max(1, b.sure)

sureOf(b, i):
    return b.succs[i].block.sure ?? 0

nearOf(b, i):
    return b.succs[i].block.near ?? 0

likelyWay(b):
    x <- b.succs[0].block.loop
    y <- b.succs[1].block.loop
    if b.loop /= none and x /= y:
        if y = none or b.loop = x:
            return 1
        if x = none or b.loop = y:
            return 0 - 1
        return 0
    d <- sureOf(b, 1) - sureOf(b, 0)
    if d = 0:
        d <- nearOf(b, 1) - nearOf(b, 0)
    return max(0 - 1, min(1, d))
```

The [[postorder]] gives the blocks behind b before b itself, but for the way back to the head of a loop. There `sure` is not known yet, and 0 is taken. So a way that goes round the loop counts as harmless, which is right: loops usually go on.

`likelyWay` has three rules, and the first that decides is taken:

1. **Stay in the loop.** If one way stays in the innermost loop and the other leaves it, staying is likely. If both lead to other loops, or none is known, the answer is 0, and the other rules are not asked.
2. **Avoid the worse end**, by `sure`.
3. **Avoid the worse next block**, by `near`. Of two ways that end alike, the one with a call right away is less likely.

In `find` the branch of `b2` goes to `b8` in the loop or to `b5` outside, so `b8` is likely by the first rule. In `b8` it is `b7`, which returns, or `b4`, which goes on. The dump writes this as `(likely)` and `(unlikely)` behind the branch:

{{dump ssa find likelyadjust in running/lower.gl :: b8: :: EQ | (unlikely) | The return is the first way out of `b8`, and now it has the mark for unlikely.}}

A mark that was there before is never changed.

The guess is often wrong, and that is no harm: the program is right with any marks. The processor makes a guess of its own while the program runs, and a better one.

## Placing the blocks

Start with the entry. After each block, choose the one that should follow, until all are placed:

```pseudo | The order of the blocks.
layout():
    late <- lateBlocks()
    for b in fn.blocks:
        b.ways <- len(b.preds)
        if b in late:
            b.ways <- 0
    order <- []
    ready <- []
    met <- []
    b <- fn.entry
    while b /= none:
        append b to order
        b.placed <- true
        n <- len(b.succs)
        for i in downto(n - 1, 0):
            c <- b.succs[i].block
            c.ways <- c.ways - 1
            if c.ways = 0:
                append c to ready
            else:
                append c to met
        b <- follower(b, late) ??
            newest(ready) ?? newest(met)
    fn.blocks <- order

newest(l):
    for i in downto(len(l) - 1, 0):
        if not l[i].placed:
            return l[i]
    return none
```

```pseudo | The blocks after which the program always stops.
lateBlocks():
    late <- [b for b in fn.blocks
        if b.kind = "Exit"]
    seen <- 0
    while seen < len(late):
        for e in late[seen].preds:
            p <- e.block
            if not p in late and
                    all(s.block in late
                        for s in p.succs):
                append p to late
        seen <- seen + 1
    return late
```

```pseudo | The block that should come right after b, if there is one.
follower(b, late):
    if b.likely /= 0:
        c <- b.succs[0].block
        if b.likely < 0:
            c <- b.succs[1].block
        if not c.placed:
            return c
        return none
    if len(b.succs) = 2:
        e <- b.succs[0].block
        c <- b.succs[1].block
        if isEmpty(e) and
                not isEmpty(c) and
                len(e.preds) = 1 and
                len(c.preds) = 1 and
                not c.placed and
                not c in late:
            return c
    return none

isEmpty(b):
    return b.kind = "Plain" and
        len(b.values) = 0
```

`follower` has the first word. If a way is likely and its block is not placed, that is next. If the likely block is placed already, `follower` has no advice, and the unlikely one gets no preference either.

Its second half is for a branch without a mark that skips an empty block, as `if c { x = 1 }` often leaves behind. If the full block comes next, the empty one can be placed anywhere, and its jump becomes the way round. The last three conditions keep this to blocks to which nothing else leads.

Without advice the choice is made from two lists. `ready` has blocks all of whose ways in come from placed blocks. `met` has those to which at least one way leads from a placed block. The newest entry wins, so the walk stays near where it is and finishes the inside of a branch before it goes to what follows. For a block with two ways out the second is entered first, so the first one is the newer.

**Late blocks** are those after which the program always stops: the kind `Exit`, and blocks that lead only to such. Their number of ways in is set to 0 at the start, so it becomes negative and never 0. They never get into `ready`. They are placed only when `ready` has no block left, and so they collect at the end of the function, behind the last return. Only a mark can bring one forward, and the marks point away from them.

A block that cannot be reached is not in the result. There is none at this point, since the pass that removes them has run.

## The walk through find

| Placed | `ready` afterwards | `met` afterwards | Next | Why |
| --- | --- | --- | --- | --- |
| `b1` | | `b2` | `b2` | the only one. It is not ready, as the way back from `b4` is open |
| `b2` | `b5 b8` | `b2` | `b8` | likely |
| `b8` | `b5 b8 b4 b7` | `b2` | `b4` | likely: the first way has the mark for unlikely |
| `b4` | `b5 b8 b4 b7 b2` | `b2` | `b7` | `b4` leads to `b2`, which is placed. The newest that is not placed is `b7` |
| `b7` | the same | the same | `b5` | |

The order is `b1 b2 b8 b4 b7 b5`. The loop lies together, and only `b4` needs a jump, back to `b2`. [A later pass](rotate.md) removes that one as well.

## Where the compiler differs today

The steps say what is meant. In one line the compiler does something else: for a block with a call it takes `sure` from its first way out alone, and not from both. In

```gloss
if a {
	g();
	if !b {
		return;
	}
	panic("x");
}
```

the block with the call to `g` has the panic as one way out. If that is the first, the whole block counts as if it always ended in a panic, and `a` is thought to be unlikely. The order is worse then, and the program still right. The check of this site changes the line before it compares.

## What it costs

Both passes look at each edge a fixed number of times. `newest` searches a list, but what it passes over was placed, and it can remove those from the end. `c in late` should be a mark at the block and not a search.

The order is not the best. To find the best one for given numbers of runs is a hard problem, and the numbers are not known here.

## Testing your own

The order after `layout` can be seen in any dump, block by block:

```text
gloss build -a -o /dev/null -gcflags='-d=ssa/critical/dump=find,ssa/likelyadjust/dump=find,ssa/layout/dump=find' main.gl
```

What holds for any correct result: the entry is first, and each block is there exactly once. Two things to look at with your own eyes in a larger function: panics stand behind the last return, and the blocks of an inner loop stand together.

Random graphs find mistakes in the lists quickly, if they have few blocks, up to eight, and many loops, blocks of the kind `Exit`, empty blocks and marks. Include a block with both ways out to the same block.
