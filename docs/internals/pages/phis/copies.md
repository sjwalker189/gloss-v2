title: Copies, and what nothing needs
tab: Copies and dead code
chapter: 4.12
place: 1
need: Removing dead code is required, and it needs the removal of copies. One value for each constant can wait, and so can the names and the marks, until there is a debugger.
search: Three cleaning passes of the Gloss compiler. One makes every use of a copy a use of what was copied, and finds phis that join one value. One finds the blocks that are reached and the values that count, and removes all others, with their numbers going back to be used again. One leaves a single value for each constant. Each is given as pseudocode with the orders that decide numbers and lists.

{{dump ssa area early phielim and copyelim :: b9: :: Plain | v19 = Copy, DEAD, v20 = StructSelect, v6 | An arm of `area` after the copies have been taken out of the way. `v20` had the argument `v19`, and now it has `v6`, which `v19` copies. Nothing needs `v19` any more.}}

A pass is easier to write if it may leave a mess. [Placing phis](simple.md) leaves a copy for nearly every read. A [[rewrite rule => 4.6]] that finds that `x + 0` is x turns the sum into a copy of x, and does not look for those who use the sum. An `If` whose condition is now a constant still has two ways, and the blocks on one of them are never reached.

So there are passes that do nothing but clean. They run [again and again](../ref/passes.md): dead code is removed at eight places in the list, copies at two and inside each removal of dead code. This page has three of them. They change no result, and they are short, but nearly every other pass relies on what they leave.

## Copies

Whoever uses a copy can use the original. So each argument that is a `Copy` is replaced by what that copies, and if that is a copy too, by what it leads to. The copies stay where they are, unused, until the dead code goes.

At the same place phis are looked at. A phi whose arguments are all one value, itself left out, joins nothing. It becomes a copy, by [`simplifyPhi`](../ssa/values.md#changing-a-function). Then there is a new copy, and another phi may have become simple, so the whole goes round until a round has made no copy.

```pseudo | The pass `copyelim`.
copies(f):
    repeat:
        again <- false
        for each block b of f.blocks, each
                value v of b.values:
            if v.type is a struct or an
            array, of the size 0:
                reset(v, Empty)
            for each i of v.args:
                a <- v.args[i]
                if a.op is not Copy: go on
                w <- source(a)
                if v has no arguments:
                    leave this loop
                setArg(v, i, w)
            if v.op = Phi:
                simplifyPhi(v)
                if v.op = Copy:
                    again <- true
    until not again
    for each control of each block, and
            each value in the list of each
            name:
        if it is a Copy:
            put its argument in its place

source(v):       -- v is a Copy
    w <- v.args[0]
    slow <- w
    step <- false
    while w.op = Copy:
        w <- w.args[0]
        if w = slow:           -- a ring
            reset(w, Unknown)
            leave this loop
        if step: slow <- slow.args[0]
        step <- not step
    while v is not w:
        next <- v.args[0]
        setArg(v, 0, w)
        v <- next
    return w
```

The last loop of `source` makes every copy on the way point to the end. It changes no result, for every copy has its own argument replaced in the end. Without it a chain of n copies would be walked n times. It is also why the controls and the names need one step only: every argument has been looked at, those of the copies too, so no copy has a copy as its argument any more.

The names' lists may get the same value twice this way. Removing dead code takes out the second. They may also have a value that some pass has removed already, whose number nobody has at present. `copies` passes over it, and `dead` drops it, since it is not in `live`.

**A value of no size** is the first thing in the loop because this is the first pass that sees every value. A struct without fields, or an array of length 0, needs no register and no load. All such values become `Empty`, an operation without arguments.

### Copies in a ring

In code that is reached, a copy leads to a value that is none. In code that nothing reaches, copies may name each other in a ring, as [on the last page](frontier.md#code-that-is-never-reached), and a loop that follows them would never end. So `source` follows the chain a second time at half the speed. If the fast one meets the slow one, the chain is a ring. One value of it becomes `Unknown`, and the others are copies of that.

If v itself is in the ring, it can be the one that has become `Unknown`, and then it has no arguments any more. The line "if v has no arguments" is for that. Without it the pass goes on to set an argument that is not there. The smallest case is a copy of itself, `v7 = Copy v7`. The compiler lacked the line until a function made for this page stopped it.

## Dead code

What is dead is found from the other end: what is alive? A block is, if a way leads to it from the entry. A value is, if it does something that can be seen, or if a value that is alive has it as an argument. All others can go, also those that use each other in a circle, which no count of uses would find.

```pseudo | The pass `deadcode`. `reached` and `live` are sets that are made anew each time.
dead(f):
    if registers are given out: stop with
        an error
    reached <- the blocks that a walk from
        the entry comes to; from a block
        of the kind First by succs[0] only
    -- 1. the ways that lead from the dead
    for each block b not in reached:
        i <- 0
        while i < the number of ways out:
            if b.succs[i] is in reached:
                removeEdge(b, i)
            else: i <- i + 1
    -- 2. a branch that is decided
    for each block b in reached:
        if b.kind = First:
            removeEdge(b, 1)
            b.kind <- Plain
            b.likely <- 0
    copies(f)
    -- 3. what counts
    live, found <- alive(f, reached)
    -- 4. the names
    for each name x of f.names:
        keep those of its values that are
            in live, each the first time
        if none is left:
            remove x from f.names
    -- 5. the marks of statements
    for each block b of f.blocks:
        if b is not in reached:
            take away the controls of b
        for each v of b not in live:
            setArgs(v, [])
            if v is marked, b in reached:
                lost[file, line of v] <- b
    moveMarks(lost, found)
    -- 6. away with it
    for each block b, each v of b.values
            not in live, in order:
        take v out of b.values
        freeValue(v)
    for each block b not in reached:
        stop with an error if a value is
            left in it
        take b out of f.blocks
        push b on f.freeBlocks
```

"For each block" means in the order of `f.blocks`, and what stays keeps its order.

Step 5, `moveMarks` and the lists `lost` and `found` are for a debugger only. They hand the mark at which it stops on to another value, and [the next page](lines.md#when-a-marked-value-goes) has them. Leave them out until then: the program is the same.

`removeEdge` [also takes the arguments of the phis](../ssa/values.md#changing-a-function) at the other end, and makes a copy of a phi that has one value left. That is why `copies` comes after it, and before the count.

**The edges from dead blocks go first.** A block that is reached may have a way in from one that is not. Its phi has an argument for that way, which would keep alive a value in a block that is about to go.

**A `First` block** is what is left of an `If` whose [condition turned out to be a constant](../rulesch/driver.md#rules-for-blocks). Its second way is still there, so that the pass that decided it need not take care of the phis behind.

```pseudo | What counts. `find` is where a value is met for the first time.
alive(f, reached):
    if registers are given out:
        return all values, nothing
    copied <- the numbers i for which the
        position of any value or block
        is in the i-th copied body
    live <- empty; found <- empty
    work <- an empty stack
    for each block b of f in reached:
        for each control v of b: find(v)
        for each v of b.values:
            if v.op has the flag call,
            hasSideEffects or nilCheck, or
            is InlMark with v.auxInt in
            copied:
                find(v)
    while work is not empty:
        v <- pop from work
        for each i of v.args:
            if v.op = Phi and the way in i
            of v.block is from a block not
            in reached: go on
            find(v.args[i])
    return live, found

find(v):
    if v is in live: return
    put v into live
    push v on work
    if v.pos is not "no statement":
        add v at the end of found
```

The question about a phi's ways never matters inside `dead`, for step 1 has removed the ways from dead blocks. It is there because a [dump](../ssa/dump.md#dead) uses `alive` too, before anything is removed.

The three flags are those of [the table of operations](../ref/ops-general.md). A store has none of them. It is alive because the control of the block that returns is a memory, and that memory comes from the store. A store that is made again before anybody reads it stays alive, for memory is a chain, and is the business of [[another pass => 4.26]].

An `InlMark` stands where a call was replaced by the body of the function, so that a [[trace of the stack => 8.7]] can show the call that is not there. `copied` tells which bodies have something left in this function: a position says [through which copy](../backtypes/positions.md) it came. If nothing is left, no trace can begin in the body, and the mark goes too. Dead values and blocks count for `copied` as well: this is asked before they are removed.

**After the registers are given out nothing is dead**, and the pass refuses to run. The allocator makes copies and loads whose use is not written in `args`.

### Numbers come back

`freeValue` puts the number of a value on a stack, and the next value that is made gets [the number that came back last](../ssa/values.md#numbers-and-constants). A constant that goes is taken out of the table of constants. The blocks have a stack of their own. So the order of step 6 decides which numbers the values of later passes have. It changes no code, but if you compare dumps you will want it to be the same.

## One value for each constant

The builder makes the same constant only once, by a table. A string is not in the table, and rules make constants of other types and operations. The pass `zero arg cse` makes one of all equal values that have no arguments:

```pseudo | The pass `zero arg cse`. Two values are equal if operation, `auxInt`, `aux` and type are the same.
same(f):
    first <- an empty table
    for each block b of f.blocks:
        i <- 0
        while i < the length of b.values:
            v <- b.values[i]
            if v.op has no arguments, and
            first has no value equal to v:
                put v into first
                if b is not the entry:
                    moveTo(v, the entry)
                    go on with the same i
            i <- i + 1
    for each value v, each i of v.args:
        a <- v.args[i]
        if a.op has no arguments:
            setArg(v, i, the value in
                   first equal to a)

moveTo(v, b):
    take the last value off the list of
        v's block, and put it in v's place
    add v at the end of b.values
    v.block <- b
```

"Has no arguments" is asked of [the table](../ref/ops.md), not of the value. The field is 0 there for constants, `Arg`, `SP`, `SB`, `InitMem`, `GetClosurePtr` and a few more. A call has -1, since the number varies, and is not among them.

The one that stays moves to the entry, for the entry dominates everything. So no dominators are needed, and none of these values can come too late. The others have no uses then, and go with the dead code. A control is not replaced: a second `ConstBool` that a branch asks stays where it is.

The type is compared by its address. Two equal constants of the types `int` and `Weight` are two values, and so are two of one type if the compiler has made that type twice.

**Whether it is required.** The list of passes says so, "to merge `SB` values": all addresses of globals have `SB` as their argument, and two `SB` would make two addresses of one. But the builder makes one `SB`, and whoever needs it later looks for that one first. A compiler without this pass was tried when this page was written. The running program came out right with `-N` and without, and the tests of `std.fmt` and `std.json` went through. So this is a precaution, and otherwise the pass makes the code shorter and the search for [[equal values => 4.22]] quicker.

## What it costs

Each of the passes goes over the function once, and `copies` once more for each round in which a phi became a copy. In the 8,955 functions of a small program and its libraries for arm64, the first removal of dead code changed every one, for the builder makes an address for each parameter whether it is used or not. The last one changed 24. The second run of `copyelim`, late in the list, changed none.

## What to leave out

The smallest `dead` is steps 1, 2, 3 and 6, without `found`, `lost` and the names. Leave the numbers alone at first and count on. A bug in the freeing shows as a value that is somebody else, which is hard to find.

`copies` alone is not needed: with `-N` it runs only as a part of `dead`, four times.

## Testing your own

1. Take the [dump](../ssa/dump.md#testing-your-own) from before a pass, do yours, and compare with the dump from after it. The text has a value's operation, type and arguments, and the order may differ, for a dump hides the order of the list. The names and marks can be compared too. The check of this site does this with the functions of `running/main.gl` and `running/phis.gl` after each of the ten removals of copies and dead code, for both machines.
2. Make functions at random, with rings of copies, phis that name themselves, and blocks that nothing reaches. After `dead` ask by the plain definition whether something is left that is not alive.
3. Run [the checker](../ssa/checker.md) behind each pass. A use that was not counted shows there first.
