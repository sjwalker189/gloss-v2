# How Gloss is made

A site that explains the compiler and the runtime, from the bytes of a
source file to the running program, in enough detail to write them
again. The generated static site is in `site/` (open `site/index.html`;
it needs no server). Chapters that are only planned are marked as such.

This file is for the people who write it. Read it, and `outline.md`,
before writing a page; then look at `site/specimen/`, which shows every
kind of block once (its source is `specimen/`).

| Where | What |
| --- | --- |
| `outline.md` | the plan of the whole site: every chapter, what it says, its sources, how it is tested, the rules for every page, and the order of writing |
| `pages/index.txt` | the parts and the numbers and titles of their chapters, in reading order; a large group has themes |
| `pages/<name>.md`, `pages/<directory>/<name>.md` | the text of a page. The reference pages are in `pages/ref/` |
| `pages/glossary.md` | one line for each term |
| `pages/reference.md` | the way into the reference pages: which of them answers which question, and a list of all tables |
| `blocks.md` | the checks, directives, fences and stages that areas have added |
| `running/main.gl` | the program that is followed through every stage. Other programs that a page shows stand beside it |
| `data/<table>.txt` | the columns of a table that a person writes, by the rows' keys |
| `recorded/<trace>.txt` | runs of a program whose output is never the same twice |
| `measured/<area>.txt` | sizes and speeds, with their date, commit and machine |
| `coverage.txt` | every package of the toolchain and the runtime with the chapters that teach it, or why none does |
| `gen/` | the generator, written in Gloss. It imports the compiler's own lexer, parser and checker |
| `specimen/` | pages with one of everything, for writers and for the check |
| `rules/` | the compiler's rewrite rules in short form, with a rule compiler that makes the compiler's code of them: `rules/README.md` |
| `grammar/` | the grammar as data, with a check that holds it to the compiler's parser: `grammar/README.md` |

With the Gloss toolchain on your `PATH`:

```sh
cd docs/internals
gloss run ./gen -out /tmp/x -page ssa/phis   # only pages/ssa/phis.md and its checks
gloss run ./gen -out /tmp/x                  # the whole site, somewhere else
gloss run ./gen -check-pages                 # is every page right? (site/ is not compared)
gloss run ./gen -terms ssa/phis              # terms of the glossary the page uses and never links
gloss run ./gen                              # write site/
gloss run ./gen -check                       # -check-pages, and fail if site/ is stale
gloss run ./gen -text all.txt                # everything a reader sees, as plain text
gloss run ./gen -measure -area lexer         # measure again: writes measured/lexer.txt
gloss run ./gen -record init                 # run again: writes recorded/init.txt
gloss run ./rules/check                      # are the rules what the compiler does?
gloss run ./grammar                          # is the grammar what the parser reads? (-full: all of it)
```

`-times` prints how long each step takes, and `-quick` leaves out what is
marked slow and says so. With `-page` every check runs that covers
something on the page, slow ones too: a page of plain text takes one or
two seconds, and one with the operations of a machine about ten. Add `-quick`
while you only look. `scripts/check-internals.sh` runs `-check`, and
so does `scripts/ci.sh`; `scripts/check-internals.sh -pages` is for a
writer's branch. After a change of the compiler that a page quotes or
describes, run the generator, read what it says, and correct the page.

## Many writers at once

Each writes on a branch of their own, and somebody puts the branches
together. These rules keep the branches from meeting.

- **Do not commit `site/`.** It is made from everything, so any two
  branches would differ in it. Look at your pages with `-out`, check them
  with `scripts/check-internals.sh -pages`, and leave `site/` as it was
  (`git checkout site` if you wrote it by mistake). Whoever merges runs
  `gloss run ./gen` once at the end and commits the result.
- **A new page needs no other file changed.** It says at its start which
  chapter it is, `chapter: 4.20`, and the site puts it there. (A new
  reference page also has to be the answer to a question in
  `pages/reference.md`.) The files
  `pages/index.txt`, `outline.md` and `coverage.txt` name chapters and
  not pages, so they stay as they are. Change your own chapter's entry in
  `outline.md` only when it turns out to be wrong, and a title there and
  in the index together.
- **Put your pages in a directory of your own**, `pages/ssa/phis.md`. All
  HTML files are in one directory, so this page is `ssa-phis.html`; the
  check says if two pages would be the same file.
- **Put what you add to the generator in files of your own**, an area to
  a file (see below). Nothing else names them. Do not change the shared
  files of `gen/`; if one lacks something or is wrong, say so.
- **The glossary** has one line for a term, in no order. Git keeps both
  lines when two branches add at one place (`.gitattributes`), and the
  check finds a term that is defined twice. Look for your term, in the
  second column too, before you add it. `blocks.md` is alike: a check,
  directive, fence or stage that your area adds has a line there.
- **Tables, traces, measurements and programs** have a file each, under a
  name that begins with your area's.
- **To name what is not written yet**, link its chapter by number:
  `[[register allocation => 4.20]]`. The site shows the words with a mark
  that the chapter is planned, and makes it a link by itself when the
  chapter is there.

## The format of a page

A page starts with `name: value` lines, up to the first blank one:

| Line | Meaning |
| --- | --- |
| `title:` | the heading, and the name in the contents |
| `tab:` | the title of the browser's tab, two to four words that no other page has |
| `search:` | two or three sentences that describe the page |
| `need:` | (may be left out) whether a rebuild requires the subject, shown under the heading |
| `chapter:` | the number of the chapter in `outline.md` that the page is, or a part of |
| `place:` | which of the chapter's pages it is, if there are several: 1, 2, 3 |

The text is Markdown: `##` and `###` headings, paragraphs, lists, tables,
`code` (`` ` `` for a backquote), **strong**, *stress*. A paragraph or an
item is one line, however long. `{{m name}}` in the text is a value of
`measured/`. A type like `*T` stands in backquotes, in a message and in a
cell too: two of them in plain text would be a mark of stress, and the
check refuses what looks like that.

| Link | To |
| --- | --- |
| `[names](lexer-names.md#where-a-name-ends)` | a page, or a heading of it: the file as seen from this one, so `../lexer.md` from a directory |
| `[[phi]]`, `[[phis]]` | a term of the glossary, in the singular or the plural, by any of its names |
| `[[4.20]]` | a chapter, with its title as the words |
| `[[passes:lower]]` | a row of a table made from the source, by the table's name and the row's key |
| `[[rule:FnDecl]]`, `[[look:7]]` | a rule or a set of the grammar, and a look-ahead rule |
| `[[code:first/main.c]]` | a file that the pages build, on whichever page |
| `[[any words => 4.20]]` | any of the five, with words of your own |

The check fails for a link to what is not there.

A directive is a line of its own. These are for all pages; `blocks.md`
has those of the areas, `{{rules}}` and `{{grammar}}` among them, and the
same goes for the fences, stages and checks below:

| Directive | What it shows |
| --- | --- |
| `{{code FILE NAME}}` | the declaration `NAME` of `FILE` (`Type.method` for a method), with its comment; a `const` or `var` to the end of its list |
| `{{code FILE NAME :: FIRST :: LAST}}` | its lines from the one that starts with `FIRST` to the next that starts with `LAST`; `LAST +2` is two more |
| `{{dump STAGE ... \| POINTS \| CAPTION}}` | a stage of a program, made by the toolchain: see "Stages of the program" |
| `{{flow FUNC PASS \| POINTS \| CAPTION}}` | the blocks of a function after a pass, as a graph |
| `{{table NAME}}`, `{{table NAME \| GROUP \| GROUP}}` | a table made from the source, or some of its groups: see "Reference pages" |
| `{{file PATH \| CAPTION}}` | the whole of a file that the pages have built so far |
| `{{tape TEXT \| POINTS \| CAPTION}}` | the tokens of a piece of the running program; those with a text of `POINTS` (split by `, `) are pointed at |
| `{{program CAPTION}}` | the whole running program |
| `{{tree CAPTION}}` | the syntax tree of the running line |
| `{{bytes CAPTION}}` | the 256 bytes, by the first-byte table |
| `{{map}}` | the front page's list of parts, with the running line in each |
| `{{coverage}}` | the packages taught by written pages |
| `{{check NAME}}` | nothing: the table after it is held to the source or run, see "What is checked" |

A fenced block has a kind, and most take a caption after a `|`:

| Fence | What it shows |
| --- | --- |
| `gloss`, `gloss-part`, `text` | a listing; `scripts/check-docs.sh` checks the syntax of a plain `gloss` one |
| `pseudo` | pseudocode; `-- ` starts a comment. A line has at most 42 characters, which is what a phone shows |
| `bits`, `layout`, `graph`, `tree`, `timeline` | a drawing: see "Drawings" |
| `file`, `run`, `output` | code that readers copy, and commands: see "Code that readers copy" |
| `lex OPTIONS` | a sample as the compiler's lexer reads it |
| `machine` | a state machine of the lexer, drawn from its states and edges, and the same as a table. For any other, use `graph` |

The options of `lex` are what to show, in order: `tape`, `table` (offsets,
lengths, kinds), `match` (how the longest operator is chosen), `trace`
(a row for each turn of the lexer's loop, with the state after it),
`stack=templates` and `stack=elements` (a tape with the stack above each
token), `errors` (what the lexer says is wrong). `depth`, `templates`, `elements` and `mode` add columns to the
trace, `point=X` points at tokens with the text or the kind `X`, and
`bytes` reads `\xNN`, `\n` and `\r` in the sample.

The lines of a `machine` are
`state ID X Y "label" [gives KIND [unless BYTES]]` and
`edge FROM TO "label" [bend N] [at N] [side -1] : BYTES`, where bytes are
written `0-9 _ 0x80-0xff`. The label stands beside the line, `at` so many
hundredths of the way, above it or, with `side -1`, below. In the figure of the lexer's modes an edge has
`on EVENTS` in place of bytes.

## Drawings

A few lines make each, and all of their text stays text: it can be
searched and read aloud, it follows the light and the dark theme, and it
fits a phone. A `*` before a name points at it, in red; point at one
thing, or two. Notes after ` : ` take the marks of a paragraph. The page
`specimen/drawings.md` has one of each.

```text
```bits 32 1e610800 | The word in hexadecimal is optional: with it the values are filled in and checked
31-24 = 00011110
23-22 ftype = 01 : the operands are `f64`
...                        every bit once, from the highest down

```layout 24 of=FILE:TYPE | SIZE NAME : NOTE. The offsets are added up and the total is checked
8 _0 : `r` of `Circle`     of=: the names, their offsets and the total are the type's, see below
7 -                        - is padding, and ? a size that differs
                           from=N: the first offset. down: the highest first, as in a stack

```graph | Boxes and arrows, placed by the program. graph right goes from left to right
entry -> body, exit        arrows to two boxes
body -> body : again       a label
*body : v1 = Phi / v2 = 1  the lines in a box
s.1 -> bytes               in graph right: from the first line of the box s

```tree | NAME : NOTE, two spaces deeper than the parent
```timeline | Time goes down, and each that acts has a column
lanes M0 | M1
1 | lock() |               an empty cell: idle
2 | "      | spins         ": goes on with what is above
```

A layout that readers copy, and that is a type of the source, has
`of=runtime/lib/runtime2.gl:g`. The names are then compared with the
source, and the offset of each and the size of the whole with those that
the back end gives them, on `linux/arm64` or the machine of `on=`. For an
enum the names are the compiler's slots, `_tag`, `_0` and so on. A type of
the running program is `of=docs/internals/running/main.gl:Shape`. What is
not compared is the size of a field with padding after it: the figure may
say `4 kind` for a byte and three of padding, if a note says so. For a
generic struct the compiler gives no offsets: `names=FILE:STRUCT` compares
only the names, and the page has to say how the sizes are known. A layout
with neither is held to nothing but its own sum.

A program of your own that draws a figure is an area's directive or
fence. Build it from HTML and these parts first; a drawing in SVG needs
the same facts as text beside it.

## Stages of the program

`{{dump}}` shows a stage of `area` and `main` made by the tree's own
toolchain, on any machine, for the machine that is asked for. Nothing
that a tool printed is ever pasted into a page.

```text
{{dump STAGE WORDS [on MACHINE] [in FILE] [of PACKAGE] [plain] :: FIRST :: LAST | POINTS | CAPTION}}

{{dump ssa area late opt on linux/amd64 :: b6: :: Plain | FMULD | The first arm.}}
```

- `on`: `linux/arm64` (if it is left out), `linux/amd64`, `darwin/arm64`.
- `in running/maps.gl`: another program than `running/main.gl`. Keep it
  as small as that one. `of runtime`: a package of the tree, by the path
  that `gloss list` prints (`gloss/std/text`, `cmd/glossc/syntax`), for
  `ir`, `inline`, `live`, `ssa`, `asm`, `listing` and `pctab`.
- A function is named as in the source, and a method `Type.name`, in every
  stage: the compiler's own names, `main.(*Type).name` and with a capital
  for what is `pub`, are found from it, and may be written too.
- `plain`: compiled with `-N -l`: only the required passes, nothing
  inlined.
- `FIRST` and `LAST` are texts in the first and the last line to show;
  `LAST +2` is two lines more, `+5` five lines after the first, `$` the
  end, and without `LAST` it is one line. Without either, all; a page
  shows 200 lines at most. Choose few: a reader looks at each.
- `POINTS`, split by `, `, are the parts to point at. They must be there.
- The line numbers in a dump are those of the program as `{{program}}`
  shows it, from its first import.

| Stage | What it shows |
| --- | --- |
| `tree`, `tree FUNC` | the syntax tree: nodes with their offsets, and tokens |
| `types` | each expression with its type, mode and constant value |
| `unit header`, `unit sections`, `unit strings`, `unit SECTION N` | the file from the front end to the back end; the last is one element, its references and bytes |
| `export` with the same words | the export data in the archive |
| `ir FUNC STEP` | the back end's tree: `before order`, `before walk`, `after walk` and the others the compiler prints |
| `inline WORDS`, `live WORDS` | the lines of `-m=2` and of `-live` that have the words |
| `ssa FUNC PASS` | SSA after a pass; `start` is before the first, `genssa` the instructions made from it |
| `asm FUNC` | offset, bytes, line and text of each instruction, then the relocations |
| `listing FUNC` | the compiler's own `-S` |
| `pctab FUNC TABLE` | where a table by program counter changes: `pctofile`, `pctoline`, `pctoinline`, `pctopcdata`, `pctospadj` |
| `archive`, `archive member NAME` | the members of the compiled package, or the header of one |
| `object header`, `object blocks`, `object symbols`, `object symbol NAME` | the object in it; the last has the symbol's record, data, relocations and auxiliary symbols |
| `symbols PREFIX` | the symbols of the executable whose names begin so |
| `elf header`, `elf segments`, `elf segment N`, `elf sections`, `elf section NAME` | the executable on Linux |
| `macho header`, `macho commands`, `macho command NAME`, `macho segment NAME`, `macho section NAME` | the executable on macOS |
| `trace NAME` | a recorded run, see below |

Addresses, and many offsets and sizes in an archive or an executable, move
with every change of the packages below the program, and the lines of the
runtime's functions with every edit above them. Those numbers and their
bytes are marked where the dump is made (`gen/moves.gl`), as
`<i class="mv">` in the page, and the check of `site/` lets them differ.
All else is compared: the offset and the size of each field of a header,
a version, a machine's number, an alignment, the names. A dump cannot be
chosen by a number that moves, nor point at one, and do not repeat one in
the text.

What the runtime says of its start, its collector and its scheduler is
never the same twice. An area names such a run as a `Trace`: the
variables that make the runtime speak, a program, and the machine.
`gloss run ./gen -record NAME` runs it there and writes
`recorded/NAME.txt`, which the pages show. On a machine of the same kind
the check runs it again, and compares the lines without their numbers.

`gen/lab.gl` runs the tools. It calls `glossc` and `glosslink` by hand,
with the flags of `gloss build`, in a directory that is removed:
`GLOSS_SSAFUNC` is not a part of the build cache's key, so output made
with it in a build would come back in other builds, and the listing of a
package like the runtime has 30 MB. Only the packages that a program
imports come from the cache. A dump of your own belongs in an area, and
goes through `lab.compile`, `lab.compilePackage`, `lab.archive`,
`lab.executable` and `lab.once`, which run each command once however many
pages want it. `record` in `gen/formats.gl` writes bytes with their
fields' names and values. A field whose value moves is
`moving(true, SIZE, NAME)` in place of `field(SIZE, NAME)`, and any other
text that does is `moves(text)`; mark nothing that a rebuilder has to
write as it is.

## Reference pages

A table that a reader copies is made from the source each time the site
is. An area has a function that gives its rows, and a page has
`{{table NAME}}`. There are three ways, with an example of each:

| Way | Example | |
| --- | --- | --- |
| all from the source | R.1: `gen/tokens.gl`, `pages/ref/tokens.md` | the function reads the source by name, or asks the compiler's own packages |
| with columns by hand | R.19: `gen/passes.gl`, `data/passes.txt` | a column of the kind `Written` is taken from the file of the table's name |
| worked out by a program | R.32: `gen/sizes.gl` | the page prints the program, and the function returns an error if the tree's own table differs |

```gloss-part
fn passesTable(s: *Site) Result<Rows, string> {
	...
	rows.push(Row(key: name, group: "", cells: [number, name, when]));
	...
	return Ok(Rows(what: "passes", columns: [column("No.", Number), column("Pass", Code), column("With -N"), column("What it does", Written)], rows: rows));
}
```

- A **key** is unique and stays the same from one version to the next: a
  name, never a row's number. It is the row's address,
  `ref-passes.html#passes.lower`, and what `[[passes:lower]]` names.
- `data/NAME.txt` starts with the titles, the key's first, and has a line
  for each key: `key | cell | cell`. A line starting with `# ` is a
  comment, `\|` a bar in a cell, and `-` says that there is nothing to
  say. The check fails for a row without a line, for a line without a row,
  for a key that is there twice, and for an empty cell.
- Kinds of columns: `Words`, `Code`, `Number`, `Marked` (with the marks of
  a paragraph) and `Written`.
- Rows with a `group` stand under headings, with links to them above the
  table. A page has 2,000 rows at most: a larger table is split over
  pages by its groups, `{{table rules-amd64 | Shifts | Flags}}`. Once one
  page shows a table, every row of it has to be on one page, and on one
  only.
- Count what you read, and compare the count with one that the source
  says or that another way of counting gives. A pattern that no longer
  fits the source must fail, and not give a shorter table.
- The page says what the columns mean, and which chapter teaches the
  subject. It gets a box that narrows the rows by itself, the search of
  the site finds its rows by their keys and by what stands in the first
  column of names, and `pages/reference.md` lists it.
- A column of long texts gets a least width by itself, and one of short
  texts none. Set widths in an area's `style` only where that looks
  wrong, by the place of the column: `tr[id^="ops-a"] td:nth-child(9)`. A
  cell of a `Code` column is a `td` without a `code` inside.
- `outline.md` may say how many rows a table has, `` `passes` 59 ``, and
  the check holds it to within a tenth. `` `generic.rules` 1,656 `` is
  for the rules of a file in `rules/text`.

## Code that readers copy

The smallest runtime and the first compiler are given whole. A page shows
a file in pieces, and the pieces of all pages, in reading order, with an
empty line between two, are the file:

````text
```file first/main.c | The caption may say what the piece is for.
...
```

```file first/main.c replace int emit( | A later version of the piece that starts so.
...
```

```run on=linux/arm64 needs=cc | Commands, run by sh -eu.
cc -o first first/main.c
./first main.gl >out.s
```

```output
what they print, if a page says it
```
````

- A `run` block works in a directory that has the files as they are at
  that place, byte for byte as in `site/code/`, and the running program as `main.gl`. The blocks of one
  page share the directory, in order. `$T` is the directory of `glossc`,
  `glossasm` and `glosslink`, and `$ROOT` the tree.
- It fails the check if a command fails, or, with `fails`, if none does;
  and if an `output` block follows it, if they print anything else. An
  `output` block stands directly after its `run` block; elsewhere the
  check refuses it, for nothing would compare it.
- `on=` is for a block that can run on one kind of machine only, and
  `needs=` names the programs it needs besides the toolchain and those of
  every Unix. Where it cannot run, the check prints a line SKIPPED. CI's
  Linux is a bare Debian, without a C compiler and without `make`. Say on
  the page what a reader sees; never give an output that was not made.
- `slow` is for a block of more than a few seconds: `-quick` leaves it out.
- The files are in `site/code/`, and each piece links to its file. The
  notice of Gloss's licence is put above a file that has no notice, below
  a `#!` line, before the commands run: the number of a line in what they
  print counts it. Code that comes from Go has Go's in its first piece.
  The comments of `.gl .c .h .js .mjs .sh .py .toml .yml .yaml .mk .gdb .s
  .S .ld .lds .css` and of a Makefile are known, `.json` and `.txt` get no
  notice, and any other kind has to bring its own.
- "Every command is run by the site's check", in the plan, means these
  blocks.

## Adding to the generator

An **area** is a file, `gen/<area>.gl`, that adds itself to the list:

```gloss-part
fn init() {
	areas.push(Area(
		name: "liveness",
		tables: {"liveness-maps": livenessMaps},
		checks: {"liveness-points": livenessPoints},
		whole: [Whole(name: "the live pointers of every sample", slow: false, run: livenessAll)],
	));
}
```

| Field | What it adds |
| --- | --- |
| `checks` | `{{check NAME ARGS}}`: a function that gets the site and the table after it, and returns what is wrong |
| `whole` | a check of several tables or of the source. `holds` lists the `{{check}}`s it is for, and `covers` the tables, fences and stages of other areas that it tests, so that `-page` runs it; `wholeSite` if it is about no page. `slow` if it takes more than a second |
| `tables` | `{{table NAME}}` |
| `dumps` | a stage for `{{dump}}`: a function from what is asked to the text |
| `traces` | runs for `-record` and `{{dump trace NAME}}` |
| `directives`, `fences` | more kinds of block |
| `goals` | links to what the area shows and is no table: `[[rule:FnDecl]]` asks the function of the name `rule` |
| `measure` | what `-measure` writes to `measured/<area>.txt`, as names and values |
| `style` | rules for the style sheet, with the variables of `gen/style.gl` for colours |

Every name that the file declares at its top begins with the area's name,
`livenessMaps`, so that two areas never clash; the check fails otherwise.
A method of a type of your own needs no such name. An area that grows is
split into files that each are an area. The name of a file does not end
in `_linux`, `_arm64` or the like, which would compile it for that
machine only. Helpers that all may use: `quoted`, `part` and `sourceOf`
(`gen/source.gl`), `rowsOf`, `one`, `codeOf`, `inputOf`, `differ`,
`diagnosticsOf` (`gen/checks.gl`), `plainTable` (`gen/figures.gl`),
`aligned` and `record` (`gen/formats.gl`).

**Side by side.** The tables are made at once, and so are the checks, each
with a `Site` of its own. So a function of `gen/` may not keep anything
in a variable at the top of a file, and the check refuses one. What is
worked out once is a `const` made with `keep`, and three helpers of
`gen/keep.gl` are for all:

```gloss-part
const livenessKept = keep<Result<Liveness, string>>();

fn livenessOf(s: *Site) Result<Liveness, string> {
	return livenessKept.get("", () => livenessRead(s));  // read once, whoever asks first
}
```

- `regexOf(PATTERN)` is `regex.must`, which reads its pattern again at
  each call: in a loop that took more time than the work.
- `runnerCommand(PROGRAM, ARGS...)` is `process.command` for the generator,
  with `within(TIME)` for a limit, and `s.lab.command` gives one for a tool.
  A small process of its own starts the program (`runner.gl`). With
  `process.command` macOS copies the table of all the generator's memory for
  each program, which once took more time than the checks.
- `checkAlone(PATH, FILES, IMPORTER, USE)` is the compiler's checker. It
  keeps state in variables, and one runs at a time. `USE` gets the result,
  and returns plain data of it.
- A long text is put together with `text.Builder`. `src += line` copies
  all of it for each line.
- A map has no order. Sort its keys before they become rows or messages,
  or the site differs from one run to the next.

**Keeping it fast.** With four processors, on Linux, all of the check
takes about 40 seconds once the packages of the three machines are in the
build cache, and 35 on a Mac with fifteen. Most of it is the units of the
tree (R.7), the two lexers, the formulas of the operations (R.12 to R.14)
and the sweeps of the two assemblers (R.21 to R.24); `-times` has the rest.
A tool is run once for each program, machine and set of flags
(`lab.once`), and the largest check decides how long the end takes.
Before you add something slow, make it smaller: a sample in place of the
whole tree. If it still takes more than a second, mark it `slow`. CI runs
everything, slow or not; nothing may be left out there. On macOS each
program that is started costs more the more memory the generator holds,
about 0.07 seconds for each GB, so give a tool many inputs at once.

**The same on every machine.** The site is generated on one machine and
checked on three. So a page has no path, time or number of cores, a dump
is for a machine that it names, and what can only be seen by running a
program on one system is a trace, or a block with `on=`.

## What is checked

- Samples of tokens, tapes, traces and errors are the output of the
  compiler's lexer, and dumps that of the toolchain. Nothing is typed by
  hand.
- Quoted code is found by the name of its declaration, which must exist. A
  function of the same file that it calls must be quoted too, or named on
  some page.
- The generator has a second lexer (`gen/lexer_model.gl`), whose tables are
  the pages' own: the first bytes, the classes of bytes, the operators, the
  keywords, the kinds that end an operand, the three machines for
  numbers, and the messages. Its rules for names, strings, templates,
  elements and comments, and for what is wrong with a number, are code.
  Its tokens and its errors are compared with those of the compiler's
  lexer on every short string of operators, every byte after every state
  of the machines, every character of Unicode, every source file of the
  tree, and generated input. So a wrong row in one of these tables, a
  changed message, or a new operator, fails the check.
- The tables after a `{{check NAME}}`, listed below. A name that no area
  has fails.
- Tables made from the source, their hand-written columns, and that each
  row is on one page.
- Links, those to files of code among them; two things on a page with one
  address; terms that are defined twice; tabs with one title.
- `blocks.md` and the tables of this file: they have every check,
  directive, fence, stage and kind of link that the generator has, and no
  other. `pages/reference.md`: every reference page answers a question.
- Layouts with `of=`, and that the numbers that may move are no others.
- The commands of `run` blocks, and the files that the pages build.
- The running program is compiled for all three machines, linked, and run.
- `outline.md`: its chapters are those of `pages/index.txt`, or name the
  pages they were written as; their sources are in the tree; none builds on
  a later one.
- `coverage.txt` has every package and no other, and names chapters that
  exist.
- The sizes in `measured/tree.txt` are within a fifth of the tree's. Speeds
  are not checked.
- The specimen, so that a change of the generator is seen in each kind of
  block.

`blocks.md` has the checks of the reference pages.

| Check | The table | Held to |
| --- | --- | --- |
| `kinds`, `kinds-parser`, `kinds-unused` | every token kind | the source; each sample is run |
| `keywords`, `operand`, `name-like`, `bare`, `bare-operand`, `bare-statement` | words and lists of kinds | the source |
| `operators`, `first-byte`, `classes` | operators, bytes | the comparison of the two lexers |
| `fields FILE NAME` | a struct's fields, and their types in a column `Type` | the source |
| `cases` | an input and its tokens, as kinds or as text | the lexer |
| `angle` | an input and whether its first `<` is an operator or an element | the lexer |
| `tag`, `content` | what each byte gives inside an element | the lexer, for all 256 bytes |
| `errors` | each `Error` token: the function, a sample, the token's text, who reports it | the lexer; the functions are all that give one |
| `messages` | each message of the lexer: what is wrong, a sample, the text the error covers, and the message, its words in capitals to be filled in | the comparison of the two lexers; the sample is run |
| `embeds` | code, and the files it embeds | `embeds` of the lexer |
| `pieces` | how the tokens of a template start and end | the lexer |
| `semis` | a file, whether it is of today's Gloss, and where its first bare line ends | `usesSemicolons` and `firstBareLine` |
| `splits`, `val` | what the parser makes of a token | the parser |
| `diagnostics` | a file or statement, and a part of what the compiler says of it, or "accepted" | the checker |
| `escapes` | each escape and its value, in a string and in a character | the checker, and a program that is run |
| `tests` | tests that a page names, with their directories | the source |
| `glossary` | the terms, on their page | each once, with a chapter of the plan |

What needs a program or a machine that is not here is left out, and the
check prints a line that starts with SKIPPED for each:

| Without | is left out |
| --- | --- |
| LLVM's `llvm-objdump` of a known version | that a second assembler reads the words of arm64 as the page writes them, and finds none unknown |
| LLVM 22's `llvm-mc` | to ask it again about the examples of amd64 (its answers in `measured/x86.txt` are compared), and about the units and suffixes of EVEX |
| a C compiler, `cc` | the numbers of the system against its headers |
| a program of `needs=`, or the machine of `on=` | that `run` block |
| the other system, Linux or macOS | what its signals do |
| the machine of a recorded run | to run it again and compare the lines |

All else runs everywhere: `glossc`, `glossasm` and `glosslink` make code
for all three machines on each of them.

Everything else is not checked by a program: the prose, among it the rules
for a bare line break, the speeds, and the tables without a `{{check}}`,
such as the one of contextual words on the page on names and the one of
files that end too early. Read them again when the code beside them
changes. A new table that a reader would copy should have a check, or be
made from the source.

## How the pages are written

The pages on the lexer set the style, and the owner has approved it. Read
`pages/lexer.md`, `pages/lexer-numbers.md` and `pages/lexer-after.md`
before your first page, and one of them again after it.

- **The start.** Most pages open with a figure from the running program,
  and then a problem that the reader can see: "Many operators begin with
  the same byte. After a `<` the token may be `<`, `<<`, `<<=`, `<=` or
  `<-`." The rule comes after the problem, never before.
- **One idea on a page**, and a heading that says it in plain words:
  "Names after a dot", "Why the sign is not part of the number".
- **The order inside**: the problem, the data, the algorithm, the code of
  the source with what it does not say about itself, a trace of an
  example, a table of edge cases, and last why it is made this way and
  what the other ways would cost.
- **Sentences are short**, in the present tense, and say one thing. The
  words are ordinary ones. The subject is the thing that acts: the lexer
  cuts, the parser asks. "You" is for what the reader does, and "we" does
  not occur.
- **A term** is in **strong** once, where it is explained, and used freely
  after. Its line in the glossary is written with it. Link a term from
  another part at its first use on a page, and no further.
- **Exact and complete.** A number, a limit and an exception are given
  where the rule is. "This list is complete" is said when it is so and
  checked. "Usually" is said only with what happens otherwise.
- **What is wrong is said to be wrong**, and so is what is only a habit:
  "The number is a guess that has worked." A reason is given for each
  choice, or the text says that it could have been otherwise.
- **Tables** for what is looked up, prose for what is understood. A table
  has a sentence before it that says how to read it.
- **Nothing beside the matter**: no greeting, no summary of what was just
  said, no praise of the design, no joke, no exercise and no quiz. No
  exclamation marks, no dashes in the middle of a sentence, no emoji.
- **A caption** is a whole sentence that says what to see.
- Spelling is British (behaviour, colour), with -ize.

## What the trial chapters taught

Four chapters were written first and rebuilt from their text: the
container of export data, register allocation, maps and the bits of arm64.
Real input came out right nearly everywhere on the first run. These are the
faults that were left, as rules. They matter more than the style.

**Pseudocode**

1. Every algorithm on a page is run. Its area has a program that does those
   steps, line for line, on real input. The one block that nobody had run
   was the one that never ended. After each edit, compare the two again: a
   program that is quietly better than the page hides the page's mistake.
2. If the text under a block corrects the block, change the block. Readers
   copy the code first. Refusals, limits and conditions stand in it too.
3. For what is kept between two steps, say what it holds at the start, when
   it is emptied, and what happens if the loop runs no times.
4. For recursion, say when the number is entered, what is filled, and in
   which order.
5. "First", "lowest" and "in order" need an "of what". One procedure has
   one name, and its parameters are written out.
6. Say how wide a number is, whether it has a sign, what a shift by the
   whole width gives, and what an absent value is.
7. Three conditions or more belong in a box or a table, not in a sentence.

**Claims**

8. "Each once", "always", "never" and "enough" are counted over the whole
   tree before they are written, or somebody tries to break them.
9. For each rule, break it in the program and see whether the check
   notices. If nothing decides a rule, write an input that does, or say
   that the rule is not checked.
10. Test with little: few registers, a small limit, a short buffer. Normal
    input hardly reaches the hard parts. Test with made input as well as
    the tree, and compare what is refused, not only what is taken.
11. Where the compiler's bytes can be compared, compare them. A count or a
    round trip misses real mistakes. A check that looks at the beginning
    only, or passes when there is nothing, is none.
12. The generator holds what a caption says, and each input of a figure is
    given: the seed, the offsets, a value to try with.

**The text**

13. The order on a page is that in which a reader builds. No figure needs a
    term that comes later, and each name in a dump is explained there.
14. A few words from a chapter that does not exist yet are explained where
    they are used. A link that says "planned" explains nothing.
15. Say what each step does for the odd kinds: nil, empty, of no size, not
    equal to itself, already at its end.
16. If the program does otherwise for some types or on one machine, say so
    where the behaviour is taught.
17. A listing that says what the pseudocode has said is left out. No motive
    is given that the source does not give.

The second round, 27 chapters in twelve parts, added these.

**Oracles**

18. An oracle calls the real code, set up as the compiler sets it up. One
    that is written from the same reading as the page confirms the page's
    mistake, and a full score from it means nothing.
19. A round trip does not test an order, a tie or a default, for what was
    read is right already. Reverse or mix the input first. Give made input
    names whose order is not that of the source, and two candidates for
    every "first" and "last".
20. A second program quietly does more than the page: it leaves out a
    duplicate, it stops at a missing part. After each edit read the two
    side by side, and run what is in tables from the generated page.
21. A check says how many cases it saw and fails if they are few. An empty
    figure, a skipped class of input and a check that is never called have
    all passed. What a check sets aside is compared all the same.
22. Plant one mistake at a time, and first see the check pass without it.
23. A result that was guessed right is a finding. Look the guess up.

**Words that hide something**

24. "It has 4 bytes", "in the same way", "find the bracket that closes it",
    "sorted by name": say what "it" is, write the loop out, say what a wrong
    bracket and the end of the file do, and give the whole key of the sort.
25. "The checker refuses it", "it means nothing anyway" and "you need none
    of it" are claims about another stage. Ask that stage, with three
    programs around the case.
26. If two programs read the same thing, say what each does with a wrong
    one. If two sources state one rule, say which one counts.
27. For a new object give every property: its type, its place, its position
    in the source, and what it takes over from the old one. For each error
    say whether the step returns or goes on, and what is changed already.
28. A list of names or of conditions in a sentence is a table, held to the
    source. A helper of fewer than ten lines is printed, not described.
29. A rule stands in one place. When a page is corrected, look for the same
    sentence on the reference pages.

The chapters on types and checking added these.

30. The pseudocode says what is *right*. What the compiler does wrongly is a
    list of line changes, which the check applies before it compares, as
    `running/operands/faults.txt` does. Then no reader copies a fault, and
    every other difference shows. Run the right version over the tree too:
    it has to refuse no real program.
31. The input of a test holds no answer. If an outline marks what a name is,
    the rule for it is untested. The answer comes from the end of the claim:
    "the bits that a program gets" needs a program that prints them.
32. A whole decision is one procedure. Rules that are spread over headings
    are each right and together incomplete. All wording of messages stands
    in one place, copied from runs.
33. "No program suffers from it", "it has no influence" and "harmless" are
    claims. Spend ten minutes on the program that would show the contrary,
    with a limit of time and memory.
34. For a limit run the last case that works and the first that fails. For
    a flag, a passage "while X is looked at" and every form of a statement,
    say for which node it holds: itself, inside it, through parentheses.
35. A result that rests on a "no" given meanwhile is not kept. What is
    emptied on entry is put back on leaving. Both mistakes were made.
36. Try names in another order, a keyword as a name, a name that begins with
    a letter outside ASCII, `_`, and a type called `T`.
37. No check depends on the machine that runs it. A product and a sum in
    floating point are rounded once on arm64 and twice on amd64.

Start the site's check in the foreground: started with `&` or `nohup` it
inherits ignored signals. Headless Chrome follows the system's theme, so
force light and dark, and look at 390 pixels in an iframe.

## A checklist for a page

1. Its chapter's entry in `outline.md` is read, with "Rules for every
   page", and the pages named under *After* that exist.
2. `chapter:`, and `place:` if there are several; `need:` says required or
   optional, and what is lost without it.
3. It says what comes in, what goes out, and where in the whole it stands.
4. Every number, name, table and dump is from the source, by a directive.
   Every table that a rebuilder copies has a `{{check}}` or is a
   `{{table}}`, and every layout of a type of the source has `of=`.
5. A function that quoted code calls is quoted or explained.
6. Someone who has only this page and those before it could write the
   stage: format to the byte, order, ties, limits, errors.
7. Both machines are there in full where the chapter has machine code.
8. New terms are in the glossary; `-terms` lists those it uses and does
   not link.
9. The section ends with how to test one's own version.
10. Looked at in a browser, at 1280 and at 390 pixels, light and dark.
    Nothing but listings, wide tables and graphs scrolls sideways.
11. `scripts/check-internals.sh -pages` and `scripts/check-docs.sh` pass,
    and `gloss fmt` changes nothing in your files of `gen/`. What your area
    adds has its line in `blocks.md`.
12. `site/` is not in the commit. What you found wrong in the compiler,
    the runtime or std is reported, and not changed.

## Rebuilding a chapter from its text

The aim is that a reader can write the stage again. Whether a chapter is
enough for that, its writer cannot say. So someone who has not seen the
source writes the stage from the pages alone, and the result is the
chapter's score.

The lexer shows what to expect of it. `gen/lexer_model.gl` is a second
lexer, and it takes its tables from the pages themselves: the bytes, the
operators, the keywords, the machines for numbers, the messages. A
comparison with the compiler's on short strings, on every character and on
every file of the tree finds each wrong row. But the rules for names,
strings, templates and comments are code in it, and whoever wrote that
code had read the source. Where the page is silent about such a rule, the
second lexer is right all the same, and no comparison can say so. Only a
writer who does not know the answer finds what is missing.

1. **The kit** has two things. The pages are the generated site with the
   chapter, the chapters before it and the reference pages. The test is a
   set of inputs and a program that says what is right for each, without
   its source or a hint of how it is done. First try the test on the real
   stage, which has to pass, and on one with planted mistakes, which has
   to fail.
2. **The rebuilder** opens nothing but the kit: not the repository, not
   Go's source, not the web. What one remembers of such programs counts as
   opening them. Where the pages do not say something, that is a finding:
   it is written down before the guess.
3. **The first run** is complete, over all inputs, and its numbers are
   noted before any difference is looked at. They are the score. A
   corrected program always gets everything right in the end.
4. **Each difference** has one cause: the page is *wrong*, *silent* or
   *unclear*, with the sentence quoted, or the *slip* is the rebuilder's
   own. A slip that two people make is an unclear page.
5. **The report** is short, and has a line for each of these:

| Line | For example |
| --- | --- |
| The pages, the commit, the language of the rebuild | chapter N.N, two pages, at the commit C, in Python |
| The first run | N of M inputs, before any look at the differences |
| Findings | wrong N, silent N, unclear N, slips N; each with its sentence |
| After the corrections | N of M |
| Guesses that happened to be right | they are findings too, and no run shows them |
| Read more than twice, or needed earlier | the sentence, or the term |
| Superfluous | what could go |
| Not tried | what the test does not reach |

6. **The writer** finds the truth of each finding in the source, not in
   the report, and corrects the page. If the rebuild is short enough, it
   becomes an area that runs in the site's check, as the second lexer
   does, and then reads its tables from the pages.

## Putting the branches together

Merge them one after another, and only then:

1. `gloss run ./gen -check-pages`: two definitions of a term, a chapter
   with two pages of the same place, and two areas with one name show here.
2. Read the pages in their order across the seams between writers: a term
   that is used before it is explained is found by no program.
3. `gloss run ./gen`, look at the front page and at `reference.html`, and
   commit `site/`.
4. `scripts/check-internals.sh`, `scripts/check-docs.sh`,
   `scripts/ci.sh -quick`.
