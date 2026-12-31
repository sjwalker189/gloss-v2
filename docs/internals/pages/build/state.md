title: What the builder keeps
tab: The builder's state
chapter: 4.8
place: 1
need: Required.
search: How the Gloss compiler builds SSA from the tree of a function. The builder's state, the table of variables, which variables can be values and which live in the frame, how blocks begin and end, constants that are made once, positions of values, and how to read the steps of these chapters.

{{build-ssa area :: b1: :: If | What the builder makes of the start of `area`. Behind `{ }` stands what a value names, behind `[ ]` its number: `v12` is 3.14 as bits. No instruction stands for `s`, `.t2` or the tag in `.autotmp_7`. They are `v6`, `v6` and `v8`.}}

After [[the lowering => 3.33]] the tree of a function has only small steps left: assignments, tests, jumps and calls. The **builder** goes through it once, from top to bottom, and writes [values and blocks](../ssa/values.md) as it goes. It never looks ahead, and it goes back in few places. What comes out is slow code with every check in it. Making it quick is the work of [the passes](../ssa/passes.md).

Two questions come up at every step. Where is a variable now: in a value, or in memory? And which block gets the next value? This page has the state that answers them. The next ones have [the form of the tree](text.md), [the start and the end of a function](start.md) and [the statements](flow.md). Chapter 4.9 has [the expressions](exprs.md).

## The steps are a program

The pseudocode of the two chapters is complete. The check of this site reads it from the pages, runs it on the trees of some 500 functions for each of two machines, and compares every value with the compiler's. Each step is taken by one of them at least. In one place the compiler is wrong, and [the page says so](places.md). So the pseudocode has a fixed notation:

- `x <- e` sets a variable, a field or an entry of a table, and `a, b <- b, a` sets two at once. A line that begins further to the right than it should, or with `and`, `or`, `+` or `<-`, continues the line above.
- `=` compares, and `/=` is unequal. Two nodes, names, types, blocks or values are equal if they are the same one; numbers, texts and lists if their content is. `x in l` asks with this `=`, of a list or of the keys of a table.
- `none` is nothing. An argument that is not given is `none`, and so is a field that nobody has set. In a condition `none`, `false` and an empty list count as no, and everything else as yes, the number 0 too.
- `not` is stronger than `and`, `and` stronger than `or`, and all three are weaker than a comparison or `in`. So `not x in l` is true if x is not in l.
- `x ?? y` is x, or y if x is `none`.
- Numbers are integers of 64 bits with a sign, and what goes beyond that wraps around. `/` drops the remainder.
- `Kind(field: value)` makes a new record. `[a, b]` is a list, `[f(x) for x in l]` a list made from another, `l[1:]` a part of one, and `{A: b}` a table.
- Words in capitals are the operations and kinds of the tree. Words such as `Load` and `Plain` are the operations of values and the kinds of blocks. A word is not a record: a field of it is `none`.

These functions belong to the notation:

| Function | What it gives |
| --- | --- |
| `len(l)`, `min(a, b)`, `max(a, b)` | as you expect |
| `upto(a, b)`, `downto(a, b)` | the numbers from a to b, both included |
| `text(n)` | a number in decimal digits |
| `power(n)`, `wrap(n, k)` | 2 to the power of n in 64 bits; the low k bits of n, with the sign spread over the rest |
| `empty()` | a table with nothing in it |
| `ptr(t)` | the type pointer to t |
| `several(l)` | the type of a value that has several results, of the types l |
| `known(p)`, `lineOf(p)`, `marked(p, m)` | whether a position has a line, which `none` has not; the position without its mark; the position with the mark m, unless it has no line |
| `byteAt(s, i)` | byte i of the text that the literal s stands for |

## The state

{{check build-state}}
| Name | What it holds | At the start |
| --- | --- | --- |
| `fn` | the function | |
| `blocks` | all blocks, in the order in which they were made | none |
| `entry` | the first of them | |
| `cur` | the block that gets the next value, or `none`: nothing leads here | |
| `vars` | what each variable is at this place, for those that `cur` has set | |
| `reads` | the `FwdRef` of each variable that `cur` has read without setting it | |
| `notes` | for a debugger: each value that a named variable was | empty |
| `lines`, `last` | the stack of positions, and the last one that was known | empty, unknown |
| `consts` | the constants made so far | none |
| `labels`, `breaks`, `continues` | the blocks that labels stand for | empty |
| `breakTo`, `continueTo` | where a plain `break` and `continue` go | `none` |
| `panics` | [blocks that panic](exprs.md#a-check-that-panics), by their function and line | empty |
| `lastCall` | the last call, [whose results are asked for](calls.md#results) | `none` |
| `pending` | [small new objects](heap.md) that will share one | none |
| `rooms` | [room in the frame](append.md#room-in-the-frame) for lists | empty |
| `open`, `saved`, `bitsAt`, `deferReturn` | what [`defer`](defers.md) needs | |

A few names are given. `machine` is `arm64` or `amd64`. `frame` is 8 on arm64, where the return address lies below the arguments of a call, and 0 on amd64. `small` is 64 on arm64 and 16 on amd64. `caches` is yes. `nowhere` is the position that nothing has. `sp` and `sb` are the values of `SP` and `SB`, and `start` is the memory as the caller left it; `build` sets the three. `int`, `uint8`, `uintptr` and so on are types; `bytePtr` is `*uint8`, `rawptr` a pointer without a type, `mem` the type of memory and `void` that of nothing. `deferRecord` is the type of the runtime's record of a `defer`, `runtime._defer`, with 48 bytes aligned to 8. Its closure lies at byte 24.

`MEM`, `PTR`, `LEN`, `CAP`, `OK`, `TYP`, `HASH` and `BITS` are variables that only the builder knows. They go into `vars` like any other. So does a node: the result of `a && b` is kept under the node itself. `mark` makes one more such variable whenever it is called.

```pseudo
mark():
    return Mark()
```

## Where the steps are

The steps of a page use some of other pages. `build`, where all begins, is on [Start and end](start.md).

{{check build-procs}}
| Page | What others use of it |
| --- | --- |
| [The builder's state](state.md) | `atEntry`, `canBe`, `constant`, `edge`, `endBlock`, `finish`, `float`, `here`, `isVague`, `isValue`, `lacksLine`, `mark`, `memory`, `new`, `newBlock`, `note`, `number`, `onStack`, `popLine`, `pushLine`, `setMemory`, `startBlock`, `truth`, `variable`, `zero` |
| [Start and end](start.md) | `begin`, `exit`, `offset`, `setHome` |
| [Statements and blocks](flow.md) | `branch`, `goto`, `stmts`, `word` |
| [Building expressions](exprs.md) | `expr`, `load`, `opFor` |
| [Places and checks](places.md) | `addr`, `element`, `inBounds`, `nilCheck`, `placeOf`, `pointer`, `slicing` |
| [Converting numbers](convert.md) | `convert` |
| [Building stores](stores.md) | `assign`, `assignment`, `clear`, `copyTo`, `hush`, `move`, `put`, `shares`, `store` |
| [New objects](heap.md) | `flush`, `newObject`, `roundUp`, `toHeap`, `typeWord` |
| [Building calls](calls.md) | `call`, `callRuntime`, `callStmt`, `newName`, `newPlace`, `newTemp`, `resultOf`, `resultPlace` |
| [Three kinds of defer](defers.md) | `deferStmt`, `mayOpen`, `openExit`, `recovery`, `startOpen` |
| [Appending to lists](append.md) | `grow` |
| [Type assertions](assertions.md) | `assert`, `assertStmt` |

`SLICINGS`, which the expressions ask for, is a list on the page of places.

To begin, write this page, `build`, and `stmt` and `exprOf` with a few operations each. Let everything else stop with a message. Then each function that you can build tells you which part is missing in the next one.

## Blocks

```pseudo | A block has its edges in two lists, and the order in them counts: `succs[0]` is the way of a yes.
newBlock():
    b <- Block(kind: Plain, pos: nowhere,
        start: nowhere, likely: 0,
        values: [], preds: [], succs: [])
    append b to blocks
    return b

edge(a, b):
    append b to a.succs
    append a to b.preds

startBlock(b):
    cur <- b
    vars <- empty()
    reads <- empty()

endBlock():
    flush()
    b <- cur
    b.defs <- vars
    cur <- none
    if not lacksLine(b):
        b.pos <- last
        if not known(b.start):
            b.start <- last
    return b

finish(kind, v):
    b <- endBlock()
    b.kind <- kind
    b.control <- v
    return b
```

`finish` ends the block with something that it decides or gives back. `endBlock` alone leaves it `Plain`, and whoever calls it adds the edge. In both cases `cur` is `none` afterwards. The statements that follow are skipped until a label or an `end` block starts the next one, so most code that nothing reaches is never built.

`b.defs` is kept for [[placing the phis => 4.10]].

## Which variables are values

A variable that is a value costs nothing. It has no place, only a present value in `vars`. A variable needs a place if somebody has its address, if it outlives the function, or if it is too large.

```pseudo | `isValue` is asked of a variable and of a part of one, such as `p.a[0]`.
canBe(t):
    if t.size = 0: return true
    most <- 32
    if t.value: most <- 64
    if t.size > most: return false
    if t.kind = ARRAY:
        return t.len <= 1
            and canBe(t.elem)
    if t.kind /= STRUCT or t.direct:
        return true
    if len(t.fields) > 4: return false
    return all(canBe(f.typ)
        for f in t.fields)

onStack(x):
    return not x.heap and x.class in
        [param, result, auto]

isValue(n):
    while n.op = DOT or n.op = INDEX
            and n.x.typ.kind = ARRAY:
        n <- n.x
    if n.op /= NAME or n.addrtaken
            or not onStack(n):
        return false
    if n.class = result:
        if fn.defers or fn.unsafeargs:
            return false
    return canBe(n.typ)
```

- **Size.** Four words are the limit, for a value lies in one register for each of its parts, and more of them would push others out. `t.value` is set for enums and tuples, which hold a tag or several results: those may have eight words.
- **Fields.** At most four, at every depth. A struct that consists of one pointer (`t.direct`) is asked no further.
- **Arrays.** Only of one element or none. With two, `a[i]` would have to choose a register while the program runs.
- **Results.** After a panic that was recovered the caller gets the results as they are in the frame. So in a function with a `defer`, results have places.

The rule must agree with what [[takes the values apart => 4.13]] afterwards, which has the same four fields and one element.

## Marks for later

Four steps of these chapters set a mark on a variable that the SSA does not show. The frame's layout and [[the lists of live pointers => 5.3]] need them. Without them the program works until a panic or a garbage collection comes at the wrong moment.

{{check build-marks}}
| Mark | On what | What it asks for |
| --- | --- | --- |
| `addrtaken` | the bits of open defers, room for a list | somebody has its address, so it shares no place |
| `unmergeable` | the record of a `defer` | it shares no place: the runtime keeps its address |
| `deferslot` | the closure of an open defer | it is live in the whole function and is zero at the start, and in the frame these places lie side by side, in rising order of the mark |
| `resulthome` | the home of a result on the heap | it is live and zero at the start in a function with a `defer`, for a recovery returns through it |

## Reading a variable

```pseudo
variable(x, t):
    if x in vars: return vars[x]
    if x in reads: return reads[x]
    if cur = entry: stop "read too early"
    v <- new(FwdRef, t, [], 0, x)
    reads[x] <- v
    note(x, v)
    return v

note(x, v):
    if x.op = NAME and not x.temp
            and x.class /= result:
        if not x in notes: notes[x] <- []
        append v to notes[x]

memory():
    return variable(MEM, mem)

setMemory(v):
    vars[MEM] <- v
```

A read of what the block has not set gives a `FwdRef`, a [[forward read]], which chapter 4.10 resolves. The second read finds the first. Memory works the same way: each store makes [a new memory](../ssa/values.md#memory), and `MEM` is the newest.

If `variable` stops, your builder has read a variable of the entry before it was set. Every variable is set before, at least to zero, so this is a mistake of yours.

## Making values

```pseudo | The symbol of a value is the variable, the name or the type that it stands for.
new(op, t, args, num, sym):
    p <- here()
    if op in SILENT: p <- marked(p, "-")
    return add(cur, p, op, t, args,
        num, sym)

atEntry(op, t, args, num, sym):
    return add(entry, nowhere, op, t,
        args,
        num, sym)

add(b, p, op, t, args, num, sym):
    v <- Value(op: op, typ: t, pos: p,
        args: args ?? [], num: num ?? 0,
        sym: sym)
    append v to b.values
    return v

SILENT <- [Copy, FwdRef, Arg, ArgIntReg,
    ArgFloatReg, VarDef, VarLive]
```

The list `SILENT` has the operations that make no instruction, or one that no statement asked for. A debugger should not stop there, so their positions get the mark `-`. What stands in the entry for the whole function gets no position.

**Constants** are made once for each number and type, all in the entry, and found again:

```pseudo | `bits` of a float is the number whose bits are those of the float64, whatever the type.
constant(op, t, num, sym):
    for c in consts:
        if c.op = op and c.num = num
                and alike(c.typ, t):
            return c
    c <- atEntry(op, t, [], num, sym)
    append c to consts
    return c

number(t, n):
    return constant("Const"
        + text(t.bits),
        t, wrap(n, t.bits))

truth(b):
    if b:
        return constant(ConstBool, bool,
            1)
    return constant(ConstBool, bool, 0)

float(t, bits):
    return constant("Const" + text(t.bits)
        + "F", t, bits)

alike(a, b):
    return a = b
        or a.empty and b.empty
        or a.link startsWith "[]"
            and b.link startsWith "[]"
            and alike(a.elem, b.elem)

zero(t):
    if t.size = 0:
        return atEntry(Empty, t)
    if t.integer: return number(t, 0)
    if t.float: return float(t, 0)
    if t.pointer:
        return constant(ConstNil, t, 0)
    if t.kind = BOOL: return truth(false)
    if t.kind = STRING:
        return constant(ConstString, t, 0,
            '""')
    if t.kind = INTER:
        return constant(ConstInterface, t,
            0)
    if t.kind = SLICE:
        return constant(ConstSlice, t, 0)
    if t.kind = ARRAY:
        return atEntry(ArrayMake1, t,
            [zero(t.elem)])
    v <- atEntry(StructMake, t)
    for f in t.fields:
        append zero(f.typ) to v.args
    return v
```

`number(t, n)` wraps n to the size of t, so 200 as a `uint8` has the number -56. `alike` says when one constant does for two types: lists of the same elements, and interfaces without methods. The zero of a struct, of an array of one and of a type without size is made anew each time.

## Positions

Each value has the position of the innermost statement or expression that it was made for. `lines` is a stack, for nodes stand in nodes.

```pseudo
pushLine(p):
    if not known(p): p <- here()
    else: last <- p
    if cur and not known(cur.start):
        cur.start <- p
    append p to lines

popLine():
    lines <- lines[: len(lines) - 1]

here():
    return lines[len(lines) - 1]
```

A node without a position gets that of the node around it. The first position that a block sees becomes its `start`, which its phis will get.

`endBlock` gives the block the last position, but not if it would be a lie. `lacksLine` says whether a block has nothing in it for a line:

```pseudo
lacksLine(b):
    if b.kind /= Plain or known(b.pos):
        return false
    return all(isVague(v)
        for v in b.values)

isVague(v):
    if v.op in [FwdRef, Copy]:
        return v.typ = mem
    return v.op in [VarDef, VarLive, Phi]
```

## What can be left out

A first version needs no `notes`, no `start` and no marks: they serve the debugger. It may also have no table of constants, for a later pass [[joins equal values => 4.22]]. To take fewer variables for values is right as well, down to none but memory: that is what a compiler does without optimization. `canBe` must then still say yes to everything that `expr` returns and that is no variable, so keep `canBe` and make `isValue` stricter.
