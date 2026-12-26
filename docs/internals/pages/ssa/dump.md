title: Reading and writing a dump
tab: SSA dumps
chapter: 4.2
place: 2
need: Required, before the first pass: it is how you see your own work, and how you get functions from the real compiler to work on.
search: The text form of a function in SSA in the Gloss compiler, to the byte. It says what each part of a line means, in what order blocks and values are written, when something is marked dead, what the names in parentheses are worth, and how to read a dump back into values, blocks and edges.

{{dump ssa area regalloc :: b1: :: ZW | : R0, ZW | The first block of `area` after the registers have been given out.}}

A compiler with sixty passes is not understood with a debugger. It has a way to write a function down after each of them, and the text says nearly everything that the data has. This page gives the text exactly, so that you can write it, and read it. If you read a dump of the real compiler and write the same bytes again, you have the data structures right. And your passes have input, before you have a builder.

```text | The command
GLOSS_SSAFUNC=area+ gloss build -a -o /dev/null main.gl
```

prints `area` before the first pass and after each, and also writes a page of HTML. The name is that of the source; the `+` asks for text. `-a` is needed, for the build command does not know that the variable changes what the compiler prints, and would take the package from its cache. A function that is copied into its callers is still compiled by itself.

## The lines

| Line | Begins with | What it says |
| --- | --- | --- |
| the first | the name | the function's name, a blank, its type |
| a block begins | two blanks, `b` | its number, `:`, and if there are ways in ` <-` and the blocks that they come from |
| a value | four blanks, `(` | see below |
| the block ends | four blanks | [see below](#the-end-of-a-block) |
| `dependency cycle!` | the start | the values after it, up to the end of the block, need one another. This is a mistake |
| a variable | `name ` | the variable with its type, `: [`, the values that it was, `]` |

Each line ends with a line break, the last one too. The lines about variables come after all blocks.

This is a value with everything that it can have:

```text
    (+14) v28 = StaticCall <int,mem> {AuxCall{main.h}} [16] v7 v1 : <R0> tmp=R5 (x[int]) DEAD
```

| Part | Meaning |
| --- | --- |
| `(+14)` | the line in the source. `+`: a debugger may stop here. `-`: it may not. Neither: nobody has decided. `(?)`: the value comes from no line |
| `v28 = StaticCall` | the number and the operation |
| `<int,mem>` | the type. A pair and the list of a call's results have commas and no blanks |
| `{…}`, `[…]` | what the operation keeps, `aux` and `auxInt`, in a form for [each sort](../ref/ops.md#what-an-operation-keeps) |
| `v7 v1` | the arguments, each with a blank before it |
| `: <R0>` | after the registers are given out: the register, the slot on the stack, or in `<>` and with commas the registers of a pair or of all results of a call |
| `tmp=R5` | the register to work in, for the few operations that need one |
| `(x[int])` | [the variables that it was](#the-names-in-parentheses), with a comma and a blank between two |
| `DEAD` | nothing needs it: [see below](#dead) |

There is one blank between the parts, with a single exception: the brackets of the operation `FlagConstant` stand directly behind the type.

Whether `aux` or `auxInt` is written, and how, depends on the operation, not on what is in them. An operation that keeps an offset, `SymOff`, writes `[8]` and leaves `[0]` out. One that keeps a number, `Int64`, writes `[0]`. If a value has something in a field that its operation does not use, a dump does not show it, and [the checker](checker.md) does.

A floating-point number has the fewest digits that give the same `f64` back, `3.14` or `1`, and an exponent of two digits at least if it would be less than -4 or more than 5: `1e-05`, `1.5e+06`. A constant of 32 bits is kept as an `f64` too, so an `f32` of 0.1 is written `0.10000000149011612`. Infinity is `+Inf` or `-Inf`. A string is in quotes, with `\n`, `\t`, `\"`, `\\` and the like, `\x00` for a byte that is no character, and characters that can be printed as they are.

### The end of a block

```text
    TBNZ [63] v28 -> b15 b7 (unlikely)
```

The parts, in this order, each with one blank before it:

1. the kind;
2. `{…}`, the symbol of the table, only for a block that jumps by a table of the machine, `JUMPTABLE`;
3. `[…]`, the number of the bit, only for `TBZ` and `TBNZ`, and there always, `[0]` too;
4. the controls;
5. `->` and the blocks that it leads to, if there are any, in the order of `succs`;
6. `(likely)` if `likely` is 1, and `(unlikely)` if it is -1.

### Types

A type stands in the form of Go, from which this part of the compiler comes:

{{dump ssa lists start in running/ssaabi.gl :: lists func | func(int) int | The first line for a function with the parameters `List<int>`, `any`, `Map<string, int>` and `fn(int) int`. `f64` is `float64`, `Array<int, 3>` is `[3]int`, and an `Option` of a pointer is the pointer.}}

A type with a name is written as the name, with the last word of its package before it if it is from another one. Its size is not to be seen, nor whether it is a struct or a number. So **from a dump alone you know the kind and size of a type only if it is built in**. What a pass or the checker asks about others must come from somewhere else.

## Order

The blocks are in the order of `f.blocks`. Before the [[layout => 4.19]] this says nothing, and the first block need not be the entry: the entry is the one without ways in, and if dead blocks have none either, the one with `InitMem`.

The values are in the order of `b.values` once they are scheduled. Before that, this order has no meaning, and would be hard to read. So they are written in an order in which each comes after its arguments:

```pseudo | The values of a block that is not scheduled.
order(b):
    write the phis, as b.values has them
    repeat until all are written:
        for each v of b.values, in order:
            if v is written: go on
            if every argument of v
               that is in b is written:
                write v
        if this round wrote none:
            write "dependency cycle!"
            write the rest as it stands
```

A value that becomes possible in the middle of a round is written in the same round, if it stands further back in the list. The phis need no such care: each cycle of values goes through a phi.

This means that you cannot see from a dump how the list was. If you read one and write it again you get the same text, because the order that you have read is one that fits.

## DEAD

A block that cannot be reached is marked at its first line, behind the ways in, and a value at the end. A dump marks these before the pass that removes them has run:

```pseudo | What is reached, and which values count.
reach:
    mark the entry, and from each marked
    block those that it leads to; from a
    block of the kind First only succs[0]

live, once registers are given out:
    every value

live, before that:
    in each block that is reached mark
        its controls
        every value whose operation has
          the flag call, hasSideEffects
          or nilCheck
        InlMark, if something is left of
          the function that it stands for
    from each marked value v mark
        its arguments, but of a phi only
        those of ways in from blocks that
        are reached
```

`InlMark` stands where the body of a called function was copied in. Whether anything is left of that body is known from the positions of all values, and the text has only their lines. So whoever reads a dump takes the mark of an `InlMark` as it is written.

A store does not count by itself. It counts because the control of the last block is a memory, and that memory was made from it.

## The names in parentheses

The variables behind a value are collected from a table that has every variable, and sorted as text; the lines at the end are from a [list](values.md#names-of-variables). The two can differ. When a variable is cut into its parts it leaves the list, and stays in the table with the values that it had. Later such a value is removed, its number is used for another, and the dump says that this one is the variable:

{{dump ssa area regalloc :: v6 = FMOVDconst | s[Shape] | A constant 0 that is said to be the parameter `s`. The number 6 belonged to `s` once.}}

So believe the names in parentheses until the pass "decompose user" has run, and after it only those that a line at the end has too. In the library one function of five has others after "expand calls", and one of twelve after the registers have been given out.

## Reading

Read a line from the left. The difficulty is where a type, or what is in braces, ends, for both can contain nearly any character. One rule is enough for all:

```pseudo | Where a part ends that begins at i: the first of the characters in `ends` that is in no bracket and in no string.
until(s, i, ends):
    deep <- 0
    while i < the length of s:
        c <- s[i]
        if c = ":
            go to the closing ", where a \
            skips the character after it
        else if s[i], s[i+1] = "<-":
            i <- i + 1
        else if deep = 0 and c is in ends:
            return i
        else if c is one of ( [ { <:
            deep <- deep + 1
        else if c is one of ) ] } >:
            deep <- deep - 1
        i <- i + 1
    return i
```

The `<-` is there for the types of channels, `<-chan int`, whose arrow is no bracket. Strings must be skipped, for the name of the symbol of a string constant contains its text: `{go:string."expected , or }"}`.

```pseudo | Reading a function. `from` and `to` are the lists of numbers behind `<-` and `->`.
read(text):
    the first line: until(s, 0, blank) is
        the name, the rest the type
    for each line:
        a block begins: a new block, its
            number and `from`
        a value: number, operation; the
            type to until ">"; while the
            rest begins with " {", " [" or
            "[", aux or auxInt; then the
            arguments, ": " and the place,
            " tmp=", the names, " DEAD"
        a block ends: kind, {aux},
            [auxInt], controls, `to`,
            likely
        name: a variable, to until ":"
    -- the edges
    for each block b, and i = 0, 1, ...:
        c <- to(b)[i]
        n <- how often c stands in to(b)
             before i
        j <- where b stands in from(c)
             for the (n+1)-th time
        b.succs[i] <- (c, j)
        c.preds[j] <- (b, i)
    -- the numbers of uses
    for each argument and each control w:
        w.uses <- w.uses + 1
```

Two things that the text does not say are settled here. If a block leads to another one twice, the first of the two ways out is taken to be the first way in. In the library this is always so, but it could be otherwise. And the type of an operation with several results is written alike for a pair and for a list. It is a list if the operation is a call or `MakeResult`, and a pair with all others.

## Testing your own

1. Take a dump, read it and write it again. It has to be the same to the byte, after every pass, with the marks and the names. This is a strict test of the reader and the writer together, and of the order: each value must find its arguments written.
2. Compare the numbers of uses with a count, and both ends of each edge with each other: that is [the checker's](checker.md) first work.
3. Mix the values of each block before you write. The text changes, and each argument must still stand before its use.

The check of this site does the first for the functions of its programs after each pass on both machines. When this page was written it was also done with every function of the library and the runtime, 14,581 for arm64 and 14,597 for amd64, after five of the passes. There a writer that had the compiler's own lists gave the compiler's text too.
