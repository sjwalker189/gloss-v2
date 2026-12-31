title: The order of the values
tab: Order of the values
chapter: 4.19
place: 2
need: Required: machine code has an order, and stores, loads, flags and nil checks need a correct one. How to choose among the correct ones is open to you.
search: How the Gloss compiler puts the values of a block into the order in which they become instructions. What has to wait for what, eleven classes from phis to control values, how ties are decided, and what is removed afterwards because it only held the order.

{{dump ssa at critical in running/lower.gl :: b4: :: Ret | v33 = MakeResult, v31 = Select0 | A block of `at` before the pass. The order means nothing: the result stands before what it is made of.}}

{{dump ssa at schedule in running/lower.gl :: b4: :: Ret | v29 = LDP, v18 = Select1, v31 = Select0 | Afterwards it is the order of the instructions. `LDP` loads two registers at once, and both selections stand directly behind it.}}

Until now a block was a set of values. What has to come first was said by the arguments alone. This made every pass before simpler, for it could put a value into a block without asking where. From here on the order counts. The [register allocator](../regalloc/walk.md) goes through each block from top to bottom, and the code generator writes the instructions in the same order.

**In** comes a function whose [blocks are laid out](layout.md). **Out** goes the same function with each `values` in its final order. The only thing between it and machine code that adds or moves values is what the next passes need: flags made again, copies, loads and stores of registers.

A block is done by itself, in these steps: give each value a class; find for each what it has to wait for; and then take, again and again, the best of those that wait for nothing.

## What has to wait

- **A value waits for its arguments** in the same block. Phis wait for nothing, since they take their arguments at the ends of other blocks. A phi of a loop may take a value of its own block, which comes later.
- **A load waits for the store that it reads**, which is its argument. It must also come before the *next* store, and no argument says so. So the next store waits for it.
- **What needs a checked pointer waits for the check**, because the check gives the pointer and is an argument.

The second rule needs the next store for each state of memory. Within one block each state has at most one, because the states are a chain. `m.store` can be left over from another block, so its block is asked too.

```pseudo | The order in one block.
inOrder(b):
    for v in b.values:
        v.waits <- 0
        v.then <- []
    for v in b.values:
        if v.op /= "Phi":
            for a in v.args:
                if a.block = b:
                    follow(a, v)
            if v.op /= "InitMem" and
                    holdsMemory(v.type):
                m <- memoryOf(v)
                m.store <- v
    for v in b.values:
        if v.op /= "Phi" and
                not holdsMemory(v.type):
            m <- memoryOf(v)
            if m /= none and
                    m.store /= none and
                    m.store.block = b:
                follow(v, m.store)
    ready <- [v for v in b.values
        if v.waits = 0]
    order <- []
    while len(ready) > 0:
        v <- ready[0]
        for x in ready:
            if comesBefore(x, v):
                v <- x
        ready <- [x for x in ready
            if x /= v]
        append v to order
        for x in v.then:
            x.waits <- x.waits - 1
            if x.waits = 0:
                append x to ready
    if len(order) /= len(b.values):
        stop "values wait in a circle"
    return order

follow(a, v):
    append v to a.then
    v.waits <- v.waits + 1
```

`waits` counts how many are missing. When a value is placed, all in its `then` have one less to wait for. A value that takes the same argument twice is there twice, and waits for two.

## The classes

Among those that wait for nothing the class decides first, from the smallest number to the largest:

{{check lower-classes}}
| Class | Name in the compiler | Values | Why there |
| --: | --- | --- | --- |
| 0 | `scorePhi` | `Phi`, parameters in registers, the closure's pointer | their registers have the values when the block begins, and the next instruction could overwrite them |
| 1 | `scoreArg` | `Arg`, `SP`, `SB` | they make no code, and a debugger likes them early |
| 2 | `scoreInitMem` | `InitMem` | marks the end of the parameters |
| 3 | `scoreReadTuple` | `Select0`, `Select1`, `SelectN` | directly behind what gives the results |
| 4 | `scoreNilCheck` | nil checks | before loads that could make them unnecessary: a later pass drops the check if [[the access itself faults => 4.26]] |
| 5 | `scoreMemory` | stores and calls | what is stored needs its register no longer |
| 6 | `scoreReadFlags` | what reads the flags | before another comparison comes |
| 7 | `scoreDefault` | all others | |
| 8 | `scoreFlags` | what gives flags | late, so the reader is near |
| 9 | `scoreInductionInc` | `i + 1` at the end of a loop | after all other uses of `i` |
| 10 | `scoreControl` | what the branch of the block reads | last, so nothing comes between |

```pseudo | The class of a value.
early <- ["Phi", "ArgIntReg",
    "ArgFloatReg", "LoweredGetClosurePtr"]

classOf(v, b):
    if has(v, "nilCheck"): return 4
    if v.op in early: return 0
    if v.op in ["Arg", "SP", "SB"]:
        return 1
    if v.op = "InitMem": return 2
    if holdsMemory(v.type): return 5
    if v.op in ["Select0", "Select1",
            "SelectN"]:
        return 3
    if any(givesFlags(a) for a in v.args):
        return 6
    if givesFlags(v): return 8
    if stepsOn(v, b): return 9
    return 7

givesFlags(v):
    return isFlags(v) or
        v.type.kind = "tuple" and
        v.type.parts[1].kind = "flags"

stepsOn(v, b):
    if len(v.args) /= 1 or
            len(b.succs) /= 1:
        return false
    p <- v.args[0]
    e <- b.succs[0]
    return p.op = "Phi" and p.uses > 1 and
        p.block = e.block and
        p.args[e.index] = v
```

`has`, `holdsMemory` and `isFlags` are [explained before](tighten.md#the-records) and [here](flags.md#who-writes-the-flags). The order of the questions counts. A value that both reads and gives flags has class 6. A store that reads flags has class 5.

**Class 3 must be exact**, for the results of a call are in registers that the next instruction may use. It works because classes 0 to 2 wait for nothing within the block and are all placed before the first pair is made. When the operation is placed, its selections are the only ones with a class so small. This needs all of them to be in the same block as the operation, for which [[a pass of its own => 4.13]] takes care.

**Class 9.** In `count` the loop computes `i * i` and then `i + 1`. The phi `i` and the new number should share one register, so that no copy is needed at the end of the turn. That works only if nobody needs the old number after the new one is made. `stepsOn` recognizes the case: a value with one argument, which is a phi of the block behind, and the phi takes this very value on the way from here. If the phi has no other use, there is nothing to wait for.

{{dump ssa count schedule in running/lower.gl :: b4: :: Plain | v16 = ADDconst, v14 = MADD | The body of the loop in `count`. `v8` is `i`. The product and sum come first, and then the step.}}

```pseudo | The pass.
schedule():
    for b in fn.blocks:
        for v in b.values:
            for a in v.args:
                if a.block = b and
                        fn.optimize:
                    a.used <- true
            v.class <- classOf(v, b)
        for c in b.controls:
            if c.block = b and
                    c.class = 3:
                c.args[0].class <- 10
            else if c.block = b and
                    c.class > 3:
                c.class <- 10
    for b in fn.blocks:
        b.values <- inOrder(b)
    for b in fn.blocks:
        unlink(b)
```

`used` says that some value of the same block takes this one. A control value is not counted there. If optimization is off, `used` is not set, so a debugger meets the lines more in their order.

A control value gets class 10, unless it belongs at the top. If it is one of the results of a pair, it has to stay behind the pair, so the pair gets the 10 in its place. All classes are given out before the first block is put in order.

## Ties

```pseudo | Which of two values comes first if both can.
comesBefore(x, y):
    if x.class /= y.class:
        return x.class < y.class
    k <- x.used ?? false
    if k /= (y.used ?? false):
        return k
    if x.pos.file /= y.pos.file:
        return x.pos.file < y.pos.file
    if x.pos.place /= y.pos.place:
        return x.pos.place < y.pos.place
    if x.op /= "Phi" and
            len(x.args) /= len(y.args):
        return len(x.args) > len(y.args)
    if x.uses /= y.uses:
        return x.uses > y.uses
    if x.auxInt /= y.auxInt:
        return x.auxInt < y.auxInt
    if x.type.order /= y.type.order:
        return x.type.order < y.type.order
    return x.id < y.id
```

Only the classes are needed for correct code. The rest makes the code a little better, and always the same:

1. Values that nobody in the block needs come later. They would only occupy a register until the end.
2. Then [the position](../backtypes/positions.md) in the program decides, so a debugger that steps through goes forward. Positions are compared as whole numbers, with column and mark.
3. More arguments come first: they may free more registers. This is not asked if x is a phi.
4. More users come first.
5. The constant, the type and the number decide the rest. They have no meaning. They are there because the result must not depend on chance. The same program has to give the same bytes each time it is compiled.

`auxInt` is a number with a sign here, also if it holds a mask or the bits of a floating-point number. An operation without a constant has 0.

`inOrder` looks for the smallest with a loop. A [[heap]] does it faster and gives the same order, since no two values are equal: the numbers differ.

## What only held the order

A nil check gives its pointer back, so that loads wait for it. Now the order is fixed, and the loads can take the pointer itself. Otherwise the allocator would think there are two pointers. The check stays, with the type `void`, which tells the allocator that it needs no register for a result.

`SPanchored` is the same for the stack pointer. It ties an address on the stack to a state of memory, so that the address is not computed before the stack has been made ready. It is not needed any longer, and goes. Its [number goes back](../phis/copies.md#numbers-come-back) to the front of the free ones, one after another in the order of blocks and values.

```pseudo | What only held the order is taken away.
unlink(b):
    for v in b.values:
        for i in upto(0, len(v.args) - 1):
            a <- behind(v.args[i])
            if a /= v.args[i]:
                setArg(v, i, a)
    for i in upto(0, len(b.controls) - 1):
        c <- b.controls[i]
        a <- behind(c)
        c.uses <- c.uses - 1
        a.uses <- a.uses + 1
        b.controls[i] <- a
    for v in b.values:
        if has(v, "nilCheck"):
            v.type <- void
    b.values <- [v for v in b.values
        if v.op /= "SPanchored"]

behind(a):
    while a.op = "SPanchored" or
            has(a, "nilCheck"):
        a <- a.args[0]
    return a
```

`behind` goes through several in a row, if a checked pointer was checked again.

## Where the compiler differs today

The compiler compares two constants by their difference, and a difference can be too large for 64 bits. Then it wraps round, and the larger number seems smaller. With a third number between the two there is no order at all: a comes before b, b before c, and c before a. What comes out depends on how the heap moved them. This program shows it, if its three lines are written in another order each time:

```gloss
*a = 0x7000000000000001;
*b = -0x7000000000000001;
*c = 5;
```

The code is correct in each case. The check of this site leaves out functions that have a block with two such numbers. The usual ones are plus and minus infinity.

## Why no more is done

A processor from thirty years ago stood still if a value was used directly after its load, and schedulers of that time put something in between. The processors for which Gloss compiles look for work ahead by themselves, over hundreds of instructions. What they cannot do is find more registers. So the classes think of registers and flags alone.

They do not count registers either. In a long block with a hundred values the order can be such that forty are needed at once, though another order would need twenty. A scheduler that counts would be the first thing to try for faster code. This one is short, and is rarely bad, since most blocks are small: of the 103,507 blocks of 10,281 functions in the library, half have at most two values, and nine of ten fewer than ten (counted on 31 December 2026).

## What it costs

With a heap, n values and m arguments take about (n + m) log n steps. Looking for the smallest with a loop, as the steps above do, takes n times the number of values that are ready, which is slow in a block with hundreds of values.

## Testing your own

What has to hold in each block, whatever you choose:

- Each value is there exactly once, and behind its arguments from the same block, unless it is a phi.
- Between a load and the store that it reads there is no other store.
- Behind an operation with several results come its selections, and nothing else before them.
- Phis and parameters in registers come before all others.

This finds real mistakes with any order. To compare with the compiler:

```text
gloss build -a -o /dev/null -gcflags='-d=ssa/layout/dump=at,ssa/schedule/dump=at' main.gl
```

Made blocks are better than real ones for the ties. In real ones the position decides nearly always. Give all values the same position, and let them differ in one property at a time.
