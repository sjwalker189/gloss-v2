title: The front end in one page
tab: The front end
chapter: 1.1
need: Required. The checks of the command line are for exactness: a compiler that only your own build command calls needs few of them.
search: What the Gloss compiler does from its arguments to the unit that it hands to its back end. It gives the order of the steps, how the command line and response files are read, what is printed and with which status the program ends, where the unit is written, and what happens when the front end itself is wrong.

```run | The running program, compiled and linked by hand. `$T` is the directory of the tools.
gloss list -deps -export \
  -f '{{if .Export}}packagefile {{.ImportPath}}={{.Export}}{{end}}' \
  main.gl >importcfg
"$T/glossc" -p main -importcfg importcfg -pack -o main.a main.gl
"$T/glosslink" -importcfg importcfg -o prog main.a
./prog
```

```output
total 15.14
```

`gloss build` runs `glossc` once for each package. The compiler gets the source files of one package and the compiled forms of all that they import, and writes one file, the [[archive]]. It never looks for a source file or a package by itself: everything it reads is named on its command line, or in a file that is named there.

`glossc` is one program with two halves. The **front end** knows Gloss: it reads the files, finds what is wrong with them, and writes what it knows of a correct package to a file, the [[unit]]. The **back end** knows machines. It reads the unit and makes instructions. It never sees the source.

```graph right | The way through the compiler. Parts 1 and 2 are the first three boxes, and part 3 begins at the fourth.
args -> parse
parse -> check
check -> write
write -> back
back -> out
args : arguments
parse : parse / trees
check : check / types
*write : write / the unit
back : back end
out : archive
```

This page is about what holds the first four boxes together: which words of the command line are for the front end, in which order things happen, what is printed, and how the program ends. The boxes themselves have chapters of their own. Here a sentence for each is enough:

- [[Parsing => 1.4]] turns the text of a file into a tree. It always succeeds. What is wrong with the syntax is in a list beside the tree.
- [[Checking => 2.6]] takes the trees of all files at once, and returns three things: the package, tables of what it found out, and a list of diagnostics.
- [[Writing the unit => 3.5]] turns the first two into bytes.

## What the front end reads of the command line

The command line is for the back end, whose [flags](../ref/flags.md#the-compiler) are many. The front end reads the same words before it, with a small loop that knows seven things.

| Word | What the front end does with it |
| --- | --- |
| `-p PATH` | the import path of the package. A program is `main` |
| `-importcfg FILE` | [where the compiled packages are](#where-the-imports-are) |
| `-trimpath LIST` | [how the names of files are changed](#the-names-of-files-in-the-unit) in the unit |
| `-d LIST` | a list, split at `,`. The front end looks for `syncframes=N` or `syncframes:N` in it, which puts [marks into the unit](../pkgbits/writing.md#sync-markers), and passes over the rest |
| `-dependency` | the package is of a project that the one being built depends on, so [some warnings](#what-is-printed) are left out |
| `-glossunit FILE` | somebody has written the unit already. The front end does nothing at all, and [the back end reads that one](#how-to-test-your-own) |
| a word that ends in `.gl` or `.go` and does not begin with `-` | a source file. One in `.go` is refused, with a message of its own |

Every other word is passed over. The loop does not know which other flags have a value, and this can be seen: in `-o out.gl ok.gl` it takes `out.gl` for a source file. For the four flags with a value it does know, so in `-trimpath x.gl` the second word is no file.

```pseudo | Reading the words. args is the list after the program's name, with the response files put in. cut takes a text apart at the first place of another.
path, cfg <- "", ""
dependency <- no
files <- an empty list
i <- 0
while i < length of args:
    a <- args[i]
    i <- i + 1
    rest <- a without a '-' at its start,
            and without a second one
    if rest has a '=':
        name, value <- cut rest at '='
    else:
        name <- rest
        value <- absent
    if a begins with '-', and name is
            glossunit:
        go to the back end
    if a begins with '-', and name is p,
            importcfg, trimpath or d, and
            (value is there, or
            i < length of args):
        if value is absent:
            value <- args[i]
            i <- i + 1
        keep value as what name says
    else if a begins with '-', and name is
            dependency:
        dependency <- value is absent, or
                is a yes of the back end
    else if a does not begin with '-', and
            ends in ".gl" or ".go":
        append a to files
```

A yes of the back end is `1`, `t`, `T`, `TRUE`, `true` or `True`, [as for any switch](../backend/flags.md#one-struct-for-all-flags). A flag that comes twice counts with its last value. A value may begin with `-`. A value may be empty, as in `-p=`, and is then as good as none. If one of the four is the last word and has no value, it is passed over here, and the back end reports it later.

**Files come last.** The loop finds a flag after a file, and the back end does not: it stops at the first word that is no flag, and takes the rest for files. So `glossc ok.gl -p p -importcfg importcfg` is checked as the package `p`, and then the back end refuses the word `-p` in the list of files. It does so with every word there that begins with `-` or does not end in `.gl`.

### Response files

A word `@FILE` stands for the words in a file, a **response file**. Those words may be of this form again. This is done before the loop above, over all words, those that are the value of a flag too. If the file cannot be read, the compiler [says why](#files-that-cannot-be-read) and ends with the status 1. The name of the file is taken as it stands, from the directory in which the compiler was started, also for a name that stands in another response file. A file that names itself, or names one that names it, would never end. So the names of the files that are being read are kept, and if one comes again among its own words, the message is `@FILE: the file names itself among its arguments`, with the status 1.

The text of the file is split at spaces, tabs, line feeds and carriage returns, unless they are quoted.

```pseudo | Splitting the text of a response file. begun says whether a word has begun. Two quotes with nothing between them are an empty word. A line end is a line feed, or a carriage return and a line feed.
word <- empty
begun <- no
quote <- none
for each byte c, from the first:
    if quote is ':
        if c is ':  quote <- none
        else:       add c to word
    else if quote is ":
        if c is ":  quote <- none
        else if c is \ and one of \ " $ `
                follows:
            add that one, and step over it
        else if c is \ and a line end
                follows:
            step over the line end
        else:       add c to word
    else if c is a space, tab, line feed
            or carriage return:
        if begun:
            word is finished
            word <- empty
            begun <- no
    else if c is ' or ":
        quote <- c
        begun <- yes
    else if c is \ :
        if a line end follows:
            step over it
        else if any byte follows:
            add it, and step over it
            begun <- yes
    else:
        add c to word
        begun <- yes
if begun:
    word is finished
```

A quote that is not closed ends with the file, and its word counts. A `\` as the last byte of the file, outside of quotes, is dropped.

{{check tree-words}}
| The file has the bytes | Words |
| --- | --- |
| `a.gl 'b c.gl'` | `a.gl`, `b c.gl` |
| `a.gl\n\nb.gl` | `a.gl`, `b.gl` |
| `a" b"' c'.gl` | `a b c.gl` |
| `"a\"b\q.gl"` | `a"b\q.gl` |
| `'a\"b.gl'` | `a\"b.gl` |
| `a\ b.gl` | `a b.gl` |
| `a\q.gl` | `aq.gl` |
| `a.gl "b.gl` | `a.gl`, `b.gl` |

The build command makes no such file. It matters to other build systems, on whose machines a command line may be too long.

## The steps

```pseudo | The front end, from the arguments to the back end. To stop with N is to end the program with the status N.
if the first word is "parse":
    only parse; see below
args <- the words, response files put in
read the words, as above
if files is empty:
    go to the back end
if path is empty:
    print "glossc: give the import path
        of the package, -p main for a
        program"
    stop with 2
if a name in files does not end in ".gl":
    print "NAME: not a Gloss file (Gloss
        compiles .gl files)", for the
        first such
    stop with 2
for each name in files, in their order:
    text <- the bytes of the file
    if it cannot be read:
        print "NAME: " and why not
        stop with 2
    parse text     -- never fails
read the import configuration cfg
if it cannot be read, or has a wrong line:
    print "compile: " and what is wrong
    stop with 1
if GLOSS_ICE_TEST is set and not empty,
        and not "worker":
    panic; see below
check all files as the package path
print the diagnostics, in their order
if one of them is an error:
    stop with 2
write the unit
put -glossunit and the unit's name
    in front of args
go to the back end
```

What is printed here goes to the standard error, each message with a line feed after it, and the messages above are one line each. The back end is different: its messages about a package go to the standard output, those about the command line to the standard error.

Some of the order can be seen from outside, and a build that reads the messages relies on it.

- **No files is no error of the front end.** `glossc -V` has none, and is a question to the back end. `glossc` alone gets the list of flags from it.
- **A file that cannot be read hides the mistakes in all others.** All files are read before one message about their contents is printed.
- **An error of syntax does not stop the checker.** The trees go to it as they are, with the parser's errors, and it reports both sorts in one list. So one run shows a missing `;` and a wrong type in another function.
- **An error stops before the unit.** The back end never gets a package that is wrong, and has no message for a mistake in a program but a few about its own limits.

The last point is what makes the halves separate. If the back end had to be ready for a wrong program, each of its steps would have to be.

### Files that cannot be read

The words of the message are not the same for all files, because two libraries are at work.

{{check tree-unread}}
| What is wrong | For a source file | For a response file |
| --- | --- | --- |
| it is not there | `FILE: not found` | `open FILE: no such file or directory` |
| it is a directory | `FILE: is a directory` | `read FILE: is a directory` |
| a part of its path is a file | `FILE: not a directory` | `open FILE: not a directory` |
| it may not be read | `FILE: permission denied (reading)` | `open FILE: permission denied` |

For the import configuration the words of the right column follow `compile: -importcfg: `, and the status is 1. If a compiled package that it names cannot be opened, the message for the `import` has the words of the middle column.

## Where the imports are

The file of `-importcfg` has a line for each package that the source may need, those that are imported only by imports among them.

```text
packagefile gloss/std/fmt=/home/ada/.cache/gloss-build/2d/2db7…-d
importmap old/path=new/path
```

```pseudo | Reading the import configuration. Both maps are empty at the start.
for each line, split at line feeds:
    take the white space off both its ends
    if it is empty or begins with '#':
        go on with the next line
    cut it at its first space into
            verb and rest
    take the white space off both ends of
            rest
    if verb is none of the two below:
        stop: unknown directive
    cut rest at its first '=' into
            name and value
    if there is none, or name or value
            is empty:
        stop: invalid, and its syntax
    if verb is "packagefile":
        packagefile[name] <- value
    if verb is "importmap":
        importmap[name] <- value
```

White space is that of Unicode, so a no-break space goes too. Spaces beside the `=` belong to the name and to the value. If a name comes twice, the later line counts. A wrong line ends the compiler with the status 1, after the source files have been read and before they are checked.

The back end reads the same file again when its turn comes, with the same procedure.

{{check tree-configs}}
| The first line of a file `cfg` | What the compiler says of a right package |
| --- | --- |
| `# made by hand` | nothing |
| `importmap   old/path=new/path` | nothing |
| `packagefile x` | `compile: cfg:1: invalid packagefile: syntax is "packagefile path=filename"` |
| `importmap =y` | `compile: cfg:1: invalid importmap: syntax is "importmap old=new"` |
| `module x=y` | `compile: cfg:1: unknown directive "module"` |

```pseudo | Finding the compiled package for an import path.
real <- importpath
if packagefile has no line for importpath,
        and importmap has one:
    real <- what importmap gives
if packagefile has no line for real:
    fail with: can't find export data
        for "importpath"
open the file that packagefile names
```

An `importmap` is followed once: what it gives is not looked up in it again. In the message the path that was asked for, not what the map made of it, is between quotes, and written as [a text in the dump of a tree](tree.md#the-dump). This is seen only if a path has such characters as `"`, which no `import` of today's Gloss can write.

A failure is no end of the program. It is the checker that asks, when it comes to the `import`, and it reports what it was told, at that place. The [[prelude]] is imported without being written anywhere, so its message has no place, and begins with `-` in the place of one:

```run fails | A package that is checked without an import configuration.
printf 'package p;\n\npub fn two() int { 2 }\n' >ok.gl
"$T/glossc" -p p -o p.a ok.gl 2>&1
```

```output
-: can't import the prelude: can't find export data for "gloss/prelude"
```

## What is printed

The checker returns a finished list. The front end prints a line for each entry:

- `FILE:LINE:COLUMN: TEXT` for an error, and `FILE:LINE:COLUMN: warning: TEXT` for a warning. `FILE` is the name as it was given on the command line. Lines and columns count from 1, and columns count bytes.
- An entry without a place, for the whole package, has `-` in place of `FILE:LINE:COLUMN`. Its file counts as the empty name, so it comes first.
- `TEXT` is one line. If it has a line feed in it, because it quotes a piece of source, each run of white space in it becomes one space.
- The list is sorted by the name of the file, byte by byte, then by line, then by column. Entries of one place stay in the order in which they were found, so the sort has to be a stable one. The order of the files on the command line has no influence: `./use.gl` comes before `bad.gl`, because `.` is less than `b`.
- An entry that only the author of the package can act on is marked as such. With `-dependency` it is left out. All of these are warnings.
- One error is enough for the status 2. Warnings alone leave the status to the back end.

[Every diagnostic](../ref/diagnostics.md) has the texts. If two files have the package clauses `p` and `q`, nothing is said here: the build command has read these clauses before, and does not call the compiler.

```pseudo | The line and the column of the offset at in text.
line, column <- 1, 1
for each byte of text before at:
    if it is a line feed:
        line <- line + 1
        column <- 1
    else:
        column <- column + 1
```

The checker asks for many places. So it makes a list of the offsets at which lines begin, once for each file, and looks in it, by halving, for the last that is not more than `at`. In a file with [foreign blocks](../lexer-parser.md#what-comes-between) the places are those of the text before it was rewritten.

Here are a few files, all in one directory, with the import configuration of the running program.

{{table tree-files}}

{{check tree-front}}
| Command | Status | It prints | A unit is left |
| --- | --- | --- | --- |
| `glossc` | 2 | how it is used | no |
| `glossc ok.gl` | 2 | `glossc: give the import path of the package, -p main for a program` | no |
| `glossc -p p notes.txt old.go` | 2 | `old.go: not a Gloss file (Gloss compiles .gl files)` | no |
| `glossc -p p -importcfg importcfg -o p.o ok.gl` | 0 | nothing | no |
| `glossc @args` | 0 | nothing | no |
| `glossc -p p -importcfg importcfg -o p.o use.gl bad.gl` | 2 | `bad.gl:4:6: declared and not used: x`, `bad.gl:4:10: expected an expression`, `use.gl:3:14: undefined: h` | no |
| `glossc -p p -importcfg importcfg bad.gl none.gl` | 2 | `none.gl: not found` | no |
| `glossc -p p -importcfg importcfg -o out.gl ok.gl` | 2 | `out.gl: not found` | no |
| `glossc -p main -importcfg importcfg -o p.o ok.gl` | 2 | `ok.gl:1:1: function main is undeclared in the main package` | no |
| `glossc -p p -importcfg importcfg -o p.o warn.gl` | 0 | `warn.gl:3:8: warning: len is the predeclared function inside this package, which cannot call its own pub fn len: rename it, or put its body in a private function for the package to call` | no |
| `glossc -dependency -p p -importcfg importcfg -o p.o warn.gl` | 0 | nothing | no |
| `glossc -p p -importcfg importcfg -nosuch ok.gl` | 2 | the flag, and how it is used | yes |
| `glossc -p p -importcfg importcfg -V ok.gl` | 0 | `glossc version gloss1.0-devel` | yes |
| `glossc -p p notes.txt` | 1 | `compile: notes.txt: not a Gloss file (Gloss compiles .gl files)` | no |
| `glossc ok.gl -p p -importcfg importcfg` | 1 | `compile: -p: the flags come before the files` | no |
| `GLOSS_ICE_TEST=1 glossc -p p -importcfg importcfg ok.gl` | 3 | `ok.gl:1:1: internal compiler error: the panic GLOSS_ICE_TEST asks for (please report)` | no |

The last column is the subject of the next section. A file that is neither `.gl` nor `.go` is not seen by the front end, so it is the back end that refuses `notes.txt`.

## Handing over

The unit is a file in the directory that the variable `TMPDIR` names, or in `/tmp` if it is not set or empty. The file's name is `glossunit-` and the number of the process, so that compilers that run at the same time do not meet. If the directory's name ends in `/`, no second one is put behind it. If the file cannot be written, `FILE: ` and the reason are printed, as [for a source file](#files-that-cannot-be-read), and the status is 2.

Then the front end puts two words in front of the arguments, `-glossunit` and the name of the file, and the back end begins as if it had been called with them. It reads [the flags](../ref/flags.md#how-a-flag-is-read) again, all of them this time. This is why an unknown flag is reported only after the whole package was checked.

The back end reads the unit into memory, and the front end's own file is removed at once. If it stops before that, the file stays: the rows with *yes* in the table show two ways. A panic while the unit is written leaves a part of one. Nothing cleans such files up.

### The names of files in the unit

The program that is built says in a traceback which file a function is from, and that name comes from the unit. The writer puts the directory of the first file in front of each name that does not begin with `/`, and then applies `-trimpath`. For `ok.gl` that directory is `.`, and nothing changes. For `sub/ok.gl` it is `sub`, and the name in the unit is `sub/sub/ok.gl`. This is wrong. It does no harm in a build, for the build command gives every name from the root on. Your own version can write the name as it was given.

```run | The wrong name can be seen in the compiled package.
mkdir sub
cp ok.gl sub/ok.gl
"$T/glossc" -p p -importcfg importcfg -pack -o p.a sub/ok.gl
grep -aqF sub/sub/ok.gl p.a
```

The value of `-trimpath` is a list of `FROM=>TO`, with a `;` between two. The first entry that fits is applied, and only that one.

```pseudo | What -trimpath makes of a name. Two bytes are alike if they are equal, or the same letter of ASCII, one of them a capital, or if each is a '/' or a '\'.
for each entry of the list, cut at ';':
    from, to <- cut entry at its last "=>"
    if there is none:
        from, to <- entry, ""
    n <- length of from
    if n = 0, or n > length of name, or
            the first n bytes of name are
            not alike those of from:
        go on with the next entry
    rest <- name without its first n bytes
    if rest is empty:
        the result is to; stop
    if rest begins with neither '/' nor
            '\':
        go on with the next entry
    if to is empty:
        the result is rest without its
                first byte; stop
    the result is to and rest; stop
the result is name
```

{{check tree-trims}}
| The list | The name | What it becomes |
| --- | --- | --- |
| `/src/p=>acme/p` | `/src/p/a.gl` | `acme/p/a.gl` |
| `/src/p` | `/src/p/a.gl` | `a.gl` |
| `/src/p=>x` | `/src/pq/a.gl` | `/src/pq/a.gl` |
| `/src/=>x` | `/src/a.gl` | `/src/a.gl` |
| `=>x;/SRC=>y;/src=>z` | `/src/a.gl` | `y/a.gl` |
| `/src/a.gl=>b.gl` | `/src/a.gl` | `b.gl` |
| `/a=>b=>c` | `/a/a.gl` | `/a/a.gl` |

## When the front end is wrong

Checking can fail in a way that is nobody's mistake but the compiler's: a list that is shorter than it should be, a case that nobody thought of. In Gloss that is a [[panic]]. A traceback of the compiler tells the user nothing. So the front end catches the panic, prints one line and stops with 3. This is an **internal compiler error**:

```text
FILE:LINE:COLUMN: internal compiler error: TEXT (please report)
```

The place is found so:

1. The parts that write the unit know what they are at, and panic with a place and a text.
2. For any other panic it is the start of the statement that was last begun. The checker, and the writer of function bodies, note each statement as they come to it.
3. If none was begun, it is `1:1` of the first file.

If the variable `GLOSS_ICE_TRACE` is set to anything but an empty text, nothing is caught, and the panic ends the program with its traceback and the status 2. Whoever mends the compiler needs it. `GLOSS_ICE_TEST=1` makes the front end panic just before it checks, which is how the table shows the message. Any other text does the same, but for `worker`: with that the back end panics, in one of the tasks that compile functions.

Only the steps from the checking on are guarded. A panic in the parser is not caught. The parser is a simpler program, and [is tried on random text](../lexer-cost.md#how-the-real-one-is-tested).

## How the compiler ends

| Status | Meaning |
| --- | --- |
| 0 | the archive is written. There may have been warnings |
| 1 | from `glossc parse`: a file had an error, or could not be read. Otherwise a response file could not be read, or another early failure of the back end |
| 2 | the command line, the files or the package are wrong, and the messages say how |
| 3 | the compiler is wrong |

That 3 is a number of its own lets a build tell the two apart. `gloss build` ends with 3 itself when a tool did, and a fuzzer that feeds the compiler with programs looks for this number.

## Only parsing

`glossc parse FILE...` has the lexer and the parser read each file, and prints the errors of their list. It is a tool for tests, and for editors.

```run fails
printf 'package p;\n\nfn f() int {\n\tval x = ;\n\t1\n}\n' >bad.gl
"$T/glossc" parse ok.gl bad.gl
```

```output
bad.gl:4:10: expected an expression
```

It differs from the main way in these points:

- The word `parse` has to be the first after the program's name. All that follow are names of files, of whatever ending. `-` and `@` mean nothing.
- The messages go to the standard output. That [a file cannot be read](#files-that-cannot-be-read) goes to the standard error. It goes on with the next file in both cases, and the status is 1 at the end. Without any file the status is 0.
- The files are read in their order. The errors of a file are printed in the order of [its list](tree.md#three-lists), which may differ from that of the text.
- [Foreign blocks](../lexer-parser.md#what-comes-between) are not rewritten first, so a file that has one gets errors that it does not deserve.

## Cost

These are the times of the parts for the package that is the checker itself, the largest of the front end, {{m treefront.lines}} lines in {{m treefront.files}} files, on an {{m treefront.machine}}, on {{m treefront.date}}.

| Part | Milliseconds |
| --- | --- |
| reading and parsing the files | {{m treefront.parse}} |
| checking, with reading the imports | {{m treefront.check}} |
| writing the unit | {{m treefront.write}} |
| the whole compiler, with a back end that compiles one function at a time | {{m treefront.all}} |

The compiler counts the first three itself, in microseconds. If the variable `GLOSS_FRONT_TIME` names a file, it puts a line at the end of it: the import path, the sum, and `parse=N`, `check=N` and `write=N`, with a space between two. The numbers are the best of five runs, and the last is what the clock says of the whole process.

The compiler makes many small objects and ends soon. So it starts with a [[heap goal]] of 128 MiB, 2^27 bytes: the garbage collector does not run before that much has been allocated, and for most packages it never does. This is left out if `GLOSS_GC` or `GLOSS_MEMLIMIT` is set to something, since then the user has decided. It is a matter of speed alone.

## Why it is made this way

**Why a file between the halves.** Both are in one program, and could share memory. The back end was there first, as a part of Go's compiler, and read such a file from Go's front end. A new front end that writes the same file could be tried on real programs long before it was complete. The file costs a little time for writing and reading. It is still what lets you put one half of your own beside the other half of the real one.

**Why the command line is read twice.** The front end could ask the back end's flag reader. It would then have to be changed with each flag. The price is the few words on which the two disagree, and each of the mistakes above is one of these.

## What to leave out at first

A first version needs `-p`, `-importcfg`, the files, the list of diagnostics on the standard error, and the statuses 0 and 2. Response files, `-trimpath`, `-dependency`, the `.go` message, the larger heap and the variables can wait. Catch panics from the start. You will see them often.

## How to test your own

Put the real parser and checker behind your version of this page if yours are not written, or the reverse. Then compare what it prints and its status with the table above, for the same files. Try each of the four flags in both forms, twice, last on the line, and after the files.

**Give the real back end a unit.** If `-glossunit` is on the command line, the front end does not run, and the back end reads the file that is named. This is the way to try [[the unit of your own front end => 3.5]]:

```run | The compiler is given a unit. The unit is taken from a run that ends when it has listed the settings of `-d`.
mkdir units
TMPDIR=$PWD/units "$T/glossc" -p main -importcfg importcfg \
  -d=help main.gl >/dev/null 2>&1
mv units/glossunit-* main.unit
"$T/glossc" -p main -importcfg importcfg -pack -o main.a \
  -glossunit main.unit main.gl
"$T/glosslink" -importcfg importcfg -o prog main.a
./prog
ls *.unit
```

```output
total 15.14
main.unit
```

What is compiled is the unit alone. The files that are named are not read, though the back end wants one on its command line. The unit stays where it is: only a unit that the front end wrote is removed.

The tests of the real one are these.

{{check tests}}
| Test | What it holds |
|---|---|
| `testCmdCompilerFlags` in `compiler/lib/build` | the front end reads its flags in all forms |
| `testInternalError` in `compiler/lib/build` | what a panic of either half looks like, and the status 3 |
