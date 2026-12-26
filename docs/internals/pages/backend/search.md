title: Finding the place that breaks
tab: Choosing by hash
chapter: 3.11
place: 3
need: Optional. A compiler works without any of this page. Whoever changes an optimization will want it.
search: How to find the one place that a wrong optimization of the Gloss compiler breaks - choosing the functions or lines where it is applied by a hash, with the settings that do so, the hash to the bit, the pattern, the lines that are printed, and the search.

{{dump backend hash vy in running/backendhash.gl | backendhash.gl:3:40 | What the compiler prints with `-d=fmahash=vy`: each place where a product and a sum become one instruction, with a hash.}}

An optimization is wrong, and a program of a million lines crashes. Somewhere among ten thousand uses of the optimization is the one that breaks it. Nobody reads ten thousand uses. But one can be found with some fourteen tries, if the optimization can be applied to half of the places, and then to a half of that half.

For this each place needs a number that stays the same from one run to the next, and the numbers should be spread evenly. A hash of its name is such a number. Its last bit cuts the places into two halves, and each further bit cuts again.

## What can be chosen

{{check backend-hashes}}
| Setting | Its lines say | The hash is of | It chooses where |
| --- | --- | --- | --- |
| `fmahash` | `fmahash` | a place | a product and a sum become one instruction, which rounds once and not twice |
| `converthash` | `converthash` | a place, or a place and `U` | a number of floating point becomes an integer in the way that is the same on all machines. Without the setting nowhere |
| `mergelocalshash` | `mergelocals` | a place and `mergelocals` | a variable may share its slot |
| `literalallochash` | `literalalloc` | a place | a literal gets the cheaper sort of allocation |
| `variablemakehash` | `variablemake` | a place | a list of unknown length begins on the stack |
| `loopvarhash` | `loopvarhash` | the innermost place only, or with `IL` before the pattern a place | a loop has a new variable for each turn |
| `pgohash` | `pgohash` | a place, and `inline` or `devirt` | a profile decides |
| `gossahash` | `gossahash` | a function | whatever its author has put under it: today the pass that [[goes past branches => 4.25]] |

The second column is the name that the compiler prints, in [the lines](#the-lines) for each place and in the message about a wrong pattern. An empty value is the same as no setting.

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
set     = [ "+" ] term { "+" term } { "-" term }
        | "-" term { "-" term }
term    = "y" | digit of 0 and 1 { digit }
        | "x" hexadecimal digit { digit }
```

A **term** stands for the hashes that end in its digits, and `y` for all. `+` adds the hashes of a term, `-` takes them away. A `-` at the beginning takes them away from all hashes. No `+` may follow a `-`, not even after a `-` at the beginning: `-1+0` is refused. A term has 64 bits at most, so 16 hexadecimal digits. (The compiler does not refuse all that is left out here: it takes `0y`, which means nothing.)

```pseudo | Whether a hash is in the set. A term has a mask, as many ones as it has bits, and the bits.
in <- yes if the set begins with "-",
        else no
for each term, from the first:
    if hash and mask is bits:
        in <- no if a "-" stands before
                the term, else yes
```

The letters before the set:

- `!` turns the answer round: what is in the set is *not* done, and all else is. Two of them take each other back. This is for a program that fails only if the optimization is missing somewhere.
- `n` is `!y`.
- `v` prints words. Without it only the hash is printed, which is quicker: a place has to be looked up and formatted.
- `q` prints nothing, unless a `v` follows.

A place is **done** if it is in the set and there is no `!`, or if it is not in the set and there is one. It is **printed** if it is in the set. So the printed places are always those that the pattern is about.

What does not fit the form is a fault of the compiler, by its own words, with [the status 3](messages.md#the-ways-to-stop):

| What is wrong | The line |
| --- | --- |
| a `+` after a `-` | `<unknown line number>: internal compiler error: NAME: invalid pattern syntax (+ after -): PATTERN (please report)` |
| more than 64 bits | the same with `pattern bits too long: PATTERN` |
| all else | the same with `invalid pattern syntax: PATTERN` |

**An older form** has a `/` in it. It is left from the program that searched before, and you do not need it. It is terms of 0 and 1 with a `/` between two of them, without letters. Those at the beginning that have a `-` before them come first: a hash that ends in one of these is not done, and nothing is printed. A hash that ends in one of the others is done and printed, always with its words. The first that fits counts, and the lines name it: `NAME` for the first of these terms, `NAME0` for the second, `NAME1` for the third. So `01/10` prints `fmahash triggered` for the one and `fmahash0 triggered` for the other. If nothing stands behind the last `/` but terms with a `-` before it, all other hashes are done.

## The lines

{{dump backend hash n in running/backendhash.gl | [DISABLED] | The same places with `n`: nothing is done, and there is no `v`.}}

For each place that is printed there are two lines:

```text
WORDS [bisect-match 0x0123456789abcdef]
NAME triggered WORDS BITS
```

`NAME` is [the second column](#what-can-be-chosen) of the settings. `WORDS` is the path of the package, a dot and the name of the function, or the positions as `FILE:LINE:COLUMN` with `; ` between them, and ` (WORD)` behind them if there is a word. For `loopvarhash` a `: ` and a description of the variable follow. Without `v` it is empty. If the place is not done, ` [DISABLED]` follows. Blanks at both ends of `WORDS` are taken off, and the blank after it stays, so a line may begin with one. `BITS` is the hash in binary, without the zeros in front, and only the last 24 digits.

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

## How to test your own

- **The hash.** `-d=fmahash=vy` prints the hashes of three places of the program in the figure. Give yours the same positions.
- **The pattern.** Take one of the hashes, and patterns made of its last digits. The check of the site does so with fourteen patterns, and with four that are refused.
