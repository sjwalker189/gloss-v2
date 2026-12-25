# How Gloss is made

A site that explains the compiler and the runtime, from the bytes of a
source file to the running program, in enough detail to write them
again. The generated static site is in `site/` (open `site/index.html`;
it needs no server). Planned pages are marked as such.

- `pages/index.txt` lists the parts, their pages in reading order, and
  the pages that are planned.
- `pages/<name>.md` is the text of a page, in the format below.
- `running/main.gl` is the program that is followed through every stage.
- `coverage.txt` lists every package of the toolchain and the runtime with
  the page that teaches it, the part that will, or why none does.
- `measured.txt` holds what changes with every commit and machine: sizes
  and speeds, with their date. Pages name them.
- `gen/` is the generator, written in Gloss. It imports the compiler's own
  lexer, parser and checker.

With the Gloss toolchain on your `PATH`:

```sh
cd docs/internals
gloss run ./gen                  # write site/
gloss run ./gen -check           # fail if site/ is stale or a page is wrong
gloss run ./gen -text all.txt    # everything a reader sees, as plain text
gloss run ./gen -measure         # measure again: writes measured.txt
```

`scripts/check-internals.sh` runs the check, and so does `scripts/ci.sh`.
After a change of the compiler that a page quotes or describes, run the
generator, read what it says, and correct the page.

## The format of a page

A page starts with `name: value` lines, up to the first blank one:

| Line | Meaning |
| --- | --- |
| `title:` | the heading, and the name in the contents |
| `tab:` | the title of the browser's tab, two to four words |
| `search:` | two or three sentences that describe the page |
| `need:` | (may be left out) whether a rebuild requires the subject, shown under the heading |

The text is Markdown: `##` and `###` headings, paragraphs, lists, tables,
`code` (`` ` `` for a backquote), **strong**, *stress*. A link to a page
names its Markdown file, `[names](lexer-names.md#where-a-name-ends)`, and
fails the check if the page or the heading is not there. `{{m name}}` in
the text is a value of `measured.txt`.

A directive is a line of its own:

| Directive | What it shows |
| --- | --- |
| `{{code FILE NAME}}` | the declaration `NAME` of `FILE` (`Type.method` for a method), with its comment |
| `{{code FILE NAME :: FIRST :: LAST}}` | its lines from the one that starts with `FIRST` to the next that starts with `LAST`; `LAST +2` is two more |
| `{{tape TEXT \| POINTS \| CAPTION}}` | the tokens of a piece of the running program; those with a text of `POINTS` (split by `, `) are pointed at |
| `{{program CAPTION}}` | the whole running program |
| `{{tree CAPTION}}` | the syntax tree of the running line |
| `{{bytes CAPTION}}` | the 256 bytes, by the first-byte table |
| `{{map}}` | the front page's list of parts, with the running line in each |
| `{{coverage}}` | the packages taught by written pages |
| `{{check NAME}}` | nothing: the table after it is held to the source, see below |

A fenced block has a kind, and most take a caption after a `|`:

| Fence | What it shows |
| --- | --- |
| `gloss`, `gloss-part`, `text` | a listing; `scripts/check-docs.sh` checks the syntax of a plain `gloss` one |
| `pseudo` | pseudocode; `-- ` starts a comment |
| `lex OPTIONS` | a sample as the compiler's lexer reads it |
| `machine` | a state machine, drawn from its states and edges |

The options of `lex` are what to show, in order: `tape`, `table` (offsets,
lengths, kinds), `trace` (a row for each turn of the lexer's loop),
`stack=templates` and `stack=elements` (a tape with the stack above each
token). `depth`, `templates`, `elements` and `mode` add columns to the
trace, `point=X` points at tokens with the text or the kind `X`, and
`bytes` reads `\xNN`, `\n` and `\r` in the sample.

The lines of a `machine` are
`state ID X Y "label" [gives KIND [unless BYTES]]` and
`edge FROM TO "label" [bend N] : BYTES`, where bytes are written
`0-9 _ 0x80-0xff`. In the figure of the lexer's modes an edge has
`on EVENTS` in place of bytes.

## What is checked

- Samples of tokens, tapes and traces are the output of the compiler's
  lexer. Nothing is typed by hand.
- Quoted code is found by the name of its declaration, which must exist.
- The generator has a second lexer (`gen/model.gl`) that works from the
  pages' own tables and figures. It is compared with the compiler's on
  every short string of operators and of digits, on every source file of
  the tree, and on generated input. So a wrong table, or a new operator,
  fails the check.
- Tables after a `{{check NAME}}` are compared with the source: `kinds`,
  `kinds-parser`, `kinds-unused`, `keywords`, `operators`, `first-byte`,
  `operand`, `name-like`, `bare`. Tables of edge cases are run: `cases`
  (an input and its tokens, as kinds or as text), `angle` (an input and
  whether its first `<` is an operator or an element) and `semis`. `tests`
  is a table of tests that must exist.
- The running program is compiled for linux/arm64 and its forms at each
  stage are read from the compiler; it is also run.
- `coverage.txt` has every package and no other.
- The sizes in `measured.txt` are within a fifth of the tree's. Speeds are
  not checked.

The prose itself is not checked by a program. Read it again when the code
beside it changes.
