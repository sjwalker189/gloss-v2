title: Times and the log of optimizations
tab: The compiler's reports
chapter: 3.11
place: 4
need: Optional. Nothing else depends on it.
search: Two files that the back end of the Gloss compiler writes about its own work - the times of its parts with -bench, line by line and cell by cell, and the log of what was optimized and what was not with -json, in the form of a language server's diagnostics.

{{dump backend times | subtotal | What `-bench` writes for the running program, below three lines about the compiler.}}

Is your compiler slow, and where? A program that measures it from outside sees one number. The flags `-m` and `-S` say what the compiler did, but to a person, in words that change. So there are two files for programs: the times of the parts, and what was optimized.

## The parts

`-bench=FILE` makes the compiler append a line for each part. The clock is stopped nowhere, so a part goes on to the start of the next, and has more than its name says.

{{check backend-timed}}
| Name | From, up to the next |
| --- | --- |
| `fe:init` | the start of the back end |
| `fe:loadsys` | declaring the runtime's functions |
| `fe:unit` | reading the unit and the packages |
| `fe:pgo-load-profile` | the profile, if there is one |
| `fe:devirtualize-and-inline` | inlining, and all up to the wrappers of `genABIWrappers` and `deadlocals` |
| `fe:escapes` | escape analysis, and the lists on the stack |
| `fe:subtotal` | the sum |
| `be:compilefuncs` | the loop: walking and compiling |
| `be:dumpobj` | the data that comes last, the numbers and the archive |
| `be:subtotal` | the sum |
| `total` | |

`fe` and `be` stand for front end and back end, from the time when both were one. The lexer, the parser and the checker are in none of these, because they are done before the clock starts.

## Times

`-bench=FILE` appends three lines and a table to the file:

```text
commit: VERSION
goos: SYSTEM
goarch: MACHINE
```

The system and the machine are those that the compiler runs on. The table is made from a list of stamps: a name, a time, and whether it is the start of a part or the end of one. All starts in the source give two words, `fe` and `unit`, which are joined by a colon. A stamp may have counts, a number and a word, such as `5` and `funcs`. A count that is noted belongs to the last stamp so far, or to the first one if there is none yet. The compiler notes one, the number of functions.

```pseudo | The lines of the table. `group` is a text and `n` a number; a line has a label, a time in nanoseconds, and counts.
total <- time of the last stamp less that
        of the first
n <- 0; sum <- 0; group <- empty
lost <- 0
for each two stamps a, b that follow each
        other:
    if a is a start:
        label <- that of a, and if b is an
                end with a name, ":" and
                that
        counts <- those of a; but if b is
                an end that has counts,
                only those of b
    else if b is an end:
        label, counts <- those of b
    else:
        lost <- lost + the time between;
                go on with the next
    if label is empty: go on with the next
    c <- what group and label have in
            common at the beginning
    if n is 1 and c is not empty, or n is
            more than 1 and c is group:
        group <- c; n <- n + 1
        add the time to sum
    else:
        close the group
        group <- label; n <- 1
        sum <- the time
    a line with label, the time and
            the counts
close the group
if lost is not 0: a line "unaccounted"
a line "total"
```

The lines `subtotal`, `unaccounted` and `total` have no counts. To **close the group** is to write a line, if `n` is more than 1, with the label `group` and `subtotal`. `fe:init` and `fe:loadsys` have `fe:` in common, so the label is `fe:subtotal`. The comparison is by letters: `fe:unit` and `fe:unknown` alone would make `fe:unsubtotal`.

A line has these cells, one behind the other without a blank between them:

| Cell | As in |
| --- | --- |
| `BenchmarkCompile:`, the path of the package, `:` and the label | `BenchmarkCompile:main:be:dumpobj` |
| `    1` | |
| the time, with four blanks before it and ` ns/op` behind | `    467458 ns/op` |
| the part of the total with two digits, with four blanks before it and ` %` behind | `    4.36 %` |
| for each count: four blanks and the count, a blank and its word | `    5` ` funcs` |
| and four blanks and the count for a second, rounded, a blank and the word with `/s` | `    2820` ` funcs/s` |

The count for a second is the count divided by the time in seconds, plus 0.5, without what stands behind the dot. For a time of 0 it is 9223372036854775807, or 0 if the count is 0 too. If the total is 0, each part of it is `NaN %`. With a single stamp there is only the line `total`, and without a stamp no line.

Every column is made as wide as its widest cell, the last one too, so a line may end in blanks. A column is set to the right if its cell in the first line that has one begins with a digit, `.`, `-` or `+` after its blanks. A table of this form is what programs that compare benchmarks read.

## The log of optimizations

`-m` prints for a person. `-json=0,DIRECTORY` writes the same facts for an editor: which functions can be inlined, which functions and calls cannot be and why, what goes to the heap, which checks of an index or for `nil` remain. That a call was inlined it does not say.

```run
gloss build -o /dev/null "-gcflags=-json=0,$PWD/log" main.gl
sed -e "s|$PWD|DIR|" -e 's/"gc_version":"[^"]*"/"gc_version":"V"/' \
  -e 's/"goos":"[^"]*","goarch":"[^"]*"/"goos":"S","goarch":"M"/' \
  log/main/main.gl.json | head -3
```

```output
{"version":0,"package":"main","goos":"S","goarch":"M","gc_version":"V","file":"DIR/main.gl"}
{"range":{"start":{"line":9,"character":4},"end":{"line":9,"character":4}},"severity":3,"code":"canInlineFunction","source":"go compiler","message":"cost: 48"}
{"range":{"start":{"line":16,"character":4},"end":{"line":16,"character":4}},"severity":3,"code":"cannotInlineFunction","source":"go compiler","message":"function too complex: cost 203 exceeds budget 80"}
```

The value is a version, which has to be 0, a comma, and a directory: an absolute path, or `file://` and one. In it is a directory for each package and in that a file for each source file that there is something to say of, both with the characters escaped that a part of a URL cannot have. A name of a file gets `.json`.

1. While the compiler works, each fact is put on a list, under a lock: a position, a code, a message, and in rare cases a second position where the fact ends.
2. At the end the list is sorted by the outermost position: the name of the file, the line, the column. Facts with the same position stay in the order in which they came.
3. For each file there is a line of JSON that says what it is about, and then a line for each fact, in the form in which language servers send a [[diagnostic]].
4. If the code was inlined, `relatedInformation` has the other positions, from the second outermost on, with the message `inlineLoc`. For escapes the steps that lead to the heap follow, each with the positions of its own.

These are the codes. The message is empty where the table has none.

| Code | It says | Message |
| --- | --- | --- |
| `canInlineFunction` | calls of the function can be replaced by its body | `cost: 48` |
| `cannotInlineFunction` | they cannot | the reason |
| `cannotInlineCall` | this call is not replaced | the function, or the reason |
| `escape`, `escapes` | a variable or a literal goes to the heap | what it is, or nothing |
| `leak` | a parameter can be reached from outside after the call | the parameter |
| `isInBounds`, `isSliceInBounds` | the check of an index remains, or of the bounds of a piece | |
| `nilcheck` | a check for `nil` remains | |
| `copy` | something large is copied | `N bytes` |
| `iteration-variable-to-heap`, `iteration-variable-to-stack`, `loop-modified-...` | what became of a loop's variable | the variable, or nothing |

A line for a fact has `range`, `severity`, which is always 3, `code`, `source`, `message` and `relatedInformation`, in this order. The last is left out if it is empty. An element of it has `location`, with `uri` and `range`, and `message`; for a step of an escape that is `escflow: ` and what flows where.

Two things in it are wrong. Lines and columns count from 1, where the form says from 0. And `.go` is taken off the end of a file's name before `.json` is put there, but `.gl` is not.

## How to test your own

The times are never the same twice, but the table is determined by them. Read the times of a file, lay the table out again, and compare it with the file. The check of the site does so. In what the compiler writes, each stamp but the last is a start, so what the steps do with ends in the middle was tested apart, with stamps made by chance.

For the log, `gloss build` with `-gcflags=-json=0,DIRECTORY`, as above, gives a file to compare with.
