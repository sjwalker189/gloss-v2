title: A new loop variable for each turn
tab: Loop variables
chapter: 3.29
place: 1
need: Required. Without it closures and addresses from different turns of a loop share one variable, and programs print the wrong numbers.
search: How the Gloss compiler gives each turn of a for loop its own variables. Which loop variables are copied, because a closure captures them or their address is taken, the simple copy of a range loop, and the rewrite of a loop with three parts, with continue, with the step after the body and the test that comes behind it.

```gloss
for var i = 0; i < 3; i++ {
	keep(() => i);
}
```

`keep` stores the three closures, and they are called after the loop. They give 0, 1 and 2, for [each turn has a variable `i` of its own](../stmts/loops.md). Machine code would have one: a register that counts up. Then all three closures would give 3.

A copy in each turn is right for every loop, and slow for nearly all. Most loop variables are only read and counted. So this step copies a variable only if somebody could tell: if its address is taken in the loop, or a closure captures it.

What comes in is one function after [[inlining => 3.25]]. What goes out is the same function, in which a loop variable is an ordinary variable again. It is done for every function of the package, the literals too, and each is looked at by itself. The step comes after inlining, because a closure that was given to a small function is often gone by then, and needs no copy.

## Which variables

```pseudo | `nodes`, `parts` and `LISTS` are those of [the call graph](../callorder/order.md#who-calls-whom) and of [single assignment](../callorder/once.md). `outerValue` is [the variable behind a place](../nodes/walks.md#the-variable-behind-a-place).
copyTurns(f):
    t <- Turns(f: f, leaks: empty(),
        depth: 0, returnAt: 0, next: 1,
        homes: empty())
    for n in f.body: scan(t, n)
    if len(t.homes) > 0: moveDecls(t, f)

scan(t, n):
    if n.op = CLOSURE:
        for c in n.func.captured:
            leak(t, c.of)
    if n.op = ADDR:
        leak(t, outerValue(n.x))
    if n.op = RETURN:
        old <- t.returnAt
        t.returnAt <- t.depth
        scanParts(t, n)
        t.returnAt <- old
    else if n.op in [RANGE, FOR]
            and n.distinct:
        loopVars <- varsOf(n)
        for v in loopVars:
            t.leaks[v] <- false
        t.depth <- t.depth + 1
        scanParts(t, n)
        t.depth <- t.depth - 1
        n.distinct <- none
        kept <- [v for v in loopVars
            if t.leaks[v]]
        if n.op = RANGE: copyRange(t, n)
        else if len(kept) > 0:
            copyFor(t, n, kept)
    else:
        scanParts(t, n)

scanParts(t, n):
    for c in parts(n): scan(t, c)

leak(t, v):
    if t.returnAt < t.depth:
        t.leaks[v] <- true

varsOf(n):
    if n.op = RANGE:
        return [v
            for v in [n.key, n.value] if v
            and not v.blank]
    l <- []
    for s in n.init:
        if s.op = AS and s.def:
            append s.x to l
        if s.op in LISTS and s.def:
            l <- l + s.lhs
    return l
```

`leaks` is a table with an entry for each loop variable around the node that is looked at, at first `false`. A `CLOSURE` leaks the variables that it captures, and an `ADDR` the variable that it is a part of: `&p.b[2]` is an address in `p`. A cut `a[:]` of an array has an `ADDR` in it, which [the checker has put there](../ref/tree-operations.md).

A loop is done after everything in it. So the loops inside have their copies already, and the copies of `i` for an inner loop's sake are seen by nobody.

**A return is an exception.** In `return &i` nothing follows in the loop, so no turn comes that could change `i`. The place needs no copy. The same holds for all loops around the `return`, but not for a loop that stands inside its expression, from an inlined call. That is why the depth is compared. `returnAt` is put back afterwards, for the statements behind an `if` with a `return` in it.

`distinct` is on every loop that declares variables. It is taken away when the loop is done.

## A loop over a value

```pseudo
copyRange(t, n):
    n.key <- turnVar(t, n, n.key)
    n.value <- turnVar(t, n, n.value)

turnVar(t, n, v):
    if v = none or not t.leaks[v]:
        return v
    w <- tempAt(t.f, t.f.pos, v.typ)
    s <- define(t, n, v, w)
    n.body <- [s] + n.body
    return w

define(t, n, v, w):
    s <- Node(op: AS, pos: n.pos,
        def: true, x: v, y: w)
    v.defn <- s
    t.homes[v] <- s
    return s
```

The loop writes into a new variable `w`, and the first statement of the body is `var v = w;`. Everything else in the body stays as it is, and `v` is new in each turn.

The value is copied after the key and put in front, so it stands first in the body. Key and value each get their own copy, or none.

{{dump escape-tree turned overValues in running/turns.gl :: - RANGE :: y NAME n2 | value NAME n2, x NAME n1, y NAME n2 | `for x in l { place(&x); }` after the step. The loop sets `.autotmp_2`, and `x` is declared in the body.}}

## Temporaries

```pseudo | The variable is new in `dcl`, so the length that makes its name is the one before.
tempAt(f, pos, typ):
    v <- Name(op: NAME, name: ".autotmp_"
        + text(len(f.dcl)), typ: typ,
        class: auto, pos: pos, temp: true,
        esc: never, f: f)
    append v to f.dcl
    return v
```

`t.f.pos` is the place of the function's head. The number in the name does not count temporaries but variables. `esc` is `never`: escape analysis says nothing of them.

## A loop with three parts

Here the variable is not set by the loop but by the program's own code, which counts on from the last turn: `i++` works on the variable of the next turn, which starts with the value that the last one ended with. So the value has to go through an outer variable:

```text | The loop at the top of this page, before and after.
for var i = 0; i < 3; i++ {      var out = 0; first = true;
    keep(() => i);               for ;; {
}                                    var i = out;
                                     if first { first = false; }
                                     else { i++; }
                                     if !(i < 3) { break; }
                                     keep(() => i);
                                 next:
                                     out = i;
                                 }
```

Step and condition are in the body now, so that they work on the turn's own `i`. This is seen in programs: a closure in the condition captures the variable of the turn that begins, and one in the step too.

```pseudo
copyFor(t, n, kept):
    before <- []
    after <- []
    outer <- empty()
    for v in kept:
        w <- tempAt(t.f, t.f.pos, v.typ)
        outer[v] <- w
        s <- define(t, n, v, w)
        append s to before
        append Node(op: AS, pos: n.pos,
            x: w, y: v) to after
    label <- ".3clNext_" + text(t.next)
    t.next <- t.next + 1
    for s in n.body:
        aimContinues(s, n.label, label, 0)
    for s in n.init: renameLhs(s, outer)
    first <- none
    if n.post:
        first <- tempAt(t.f, t.f.pos,
            bool)
        append firstTurn(t, n,
            first) to before
    if n.cond: append leave(n) to before
    if first:
        append Node(op: AS, pos: n.pos,
            x: first,
            y: truth(t, true)) to n.init
    n.body <- before + n.body
        + [Node(op: LABEL, pos: n.pos,
            label: label)]
        + after
    n.cond <- none
    n.post <- none

firstTurn(t, n, first):
    first.defn <- Node(op: AS, pos: n.pos,
        x: first, y: truth(t, false))
    return Node(op: IF, pos: n.pos,
        init: [Node(op: DCL, pos: t.f.pos,
        x: first)], cond: first,
        body: [first.defn],
        else: [n.post])

truth(t, yes):
    plain <- "false"
    if yes: plain <- "true"
    return Node(op: LITERAL, typ: bool,
        pos: t.f.pos, sort: "bool",
        plain: plain)

leave(n):
    no <- Node(op: NOT, typ: n.cond.typ,
        pos: n.cond.pos, x: n.cond)
    return Node(op: IF, pos: n.pos,
        cond: no,
        body: [Node(op: BREAK,
        pos: n.pos)])

aimContinues(n, name, label, depth):
    if n.op = CONTINUE:
        if n.label = none and depth = 0
                or n.label
                and n.label = name:
            n.op <- GOTO
            n.label <- label
    if n.op in [RANGE, FOR]:
        depth <- depth + 1
    for c in parts(n):
        aimContinues(c, name, label,
            depth)

renameLhs(s, outer):
    if s.op = AS: s.x <- outer[s.x] ?? s.x
    if s.op in LISTS:
        s.lhs <- [outer[v] ?? v
            for v in s.lhs]
```

Some details decide whether it is right:

- `before` has the copies first, then the step, then the condition. The step is not taken in the first turn. A loop without a step needs no `first`, and one without a condition no test.
- The initialization keeps its form, and only the names on the left are the outer ones. A variable that is not copied stays in it. `var i, j = 0, n` with a closure that captures `j` alone copies `j`, and `i` is counted as ever.
- `first = true` is the last statement of `init`.
- A `continue` has to reach the line `out = i`, which stands behind the body. So it becomes a `GOTO`, but only if it is for this loop: without a label and not inside another loop, or with the loop's label at any depth. A `continue` in a `match` is for the loop around it.
- `break` needs nothing. After the loop nobody reads `out`, and `i` has ended with the body.
- The label's number counts the copied loops of the function, inner ones first. `.` at its start keeps it from being a name of the source.
- Statements that the step makes have the place of the loop, and constants that of the function.

{{dump escape-tree turned goesOn in running/turns.gl :: - FOR :: - CALLFUNC | defines [n1], GOTO, BREAK | A loop with `if i == 1 { continue; }`. `n2` is the outer variable and `n3` says whether it is the first turn.}}

## The declaration moves

A `DCL` says where a variable begins to live, and in a loop that is where it is new. The one of the loop variable stood in the `init` of the loop, before the first turn. It has to go to the assignment that defines it now:

```pseudo
moveDecls(t, n):
    n.init <- without(t, n.init)
    n.body <- without(t, n.body)
    n.else <- without(t, n.else)
    if n.op = BLOCK:
        n.list <- without(t, n.list)
    l <- n.body
    if n.op /= DCLFUNC: l <- parts(n)
    for c in l: moveDecls(t, c)

without(t, l):
    kept <- []
    for s in l:
        home <- none
        if s.op = DCL:
            home <- t.homes[s.x]
        if home:
            home.init <- [s]
                + (home.init ?? [])
            t.homes[s.x] <- none
        else: append s to kept
    return kept
```

If it stayed outside, there would be one variable for all turns after all: escape analysis asks how deep in loops the `DCL` stands, and [the builder of SSA](../build/heap.md) allocates a variable of the heap where it meets it.

The declaration stands in the `init` of the assignment in the loop's `init`: it was there in every program that the steps have been run on. A tree could have it in a list of statements before the loop as well. So all lists are gone through, as the compiler does it. The step does this once for the function, at the end.

## What it costs

An outer variable, a copy at the beginning and at the end of each turn, and a test for the first turn. What costs more is the allocation, if the variable outlives its turn: a loop variable that is captured and escapes is one object for each turn.

## What can be left out

`copyRange` is enough for a compiler that refuses captured variables in loops with three parts. To copy every loop variable, without looking at `leaks`, gives right programs, slow ones. The exception for `return` can go in the same way.

## Testing your own

Run programs and look at what they print: a list of closures, a list of addresses, from every form of loop. `running/turns.gl` has some fifty. Take care of these:

- `for var i = 0; ; i++` and `for var i = 0; i < n;` with the step in the body
- `continue` in the loop, in an inner loop of its own, with the label of the outer, and in a `match`
- a condition that takes the address: `look(&i) < n`
- a step with a closure: `i += step(() => i)`
- two variables of which one is captured, and a second initialization `for i = 0;` of a variable from outside

Then compare the trees. The recorder writes the functions that have changed behind `=== turned`.
