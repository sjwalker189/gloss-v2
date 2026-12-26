title: A function as values and blocks
tab: SSA values
chapter: 4.2
place: 1
need: Required. Everything from here to the instructions works on this form.
search: The form in which the Gloss compiler holds a function between the tree and the instructions, static single assignment. It lists every field of a value, a block and a function, explains edges with their back indexes, phis, and memory as a value, and gives each operation that changes a function as pseudocode, with the order that it leaves.

{{flow area start | b2 | The blocks of `area` as they are first built, and the ways between them. `b2` is where the two arms and the end without an arm come together. It returns the area.}}

A compiler asks one question all the time: what is in `x` here? In a program the answer takes work, for a variable may be assigned in many places, and which assignment counts depends on the way that was taken. If each name were given its value once only, the answer would be in the name.

That is the form that the back end puts every function into, [[SSA]], short for *static single assignment*. There are no variables any more, only values, and each is computed at one place. Nearly all chapters of this part are passes over this form. A pass takes a function in it and leaves a function in it, so passes can be added, left out and tested one by one.

**In** comes the tree of a function, which [[the builder => 4.8]] turns into this form. **Out** goes, after the last pass, a function whose values are instructions. This page has the data and the operations that change it. [The next one](dump.md) has the form as text, which is how you look at your own.

Three tables below list every field of a value, a block and a function, for you will meet them all. A first version needs few of them:

- of a value `ID`, `op`, `Type`, `auxInt`, `aux`, `args`, `block` and `uses`;
- of a block `ID`, `kind`, `succs`, `preds`, `controls`, `values`, `aux` and `auxInt`;
- of a function `config`, `name`, `Type`, `blocks`, `entry`, `bid`, `vid`, `scheduled`, `constants` and, when it comes to registers, `regAlloc`.

Positions can wait until you want line numbers in a trace, names until you want a debugger, `likely` until the [[layout => 4.19]], and the caches and the storage until the compiler is too slow.

## Values

{{dump ssa area start :: v15 = :: v18 = | v18, Mul64F, v17 v15 | The first arm, `3.14 * r * r`. Each line defines a value: its number, its operation, its type, and its arguments, which are other values.}}

A [[value]] is one result. It has an [[operation]], such as `Mul64F`, and arguments, which are values again. Nothing says where it is kept. The name `v17` means the product and nothing else, wherever it is used, and `r` is gone: whoever asked for `r` uses `v15`.

{{check fields compiler/lib/backend/ssa/value.gl Value}}
| Field | What it is | Meaning |
| --- | --- | --- |
| `ID` | a number from 1 on | its name, `v17`. No two values of a function have the same |
| `op` | a number | the operation: a row of [the table of operations](../ref/ops.md) |
| `Type` | a type | that of the result. It may be one that no program can write: memory, flags, nothing, a pair, or the list of all results of a call |
| `auxInt` | 64 bits | a constant that belongs to the operation |
| `aux` | a reference, or nil | the same for what is no number: a variable, a symbol, a type, a string, a call. [This table](../ref/ops.md#what-an-operation-keeps) says what the two hold for each operation |
| `args` | a list of values | in the order that the operation gives them a meaning |
| `block` | a block | the one that has it in its list |
| `pos` | a [[position => 3.12]] | the place in the source, and whether a debugger may stop there |
| `uses` | a number | how often the value is an argument or a control, over the whole function |
| `onWasmStack` | a bool | for a machine that Gloss does not have; always false |
| `inCache` | a bool | whether it is in the function's [table of constants](#numbers-and-constants) |
| `argstorage` | three places | where `args` is, as long as there are no more than three |

`auxInt` holds a number of less than 64 bits [extended by its sign](../ref/ops.md#what-an-operation-keeps), even if its type has none, and a floating-point number as the 64 bits of an `f64`, also for an `f32`. If an operation has no use for `auxInt` it is 0, and `aux` is nil. The passes rely on this when they ask whether two values are the same.

**The number of uses is kept, not counted.** Whoever changes an argument or a control changes it, so that anybody can ask without a walk over the function whether a value is needed (`uses = 0`), or whether a rule may take it apart (`uses = 1`). A value that appears twice in one list of arguments has two uses.

## Blocks

A [[block]] is a run of values that is entered at its start and left at its end. It has no branch inside. Its **kind** says how it is left, and its **control** is the value that decides, or that is handed out:

{{dump ssa area start :: If v10 | If v10, b4 b5 | The end of `b1`: if `v10` is true go on in `b4`, if not in `b5`.}}

[This table](../ref/ops-general.md#kinds-of-blocks) has the kinds that every machine has. The passes that lower a function replace `If` by a kind of the machine, such as arm64's `EQ`, whose control is flags.

{{check fields compiler/lib/backend/ssa/block.gl Block}}
| Field | What it is | Meaning |
| --- | --- | --- |
| `ID` | a number from 1 on | its name, `b4` |
| `pos` | a position | of the statement that decides the way out |
| `CPUfeatures` | a set | which vector instructions the processor is known to have here; part of an experiment that is off |
| `kind` | a number | how the block is left |
| `likely` | -1, 0 or 1 | 1 if the first way out is the likely one, -1 if the second is, 0 if nobody knows. It is 0 unless there are two ways |
| `flagsLiveAtEnd` | a bool | set late: whether the processor's flags are still needed when the block is left, though it is not its control that needs them |
| `hotness` | a set of bits | set late: 1 if no block runs into this one, 2 if it is the first of a loop, 4 if a [[profile => 3.27]] says that the loop is hot |
| `loopSize` | a number | set late: for the first block of a small loop, a guess at its instructions |
| `succs` | a list of edges | the ways out, in an order that the kind gives a meaning |
| `preds` | a list of edges | the ways in, in the order that phis have their arguments |
| `controls` | two places | the controls. Most kinds have one or none. `JUMPTABLE`, by which both machines jump through a table, has two, the number and the address of the table. The second is nil if the first is |
| `aux` | as in a value | the symbol of the table, in `JUMPTABLE` |
| `auxInt` | 64 bits | a constant that belongs to the kind: the bit that arm64's `TBZ` tests |
| `values` | a list of values | those of the block. **Their order means nothing** until they are [[scheduled => 4.19]] |
| `Func` | a function | the one it belongs to |
| `succstorage` | two places | where `succs` is while it is short |
| `predstorage` | four places | the same for `preds` |
| `valstorage` | nine places | the same for `values` |

The values of a block have no order because they need none: an argument has to be computed before its use, and that is written in `args`. Not even the order of stores needs a list, as [will be seen](#memory). So a pass may add a value at the end of the list and never ask where it belongs.

## Edges

An [[edge]] is a way from one block to another. Both blocks have it in a list, and each entry says where the other is:

```graph right | One edge, from its two ends. The first way out of `b8` is the second way into `b2`, so the entry in `b8` says 1, and the entry in `b2` says 0.
b7 : b7 / succs[0] = (b2, 0)
*b8 : b8 / succs[0] = (b2, 1)
b2 : b2 / preds[0] = (b7, 0) / preds[1] = (b8, 0)
b7.2 -> b2
b8.2 -> b2
```

{{check fields compiler/lib/backend/ssa/block.gl Edge}}
| Field | What it is | Meaning |
| --- | --- | --- |
| `b` | a block | the one at the other end |
| `i` | a number | the index of the same edge in the list of that block |

So for every block b and every i, if `b.succs[i]` is `(c, j)`, then `c.preds[j]` is `(b, i)`, and the same the other way round. With the index a pass can go from a way out to the argument of a phi in one step. Without it, it would have to look for `b` in `c.preds`, and would not know what to do if `b` is there twice: a branch may have both its ways lead to one block.

## Phis

`b2` in the first figure returns the area, but the area is one value on the way from `b6`, another from `b9`, and 0 from `b3`. The way decides. For this there is one operation of its own, the [[phi]]:

{{dump ssa area start :: b2: :: v23 = | b3 b6 b9, v7 v18 v22 | `v23` is `v7` if `b2` was entered from `b3`, `v18` from `b6`, `v22` from `b9`.}}

**A phi has one argument for each way in, in the order of `preds`.** Two things follow from its meaning, and are often got wrong.

- An argument of a phi is used **at the end of the block that it comes from**, not where the phi stands. So `v18` has to be there at the end of `b6`, and need not be known in `b2`.
- All phis of a block act **at once**, on the values that were there before. In a loop, `v5 = Phi v1 v6` and `v6 = Phi v2 v5` exchange two values on every turn. Whoever does one after the other gets the same value twice.

Where phis are needed is [[4.10]].

## Memory

Not everything is a value. A load gives what the last store left, and nothing in `args` would say so. If the compiler were free to compute a load whenever its address is known, it might do so before the store.

The remedy is to make all of memory one value more. A store takes the memory before it as its last argument, and its result is the memory after it. Its type is `mem`. A load takes the memory that it reads from.

{{dump ssa calls start in running/ssaabi.gl :: v8 = Store :: v14 = Store | v8 = Store, v9 v8, v11 = Store, v12 v11 | Three stores into the parameter `b`. Each takes the memory that the one before has made, which puts them into an order.}}

A [[memory value]] is held in no register and costs no instruction. It is a token that is handed on, and it does three things without any rule of its own. Two stores stay in their order, for the second needs the first. A load stays between two stores, for it needs the first one's memory, and the second store makes another. And two loads of the same memory at the same address give the same: they are the same operation with the same arguments.

The rules are few:

- The function begins with one memory, `InitMem`, and each way through it hands one on. **At any point one memory is the present one.** There is never a choice of two.
- What changes memory has the type `mem`: `Store`, `Move`, `Zero`. What changes it and gives something else too has a pair or a list, **with the memory last**: a call has all its results and then `mem`, and `SelectN` takes one out by its number.
- What reads or changes memory has the memory as its **last** argument.
- Where ways come together with different memories there is a phi of the type `mem`.
- The control of a block that leaves the function is a memory: the last store must happen before the return. It is the value `MakeResult`, which has the results and the memory.

The whole memory is one value, so two stores to different places are in an order too, though none is needed. This is the price of the simple rule. A few passes ask on their own [[whether two addresses can be the same => 4.26]] and step over a store.

## The function

{{check fields compiler/lib/backend/ssa/func.gl Func}}
| Field | Meaning |
| --- | --- |
| `config` | the machine: its registers, the sizes of a pointer and a register, and the functions with its rules |
| `cache` | memory that is used again for the next function |
| `fe` | what the pass can ask the rest of the compiler: a message, a symbol of the runtime, a new variable |
| `pass` | the pass that is running, with its debugging switches |
| `name` | the function's name without its package |
| `Type` | its type |
| `blocks` | all blocks. Until the [[layout => 4.19]] their order means nothing, and the entry may stand anywhere |
| `entry` | the block in which the function begins. Nothing leads to it |
| `bid` | the last number that was given to a block |
| `vid` | the same for a value |
| `HTMLWriter` | writes the page of `GLOSS_SSAFUNC` |
| `printOrHtmlSSA` | whether that was asked for |
| `ruleMatches` | how often each rule was used, if somebody counts |
| `dumpFileSeq` | the number of the next file with a dump |
| `ABI0` | the [convention](calls.md#the-older-convention) without registers |
| `ABI1` | the one [with registers](convention.md) |
| `ABISelf` | that of this function |
| `ABIDefault` | that of a call whose function is not known: always `ABI1` |
| `maxCPUFeatures` | as in a block; unused |
| `scheduled` | whether the values are in their final order. It is set by the pass that does it, and never cleared |
| `laidout` | the same for the blocks |
| `noSplit` | whether the function has the attribute that keeps its stack from growing |
| `isPgoHot` | whether a profile says that it is worth more effort |
| `deferReturn` | the one block for the way out after a recovered panic, if there is a `defer` |
| `regAlloc` | for each value, by its number, the register or the place on the stack. **Nil until the [registers](../regalloc/before.md) are given out**, and many passes ask that |
| `tempRegs` | for a few operations, one more register to work in |
| `namedValues` | [which values were which variable](#names-of-variables) |
| `names` | the variables, in an order |
| `canonicalLocalSlots` | one copy of each variable, so that they can be compared by address |
| `canonicalLocalSplits` | the same for the parts of variables |
| `regArgs` | what to do with the arguments [if the stack must grow](calls.md#the-spill-area) |
| `ownAux` | the [assignment](convention.md#the-assignment) of this function's own parameters and results |
| `cloSlot` | a place for the address of the closure, for debuggers |
| `freeValues` | what was removed, [to be used again](#numbers-and-constants) |
| `freeBlocks` | the same |
| `cachedPostorder` | the [[postorder]] of the blocks. **Every change of an edge, and every new block, throws this and the next three away** |
| `cachedIdom` | the parent of each block in the [[dominator tree]] |
| `cachedSdom` | the same tree, made for quick questions |
| `cachedLoopnest` | the [[loops => loop nest]] |
| `cachedLineStarts` | which lines begin where |
| `auxmap` | numbers for what `aux` holds, for finding equal values |
| `constants` | the [table of constants](#numbers-and-constants) |

Every function begins with a value `SP`, the stack pointer, and a value `SB`, from which the addresses of all symbols are reckoned. Both are in the entry and have the type `uintptr`. The address of a variable on the stack is `LocalAddr`, whose arguments are `SP` and a memory: the one after which the variable [[has begun => 5.3]].

## Changing a function

A pass may set a field by hand, but the two ends of an edge and the number of uses belong together, and nearly every fault in a new pass is one that was forgotten. So all changes go through a few operations. Their **order** matters too: the order of `succs` and `preds` decides later which block comes first in the code, and by which number a value is chosen when all else is equal.

```pseudo | Edges. A list is numbered from 0, and `last` is the index of its last entry. An entry is a pair of a block and an index.
addEdge(b, c):
    i <- length of b.succs
    j <- length of c.preds
    add (c, j) to the end of b.succs
    add (b, i) to the end of c.preds

removeSucc(b, i):      -- one end only
    if i != last of b.succs:
        (c, j) <- last entry of b.succs
        b.succs[i] <- (c, j)
        c.preds[j] <- (b, i)
    drop the last entry of b.succs

removePred(c, j):      -- the other end
    if j != last of c.preds:
        (b, i) <- last entry of c.preds
        c.preds[j] <- (b, i)
        b.succs[i] <- (c, j)
    drop the last entry of c.preds

removeEdge(b, i):
    (c, j) <- b.succs[i]
    removeSucc(b, i)
    removePred(c, j)
    for each phi v of c, in order:
        n <- last index of v.args
        v.args[j].uses <- it - 1
        v.args[j] <- v.args[n]
        drop v.args[n]
        simplifyPhi(v)

simplifyPhi(v):
    others <- v.args without v itself
    if others is not empty
    and all of others are one value w:
        v.op <- Copy
        setArgs(v, [w])

swapSuccessors(b):     -- b has two
    (c, j) <- b.succs[0]
    (d, k) <- b.succs[1]
    b.succs <- [(d, k), (c, j)]
    c.preds[j] <- (b, 1)
    d.preds[k] <- (b, 0)
    b.likely <- - b.likely
```

**The last entry takes the place of the one that goes.** Nothing is moved up, so a removal takes the same time however many ways there are. The phis do the same with their arguments, by the same index, and so stay in step. If all ways of a phi but one are gone, or all that are left bring the same value, it is no phi any more and becomes a `Copy` of that value.

The steps are right as they stand for an edge from a block to itself, and for a branch whose two ways lead to one block. Before `removeEdge` each phi of `c` must have as many arguments as `c` has ways in, or the compiler stops.

`removeEdge` leaves the kind of `b` and `likely` as they are. An `If` that has lost a way must become a `Plain` block, without a control and with `likely` 0, and that is the caller's work.

A `Copy` is not the same as a phi of one argument: it uses its argument in its own block, at its own time. In a loop that nothing reaches, replacing one by the other can make a value depend on itself. In code that can be reached this cannot happen, because each argument would have to dominate the next, all the way round.

```pseudo | Values. Every place that names a value counts as a use.
setArg(v, i, w):
    v.args[i].uses <- it - 1
    v.args[i] <- w
    w.uses <- w.uses + 1

setArgs(v, list):
    for each a of v.args: a.uses <- it - 1
    v.args <- list
    for each a of list:   a.uses <- it + 1

setControl(b, w):
    for each c of b.controls:
        c.uses <- it - 1
    b.controls <- [w]
    w.uses <- w.uses + 1

reset(v, op):     -- another operation
    if v is in the table of constants:
        take it out
    v.op <- op
    setArgs(v, [])
    v.auxInt <- 0
    v.aux <- nil

copyOf(v, w):     -- v is w from now on
    if v = w: return
    reset(v, Copy)
    setArgs(v, [w])
    v.type <- w.type

replaceUses(b, old, new):   -- in b only
    for each v of b.values, each i:
        if v.args[i] = old:
            setArg(v, i, new)
    the same for b's controls
```

A pass that finds a better form of a value changes the value itself, with `reset` or `copyOf`, and not those who use it. There may be many of them, and nobody has a list of them. The [[copies => 4.12]] that this leaves are taken out by a pass of its own.

A value keeps its number and its type through `reset`. That is why `reset` with an operation of another type must be followed by setting the type, and why the rewrite rules prefer a new value there.

### Numbers and constants

```pseudo | New and old. `freeValues` is a stack: the number that came back last is the first to be given out.
newValue(b, op, type, args):
    if f.freeValues is empty:
        f.vid <- f.vid + 1
        v <- a value with the number f.vid
    else:
        v <- pop from f.freeValues
    set op, type and block; auxInt <- 0
    setArgs(v, args)
    add v to the end of b.values

freeValue(v):      -- v is in no list,
                   -- has no arguments
                   -- and no uses
    clear all of v but its number
    push v on f.freeValues

constant(op, type, n):
    for each v of f.constants[n]:
        if v.op = op
        and v.type is the same type:
            return v
    v <- newValue(f.entry, op, type, [])
    v.auxInt <- n
    add v to the end of f.constants[n]
    v.inCache <- true
    return v
```

Blocks have the same two operations, with a stack of their own, and a new block goes to the end of `f.blocks`. The first number is 1. A number is used again so that tables with an entry for each number stay small: many passes have such tables, and make them as long as the largest number.

So a number says nothing about when a value was made, and **in a dump `v6` may be one thing before a pass and another after it**.

A constant is made once and stands in the entry, which everything can use. The table goes by the number n, the sign-extended value or the bits of the `f64`, and needs the comparison of the operation and the type for the rest. *The same type* is what the language calls so: two types `*int` are one, whether they were made once or twice, and a `type Weight int` is another than `int`. Four constants have no number. Each is looked up under a large one that a program will hardly have, and its `auxInt` stays 0:

{{check ssatext-magic}}
| Constant | Operation | n |
| --- | --- | --- |
| `nil` | `ConstNil` | `3344556677` |
| the empty string, whose `aux` is that string | `ConstString` | `4455667788` |
| the empty list | `ConstSlice` | `1122334455` |
| the empty interface | `ConstInterface` | `2233445566` |

If a program does have such a number nothing goes wrong, for the operation differs. A string that is not empty is not in the table: each use makes a `ConstString` of its own, and the pass "zero arg cse" ([[4.12]]) makes one of the equal ones. The table has one thing more that is no constant: `OffPtr` of the stack pointer, by its offset, for the places of arguments on the stack.

 A constant that is changed or removed must be taken out of the table first, or the next who asks for the number gets something else.

## Names of variables

The values do not need to know what they were called, but a debugger does. `names` lists the variables, and `namedValues` has for each the values that it was at some time. One value may have been several variables, as `v6` in `area` is both the parameter `s` and the copy that `match` works on.

A variable of several words is later [[cut into its parts => 4.13]], and so are the names. The part of a parameter is written as an offset, `s+8`. A part of a local variable becomes a variable of its own with a longer name, `t.len` or `p.x`. Leaving all of this out changes no instruction, only what a debugger can show.

## What it costs, and what to leave out

In the 14,581 functions of the library and the runtime for arm64, counted when this page was written, the builder makes 104 values and 15 blocks for a function on average. After the general rules and the lowering 43 values are left. One value in seventy has more than three arguments, which is why three have room in the value itself: no list has to be allocated for the others.

The first 2,000 values and 200 blocks of a function are taken from two arrays in the cache that every function uses again. This is only for speed.

What to leave out of a first version is [at the top](#values). The table of constants is not among it, for later passes ask whether two constants are the same value.

## Testing your own

Write [the dump](dump.md) and [the checker](checker.md) next, before any pass: together they are the test of this page. Then change functions at random. Take a dump that the real compiler has made, read it, remove some edges, exchange the ways out of a branch, replace some arguments, and have the checker look at both ends of every edge and at every number of uses after each step. The check of this site does this with the functions of its programs after each of their passes.
