title: Where a debugger can stop
tab: Marks of statements
chapter: 4.12
place: 2
need: Optional for a compiler. Without it a program gives the same results, and a debugger stops too often or not at all.
search: How the Gloss compiler chooses for each source line one value at which a debugger stops. The pass goes over the blocks in reverse postorder and marks a value when its line differs from what comes before it on some way. The page also says how the mark is handed on when its value or its block goes away.

{{dump ssa digits number lines in running/phis.gl :: b2: :: v16 = | +20, +21, +22 | The loop of `digits` with its marks. A `+` before the line says that the value begins a statement. The values without a sign belong to a statement that has begun before them, and `-` says that no statement can begin there.}}

Every value knows [the line that it comes from](../backtypes/positions.md), and one line makes several. If a debugger set a breakpoint at each instruction of line 21, it would stop there three times. So one instruction of a line is marked, and the debugger stops only at those. The mark goes from the value to the instruction, and from there into the [[table of lines => 6.17]].

A mark has [three states](../backtypes/positions.md#the-marks): **marked**, a statement begins here; **not**, no statement can begin here; and **open**, nobody has decided. The builder leaves nearly all open, and gives **not** to constants, to parameters and to what it makes for itself. A value without any position counts as **not**. This page is about the pass `number lines`, the first of all, which decides the open ones, and about what happens to a mark when its value goes.

## The rule

A line begins where the line before it, on some way, is another. Take the first value of a block that is not **not**. If the block can be entered from a block that ended in another line, a statement begins at this value. If all ways come from the same line, the block goes on with it. Within a block a statement begins where the line changes.

*The same line* is asked of the file and the line, and for code that was copied in, [of the copy as well](../backtypes/positions.md#code-that-was-copied). The column and the mark do not count. The unknown position is on another line than any known one, and two unknown ones are the same.

```pseudo | The pass `number lines`. `ends(b)` is the position with which b ends. It is the unknown position until b is done.
lines(f):
    for each block b in the reverse
            postorder:
        last <- unknown
        begun <- false
        i <- 0
        while i < the length of b.values:
            if b.values[i] is not "not":
                i <- better(b, i)
                v <- b.values[i]
                here <- v.pos
                if begun:
                    new <- here is on
                        another line than
                        last
                else:
                    new <- b has no way in
                        or a way in e
                        whose ends(e.b)
                        is on another
                        line than here
                v.pos <- here, marked if
                         new, else open
                if new or not begun:
                    last <- here
                begun <- true
            i <- i + 1
        if begun:
            if b.pos is not "not", and
                    not on last's line:
                b.pos <- b.pos, marked
                last <- b.pos
            ends(b) <- last
        else:
            empty(b)

empty(b):      -- no value can begin one
    line <- unknown
    for each way in e of b, in order:
        if ends(e.b) is on another line
                than line:
            if line is unknown:
                line <- ends(e.b)
            else:
                line <- unknown
                leave this loop
    if b.pos is "not":
        b.pos <- line
    else if line is unknown, or on another
            line than b.pos:
        b.pos <- b.pos, marked
    ends(b) <- b.pos
```

`here` is the position as it was found, with the mark that it had until now, which is open for nearly every value. `last` keeps that one, and not the new mark. This shows only where `empty` takes over `ends` of another block for its own end.

`b.pos` is the position of the end of the block, of its branch. Where a block has no values left, or only constants and copies, the branch is the only place at which one can stop.

In the [reverse postorder](../rulesch/dominators.md#the-postorder), whose steps chapter 4.4 has, a block comes after those that lead to it, but for the way back in a loop. That way comes from a block whose `ends` is still unknown, and unknown is another line than any. So the first value of a loop's head is marked, and a debugger stops at the line of the condition on each turn, as one expects.

Blocks that nothing reaches are not in the postorder, and keep what they have.

`empty` asks whether all ways in end on one line. An unknown one is passed over only while nothing has been found: after a known line it makes the result unknown.

### A better place

The first value of a line is often one that will not be there in the end. `StructSelect` becomes nothing when structs are taken apart, and a constant moves into the instruction that uses it. The mark would have to be moved then, and might be lost. So the pass looks ahead for one that is likely to stay:

```pseudo | From the value at i to a better one of the same line.
better(b, i):
    if i is the last place, or the
            operation at i is not poor:
        return i
    for j <- i + 1 to the last place:
        u <- b.values[j]
        if u is "not": go on
        if u is on another line than
                b.values[i]:
            return i
        if u's operation is not poor:
            return j
    return i
```

{{check phis-words poor}}
| Poor operations | |
| --- | --- |
| `Addr`, `LocalAddr`, `OffPtr`, `ITab`, `IData` | addresses and parts, which become a part of a load or store |
| `StructSelect`, `StructMake`, `StringMake`, `SliceMake`, `IMake` | values of several words, which are taken apart |
| `ConstBool`, `Const8`, `Const16`, `Const32`, `Const64`, `Const32F`, `Const64F` | constants |
| `Phi`, `SB`, `SP`, `ArgIntReg`, `ArgFloatReg` | what is no instruction |

The values that are jumped over stay open. The loop of `lines` goes on behind the better one.

This relies on the order in a block, [which otherwise means nothing](../ssa/values.md#blocks). Here it is nearly that of the source, for the builder has just made the values, one statement after the other. This is why the pass is the first. If the [checker mixes the values](../ssa/passes.md#the-loop), other values are marked, and the program is as right as before.

Some operations are **not** from the moment they are made, by `newValue`:

{{check phis-words nomark}}
| Never the start of a statement |
| --- |
| `Copy`, `Phi`, `VarDef`, `VarLive`, `Unknown`, `FwdRef`, `Arg`, `ArgIntReg`, `ArgFloatReg` |

A few get their position in another way and can be open all the same, such as the phis that [the simple algorithm makes](simple.md) and the parameters in registers. This is why some of these stand in the first table too.

## When a marked value goes

Rules replace values, blocks are joined, and dead values go. A pass that does such a thing tries to hand the mark on to another value of the same line. If none is found, the line cannot be stopped at. That is no fault of the program, and the debugger says so.

A mark is for a debugger, and yet it can change the code, though never what the code does. Of two values that may stand in either order, the one with the smaller position [[comes first in the final list => 4.19]], and the mark is a part of the position. An `InlMark` borrows an instruction of its own line, and where there is none it becomes an instruction that does nothing. When one rule of this page was corrected in the compiler, about thirty functions of the toolchain got two instructions exchanged or other registers. So if your code differs from the compiler's in this way, compare the marks first.

**Dead code** has a list of all marks that it is about to lose, `lost`, by file and line, with the block. A second mark for the same line replaces the first. It also has [the list `found`](copies.md#dead-code), all living values that are not **not**, in the order in which they were met.

```pseudo | New places for lost marks, a part of the pass `deadcode`.
moveMarks(lost, found):
    for each v of found, from the last to
            the first:
        k <- the file and line of v.pos
        if lost[k] = v.block:
            v.pos <- v.pos, marked
            remove k from lost
    for each entry k, b that is left:
        if b.pos has the file and line k:
            b.pos <- b.pos, marked
```

`found` begins with the controls and what has an effect, and goes on to their arguments, and to theirs. So its end is what is computed first, and the mark goes to the value of the line that comes earliest in the flow of data. It stays in its block: a mark that moved to another block might be met on a way on which the statement is not executed. If the block has no living value of the line, the block's end takes it, if it is of the same line.

[Joining blocks](joins.md#runs-of-blocks) and [taking out empty ones](edges.md#taking-them-out-again) hand on the mark of a block's end, and [the rules](../rulesch/driver.md#the-marks-for-a-debugger) those of the values that they replace. In the end, what is still open becomes **not**.

## The space for `lost`

The source keeps `lost` in one structure for the whole function, which `number lines` makes: for each file a [[sparse map => 4.4]] from the first to the last line that it has met there. It costs nothing to empty. A line outside of that range is not entered, so its mark is lost without a word. Whether a mark has such a line depends on later passes. In the functions of the toolchain a table without this limit gave the same marks. A plain map does as well.

## Testing your own

The [dump](../ssa/dump.md) has the marks of all values, but not the position of a block's end. The page that `GLOSS_SSAFUNC` writes has it, behind the way out: `(+17)`. The compiler leaves out a pass there that has changed nothing but such positions, and shows its effect together with the next. The check of this site compares the marks after each pass of this chapter, for the functions into which nothing was copied, wherever the page shows both sides.

For the whole thing a debugger is the test: set a breakpoint on each line of a function, run it, and see that each line that is executed stops once for each time it is reached.
