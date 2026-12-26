title: Finding the place that breaks
tab: Choosing by hash
chapter: 3.11
place: 3
need: Optional. A compiler works without any of this page. Whoever changes an optimization will want the first part.
search: Three aids of the Gloss compiler for those who work on it - choosing the functions or lines where an optimization is applied by a hash, to find the one that it breaks, with the hash, the pattern and the lines that are printed; the times of the phases; and the log of optimizations in JSON.

{{dump backend hash vy in running/backendhash.gl | backendhash.gl:3:40 | What the compiler prints with `-d=fmahash=vy`: each place where a product and a sum become one instruction, with a hash.}}

An optimization is wrong, and a program of a million lines crashes. Somewhere among ten thousand uses of the optimization is the one that breaks it. Nobody reads ten thousand uses. But one can be found with some fourteen tries, if the optimization can be applied to half of the places, and then to a half of that half.

For this each place needs a number that stays the same from one run to the next, and the numbers should be spread evenly. A hash of its name is such a number. Its last bit cuts the places into two halves, and each further bit cuts again.

## What can be chosen

{{check backend-hashes}}
| Setting | The hash is of | It chooses where |
| --- | --- | --- |
| `fmahash` | a place | a product and a sum become one instruction, which rounds once and not twice |
| `converthash` | a place, or a place and `U` | a number of floating point becomes an integer in the way that is the same on all machines. Without the setting nowhere |
| `mergelocalshash` | a place and `mergelocals` | a variable may share its slot |
| `literalallochash` | a place | a literal gets the cheaper sort of allocation |
| `variablemakehash` | a place | a list of unknown length begins on the stack |
| `loopvarhash` | the innermost place only | a loop has a new variable for each turn |
| `pgohash` | a place, and `inline` or `devirt` | a profile decides |
| `gossahash` | a function | whatever its author has put under it: today the pass that [[goes past branches => 4.25]] |

To put another optimization under a hash, ask `matchPos` or `matchPkgFunc` where it is applied, and leave it out if the answer is no.

## The hash

It is FNV-1a with 64 bits. All sums and products are cut to 64 bits.

```pseudo | The hash of a row of bytes, going on from `h`.
for each byte c:
    h <- h xor c
    h <- h * 1099511628211
```

It begins with 14695981039346656037. A text gives its bytes. A number gives eight bytes, the lowest first.

- **Of a function**: the bytes of the package's path, and then those of the function's name, with nothing between them.
- **Of a place**: a place is a line and a column, but code that has been inlined has several, that of the outermost call first.

```pseudo | The hash of a place.
h <- 14695981039346656037
for each position, the outermost first:
    n <- h
    h <- 14695981039346656037
    go on with n, as eight bytes
    go on with the name of the file
    go on with the line, as eight bytes
    go on with the column, as eight bytes
```

- **Of a place and a word**: the hash begins anew, goes on with the hash of the place as eight bytes, and then with the word.
- **Of the innermost place only**: it begins anew, and goes on with the file, the line and the column of the last position.

The name of the file is the one that `-trimpath` left. So the numbers are the same on another computer, and are not after the file has moved.

## The pattern

{{check backend-patterns}}
| Pattern | For hashes that end in | The place is |
| --- | --- | --- |
| `y` | `0` `1` | done, printed |
| `n` | `0` `1` | not done, printed |
| `01` | `01` | done, printed |
| `01` | `11` | not done, silent |
| `01+10` | `001` `110` | done, printed |
| `01+10-1001` | `1001` | not done, silent |
| `-01` | `01` | not done, silent |
| `-01` | `11` | done, printed |
| `!01` | `01` | not done, printed |
| `!01` | `11` | done, silent |
| `x3f` | `00111111` | done, printed |
| `qn` | `0` | not done, silent |

```text
pattern = [ "q" ] { "v" } { "!" } ( "n" | set )
set     = [ "+" | "-" ] term { "+" term } { "-" term }
term    = "y" | digit of 0 and 1 { digit }
        | "x" hexadecimal digit { digit }
```

A **term** stands for the hashes that end in its digits, and `y` for all. `+` adds the hashes of a term, `-` takes them away. A `-` at the beginning takes them away from all hashes. No `+` may follow a `-`. A term has 64 bits at most. (The compiler does not refuse all that is left out here: it takes `0y`, which means nothing.)

```pseudo | Whether a hash is in the set. A term has a mask, as many ones as it has bits, and the bits.
in <- no
for each term, from the first:
    if hash and mask is bits:
        in <- yes for "+" and for the
                first term, no for "-"
```

The letters before the set:

- `!` turns the answer round: what is in the set is *not* done, and all else is. Two of them take each other back. This is for a program that fails only if the optimization is missing somewhere.
- `n` is `!y`.
- `v` prints words. Without it only the hash is printed, which is quicker: a place has to be looked up and formatted.
- `q` prints nothing, unless a `v` follows.

A place is **done** if it is in the set and there is no `!`, or if it is not in the set and there is one. It is **printed** if it is in the set. So the printed places are always those that the pattern is about.

What does not fit the form is a fault of the compiler, by its own words: "internal compiler error: fmahash: invalid pattern syntax: 2". An older form with `/` between several terms is read too, and is left from the program that searched before.

## The lines

{{dump backend hash n in running/backendhash.gl | [DISABLED] | The same places with `n`: nothing is done, and there is no `v`.}}

For each place that is printed there are two lines:

```text
WORDS [bisect-match 0x0123456789abcdef]
NAME triggered WORDS BITS
```

`WORDS` is the name of the function with its path, or the positions as `FILE:LINE:COLUMN` with `; ` between them, and ` (WORD)` behind them if there is a word. Without `v` it is empty. If the place is not done, ` [DISABLED]` follows. Blanks at both ends of `WORDS` are taken off, and the blank after it stays, so a line may begin with one. `BITS` is the hash in binary, without the zeros in front, and only the last 24 digits.

They go to the standard output, or to the end of the file that `GSHS_LOGFILE` names. The first line is for a program that searches by itself, the second for a person.

## The search

```pseudo | Finding one place. To test s is to build with NAMEhash=s and to run the program.
s <- empty
repeat:
    if the test of "0" and s fails:
        s <- "0" and s
    else if the test of "1" and s fails:
        s <- "1" and s
    else:
        two places are needed; stop
    if only one place was printed: end
build once more with "v" and s
```

If the test with `n` fails too, the optimization is not at fault. If the test with `y` does not fail, there is nothing to find. Both are tried first. The digits are added in front, because the pattern is about the end of the hash.

When two places have to come together to break the program, neither half fails. Then one half is kept whole, `+`, while the other is cut further, and the other way round.

The build command keeps packages by their flags, so each try compiles what has never been compiled with this setting: all packages, if it is given to all.

## Times

`-bench=FILE` appends three lines and a table to a file:

```text
commit: VERSION
goos: SYSTEM
goarch: MACHINE
```

{{dump backend times | subtotal | The table for the running program.}}

The system and the machine are those that the compiler runs on. The names of the parts are [on an earlier page](steps.md#the-parts-by-the-clock). The table is made from a list of stamps: a name, a time, and whether it is the start of a part or the end of one. All starts in the source give two words, `fe` and `unit`, which are joined by a colon.

```pseudo | The lines of the table. `group` is a text and `n` a number; a line has a label, a time in nanoseconds, and counts.
total <- time of the last stamp less that
        of the first
n <- 0; sum <- 0; group <- empty
for each two stamps a, b that follow each
        other:
    if a is a start:
        label <- that of a, and if b is an
                end with a name, ":" and
                that
    else if b is an end:
        label <- that of b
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
    a line with label and the time
close the group
if lost is not 0: a line "unaccounted"
a line "total"
```

To **close the group** is to write a line, if `n` is more than 1, with the label `group` and `subtotal`. `fe:init` and `fe:loadsys` have `fe:` in common, so the label is `fe:subtotal`. The comparison is by letters: `fe:unit` and `fe:unknown` alone would make `fe:unsubtotal`.

A line has these cells, one behind the other without a blank between them:

| Cell | As in |
| --- | --- |
| `BenchmarkCompile:`, the path of the package, `:` and the label | `BenchmarkCompile:main:be:dumpobj` |
| `    1` | |
| the time, with four blanks before it and ` ns/op` behind | `    467458 ns/op` |
| the part of the total with two digits, with four blanks before it and ` %` behind | `    4.36 %` |
| for each count: four blanks and the count, a blank and its word | `    5` ` funcs` |
| and four blanks and the count for a second, rounded, a blank and the word with `/s` | `    2820` ` funcs/s` |

Every column is made as wide as its widest cell. A column is set to the right if its cell in the first line that has one begins with a digit, `.`, `-` or `+` after its blanks. A table of this form is what programs that compare benchmarks read.

## The log of optimizations

`-m` prints for a person. `-json=0,DIRECTORY` writes the same facts for an editor: which function was inlined and which was not and why, what goes to the heap, which checks of an index or for `nil` remain.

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

1. While the compiler works, each fact is put on a list, under a lock: the position, a code such as `escape`, and a message.
2. At the end the list is sorted by the outermost position: the name of the file, the line, the column. Facts with the same position stay in the order in which they came.
3. For each file there is a line of JSON that says what it is about, and then a line for each fact, in the form in which language servers send a [[diagnostic]].
4. If the code was inlined, `relatedInformation` has the other positions, from the second outermost on, with the message `inlineLoc`. For escapes the steps that lead to the heap follow, each with the positions of its own.

Two things in it are wrong. Lines and columns count from 1, where the form says from 0. And `.go` is taken off the end of a file's name before `.json` is put there, but `.gl` is not.

## How to test your own

- **The hash.** `-d=fmahash=vy` prints the hashes of three places of the program in the figure. Give yours the same positions.
- **The pattern.** Take one of the hashes, and patterns made of its last digits. The check of the site does so with fourteen patterns.
- **The times.** They are never the same twice, but the table is determined by them: read the times of a file, lay the table out again, and compare it with the file.
