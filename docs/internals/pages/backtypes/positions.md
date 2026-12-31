title: Source positions
tab: Source positions
need: Required: file and line, for messages and for the table that a traceback reads. The marks serve debuggers alone, and the number of a call is needed only by a compiler that inlines.
chapter: 3.12
search: How the Gloss back end says where in the source a node, an SSA value or an instruction comes from: a line, a column and two marks packed into 32 bits, the table of position bases that supplies the file, and how a copied function body remembers each call that it was copied through.

{{dump asm main :: 0050 :: 0080 | FMULD F2, F0, F3 | Instructions of `main`: offset, bytes, the line that each comes from, and the instruction. `main` begins at line 16. Line 11 belongs to `area`, and is here because the call of `area` was replaced by its body.}}

A division by zero stops the program, and the message names a file and a line. A debugger stops at a line. A compiler that finds something wrong says where. All three need to know of an instruction which piece of the source it was made for. By then the instruction has been a node of a tree and an SSA value, was moved, and may be a copy.

So each node, value and instruction carries a **position**. There are hundreds of thousands of them in one compilation, and they are copied all the time, so a position has 64 bits. This page says what is in them, and how the file, the line, the column, the marks for a debugger and the chain of inlined calls come out again.

## Two forms

The front end writes positions into the [[unit]]. Each is a bool, and after a `true` a reference to a file, a line and a column. `false` is **no position**, which the front end gives to names that it has made up. The back end makes one of these forms from it:

| Form | Bytes | Parts | Used for |
| --- | --: | --- | --- |
| `Pos` | 16 | the address of a base, and a place | reading and printing |
| `XPos` | 8 | the number of a base in a table, and a place | everything that is kept |

The **place** is a number of 32 bits with the line, the column and the marks. The **[[position base]]** supplies what does not fit: the file, and the call if the code was copied by [[inlining => 3.25]]. A node keeps only the second form. Going from one to the other is a lookup in one table, which belongs to the whole compilation.

## The place

```bits 32 0000d041 | The place of line 13, column 4, at which a statement begins.
31-12 line : 20 bits
11-4 column : 8 bits
3-2 edge : where a function's own code begins or ends
1-0 *mark : whether a debugger may stop here
```

```pseudo | Packing a line and a column, both counted from 1. Neither has a sign.
pack(line, column):
    if line >= 1048574:
        line <- 1048574
        column <- 0
    if column > 255:
        column <- 255
    return line << 12 | column << 4
```

A line that is too large is given as 1,048,574, which is 2^20 - 2. **Line 1,048,574 itself loses its column too.** If a line at the limit kept its column, a later line with a smaller column would come before it in the order of places. A column of 255 means "255 or more", and messages do not print it. [The dump of a tree](../nodes/dump.md) does.

{{check btypes-words}}
| Line | Column | Changes | Place | Printed |
| --: | --: | --- | --- | --- |
| 13 | 4 | | `0000d040` | `main.gl:13:4` |
| 13 | 4 | `stmt` | `0000d041` | `main.gl:13:4` |
| 13 | 4 | `stmt`, `prologue` | `0000d045` | `main.gl:13:4` |
| 13 | 4 | `stmt`, `epilogue`, `default` | `0000d048` | `main.gl:13:4` |
| 13 | 254 | | `0000dfe0` | `main.gl:13:254` |
| 13 | 255 | | `0000dff0` | `main.gl:13` |
| 13 | 4,000 | | `0000dff0` | `main.gl:13` |
| 13 | 0 | | `0000d000` | `main.gl:13` |
| 1,048,573 | 4 | | `ffffd040` | `main.gl:1048573:4` |
| 1,048,574 | 4 | | `ffffe000` | `main.gl:1048574` |
| 9,000,000 | 4 | | `ffffe000` | `main.gl:1048574` |
| 13 | 4 | `not`, `column1` | `0000d011` | `main.gl:13:1` |
| 13 | 4 | `bogus` | `00001001` | `main.gl:1` |

The fields are in this order so that places can be compared as plain numbers. The line decides, then the column, and the marks last. Two positions are on the same line if `(p xor q) >> 12` is 0.

## The marks

{{check btypes-marks}}
| Value | Name in the source | Meaning |
| --: | --- | --- |
| `0` | `posDefaultStmt` | nothing is decided: the place begins no statement, but may take over from one that goes away |
| `1` | `posIsStmt` | a statement begins here |
| `2` | `posNotStmt` | no statement begins here, and none may be put here |

The two highest values of the edge are 1, "the prologue ends here", and 2, "the epilogue begins here".

An optimizing compiler takes the instructions of a statement apart and mixes them with those of others. A debugger that stopped at each instruction with a new line number would jump back and forth. So one instruction of each statement is marked, and the debugger stops only there. A pass that deletes a value with the mark 1 looks for another one on the same line with the mark 0, and gives it the mark. [[4.12]] has the pass that sets the first marks, and [[6.17]] how they reach the debugger: an instruction counts as the start of a statement unless its mark is 2.

A place that is 0 stands for no position at all, and these functions treat it apart:

```pseudo | Reading and changing the marks of the place p.
mark(p):
    if p = 0: return 2
    return p and 3

withMark(p, m):
    if p = 0: return 0
    return (p and not 3) or m

withEdge(p, e):
    if p = 0:
        if e = 0: return 0
        p <- 2
    return (p and not 12) or e << 2
```

Changes of marks give a new position with the same base. Two more changes exist. `column1` packs the same line with column 1 and sets the mark to 1. `bogus` gives the place `00001001`, line 1 with the mark 1, whatever it was before. A loop that does nothing has the line of the loop everywhere, and a debugger that steps to the next line would wait for ever. The back end gives the jump of such a loop this wrong line, so that the line changes. It needs a base for it: a wrong line in no file would be taken for a real position later, and the compiler stops with an error.

## Bases

```layout 80 of=compiler/lib/internal/src/pos.gl:PosBase | A position base.
16 pos_ : where the base begins: a position in the form `Pos`
16 filename_ : the name of the file for messages
16 absFilename_ : its full name, for the tables of the program
8 line_
8 col_ : what the line and the column at `pos_` are said to be
8 inl : the number of the call, or -1
8 fileIndex_ : the number of the file, or -1 as long as the base is in no table
```

There are three kinds.

- **The base of a file.** Its line and its column are 1, `pos_` is line 1 and column 1 *of itself*, and `inl` is -1. The front end writes no others.
- **The base of a piece that comes from another file.** A generated file can say "from here on this is `scan.y`, line 100". `pos_` is where it says so, in the real file, and `line_` and `col_` are 100 and 1. The assembler makes one for each `#line`. The unit has room for them, but Gloss's front end has no such comment.
- **The base of a copied body.** It is a copy of one of the others, in which only `inl` differs. If the original is the base of a file, `pos_` of the copy refers to the copy.

A position with a base of the second kind has two lines: the real one, and the one that is said. All tables of the program get the one that is said.

```pseudo | The line and the column that the base b says of the place p. All numbers are without a sign.
relativeLine(b, p):
    if b is none or b.line = 0: return 0
    return b.line
        + (line(p) - line(b.pos))

relativeColumn(b, p):
    if b is none or b.col = 0: return 0
    if line(p) = line(b.pos):
        return b.col
            + (column(p) - column(b.pos))
    return column(p)
```

For the base of a file both give what is in the place.

## The table of bases

```pseudo | From a base to its number in the table, and back. At the start the table has one entry, for "no base", and there are no files.
index(b):
    if b is none: return 0
    if b is in the table:
        return its number
    n <- the number of entries
    append b to the table
    if no file has the name b.absFilename:
        append that name to the files
    b.fileIndex <- the number of the
        file with that name, from 0
    return n

base(i): return entry i of the table
```

The number of a base is set when it is asked for the first time, so it follows the order of reading. Two bases of one file have different numbers and the same `fileIndex`. The names of the files, in the order of their numbers, are written to the [[object file => 6.2]], and the line tables refer to them.

`XPos` has these operations. The words are those of the source.

- **Known** is a position with a base, or with a line other than 0. A position without a base can have marks and still be unknown.
- **`before`** compares the numbers of the bases, and then the places as numbers. So positions of two files are in the order in which the back end met the files, and not in the order of the names. Error messages of the back end come in this order.
- **`sameFile`** compares the numbers of the bases. For a copied body it says no, although the file is the same.

Two positions in the form `Pos` are compared by the names of their real files, and then by their places.

## Code that was copied

When a call is replaced by the body of the function, the lines of the body must still be those of the function: a debugger should show line 11 of `area`. But a traceback has to say that `area` was called from line 19 of `main`, though no call is left in the machine code. One position has to answer both.

The back end keeps a list of all calls that it has replaced, the **inlining tree**:

```layout 56 names=compiler/lib/internal/obj/inl.gl:InlinedCall | An entry of the inlining tree. The sizes are those of the types of its fields.
8 parent : the entry of the call that this one was copied through, or -1
8 pos : the position of the call, in the form `XPos`
8 Func : the function that was copied
16 name : its name without the package
4 parentPC : used in the tree of one function only, see [[5.16]]
? -
```

The body of a function is read from the unit again for each call that is replaced. While it is read, each base in it is exchanged:

```pseudo | Replacing a call at the position at by the body of f.
parent <- base(at.index).inl, or -1
          if at has no base
call <- the number of entries
append (parent, at, f) to the tree
copies <- an empty map
for each position in the body, as read:
    b <- its base
    if b is none: leave it as it is
    if b is not in copies:
        copies[b] <- a copy of b
                     with inl = call
    use copies[b] in place of b
```

So the same line of `area`, copied through two calls, has two bases, and the number of the base says through which call the code came. The body as it is read has no copied bases. If `area` had calls of its own, they are replaced one by one *after* they have been copied to `main`. Their positions have the new base by then, and `parent` comes out right without more work. A map for each call, and not one for all, is what makes the bases differ.

This is the running program: `area` is called on line 19 and copied. To make the chain longer, the table goes on as if line 11 called another function, `square`, on line 30.

{{check btypes-inlined}}
| What is made | Base | Place | Outermost | All |
| --- | --: | --- | --- | --- |
| `base file main.gl /src/main.gl` | | | | |
| `pos 1 19 12` | 1 | `000130c0` | `main.gl:19:12` | `main.gl:19:12` |
| `call -1 0 area` | | | | |
| `base inlined 1 0` | | | | |
| `pos 2 11 21` | 2 | `0000b150` | `main.gl:19:12` | `main.gl:19:12, main.gl:11:21` |
| `call 0 1 square` | | | | |
| `base inlined 1 1` | | | | |
| `pos 3 30 5` | 3 | `0001e050` | `main.gl:19:12` | `main.gl:19:12, main.gl:11:21, main.gl:30:5` |

`base` makes a base, `pos BASE LINE COLUMN` a position with it, and `call PARENT POSITION NAME` an entry of the tree. Bases count from 1, positions and calls from 0.

```pseudo | All positions of a piece of code, the outermost first, and the outermost alone.
all(p):
    list <- [p]
    c <- base(p.index).inl, or -1
    while c >= 0:
        put tree[c].pos in front of list
        c <- tree[c].parent
    return list

outermost(p) = the first of all(p)
innermost(p) = p
```

Who asks for which:

| Asked | By | Why |
| --- | --- | --- |
| outermost | error messages, and the notes of `-m` | the user looks at the function that is compiled |
| innermost | the listing of `-S`, the tables of files and lines | the machine code does what that line says |
| the number of the call | the table `pctoinline`, from which the runtime makes the frames of a traceback; the debug information; the shared code for a failed check, which is shared only within one base | they have to tell apart two copies of one line |

{{dump inline inlining call to | area | What `-m` says of the running program: the position of a call, and the function that took its place.}}

## Printing

```pseudo | A position as text. Error messages ask for the column, and for the original only with the compiler's flag -L.
write(name, line, col):
    write name, ":", line
    if withColumn and 0 < col < 255:
        write ":", col

print(p):
    b <- base(p.index)
    if b is none and line(p) = 0:
        write "<unknown line number>"
        return
    f <- the base of b.pos
    if b is f, or both are none:
        write(b.filename,
              line(p), column(p))
        return
    write(b.filename, relativeLine(b, p),
          relativeColumn(b, p))
    if original:
        write "["
        write(f.filename,
              line(p), column(p))
        write "]"
```

The listing at the top has no columns: `-S` asks for none, and it asks for the original.

## What it costs, and what can wait

A node and a value spend 8 bytes on their position. The table has an entry for each file and one for each file and call that was replaced. A `Pos` in their place would cost 16 bytes, and the collector would have to look into every one of them, since it holds an address.

A line needs 20 bits because generated files are long. Four bits more for the marks would leave no room for useful columns, and that is why the edge of the prologue sits here and not in the instruction: the source calls that an open question.

A first version needs the place without its marks, the base of a file, and the table. Always give the marks as 0. Without inlining there is no tree, and `outermost(p)` is `p`. Then nothing that a program does is different, and a debugger stops too often.

## Testing your own

Compile the same file with your back end and with the released one, and compare the positions in the listing:

```text
gloss build -a -o prog -gcflags=-S main.gl
```

Make the hard cases yourself: a file with 1,048,570 empty lines before a function, a statement at column 300, a function that is copied through two others, and the same function called twice on one line. `gloss build -a -o prog -gcflags=-d=pctab=pctoinline main.gl` prints the tree of each function with the outermost position of each call. The tables on this page are checked by a program that asks the compiler's own functions, and a second one, written from the pseudocode, gives the same answers for positions, bases and calls made at random.
