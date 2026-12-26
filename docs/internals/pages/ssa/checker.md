title: The checker
tab: SSA checker
chapter: 4.3
place: 1
need: Required in fact, optional in name. A compiler without it gives the same programs, but nobody has written the passes without it.
search: Every rule that the Gloss compiler's checker holds a function in SSA to, in the order in which it asks, each with its message. It gives the check of dominance and the check that only one memory is alive as pseudocode, says when the checker runs and which rules are off at which time, and what it cannot find.

{{dump ssa area start :: b2: :: Ret | b3 b6 b9, v7 v18 v22, v25 | Some of what is asked of these lines: the phi has as many arguments as `b2` has ways in; `v18` is computed on every way to the end of `b6`; `v25` is a memory; and `b3`, `b6` and `b9` each say that they lead here.}}

A pass that has a fault seldom crashes. It leaves a function that is slightly wrong, a later pass makes something of it, and in the end a program gives a wrong number now and then. To find the fault from there takes days.

The checker looks at the whole function between any two passes, and stops the compiler at the first thing that cannot be right. The fault is then in the pass that has just run. Write it before the passes. It is a few hundred lines, and it needs nothing but [the data](values.md) and the [table of operations](../ref/ops.md).

**In** comes a function, after any pass or before the first. **Out** comes nothing, or one message. The function is not changed.

```text | The command, for all packages of a program
gloss build -a -gcflags=all=-d=ssa/check/on main.gl
```

## The order

The rules are asked in this order, and the first one that is broken is the message:

1. For each block, in the order of `f.blocks`: that it is there once, [its edges](#blocks-and-edges), [its kind](#kinds-of-blocks), and then each of its values, in the order of the list: [the value by itself](#a-value-by-itself), [its place](#a-value-in-its-place), [its types](#types).
2. [What is referred to is there](#what-is-referred-to).
3. [What is used has been computed](#computed-before-it-is-used), while no registers are given out.
4. [The numbers of uses](#uses).
5. [Memory](#memory).

Each table below has its rules in the order in which they are asked. In the first step all of them are asked of one block and of one value before the next is looked at. In the messages of the compiler `%s`, `%v`, `%T` and `%d` stand for a name, a line of a dump, a type or a number.

Three words are used on the whole page:

- A value or a type is a **memory** if the type is `mem`, or a pair whose second part is `mem`, or a list of results whose last is `mem`. So a call is a memory, and so are `MakeResult` and an atomic load, whose type is `uint32,mem`.
- A **pointer** is what is one address: a pointer, a map, a channel, a function or a `rawptr`. A struct with a pointer in it is none.
- A type with a name counts as what it is made from: a `type Weight f64` is a floating-point number. Only where a row says *itself* it must be that very type.

## Blocks and edges

{{check ssabreak-rules}}
| Rule | Message |
| --- | --- |
| A block is in `f.blocks` once | `block %s appears twice in %s!` |
| For the i-th way into b, which says (p, j): the j-th way out of p says (b, i) | `block pred/succ not crosslinked correctly %d:%s %d:%s` |
| The same for each way out | `block succ/pred not crosslinked correctly %d:%s %d:%s` |

The source takes the j-th entry without asking whether there are so many. If the number is far off, the compiler stops with another message.

## Kinds of blocks

{{check ssabreak-rules}}
| Rule | Message |
| --- | --- |
| `Exit` has no way out | `exit block %s has successors` |
| and one control | `exit block %s has no control value` |
| which is a memory | `exit block %s has non-memory control value %s` |
| `Ret`: the same three | `ret block %s has successors` |
| | `ret block %s has nil control` |
| | `ret block %s has non-memory control value %s` |
| `RetJmp`: the same three | `retjmp block %s len(Succs)==%d, want 0` |
| | `retjmp block %s has nil control` |
| | `retjmp block %s has non-memory control value %s` |
| `Plain` has one way out | `plain block %s len(Succs)==%d, want 1` |
| and no control | `plain block %s has non-nil control %s` |
| `If` has two ways out | `if block %s len(Succs)==%d, want 2` |
| and one control | `if block %s has no control value` |
| whose type is `bool` | `if block %s has non-bool control value %s` |
| `Defer` has two ways out | `defer block %s len(Succs)==%d, want 2` |
| and one control | `defer block %s has no control value` |
| which is a memory | `defer block %s has non-memory control value %s` |
| `First` has two ways out | `plain/dead block %s len(Succs)==%d, want 2` |
| and no control | `plain/dead block %s has a control value` |
| `JumpTable` has one control | `jumpTable block %s has no control value` |
| Any block: `likely` is 0 unless there are two ways out | `likeliness prediction %d for block %s with %d successors` |

Nothing is asked of the kinds of a machine, such as `EQ`, but the last row. A wrong number of ways out there is found when the instructions are made, or not at all.

## A value by itself

These rules need only the operation's entry in the table: how many arguments it takes, and [what it keeps](../ref/ops.md#what-an-operation-keeps).

{{check ssabreak-rules}}
| Rule | Message |
| --- | --- |
| It has as many arguments as the entry says, if the entry says a number | `value %s has %d args, expected %d` |
| `Bool`: `auxInt` is 0 or 1 | `bad bool AuxInt value for %v` |
| `Int8`: it is a number from -128 to 127 | `bad int8 AuxInt value for %v` |
| `Int16`: the same for 16 bits | `bad int16 AuxInt value for %v` |
| `Int32`: the same for 32 bits | `bad int32 AuxInt value for %v` |
| `UInt8`: **the same as `Int8`**. 200 is kept as -56 | `bad uint8 AuxInt value for %v, saw %d but need %d` |
| `Float32`, `Float64`: the bits are no NaN | `value %v has an AuxInt that encodes a NaN` |
| `Float32`: an `f32` can hold the number exactly | `value %v has an AuxInt value that is not an exact float32` |
| `String`: `aux` is a string | `value %v has Aux type %T, want string` |
| `CallOff`: `aux` is a call | `value %v has Aux type %T, want *AuxCall` |
| `CallOff`: if the operation is `StaticCall`, that call has a function | `value %v has *AuxCall with nil Fn` |
| `NameOffsetInt8`: `aux` is a part of a variable | `value %v has Aux type %T, want *AuxNameOffset` |
| `CCop`: `auxInt` is not 0, the operation that is none | `value %v has an AuxInt value that is not a valid opcode` |
| `FlagConstant`: from 0 to 15 | `bad FlagConstant AuxInt value for %v` |
| `aux` is nil, if the [table below](#what-may-be-there) does not allow one | `value %s has an Aux value %v but shouldn't` |
| `auxInt` is 0, if it does not allow another number | `value %s has an AuxInt value %d but shouldn't` |

### What may be there

{{check ssabreak-keeps}}
| The operation keeps | `aux` may be there | `auxInt` may not be 0 |
| --- | --- | --- |
| nothing | no | no |
| `Bool`, `Int8`, `Int16`, `Int32`, `Int64`, `UInt8`, `Float32`, `Float64`, `CCop`, `FlagConstant`, `ARM64BitField`, `ARM64ConditionalParams` | no | yes |
| `String`, `Sym`, `Typ` | yes | no |
| `CallOff`, `NameOffsetInt8`, `SymOff`, `SymValAndOff`, `TypSize`, `PanicBoundsC`, `PanicBoundsCC` | yes | yes |

A NaN is refused because it is not equal to itself, and because there are many of them: a table of constants, or a rule that compares two, would go wrong. The builder makes a NaN by a division.

Of the other sorts with an `aux`, such as `Sym`, nothing is asked about it: not whether it is there, nor whether it is of the right sort.

## A value in its place

{{check ssabreak-rules}}
| Rule | Message |
| --- | --- |
| No argument is missing | `value %s has nil arg` |
| A memory is the last argument, but in a phi | `value %s has non-final memory arg (%d < %d)` |
| It is in the lists of all blocks once | `value %s appears twice!` |
| Its `block` is the one that has it in its list | `%s.block != %s` |
| A phi has as many arguments as its block has ways in | `phi length %s does not match pred length %d for block %s` |

## Types

Only some operations are asked. These are the commonest, and those whose misuse is hard to find later.

{{check ssabreak-rules}}
| Rule | Message |
| --- | --- |
| `Addr`: the argument is `SB` | `bad arg to OpAddr %v` |
| `LocalAddr`: the first argument is `SP` | `bad arg 0 to OpLocalAddr %v` |
| `LocalAddr`: the second is a memory | `bad arg 1 to OpLocalAddr %v` |
| `StructMake`, `ArrayMake1`: the type has a size. One without is `Empty` | `zero-sized Make; use Empty instead %v` |
| `SP`, `SB`: the type is `uintptr` itself | `bad %s type: want uintptr, have %s` |
| `StringLen`: the type is `int` itself | `bad %s type: want int, have %s` |
| `Load`: the second argument is a memory | `bad arg 1 type to %s: want mem, have %s` |
| `Store`: the value is a memory | `bad %s type: want mem, have %s` |
| `Store`: so is the third argument | `bad arg 2 type to %s: want mem, have %s` |
| `CondSelect`: the third argument is a `bool` | `bad arg 2 type to %s: want boolean, have %s` |
| `AddPtr`: the first argument is a pointer or `uintptr` itself | `bad arg 0 type to %s: want ptr, have %s` |
| `AddPtr`: the second is a whole number | `bad arg 1 type to %s: want integer, have %s` |
| `VarDef`: the variable has a pointer in it, or its place [[may be shared => 4.21]] | `vardef must be merge candidate or have pointer type %s` |
| `NilCheck` in a function that is scheduled: nothing uses it | `nilcheck must have 0 uses %s` |
| and its type is `void` | `nilcheck must have void type %s` |
| `NilCheck` before that: its type is a pointer or `uintptr` | `nilcheck must have pointer type %s` |
| `NilCheck` at any time: the first argument is a pointer or `uintptr` | `nilcheck must have argument of pointer type %s` |
| and the second is a memory | `bad arg 1 type to %s: want mem, have %s` |
| Every argument has the [size that the operation is named for](#operations-with-a-size) | `arg %d to %s (%v) should be %d bytes in size, it is %s` |

The compiler takes it for granted that the `aux` of a `VarDef` is a variable, and stops with a failure of another kind if it is not. So make this a rule of its own in yours.

`NilCheck` changes when values are scheduled. Before, it gives the pointer back, and who uses that pointer comes after the check. After, the order says so.

### Operations with a size

The last row is asked of these. N is the size in bits, and M that of the result:

{{check ssabreak-sizes}}
| Operations | N | M |
| --- | --- | --- |
| `AddN`, `SubN`, `MulN`, `DivN`, `DivNu`, `ModN`, `ModNu`, `AndN`, `OrN`, `XorN`, `NegN`, `ComN`, `EqN`, `NeqN`, `LessN`, `LeqN` | `8`, `16`, `32`, `64` | |
| `SignExtNtoM`, `ZeroExtNtoM` | `8`, `16`, `32` | `16`, `32`, `64`, if larger than N |
| `TruncNtoM` | `16`, `32`, `64` | `8`, `16`, `32`, if smaller |

Others with such a name are not asked: a shift, since its two arguments may have different sizes, and `LessNU` and `LeqNU`, though they could be. `mem`, flags and `void` have no size and so fit none. Keep that apart from the size 0, which an empty struct has and which the rule for `StructMake` asks about: the compiler writes the size -1000000000 for them. A pair and a list of results have none either, and there the compiler stops with a failure of another kind when it is asked. Refuse them as well.

## What is referred to

{{check ssabreak-rules}}
| Rule | Message |
| --- | --- |
| The entry is in `f.blocks` | `entry block %v is missing` |
| So is each block that a way comes from | `predecessor block %v for %v is missing` |
| and each that a way leads to | `successor block %v for %v is missing` |
| Nothing leads to the entry | `entry block %s of %s has predecessor(s) %v` |
| Each argument is a value of some block | `%v, arg %d of %s, is missing` |
| So is each control | `control value for %s is missing: %v` |
| No block is in the list of [free ones](values.md#numbers-and-constants) too | `used block b%d in free list` |
| and no value | `used value v%d in free list` |

The second and third rows are asked together, block by block, first of the ways in, and so are the arguments and the controls: of each block first the arguments of its values, then its controls. The two rules of the next section go through the blocks in the same way.

The entry has no way in because its phis would have no argument for the start.

## Computed before it is used

A value must have been computed on **every** way to its use, whichever way the program takes. In terms of blocks: the block of the argument [[dominates => dominator]] the block of the use, which means that every way from the entry to the second leads through the first. A block dominates itself. For a phi the use is [at the end of the block that the argument comes from](values.md#phis).

{{check ssabreak-rules}}
| Rule | Message |
| --- | --- |
| The block of the i-th argument dominates the block of the value; for a phi, the block of the i-th way in | `arg %d of value %s does not dominate, arg=%s` |
| The block of a control dominates the block that it controls | `control value %s for %s doesn't dominate` |

Which blocks can be reached is asked of the edges alone. So the second way out of a block `First`, which is never taken, counts here, though the [marks of a dump](dump.md#dead) leave it out.

Three limits belong to this rule. A use in a block that cannot be reached is always right: no way leads there, so nothing can be missing on it. Two values of one block are not compared, for their order is not known, and **a circle of values within a block is not found**. And once registers are given out the rule is off, because the allocator puts [copies and loads](../regalloc/edges.md) where they are right for the registers and not for this rule.

[[4.4]] has the fast way to dominators. For the checker this is enough:

```pseudo | For each block that can be reached, the nearest other block that dominates it. Blocks are named by their number in the postorder: a block gets its number when all that it leads to have theirs, so the entry has the highest.
dominators(f):
    walk from the entry, into the ways
        out of each block in their order,
        and number a block on leaving it
    up[entry] <- entry
    up[all others] <- none
    repeat until a round changes nothing:
        for each b but the entry, from
                the highest number down:
            new <- none
            for each way in, from p:
                if p has no number
                or up[p] = none: go on
                if new = none: new <- p
                else: new <- meet(new, p)
            up[b] <- new

meet(a, b):
    while a != b:
        if a < b: a <- up[a]
        else:     b <- up[b]
    return a

dominates(x, y):
    if y has no number: return true
    if x has no number: return false
    while y < x: y <- up[y]
    return y = x
```

A block dominates only blocks with lower numbers than its own, which is why the smaller of two is always the one that moves up. If no loop is entered at two places, the first round finds everything, and the second finds that nothing changes.

## Uses

{{check ssabreak-rules}}
| Rule | Message |
| --- | --- |
| `uses` is how often the value is an argument or a control, counted over all blocks | `%s has %d uses, but has Uses=%d` |

## Memory

[There is one memory](values.md#memory) at each point. Before the values are scheduled there are no points, only blocks, and the question is which memory a block leaves to the next.

{{check ssabreak-rules}}
| Rule | Message |
| --- | --- |
| In a pair, the first part is not `mem` | `memory is first in a tuple: %s\n`, with a line break in the message itself |
| A block leaves one memory at most | `two live memory values in %s: %s and %s` |
| Each argument of a phi of memory is the one that the block of that way leaves | `inconsistent memory phi %s %d %s %s` |
| In a function that is scheduled: whatever takes a memory takes the last one that was made | `two live mems @ %s: %s and %s` |
| Then, for all blocks: no phi stands behind another value | `phi after non-phi @ %s: %s` |

```pseudo | The check of memory. `takes(v)` is the last argument of v if that is a memory, else none.
memories(f):
    if the type of some value is a pair
        whose first part is mem: refuse
    if some memory is a Copy
    or some memory has 0 uses
    or some block but the entry has no
            way in:
        accept, and ask no more
    left[b] <- none, for each block b

    for each block b:
        -- memories that have been
        -- replaced in this block
        old <- takes(v) of each memory v
               of b that is no phi
        for each memory v of b:
            if v is in old: go on
            if left[b] is not none:
                refuse (two live)
            left[b] <- v
        if left[b] is not none: go on
        for each v of b that is no phi:
            m <- takes(v)
            if m = none: go on
            if left[b] is not none
            and left[b] != m:
                refuse (two live)
            left[b] <- m

    repeat until a round changes nothing:
        for each b with left[b] = none:
            p <- the first block of
                 b.preds with a left[p]
            left[b] <- left[p]

    for each phi v that is a memory:
        for each i, with p the block
                of the i-th way in:
            if v.args[i] != left[p]:
                refuse (inconsistent)

    if f is not scheduled: accept
    for each block b:
        now <- none
        for each v of b, in order:
            if v is a phi:
                if v is a memory: now <- v
                go on
            if now = none
            and b has a way in:
                p <- the first of b.preds
                now <- left[p]
            for each argument a of v
                    that is a memory:
                if a != now:
                    refuse (two live)
            if v is a memory: now <- v
    -- after all blocks, once more
    for each block b:
        if a phi of b stands behind
           a value that is none: refuse
```

**Often this check asks nothing.** While copies of memory are about, or a memory that nobody uses, it cannot know which one counts, and gives up. That is so for seven of ten functions as they are first built. Once the values are scheduled it is so for hardly any. So a fault with memory in one of the first passes is reported some passes later.

A call is a memory in every part of this, since the memory is one of its results. `SelectN` of a result takes that call, so in a scheduled function it stands before the `SelectN` that takes the memory out. The pass that schedules sees to it.

## Messages that no function can cause

The source has six messages more. They cannot come up, or not by a function that you could write down.

{{check ssabreak-never}}
| Why not | Message |
| --- | --- |
| Each block has the address of its function. In a form without addresses there is nothing to compare | `%s.Func=%s, want %s` |
| The table of operations would have to have a sort of `aux` that the checker does not know | `unknown aux type for %s` |
| `Addr` has one argument, which was asked before | `no args for OpAddr %s` |
| `LocalAddr` has two, the same | `wrong # of args for OpLocalAddr %s` |
| Only for a machine without floating-point numbers | `unexpected floating-point type %v` |
| These two test the [[loops => 4.4]] that were found, not the function: with right ones no way leads into a loop but to its head | `block %s not in loop branches to non-header block %s in loop` |
| | `block %s in loop branches to non-header block %s in non-containing loop` |

## What it does not find

The checker knows whether a function is well formed. It does not know what the function should do. A pass that takes a sum for a difference, exchanges the two ways of a branch, or removes a store that was needed, leaves nothing that is wrong by these rules. For that there are the [formulas of the operations](../ref/ops.md#how-the-formulas-are-held-to-the-compiler), by which a function can be worked out, and programs whose output is known.

Some things could be found and are not:

- the type of a result against the operation's: an `Add64` of the type `bool` is accepted if its arguments have 8 bytes;
- the types of the arguments of all operations of a machine;
- a circle of values without a phi. The pass that schedules reports it, and a [dump](dump.md#order) shows it;
- an `aux` of the wrong sort in an operation that takes a symbol;
- which registers are used: the allocator is judged by [other means](../regalloc/edges.md).

When this page was written, 40,000 functions of the library were changed at one place each, at random, by some forty sorts of changes: another argument, another kind of block, a value moved, an edge removed on one side. The checker refused 31,000 of them. Many of the others were right or harmless, such as two values of a block that had changed places.

## Cost

With the checker on, a package takes {{m ssatext.checker.more}} per cent longer to compile. It is off in a normal build, and there is no reason to have it on when no pass has changed. The time is that of a few walks over the function for each pass. If yours takes much longer, look at the dominators: work them out once for each change of the edges.

## Testing your own

A checker has two ways to be wrong, and both must be tested.

1. **It must accept what is right.** Read the [dumps](dump.md) of the real compiler, after every pass, and check them. Since a dump does not tell the size of a type with a name, let a type that is not known fit anything.
2. **It must refuse what is wrong.** For each row of these tables make a function that breaks this rule and no earlier one, and look whether the message is the right one. This site's check has such a list, `gen/ssabreak.gl`: one small function, and a change of it for each rule. Without this test you will not notice a rule that never fires.
3. Break your checker: leave a rule out, and see whether the list of mistakes notices.
