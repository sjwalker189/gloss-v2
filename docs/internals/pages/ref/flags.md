title: Compiler flags and -d settings
tab: Flags and settings
chapter: R.11
need: Reference. The flags and their words are what the tools print, compared with the source; what more there is to say is written by hand.
search: Every flag of the Gloss compiler, assembler, linker and build command, every setting of the compiler's -d with those of the SSA passes, and the environment variables that the tools read. Each has its value, what it is without it, what it does, and which part of the compiler reads it.

Most of these flags are for whoever works on the compiler. The build command gives a handful, and the chapters use some ten more to show what a stage does. A rebuild needs only those with a *yes* under *Given by the build*, and may leave the rest until they are missed.

To give a flag to a tool through the build command, use `-gcflags` and `-ldflags`:

```text
gloss build -o prog -gcflags=-m main.gl            for the packages that are named
gloss build -o prog -gcflags=all=-d=nil main.gl    for all packages
gloss build -o prog -ldflags=-dumpdep main.gl      for the linker
```

The flags are a part of the key under which the [[build cache => B.2]] keeps a package, so the package is compiled again when they change. What the compiler printed is kept with the package, and is printed again when it comes from the cache.

## How a flag is read

- `-name=value` and `-name value` are the same for a flag with a value. For one without, `-name` means `-name=true`, and a value has to follow a `=`.
- A flag of the kind *a count* is one that is added up: `-m -m` is `-m=2`.
- An argument `@FILE` stands for the arguments in a file. They are split at white space, and quoted as for a C compiler. The build command uses none.
- Flags stand before the names of files.

The front end reads the same command line before the back end does, with a loop of its own that knows less. It looks only for `-p`, `-importcfg`, `-trimpath` and `-dependency`, and takes every other argument that ends in `.gl` and does not begin with `-` for a source file. So the rules above do not hold for the first three:

- The value has to be the next argument. With `-p=main` the front end finds no package and does nothing, and the back end then stops with an internal error, because it has no unit to read:

```run fails
$T/glossc -p=main -o main.a main.gl 2>&1
```

```output
<unknown line number>: internal compiler error: no -glossunit: glossc's front end writes the package's unit (please report)
```

- An argument `@FILE` is not opened by the front end, so these flags and the names of the source files cannot be in it.

## The compiler

*In its own words* is what `glossc -h` prints. Some of it was written for Go's compiler and says more than is true here; *More* corrects it. *Read by* names the packages below `compiler/lib/backend` that ask for the flag, or `base`, which has the flags, if only that one does. The back end works on several functions at once; *One function at a time* marks the flags that forbid it, most of them because they print. With `-d` it depends on the setting.

{{table flags-compiler}}

## The settings of -d

`-d` takes a list of settings, split by commas: `-d=nil,wb=1`. A setting without a value is 1, or an empty text if its value is a text. A `:` does the same as the `=`. The variable `GLOSS_COMPILEDEBUG` takes the same list. *One function at a time* is for the settings that print, or that nobody has made safe: with one of these the back end does not compile functions side by side, and what it prints is in order.

A setting that ends in `hash` finds the function that a wrong optimization breaks. Its value is a row of the digits 0 and 1. The optimization is applied only where a hash of the function's name, or of the line, ends in these digits, and the compiler prints two lines for each such place, with the hash. A `v` before the digits puts the name or the line there too: `-d=fmahash=v01`. One tries `0` and `1`, takes the one that still fails, and adds a digit in front until one place is left. `y` in place of the digits is for all places, and `n` for none.

{{table flags-debug}}

## The settings of the passes

A setting `ssa/PASS/FLAG` is for one [pass](passes.md), whose name is written with `_` for each blank. With a `~` before it the name is a regular expression, for several passes. The words `check`, `all`, `build`, `intrinsics` and `genssa` are for more than a pass. Any `ssa/` setting makes the back end compile one function at a time. Without a flag, `debug` is meant, which `check`, `all` and `genssa` do not have: `-d=ssa/check` is an error, and `-d=ssa/check/on` is not. A pass that is required cannot be turned off.

{{table flags-ssa}}

Each of these was given to the compiler when this page was made, `dump` apart, which writes files. For the last group the pass was `generic cse`.

## The assembler

The build command runs the assembler twice for a package with files in assembly: once with `-gensymabis` before the compiler, and once for each file after it.

{{table flags-assembler}}

## The linker

{{table flags-linker}}

## The build command

These flags are shared by `gloss build`, `run`, `install`, `watch`, `test` and `list`. The flags that only one of them has are in its own help, `gloss help test`.

{{table flags-build}}

## The variables of the environment

*Read in* is the file, below `compiler/lib` or `compiler/bin`; the files are those of all tools, `glosstool` and the language server too. A few variables are not read, or not only, but set for a program that the tool runs; the table says so.

The build command gives its own environment to the tools, with `GLOSS_ROOT`, `GLOSS_OS` and `GLOSS_ARCH` filled in. The variables with a *yes* under *Kept from the tools by the build* are taken out, because they change the code and are not a part of the key of the [[build cache => B.2]]. They count only for a tool that is run by hand.

On Linux the directory for caches is that of `XDG_CACHE_HOME`, or `.cache` in the home directory, and on macOS `Library/Caches` in it. The function `cacheDir` of the package `os` finds it.

{{table flags-variables}}

## What is held to the source

The names, the values and the words in the first two tables, and in those of the assembler and the linker, are read from what the tools print. The names are compared with those that the source declares, and the check fails if one side has a flag that the other lacks. *Given by the build* is read from the functions of `build/action.gl` that write the command lines, *One function at a time* from those of `base/flag.gl` that decide it, and *Read by* from the uses of each flag. The variables are found by the calls that ask for one, and every other text in the source that looks like the name of one fails the check, except the four that only `gloss env` prints: `GLOSS_HOST_ARCH`, `GLOSS_HOST_OS`, `GLOSS_TOOLDIR` and `GLOSS_VERSION`. The columns *More* and *What it does* are a person's sentences, and are held to nothing.
