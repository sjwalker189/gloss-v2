title: Statements and branches
tab: Statements and blocks
chapter: 4.8
place: 4
need: Required.
search: How the Gloss compiler builds the blocks of a function. If with and, or and not, the for loop, labels, goto, break and continue, switch, jump tables, and which way is marked as likely.

{{flow area start | b1, b5 | The blocks of `area`. The `match` has become two tests, `b1` and `b5`. `b3` and `b7` are the way when neither is true, which cannot happen}}

A straight run of statements goes into one block. A statement that decides something ends the block and starts others. The order in which blocks are made is part of what these pages fix, so read the steps for the place where `newBlock` stands.

```pseudo | A statement is left out if nothing leads to it. Only a label can be reached from elsewhere.
stmts(l):
    for n in l: stmt(n)

stmt(n):
    pushLine(n.pos)
    if cur or n.op = LABEL:
        stmts(n.init)
        stmtOf(n)
    popLine()

stmtOf(n):
    if n.op = BLOCK: stmts(n.list)
    else if n.op = DCL:
        if n.x.heap: toHeap(n.x)
    else if n.op = AS: assignment(n)
    else if n.op = IF: ifStmt(n)
    else if n.op = FOR: forStmt(n)
    else if n.op in [SWITCH, SELECT]:
        switchStmt(n)
    else if n.op = JUMPTABLE: table(n)
    else if n.op = LABEL:
        b <- target(n.label)
        if cur: goto(b)
        startBlock(b)
    else if n.op = GOTO:
        jump(target(n.label))
    else if n.op = BREAK:
        if n.label: jump(breaks[n.label])
        else: jump(breakTo)
    else if n.op = CONTINUE:
        if n.label:
            jump(continues[n.label])
        else: jump(continueTo)
    else if n.op = RETURN:
        stmts(n.results)
        b <- exit()
        b.pos <- marked(last, "+")
    else if n.op = TAILCALL:
        call(n.call, tail)
        finish(RetJmp, memory())
    else if n.op in [CALLFUNC, CALLINTER]:
        callStmt(n)
    else if n.op = GO: call(n.call, go)
    else if n.op = DEFER: deferStmt(n)
    else if n.op = AS2DOTTYPE:
        assertStmt(n)
    else if n.op = CHECKNIL:
        nilCheck(expr(n.x))
    else if n.op = INLMARK:
        new(InlMark, void, [memory()],
            n.index)
    else if n.op /= FALL:
        stop "no such statement"
```

`n.init` is what [the lowering](../nodes/tree.md) has put before a node: temporaries that it needs. An expression has one as well. The statements of the results in a `RETURN` set the results. `FALL` marks the end of a case, and needs nothing by now.

| Statement | Its steps are on |
| --- | --- |
| `AS` | [Storing](stores.md) |
| calls, `GO`, `TAILCALL` | [Calls](calls.md) |
| `DEFER` | [Defers](defers.md) |
| `AS2DOTTYPE` | [Assertions](assertions.md) |
| `DCL` of a variable that goes to the heap | [New objects](heap.md) |

`INLMARK` marks where an inlined call began, for the traceback.

## Jumps

```pseudo
goto(b):
    a <- endBlock()
    edge(a, b)

jump(b):
    a <- endBlock()
    a.pos <- marked(last, "+")
    edge(a, b)

target(l):
    if not l in labels:
        labels[l] <- newBlock()
    return labels[l]

branch(v, yes, no, likely):
    b <- finish(If, v)
    b.likely <- likely
    edge(b, yes)
    edge(b, no)
```

`goto` joins the end of one piece to the next. `jump` is for a jump that stands in the source: a debugger may stop there, so the block's position gets the mark `+`. A label gets its block when it is first named, by the label itself or by a jump to it.

`likely` is 1 if the first way is the usual one, -1 if the second is, and 0 if nobody knows. The usual way later [[follows without a jump => 4.19]].

## If

```pseudo
ifStmt(n):
    if n.cond.op = LITERAL:
        stmts(n.cond.init)
        if n.cond.bool = 1: stmts(n.body)
        else: stmts(n.else)
        return
    end <- newBlock()
    yes <- end
    no <- end
    if n.body: yes <- newBlock()
    if n.else: no <- newBlock()
    likely <- 0
    if n.likely: likely <- 1
    condition(n.cond, yes, no, likely)
    if n.body: arm(yes, n.body, end)
    if n.else: arm(no, n.else, end)
    startBlock(end)

arm(b, l, end):
    startBlock(b)
    stmts(l)
    if cur: goto(end)

condition(n, yes, no, likely):
    if n.op = ANDAND:
        mid <- newBlock()
        stmts(n.init)
        condition(n.x, mid, no,
            max(likely, 0))
        startBlock(mid)
        condition(n.y, yes, no, likely)
    else if n.op = OROR:
        mid <- newBlock()
        stmts(n.init)
        condition(n.x, yes, mid,
            min(likely, 0))
        startBlock(mid)
        condition(n.y, yes, no, likely)
    else if n.op = NOT:
        stmts(n.init)
        condition(n.x, no, yes,
            0 - likely)
    else if n.op = CONVNOP:
        stmts(n.init)
        condition(n.x, yes, no, likely)
    else:
        branch(expr(n), yes, no, likely)
```

The lowering has already taken apart each `&&` and `||` that stands in the source: it sets a variable, and an `IF` around the second test sets it again. Those that reach the builder were made by the lowering itself, for a range of cases in a `match` or for comparing the parts of two structs.

In `a && b`, b is asked in a block of its own. No value is made for the whole condition. For the likely way: if `a && b` is usual then a is, but if it is unusual nothing follows for a. So `max(likely, 0)`, and the reverse for `||`.

An `if` whose condition is known needs no blocks, only the arm that is taken. An arm without statements has no block either: its way leads to `end`.

{{build-ssa inside in running/buildclosure.gl | `inside` is `return match x { 1 | 2 | 3 => 1, _ => 0 };`. The lowering asks `x >= 1 && x <= 3`. The block of the second test is `b5`, though it is the second to run: it is made when `condition` meets the `&&`, after the blocks of both arms.}}

## Loops

```pseudo | The four blocks of a loop, in this order. The condition is taken as likely.
forStmt(n):
    cond <- newBlock()
    body <- newBlock()
    incr <- newBlock()
    end <- newBlock()
    body.pos <- n.pos
    goto(cond)
    startBlock(cond)
    if n.cond:
        condition(n.cond, body, end, 1)
    else: goto(body)
    oldBreak <- breakTo
    oldContinue <- continueTo
    breakTo <- end
    continueTo <- incr
    if n.label:
        breaks[n.label] <- end
        continues[n.label] <- incr
    arm(body, n.body, incr)
    breakTo <- oldBreak
    continueTo <- oldContinue
    startBlock(incr)
    if n.post: stmt(n.post)
    if cur:
        b <- endBlock()
        edge(b, cond)
        if not known(b.pos):
            b.pos <- cond.pos
    startBlock(end)
```

```graph | The blocks of a loop. `continue` goes to `incr`, `break` to `end`.
before -> cond
cond -> body: yes
cond -> end: no
body -> incr
incr -> cond
```

The test stands at the top. A later pass [[turns the loop => 4.19]], so that each turn has one jump. By now `for x in l` is a loop over a counter, and [[a loop over an iterator => 3.8]] one with a call in it.

## Switch and jump tables

A `match` comes from the lowering as tests and labels, or as a `JUMPTABLE` if there are enough numbers close together. `SWITCH` only says where `break` goes. The compiled list always ends in a jump, so no way falls out of it.

```pseudo | Numbers that are no case go to `end`, which goes on with the statements behind the table.
switchStmt(n):
    end <- newBlock()
    old <- breakTo
    breakTo <- end
    if n.label: breaks[n.label] <- end
    stmts(n.compiled)
    breakTo <- old
    startBlock(end)

table(n):
    jt <- newBlock()
    jt.kind <- JumpTable
    end <- newBlock()
    v <- expr(n.idx)
    v <- convert(v, v.typ, uintptr)
    low <- n.cases[0]
    high <- n.cases[len(n.cases) - 1]
    v <- new(Sub64, uintptr,
        [v, word(low)])
    c <- new(Leq64U, bool,
        [v, word(high - low)])
    branch(c, jt, end, 1)
    startBlock(jt)
    jt.control <- v
    ways <- [end 
        for i in upto(0, high - low)]
    for i in upto(0, len(n.cases) - 1):
        ways[n.cases[i] - low]
            <- target(n.targets[i])
    for b in ways: edge(jt, b)
    endBlock()
    startBlock(end)

word(n):
    return new(Const64, uintptr, [], n)
```

`v - low` as an unsigned number is large for everything below `low`. So one comparison checks both ends. The cases of a `u64` are written with a sign, so a large one is negative here. `high - low` may then wrap around, and is still the right distance.

## On the running program

`area` begins with `b1`. The first test makes `b2`, the `end` of the switch, then `b3` for the `end` of the `if`, then `b4` and `b5` for its arms. `goto .s0` makes the block of the label, `b6`. The second test sits in the arm `b5`. The numbers in [the text form](text.md) can be followed from this.

`b2` comes before the blocks that lead to it. It is made as soon as somebody has to name it, and filled when the builder gets there.

## Why there is no cleaning up

Blocks such as `b4`, which only leads on, are made in great number. The builder could avoid many, with more cases in every step. [Later passes remove them](../phis/short.md) in any case, since other passes make such blocks too.

## What can be left out

`JUMPTABLE` is an optimization of [[the lowering => 3.37]], and `likely` can always be 0. All else is needed.

## Testing your own

Compare the edges first, before any value: a wrong order of two `newBlock` moves all numbers behind it. Then run the program that prints which way it took. Loops with `break` and `continue` to an outer label, a `match` on ranges, comparisons of structs in a condition, and code behind a `return` are where mistakes sit.
