title: The dump of a tree
tab: Dump of a tree
chapter: 3.16
place: 1
need: Optional for a compiler that works, and the first thing to build for one that does not yet: without it no step of this part can be looked at or compared.
search: How the tree of the Gloss back end is printed as text, by -W=2 and -d=astdump, one node on a line. It gives the algorithm, what a line has and in which order, what each of the 54 structs shows, the text of names, types, constants and places, and the cases where the dump says less than the tree has.

{{dump ir area before devirtualize-and-inline :: .   SWITCH-init :: LITERAL-0 | SWITCH-init, SWITCH-Tag, SWITCH-Cases, CASE-List | A part of `area`. A line with a hyphen and a word in small or large letters is no node: it says which field of the node the lines below it are from.}}

A tree in memory cannot be read. A mistake in one of the steps shows itself later, as wrong machine code or as a crash of the compiler, and by then the tree is gone. So the tree is printed, before and after a step. Whoever builds the compiler again has a second use for it: the real compiler prints the same, and `diff` finds the first node that differs.

For that the text has to be the same to the last space. This page says how it is made.

## Asking for it

| Flag of `glossc` | What is printed |
| --- | --- |
| `-W` | each function before and after [[walk => 3.34]] |
| `-W=2` | also before inlining, before escape analysis and before [[the step order => 3.33]] |
| `-d=dumpptrs=1` | with one of these: the addresses of nodes, so that one sees which lines are the same node |
| `-d=astdump=area` | only the names of two files. The tree of `area` goes there, after nearly every step |

With the build command the flags go into `-gcflags`, as in `gloss build -a -o /dev/null -gcflags=-W=2 main.gl 2>trees.txt`. The build command writes all that the compiler prints to its own *standard error*, below a line `# ` and the package. `-a` is needed, since a package that is in the cache is not compiled again, and only what it printed the first time comes back.

Each tree has a title:

{{check nodes-titles}}
| Title | What follows |
| --- | --- |
| `before devirtualize-and-inline NAME` | the statements of the function |
| `before escape NAME` | the function itself, with its variables |
| `before order NAME` | the statements |
| `before walk NAME` | the statements, in the order in which they are to be computed |
| `after walk NAME` | the statements, ready for [[SSA]] |

A line break stands before each title but the last kind, and one after each tree. `NAME` is the name of the function as [a message writes it](source-form.md#names-and-types), without the package if it is the one that is compiled. A title does not come once: the functions are printed in the order in which the steps take them.

## What a line has

A node is one line. It begins with the operation without its `O`: `ADD`, `CALLFUNC`. For five operations what they are about follows, the **subject**, mostly after a hyphen:

| Operation | Subject | For example |
| --- | --- | --- |
| `LITERAL` | [the constant](#constants) | `LITERAL-3.14` |
| `NAME`, `NONAME` | the symbol. Without one there is no hyphen either | `NAME-main.r` |
| `LINKSYMOFFSET` | the name of the linker's symbol, or `<nil>`, and directly after it the offset, if that is not 0 | `LINKSYMOFFSET-type:string` |
| `ASOP` | the operation of the assignment | `ASOP-ADD` |
| `TYPE` | the symbol, after a space and not a hyphen; `<S>` if the type has no name | `TYPE main.Shape` |

Then comes what is known of the node, each part after one space. A part that is 0, empty or false is left out. The order is this:

1. **Escape analysis.** `esc(no)` if `esc` is 1, `esc(h)` for 2, `esc(N)` for 3, and the number for any other. For a name, `ld(2)` follows, the depth of the loops around it, but only while escape analysis runs.
2. **The symbol** of the node, unless it is a `NAME`, `NONAME` or `TYPE`, whose symbol is already there. It is the field of a `DOT`, the label of a `GOTO`, the function of a `DCLFUNC`.
3. **The values** are the fields of the struct that are a number or a truth, in [the order of the table below](#what-each-struct-shows). A number is written as `Name:value`, a truth as `Name` alone, and only if it is true. [What needs more than that](#values-that-are-not-plain-numbers) follows.
4. **The words**: facts that a node is asked about, in the order of the alphabet, capitals before small letters.
5. For a `CLOSURE`, `fnName(` and the symbol of its function and `)`.
6. **The type**, [see below](#names-and-types). For a `TYPE` the word `type` stands before it.
7. **The state of typing**, `tc(1)`, unless it is 0.
8. **The place**, after ` # `. It begins with `+` if the place is marked as [[the start of a statement => 3.12]], or with `_` if it is marked as none. Then file, line and column, `main.gl:11:16`, the file without its directory. Here the column is always written, 0 and 255 too, which [a message leaves out](../backtypes/positions.md). A node that came here by inlining has several places, with a space between: first that of the call in the function which is compiled, last the one where the node was written. A node without a place has no ` # `.

A missing part has no space either. So a node of which nothing is known is its operation alone, `CASE`.

```text | One line in its parts.
NAME-main.s esc(no) Class:PAUTO Offset:0 InlFormal OnStack Used main.Shape tc(1) # main.gl:19:12 main.gl:9:4
             1       3                    4                      6          7       8
```

### Values that are not plain numbers

- `Offset` is written when it is 0 too: every `NAME` has it, and every `LINKSYMOFFSET`, even if the offset stands in the subject already.
- `Class`, `BuiltinOp` and `AsOp` are written by their names, `Class:PAUTO`, `AsOp:ADD`. An operation has no `O` here either.
- `ABI` is `ABI:ABIInternal` for nearly every function. The convention of assembly has the number 0, so nothing is written for it.
- `ABIRefs` is a set of the two: `ABIRefs:{ABI0}`, `ABIRefs:{ABIInternal}` or `ABIRefs:{ABI0,ABIInternal}`. The empty set is 0 and is not written.

## What each struct shows

The table has the parts of a line that depend on the struct, and the fields whose nodes stand below the line. All come in the order in which they are written here. The names are those of [the fields](../ref/tree-operations.md#the-structs) with a capital, and without a `_` at the end: `Offset` is `offset_`, `Lhs` is `lhs`. A field in *italics* gets [no line of its own](#the-algorithm).

{{table nodes-printed}}

The values and what stands below are the fields that the source declares `pub`, in their order. The words are the questions that a struct can be asked and answers with yes or no, without knowing anything else. Most are [flags](../ref/tree-operations.md#flags) under the same name, or the mark of the step walk, `Walked`. Four are not:

| Word | When it is written |
| --- | --- |
| `Byval` | the name has the flag `Byval`, or, if it is [a closure's copy](names.md#variables-of-a-closure) of a variable, that variable has it. The flag of the copy itself does not count |
| `OnStack` | the operation is `NAME`, the class `PPARAM`, `PPARAMOUT` or `PAUTO`, and `esc` is not 2 |
| `IsClosure` | the function has no name, and takes at least one variable from outside |
| `IsPackageInit` | the flag has another name, `PackageInit` |

The compiler does not have this table. It asks the language at run time for the fields and functions of the struct ([[reflection => 8.31]]), and prints whatever has a suitable type. So a new field shows up by itself. In a language without that, copy the table. It is made from the source each time this site is.

`DCLFUNC` is the one that is written by hand, for a function has fields that lead everywhere. Below it are its variables, `DCLFUNC-Dcl`, what it takes from outside, `DCLFUNC-ClosureVars`, and its statements under `DCLFUNC-body`, with a small letter.

## The algorithm

Two procedures call each other. What a line has, from the subject on, is `writeRest`, by the list and the table above.

```pseudo | A list of nodes, as in the body of a function. depth is 1 at the start.
dumpList(list, depth):
    if list is empty:
        write " <nil>"
    for each n in list:
        dumpNode(n, depth)

newLine(depth):
    write a line break
    write ".   " depth times
```

```pseudo | A node, and all below it.
dumpNode(n, depth):
    newLine(depth)
    if depth > 40: write "..."; return
    if n is nil: write "NilIrNode"; return
    if n.init is not empty:
        write OP "-init"
        dumpList(n.init, depth + 1)
        newLine(depth)
    write OP
    writeRest(n)
    if n.op is LITERAL, NAME, NONAME or
            TYPE:
        return            -- nothing below
    for each field f that the table has
            below the struct, in order:
        if f is nil or empty: go on
        if f is not one of X, Y, Index,
                Chan, Value and Call:
            newLine(depth)
            write OP "-" F
        dumpNode of each node of f,
            with depth + 1
```

`OP` is the operation without its `O`, and `F` the name of the field with a capital, and without a `_` at its end. The `init` is not in the table, and is the same for all structs. So a node with an `init` has its operation on two lines: `AS-init`, the statements that run first, and then `AS` itself.

**Below a name, a constant and a type there is nothing.** A name knows its function and its first assignment, and to follow them would lead back up the tree. So the table has nothing for a `Name`.

The line for a field, `CASE-List`, has the depth of the node, not one more. The nodes of the field are one deeper than both. Six fields have no such line, because nearly every node has them: the operands of a sum and of an index, both sides of a sending, the value of a key, and the call of a `go`. Their nodes follow the line of the node directly.

A part that is nil in a *field* is passed over in silence. A nil in a *list* is a line, `NilIrNode`, as in the pseudocode, but the compiler has none there.

Every line begins with a line break, and none ends with one. That is why the title and an empty body stand on one line, `before walk f <nil>`.

## Names and types

**A symbol** is written with its package's name and a dot, `main.r`, even if the package is the one that is compiled. A symbol whose package has no name is written alone. The name begins with a dot itself if the compiler made it, and then there are two: `main..t1`.

**A type** that has a name is written like a symbol, `main.Shape`, and a predeclared one by its name alone, `float64`. These are [the names inside the compiler](../ref/predeclared.md), so `f64` is `float64`. The front end writes a `byte` of the program as `uint8`; where the back end chooses the type itself, as for the byte `s[i]` of a string, it is `byte`. The number after [a type of a function](../backtypes/types.md#named-types), `Local·1`, is cut off. Any other type is written as its kind in capitals, a hyphen, and the type. `rawptr` is too, although it has a name:

{{check reading-texts}}
| Type | In the dump |
| --- | --- |
| `f64` | `float64` |
| `byte` | `uint8` |
| the element `s[0]` of a string | `byte` |
| `any` | `any` |
| `rawptr` | `UNSAFEPTR-unsafe.Pointer` |
| `Local`, a struct in a function | `main.Local` |
| `Shape` | `main.Shape` |
| `List<Shape>` | `SLICE-[]Shape` |
| `*Shape` | `PTR-*Shape` |
| `fn(Shape) f64` | `FUNC-func(Shape) float64` |
| `Map<string, int>` | `MAP-map[string]int` |
| what a call of `fn() (int, string)` gives | `STRUCT-struct { int; string }` |

Inside the methods of a map or a list, `self` has a declared type: `prelude.Map[string,int]`. After the hyphen the type is written as in a message: there the package that is compiled is left out, so it is `[]Shape` and not `[]main.Shape`. [[3.13]] has the whole form.

## Constants

A constant is exact in the tree, and its text is not always. The same text stands in messages.

- **A truth** is `true` or `false`, and **a whole number** all of its digits.
- **A text** is in double quotes, with these signs for what cannot be seen: `\a \b \f \n \r \t \v`, `\\`, `\"`, `\x7f` for other bytes below `0x80` and for a byte that belongs to no character, `\u200b` or `\U0010ffff` for a character that has no picture. A character has one if it is a letter, a mark, a number, a sign of punctuation or a symbol by Unicode, or the space. Count the whole then, in characters and not in bytes, with the quotes and with `\n` as two. If there are more than 72, only the first 69 are written, and `...` after them, without a quote.
- **A real number** goes through the nearest `f64`. It is written with six significant digits, without zeros at the end: `3.14`, `0`, `1e+06`. The form with an exponent is used if the exponent would be below -4 or above 5, with two digits at least. If this has no dot although the number is not whole, as in `123456.7`, it is written with as many digits as are needed to read the same `f64` again. The rule for the exponent stays: `1000000.5` is `1.0000005e+06`. If the number is too large or too small for an `f64`, it is rounded to six digits, one before the dot and up to five behind it without zeros at the end, and then come an `e` and the exponent with its sign and no zero before it: `1e+400`.
- **A complex number** is `(2.5 + 3i)`, with both parts by these rules.

So the dump of `0.1` and that of the nearest `f64` to it are the same, and two texts that agree in their first 69 characters are too. Where that matters, compare the values.

## A file for one function

`-W=2` prints every function of a package, before and after five steps. For one function `-d=astdump=NAME` is better. It takes the name in one of these forms:

{{check nodes-asked}}
| Written | Means | For example |
| --- | --- | --- |
| `NAME` | the function of that name, in whatever package is compiled | `area` |
| `PACKAGE.NAME` | with the path of the package, or what stands behind the last `/` of the path | `gloss/std/text.join`, `text.join` |
| `~PATTERN` | every function for which the pattern is found somewhere in the path, a dot and the name | `~^main\..*a$` |

The name is that of the function inside the compiler, `(*Builder).Add` for a method. A `/` that is the first byte of a path does not count as its last one: in a package `/x`, `x.f` finds nothing.

The file is `NAME.ast` in the current directory, where `NAME` is the path of the package, a dot and the name. All bytes but letters, digits and `-_.~$&+=:@` are written as `%` and two hexadecimal digits in capitals. If that is longer than 125 bytes, the first eight bytes of its [[SHA-256 => B.2]] stand there instead, as sixteen digits in small letters. The file is emptied at the first dump of a function and grows with the others.

Each tree in it is the whole function, as in `before escape`, below a title without a line break before it, such as `escape, area`: the step that has just been done, a comma and the name. The titles of `area` are, in their order, `start`, `inline, OK`, `devirtualize-and-inline`, `loopvar`, `deadLocals`, `escape`, `slice` and `walk`. A function that is too large to be inlined has `inline, too hairy because`, the reason, a comma and the name in place of `inline, OK`. A step that has nothing to do for a function writes none: `bloop`, which comes second, is for loops of benchmarks, and a closure that takes variables has `deadlocals closure skipped` in place of `deadLocals`. Beside the file a page of HTML with the same trees is written, one column for each step.

## What the dump does not say

A dump is for reading and comparing. It cannot be read back in every case:

- **A missing field leaves no trace.** `RANGE-Key` has the node of `Key` below it, and then that of `Value`, which has no line of its own. If there is only one, one cannot see that the other is nil. The same happens under `KEY-Key`.
- **Symbols of other structs are not shown.** The label of a loop, the method that a `DOTMETH` has found, the table of a type assertion for the runtime are neither numbers nor nodes. They can be wrong and the dump is right.
- **A node in two places is printed twice.** With `-d=dumpptrs=1` each line has its address, ` p(0x...)`, right after the operation and its subject, and for a name, as far as they are there, ` defn(0x...)`, ` curfn(0x...)` and ` outer(0x...)` after it.
- **Packages of one name look alike.**
- Below depth 40 there is only `...`. In all of the library and the runtime that happens {{m nodes.deep}} times.

If the order of the fields in your structs differs from the table, the dump differs, and nothing else does.

## Cost

The dump takes a moment for one function and much space for many: the trees of the package `runtime` are 200 MB. Most of it is types and places, written again on every line. It is only made when asked for, and a normal compilation does nothing for it but test the flag.

## What can be left out

`esc`, `ld`, the addresses and the page of HTML can wait. The words can come as the flags do. The places can *not* be left out: they are half of what is wrong in a tree that is otherwise right, and the debugger's lines come from them.

If you do not want to compare with the real compiler, any text will do that shows operation, type and place.

## How to test your own

Compare with the real compiler as soon as a step runs. `gloss build -a -o /dev/null -gcflags=-W=2 main.gl` for the whole, or the file of `-d=astdump` for one function. The machine hardly matters: the trees of `std.text` and of the package that writes numbers are the same to the byte for all three. Make both sides comparable first:

1. Take the trees apart at their titles, and sort them by title. The order of the functions may differ from yours.
2. Look at the first line that differs, and at nothing after it. One missing node moves all others.
3. Names of the compiler's own variables have numbers, `.t1`, `.autotmp_4`. If only the numbers differ, a variable was made that you do not make, or the other way round.

The printer by itself can be tested before any step exists, with trees made by hand. The cases that go wrong are a node with an `init` that has an `init` itself, an empty list in a field that has a line of its own, a `RANGE` with a value and no key, a name moved to the heap, a real number such as `123456.7`, a text of 72 characters and one of 73, and 41 levels.

This site's check reads what `-W=2` prints of five packages of the library and of the programs of this site, prints it again by the rules and the table of this page, and compares. For all {{m nodes.trees}} trees of the library and the runtime it was last done on {{m nodesshow.date}}.
