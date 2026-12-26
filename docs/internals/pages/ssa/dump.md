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
| a block begins | two blanks, `b` | its number, `:`, if there are ways in ` <-` and the blocks that they come from, ` b3 b6`, and ` DEAD` if [nothing leads there](#dead) |
| a value | four blanks, `(` | see below |
| the block ends | four blanks | [see below](#the-end-of-a-block) |
| `dependency cycle!` | the start | the values after it, up to the end of the block, need one another. This is a mistake |
| a variable | `name ` | the variable with its type, `: [`, the values that it was with a blank between two, `]` |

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
| `{…}`, `[…]` | what the operation keeps, `aux` and `auxInt`, in the form of [its sort](#what-an-operation-keeps) |
| `v7 v1` | the arguments, each with a blank before it |
| `: <R0>` | the [place](#places), after the registers are given out |
| `tmp=R5` | the register to work in, for the few operations that need one |
| `(x[int])` | [the variables that it was](#the-names-in-parentheses), with a comma and a blank between two |
| `DEAD` | nothing needs it: [see below](#dead) |

There is one blank between two parts. An argument that is missing, which only a broken function has, is written `nil`.

### What an operation keeps

The table of operations says for each one [what it keeps](../ref/ops.md#what-an-operation-keeps): the *sort* of its `aux` and `auxInt`. The sort alone decides what is written. Here is the form of each. An example has what is in `auxInt`, what is in `aux` if anything is, and behind the colon the text that this gives:

{{check ssatext-forms}}
| Sort | What is written | For example |
| --- | --- | --- |
| `Bool` | `[false]` if `auxInt` is 0, else `[true]` | `1`: `[true]` |
| `Int8`, `Int16`, `Int32` | the lowest 8, 16 or 32 bits, as a number with a sign | `-3`: `[-3]` |
| `Int64` | the whole number, 0 too | `0`: `[0]` |
| `UInt8` | the lowest 8 bits, as a number without a sign | `-56`: `[200]` |
| `Float32`, `Float64` | the `f64` of these bits, [as below](#numbers-and-strings) | `4591870180066957722`: `[0.1]` |
| `String` | the string in quotes, [as below](#numbers-and-strings) | `0`, `"a"`: `{"a"}` |
| `Sym`, `Typ` | `aux`, or nothing if it is nil | `0`, `main.x`: `{main.x}` |
| `SymOff`, `CallOff`, `TypSize` | the same, and then `auxInt`, **but not if it is 0** | `0`, `main.x`: `{main.x}` |
| `NameOffsetInt8` | the same, and then `auxInt`, 0 too | `0`, `s+8`: `{s+8} [0]` |
| `SymValAndOff` | the same, and then always the upper and the lower 32 bits, each with a sign | `0`, `main.x`: `{main.x} [val=0,off=0]` |
| `PanicBoundsC`, `PanicBoundsCC` | **first** `auxInt`, 0 too, and then `aux` | `0`, `7`: `[0] {7}` |
| `CCop` | the name of the operation that has this number | `LessThan`: `[LessThan]` |
| `FlagConstant` | bits 0 to 3, **directly behind the type** without a blank | `5`: `[N=true,Z=false,C=true,V=false]` |
| `ARM64BitField` | the bits from 8 up, and the lowest 8 | `1032`: `[lsb=4,width=8]` |
| `ARM64ConditionalParams` | the operation of bits 0 to 15, the number of bits 16 to 19, and only if bit 25 is 1 that of bits 20 to 24, as `,imm=3` | `NotEqual` + `36962304`: `[cond=NotEqual,nzcv=4,imm=3]` |

The source has two sorts more, `Int128` and `Call`, and no operation has them.

What stands for `aux` in the braces:

- of a symbol its name, `main.x`. The [convention](calls.md#the-older-convention) of a function is not said;
- of a variable its name, and of a part of a parameter the name, `+` and the offset, `s+0` too;
- of a type its text, and of a call `AuxCall{main.f}`, or `AuxCall{nil}` if the function is known only when the program runs;
- of the bounds that were broken the one number `{7}` or the two `{7 3}`.

The form hides mistakes. If a value has something in a field that its operation does not use, nothing is written. If an `Int32` has a number that needs more bits, the text has the lowest 32 only. [The checker](checker.md#a-value-by-itself) refuses both, so believe it and not the dump. An `aux` that is nil where there must be one is written as the format of the compiler's language writes a nil: `{%!q(<nil>)}` for a string, and `<nil>` without braces for the bounds.

### Numbers and strings

A floating-point number has the fewest digits that give the same `f64` back, `3.14` or `1`, and an exponent of two digits at least if it would be less than -4 or more than 5: `1e-05`, `1.5e+06`. A constant of 32 bits is kept as an `f64` too, so an `f32` of 0.1 is written `0.10000000149011612`. Zero is `0` or `-0`, and infinity `+Inf` or `-Inf`.

A string is in quotes, and characters that can be printed stand as they are, those outside ASCII too. The others are written with a `\`:

| In the string | Written |
| --- | --- |
| `"` and the backslash | `\"`, `\\` |
| the bytes 7 to 13 | `\a`, `\b`, `\t`, `\n`, `\v`, `\f`, `\r` |
| another byte below 32, the byte 127, and a byte that is no valid UTF-8 | `\x1f`, `\xff` |
| another character that cannot be printed | `\u200b`, or `\U000e0001` if it needs more than four digits |

### Places

What is behind ` : ` is one of these:

| Text | The value is |
| --- | --- |
| `R0`, `AX`, `F3`, `SP` | in this register |
| `x[int]`, `s+8[int]` | in the slot of a variable on the stack: its name, `+` and the offset if it is not 0, and the type of the slot |
| `<R0,R1>` | a pair, in these two. `nil` stands for a part that is in none, such as memory or a result that nobody uses |
| `<R0,R1,R2>` | the results of a call, without the memory |
| `<>` | a call or a `MakeResult` that takes something from registers and leaves nothing in one |

A value that has no place has no ` : `: memory, flags, what has the type `void`, and a call or a `MakeResult` that touches no register.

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

{{dump ssa lists start in running/ssaabi.gl :: lists func | func(int) int | The first line for a function with the parameters `List<int>`, `any`, `Map<string, int>` and `fn(int) int`.}}

{{check ssatext-types}}
| Type | In a dump of the package `main` |
| --- | --- |
| `f32`, `u8`, `rawptr`, `any` | `float32`, `uint8`, `unsafe.Pointer`, `any` |
| `List<string>`, `Array<u8, 3>` | `[]string`, `[3]uint8` |
| `Map<string, int>`, `fn(int, f64) int` | `map[string]int`, `func(int, float64) int` |
| `*Point`, `Point` | `*Point`, `Point` |
| `Box<int>` | `Box[int]` |
| `?int`, `?*Point` | `core.Option[int]`, `core.Option[*main.Point]` |
| `(int, string)` | `struct { F0 int "gloss:\"tuple\""; F1 string "gloss:\"tuple\"" }` |

A type with a name is written as the name, with the last word of its package before it if it is from another one. In the brackets behind a name the packages are written in full, that of the function too. A type's size is not to be seen, nor whether it is a struct or a number: an `Option` of a pointer is a single pointer, and the text does not say so. So **from a dump alone you know the kind and size of a type only if it is built in**. What a pass or the checker asks about others must come from somewhere else.

## Order

The blocks are in the order of `f.blocks`. Before the [[layout => 4.19]] this says nothing, and the first block need not be the entry: the entry is the one without ways in, and if dead blocks have none either, the one with `InitMem`.

The values are in the order of `b.values` once they are scheduled. Before that, this order has no meaning, and would be hard to read. So they are written in an order in which each comes after its arguments:

```pseudo | The values of a block that is not scheduled.
order(b):
    write the phis, as b.values has them
    repeat until all of b.values
           are written:
        for each v of b.values, in order:
            if v is written: go on
            if every argument a of v with
               a.block = b is written:
                write v
        if this round wrote none:
            write "dependency cycle!"
            write the rest as it stands
```

For example, let the list of a block be `v4`, `v3`, `v2`, `v5`, `v6`, where `v4` needs `v3` and `v2`, `v5` needs `v4`, and `v3` and `v6` need `v2`. The first round writes `v2` and then `v6`. The second writes `v3` alone, for it came to `v4` before that. The third writes `v4` and `v5`. The dump has `v2 v6 v3 v4 v5`.

*Written* means written so far, in this block or one before it. In a function that is right, `a.block` is the block that has `a` in its list. In a broken one the two may differ, and then the field counts and not the list. A missing argument is not waited for.

The phis need no such care: each cycle of values goes through a phi.

This means that you cannot see from a dump how the list was. If you read one and write it again you get the same text, because the order that you have read is one that fits.

## DEAD

A block that cannot be reached has ` DEAD` at the end of its first line, `b7: <- b5 DEAD`, and a value that nothing needs has it at the end of its own. A dump marks these before the pass that removes them has run:

```pseudo | What is reached, and which values count.
reach:
    mark the entry, and from each marked
    block those that it leads to; from a
    block of the kind First only succs[0]

live, once registers are given out:
    every value

live, before that:
    in each block that is reached, mark
        its controls
        every value whose operation has
          the flag call, hasSideEffects
          or nilCheck
        InlMark, if something is left of
          the function that it stands for
    from each marked value v, mark
        its arguments, but of a phi only
        those of ways in from blocks that
        are reached
```

`InlMark` stands where the body of a called function was copied in. Whether anything is left of that body is known from the positions of all values, and the text has only their lines. So whoever reads a dump takes the mark of an `InlMark` as it is written.

An argument is followed even if no block has it in its list. A store does not count by itself. It counts because the control of the last block is a memory, and that memory was made from it.

## The names in parentheses

Two things of the function say [which values were which variable](values.md#names-of-variables): a table that has the values of every variable, and a list of the variables that count. The names in parentheses come from the table, and the lines at the end are the list:

```pseudo | The names behind the value v, and the lines at the end.
namesOf(v):
    out <- empty
    for each variable x of the table:
        if v is among its values,
           once or more often:
            add x's text to out, once
    sort out by its bytes
    if out is not empty:
        write " (", the texts with ", "
              between two, ")"

atEnd:
    for each variable x of the list,
            in the list's order:
        write "name ", x's text, ": [",
              all its values in order,
              " " between two, "]"
```

The text of a variable is that of a slot: `x[int]`, or `s+8[int]` for a part. A variable can have the same value twice, `name x[int]: [v9 v9]`, and still stands behind `v9` once. But two variables may have the same text, for functions that were copied in have parameters of the same names. Then both are written: `(base[int], base[int])`. So do not remove equal texts.

The table and the list can differ. When a variable is cut into its parts it leaves the list, and stays in the table with the values that it had. Later such a value is removed, its number is used for another, and the dump says that this one is the variable:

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
    -- what the text does not say
    f.allocated <- some value has a place
    f.scheduled <- false
    f.entry <- the block without ways in;
        of several, the one with InitMem
    the list of variables <- the lines at
        the end
    the table <- the same, and for each
        name behind a value v that the
        list does not explain, one more
        variable with this text and the
        one value v
```

A name behind `v` is explained if a variable of the list has this text and the value `v`. Of two equal texts behind `v` each needs a variable of its own.

What the text does not say is settled so that writing gives the same text again.

- **Whether registers are given out** decides which values are DEAD. After the pass that does it, one function of fifty still has no value with a place. It has only memory and calls, nothing in it is dead, and so the mistake does no harm.
- **Whether the values are scheduled** cannot be seen. It need not be known for writing, for an order that fits comes out of `order(b)` as it went in. [The checker](checker.md) asks more of a scheduled function, so tell it which pass the dump is from.
- **Two ways from one block to another.** The first of the two ways out is taken to be the first way in. In the library this is always so, but it could be otherwise.
- **A pair or a list.** The type of an operation with several results is written alike for both. It is a list if the operation is a call or `MakeResult`, and a pair with all others.

## Testing your own

1. Take a dump, read it and write it again. It has to be the same to the byte, after every pass, with the marks and the names. This is a strict test of the reader and the writer together, and of the order: each value must find its arguments written.
2. Compare the numbers of uses with a count, and both ends of each edge with each other: that is [the checker's](checker.md) first work.
3. Mix the values of each block before you write. The text changes, and each argument must still stand before its use.

The check of this site does the first and the third for the functions of its programs after each pass on both machines. When this page was written it was also done with every function of the library and the runtime, 14,581 for arm64 and 14,597 for amd64, after five of the passes. There a writer that had the compiler's own lists gave the compiler's text too.
