title: Flags and settings
tab: Reading the flags
chapter: 3.11
place: 1
need: Required are the flags -p, -importcfg, -o and -pack and the way the arguments are read. The settings of -d can wait until one is missed.
search: How the back end of the Gloss compiler reads its command line - response files, flags with and without a value, counts, the settings of -d, the file of -importcfg - with the exact rules for what is refused, what follows from the flags together, which of them make it compile one function at a time, and what is noted for a debugger.

```run fails
$T/glossc -m=2 -d=nil,pctab=pctoline,wb=high x 2>&1
```

```output
compile: invalid debug value wb
```

This command line has a flag that counts, a flag with a list of settings, and a file. `nil` stands for `nil=1`, `pctab` wants a word, and `wb` a number, which `high` is not. The compiler has about seventy flags and as many settings, and all but a handful are for those who work on it. [The reference](../ref/flags.md) has them all. This page has the rules by which they are read, and what the compiler makes of them before it starts to work.

## One struct for all flags

A flag is a field of a struct, `base.flag`, and a setting a field of another, `base.debug`. Whoever needs a flag reads the field. The names, the kinds and the words of help are not listed a second time: when the compiler starts, it goes through the fields of both structs by [[reflection => 3.39]] and makes the list of flags of them. A new flag is a new line in the struct, and nothing can be forgotten.

The name of a flag follows from that of its field:

1. the field has a tag `flag:"NAME"`: that is the name. Only `%` and `+` need it;
2. the field's name is one letter: that letter, as a capital. The field `n` is `-N`;
3. it is `lower` and a letter: the small letter. `lowerN` would be `-n`;
4. else: the name in small letters. `importCfg` is `-importcfg`.

The name of a setting is always that of its field in small letters. The type of the field is the kind of the flag, and decides how it takes a value:

| Type | Kind | How it takes a value |
| --- | --- | --- |
| `bool` | a switch | `-pack`, or `-pack=false`. The value is one of `1 t T true TRUE True` or `0 f F false FALSE False` |
| `CountFlag` | a count | `-m` adds 1, and so does `-m=true`. `-m=3` sets it, `-m=false` sets it to 0. The value has decimal digits, with a `+` or `-` before them or none |
| `int` | a number | `-c=4` or `-c 4`. The value is written as in Gloss: `0x1f`, `0b11`, `0o17`, `1_000`; and `017` is 15 |
| `string` | a text | `-o x.a` or `-o=x.a` |
| `fn(string)` | an action | as a text. The function is called at once with the value |

A pointer to one of the first four is the same, and says that the value is kept elsewhere: `-p` in the link context, for example. You need no reflection for this. A table with a name, a kind, a place and a text does as well, if one thing is certain: that the compiler stops when a flag has no words of help.

## The front end reads them too

The arguments are read twice. The front end comes first, with a loop of its own that looks only for `-p`, `-importcfg`, `-trimpath`, `-dependency` and the setting `syncframes`, and takes for source files all other arguments that end in `.gl` and do not begin with a `-`. It parses, checks, writes the unit, and puts `-glossunit FILE` in front of the arguments. Then the back end reads them all from the start. If there is no source file the front end does nothing at all, and the back end is the one that complains. That is what happens in the examples of this page: `x` is no name of a source file.

## Arguments from a file

An argument `@FILE` stands for the words in that file, and among these may be another `@FILE`. This is done before all else, for a system does not take command lines of any length.

The words are split as a shell would, with fewer rules. A **space** here is a blank, a tab, a line feed or a carriage return. A line break is a line feed, or a carriage return with a line feed behind it.

```pseudo | Splitting the text of a file. `word` is the word so far, `some` whether one has begun.
at a space:
    if some: put word on the list
    word <- empty; some <- no
at ' :
    some <- yes
    everything up to the next ' goes into
            word as it is
at " :
    some <- yes
    everything up to the next " goes into
            word, but there
        \ and a line break: nothing
        \ and one of \ " $ `: that one
        any other \ : the \ itself
at \ :
    and a line break: nothing
    and any other byte: that byte;
            some <- yes
    at the end of the file: nothing
at any other byte:
    it goes into word; some <- yes
at the end of the file:
    if some: put word on the list
```

So `''` is a word without a letter, and `a'b c'd` is the word `ab cd`. A quote that is never closed goes on to the end of the file, and is no error.

## The arguments

```pseudo | Reading the arguments. `wrong` prints a line and the help, and ends the compiler with the status 2.
repeat:
    if no argument is left: end
    a <- the next argument
    if a has less than two bytes, or does
            not begin with "-":
        end
    take a away
    if a is "--": end
    body <- a without its first "-", or
            its first two
    if body begins with "-" or "=":
        wrong: bad flag syntax: a
    name, value <- body, cut at its first
            "="; without one there is no
            value
    if there is no flag of this name:
        wrong: flag provided but not
                defined: -name
    if it is a switch or a count:
        if there is no value:
            value <- "true"
    else if there is no value:
        if no argument is left:
            wrong: flag needs an argument:
                    -name
        value <- the next argument, taken
                away
    set the flag to value, or say what is
            wrong with it
the arguments that are left are the files
```

- `-x` and `--x` are the same.
- The value of a switch or a count needs the `=`. In `-pack false` the switch is on, and `false` is a file.
- The value of any other flag is taken whatever it looks like. `-o -S` writes to the file `-S`.
- The first file ends the flags. After it `-S` is a file too.
- A flag may be there twice. The last one counts, or for a count, both. Each `-I` adds a directory, but for an empty one.
- `-help` is no flag, and prints the help without a message. `-h` is one: it stops the compiler at its first error.

What is wrong with a value is said in one of two ways:

{{check backend-refused}}
| Command line | The first line that is printed | Status |
| --- | --- | --- |
| `-pack=yes x` | `invalid boolean value "yes" for -pack: parse error` | 2 |
| `-m=x x` | `invalid boolean value "x" for -m: invalid count "x"` | 2 |
| `-m=0x2 x` | `invalid boolean value "0x2" for -m: invalid count "0x2"` | 2 |
| `-c=four x` | `invalid value "four" for flag -c: parse error` | 2 |
| `-c=08 x` | `invalid value "08" for flag -c: parse error` | 2 |
| `-c=99999999999999999999 x` | `invalid value "99999999999999999999" for flag -c: value out of range` | 2 |
| `-nosuch x` | `flag provided but not defined: -nosuch` | 2 |
| `---S x` | `bad flag syntax: ---S` | 2 |
| `-o` | `flag needs an argument: -o` | 2 |
| `-d=nosuch=1 x` | `invalid value "nosuch=1" for flag -d: unknown debug key nosuch` | 2 |
| `-d=nil= x` | `compile: invalid debug value nil` | 1 |
| `-env=X x` | `compile: -env argument must be of the form key=value` | 1 |
| `-importcfg=nosuch x` | `compile: -importcfg: open nosuch: no such file or directory` | 1 |
| `-c=0 x` | `compile: -c must be at least 1, got 0` | 1 |
| `-race -msan x` | `compile: cannot use both -race and -msan` | 1 |
| `-spectre=index x` | `compile: GOARCH=arm64 does not support -spectre=index` | 1 |
| `-spectre=foo x` | `compile: unknown setting -spectre=foo` | 1 |
| `-pack` | `usage: compile [options] file.go...` | 2 |

A status of 2 is for a command line that cannot be read, and 1 for one that can be read and makes no sense. A program that is wrong gives 2 as well.

## The settings of -d

```pseudo | The value of -d, or of the variable GLOSS_COMPILEDEBUG.
for one in the value, split at each ",":
    if one is empty: go on with the next
    if one is "help":
        print all settings; end with the
                status 0
    name, value <- one, cut at its first
            "=" or ":"
    if there is a setting of this name:
        if it wants a text:
            it is value, or empty
        else if one has no "=" or ":":
            it is 1
        else if value is a decimal number:
            it is that number
        else:
            stop: invalid debug value name
        if the setting is not marked as
                safe:
            together <- no
    else if name begins with "ssa/":
        it is for a pass
        together <- no
    else:
        wrong: unknown debug key name
```

`together` is yes at the start. It says whether functions may be [compiled side by side](#one-function-at-a-time). A setting has a mark for it, `concurrent:"ok"`, which its author has to put there, so that a forgotten mark costs time and not a wrong listing.

The settings [of a pass](../ref/flags.md#the-settings-of-the-passes) are handed to the SSA passes, which know their own names: `ssa/PASS/FLAG=VALUE`.

The variable is read after all flags, by the same rules, and so has the last word. There is one difference: a setting that does not exist ends the reading of the variable there, and nobody hears of it.

Most settings are 0 or empty if they are not given. These begin with something else:

{{check backend-starts}}
| Setting | At the start | It is |
| --- | --- | --- |
| `alignhot` | 1 | frequent blocks are aligned |
| `checkptr` | -1 | "not given": [see below](#what-follows-from-the-flags-together) |
| `compressinstructions` | 1 | short instructions, on machines that have them |
| `freeappend` | 1 | [[lists that grow give back => 3.32]] what they leave |
| `inlfuncswithclosures` | 1 | functions with closures can be inlined |
| `inlstaticinit` | 1 | so can calls in the values of variables |
| `maxshapelen` | 500 | [[names of shapes => 3.21]] that are longer become a hash |
| `mergelocals` | 1 | [[variables share a slot => 4.21]] |
| `pgodevirtualize` | 2 | what a profile is used for |
| `pgoinline` | 1 | the same |
| `rangefunccheck` | 1 | [[loops over functions => 3.8]] are checked |
| `shareinsts` | 1 | [[instances that another package has => 3.21]] are not compiled again |
| `syncframes` | -1 | no [sync markers](../pkgbits/writing.md#sync-markers) in the unit |
| `variablemakethreshold` | 32 | the largest list of unknown length that begins on the stack, in bytes |
| `zerocopy` | 1 | a string becomes bytes without a copy where nobody writes to them |

## The file of -importcfg

It says where the compiled packages are. The build command writes it for each compilation.

```text
# import config
importmap golang/sort=internal/sort
packagefile gloss/std/fmt=/tmp/b007/_pkg_.a
```

A line is a word, a blank, and `LEFT=RIGHT`, cut at its first `=`. Spaces around a line are left out, and so are empty lines and those that begin with `#`. `packagefile` names the archive of a package, `importmap` another path for a path. Of two lines for one path the last counts. Any other word is an error, with the number of the line, and so is a line without a left or a right side.

The file is read at the moment the flag is met. If the flag is there twice, the second file takes the place of the first for `packagefile`, and is added to it for `importmap`. The front end reads the file by the same form, but passes over what it does not understand.

Two more flags name a file with a form of its own. `-embedcfg` is JSON, an object with two members: `Patterns` has a list of files for each pattern of [[`#embed` => 3.40]], and `Files` the place of each file. Both have to be there. `-symabis` has the functions in assembly, and belongs to [[3.17]].

## What follows from the flags together

When all is read, the compiler goes through these points in this order, and stops at the first error.

1. The settings of `GLOSS_COMPILEDEBUG`.
2. If `-std` is given and the path of the package is [one of the runtime's](../ref/path-rules.md), `-+` is switched on.
3. The settings that end in `hash` [are read](search.md#the-pattern). If `loopvarhash` is given and `loopvar` is less than 11, `loopvar` is 1. An `IL` at the beginning of `loopvarhash` is taken off: it says that the hash is of all places that a loop was inlined through, and not of the innermost.
4. `-spectre` is split at each comma, and blanks around a word are left out. The words are `all`, `index` and `ret`, and `all` means both. `index` is for amd64 only. So is `ret`, but on arm64 it is refused much later, by the assembler: "-spectre=ret not supported on arm64", with the status 2.
5. `-dynlink` switches `-shared` on.
6. There has to be a file. Else the help is printed.
7. If `-goversion` is not the version of the compiler, it stops with 2.
8. Without `-p` the path is `<unlinkable>`. If the package turns out to be named `main`, the path becomes `main` when it has been read.
9. Without `-o` the output is the name of the first file without its directory, and with `.o` in place of what stands behind the last dot, or `.a` with `-pack`.
10. Only one of `-race`, `-msan` and `-asan` is allowed. With one of them `checkptr` is 1 if it is still -1.
11. `-c` must be at least 1.
12. If functions cannot be compiled side by side, `-c` is 1.
13. With `-+`, `-N` is taken back, and `checkptr` and `libfuzzer` are 0. The runtime cannot do without the optimizations: too many write barriers would remain where none is allowed.
14. If `checkptr` is still -1, it is 0.

The numbers of the list matter only where two points touch one flag. `-c=0 -m` is an error, because 11 comes before 12.

### `-l` is turned round

The field for `-l` counts how often inlining was switched off. The inliner wants to know how eagerly it should work. So after the flags have been [noted](#what-is-noted-for-a-debugger), 0 and 1 change places: without `-l` the field is 1, which means inlining, and with `-l` it is 0. A value of 2 or more stays: `-l=4` is inlining with more vigour. `-l=2` is therefore not "off", though it looks like it.

### What is changed after that

These come later still, when the note has been made, and only if they apply:

- Without `-dwarf`, `-gendwarfinl` is 0, and `-dwarflocationlists` is off.
- In a package that is [not instrumented](../ref/path-rules.md), `-race`, `-msan` and `-asan` are switched off. `checkptr` stays 1, unless `-+` has made it 0, and `-race` keeps its one worker.
- When the last function is compiled, `-gendwarfinl` is 0: see [the loop](queue.md#the-loop).

## One function at a time

Workers that print at the same time mix up their lines. So the number of workers is set to 1 if

- one of `-%`, `-K`, `-L`, `-m` or `-r` is not 0, or `-v` is on;
- `-live` is more than 0;
- a setting without the mark was given, or one for a pass;
- `-dynlink` or `-race` is on, which nobody has made safe.

`-S` is not in the list. The listing is printed at the end, when the object is written, and by one task. Together with `-v` it does print from the workers, and `-v` is in the list.

## What is noted for a debugger

A debugger wants to know if the code was optimized. The compiler writes a symbol `go:cuinfo.producer.` and the path, with those of these flags that were given: `B N l msan race asan shared dynlink dwarf dwarflocationlists dwarfbasentries smallframes spectre`, in this order. A flag with the value that it has anyway is left out. A switch that is on and a count of 1 are written ` -N`, all others ` -N=2`. The text ends with ` regabi`, and its first blank is taken off.

{{dump backend producer on linux/arm64 plain | -N -l | With `-N -l` the note is this. Without them it is only `regabi`.}}

It is made before `-l` is turned round, and only of flags that change the code: two compilations that differ in `-m` shall give the same object.

## What is wrong here

- `-l=-1` becomes 2, by the rule for 0 and 1. Nobody checks for less than 0, in any count.
- A setting that does not exist is an error in `-d` and silence in the variable.
- The help calls the compiler `compile` and its files `file.go`.

## How to test your own

`-goversion=X` prints X back in a message, quoted. In a response file it shows how a word was split:

```run fails
printf "%s" "-goversion='a \"b' x" >args
$T/glossc @args 2>&1 | sed 's/.*match go/go/'
exit 1
```

```output
go tool version "a \"b"
```

The rows of the table above are run by the check of this site, and so are a hundred and fifty command lines made by chance. For each, the steps of this page and the compiler have to say the same, word for word. The number of a flag that is taken cannot be seen from outside, but its effect can: `-S` of any package prints the note for the debugger, and the listing of a package is the same with `-c=1` and without.
