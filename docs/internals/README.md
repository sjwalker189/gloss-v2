# How Gloss is made

A site that explains the compiler and the runtime, from the bytes of a
source file to the running program, in enough detail to write them
again. The generated static site is in `site/` (open `site/index.html`;
it needs no server). Chapters that are only planned are marked as such.

- `outline.md` is the plan of the whole site: every chapter, what it says,
  its sources, how it is tested, and the order of writing. Read it before
  writing a page.
- `pages/index.txt` lists the parts, their pages in reading order, and
  the chapters that are planned, by their numbers in the outline.
- `pages/<name>.md` is the text of a page, in the format below.
- `running/main.gl` is the program that is followed through every stage.
- `coverage.txt` lists every package of the toolchain and the runtime with
  the page that teaches it, the chapters that will, or why none does.
- `measured.txt` holds what changes with every commit and machine: sizes
  and speeds, with their date. Pages name them.
- `gen/` is the generator, written in Gloss. It imports the compiler's own
  lexer, parser and checker.
- `rules/` has the compiler's rewrite rules in short form, with a rule
  compiler that makes the compiler's code of them: `rules/README.md`.

With the Gloss toolchain on your `PATH`:

```sh
cd docs/internals
gloss run ./gen                  # write site/
gloss run ./gen -check           # fail if site/ is stale or a page is wrong
gloss run ./gen -text all.txt    # everything a reader sees, as plain text
gloss run ./gen -measure         # measure again: writes measured.txt
gloss run ./rules/check          # fail if the rules are not what the compiler does
```

`scripts/check-internals.sh` runs both checks, and so does `scripts/ci.sh`.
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
| `{{check NAME}}` | nothing: the table after it is held to the source or run, see below |

A fenced block has a kind, and most take a caption after a `|`:

| Fence | What it shows |
| --- | --- |
| `gloss`, `gloss-part`, `text` | a listing; `scripts/check-docs.sh` checks the syntax of a plain `gloss` one |
| `pseudo` | pseudocode; `-- ` starts a comment. A line has at most 42 characters, which is what a phone shows |
| `lex OPTIONS` | a sample as the compiler's lexer reads it |
| `machine` | a state machine, drawn from its states and edges, and the same as a table |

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

## What is checked

- Samples of tokens, tapes, traces and errors are the output of the
  compiler's lexer. Nothing is typed by hand.
- Quoted code is found by the name of its declaration, which must exist. A
  function of the same file that it calls must be quoted too, or named on
  some page.
- The generator has a second lexer (`gen/model.gl`), whose tables are the
  pages' own: the first bytes, the classes of bytes, the operators, the
  keywords, the kinds that end an operand, the three machines for
  numbers, and the messages. Its rules for names, strings, templates,
  elements and comments, and for what is wrong with a number, are code.
  Its tokens and its errors are compared with those of the compiler's
  lexer on every short string of operators, every byte after every state
  of the machines, every character of Unicode, every source file of the
  tree, and generated input. So a wrong row in one of these tables, a
  changed message, or a new operator, fails the check.
- The tables after a `{{check NAME}}`, listed below.
- The running program is compiled for linux/arm64 and its forms at each
  stage are read from the compiler; it is also run.
- `outline.md`: its chapters are those of `pages/index.txt`, or name the
  pages they were written as; their sources are in the tree; none builds on
  a later one.
- `coverage.txt` has every package and no other, and names planned chapters.
- The sizes in `measured.txt` are within a fifth of the tree's. Speeds are
  not checked.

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
| `tests` | tests that a page names | the source |

Everything else is not checked by a program: the prose, among it the rules
for a bare line break, the speeds, and the tables without a `{{check}}`,
such as the one of contextual words on the page on names and the one of
files that end too early. Read them again when the code beside them
changes. A new table that a reader would copy should have a check:
`gen/checks.gl` has those that run something, `gen/verify.gl` those that
read the source.
